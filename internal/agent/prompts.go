package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/behavior"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
	"github.com/NeoLabs-Systems/neoagent/internal/timezone"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// PromptSources are what the system prompt draws on: the behavior modules
// (persona, agent identity, channel style), memory, and the clock.
type PromptSources struct {
	DB     *dbx.DB
	Memory *memory.Manager
}

var _ ai.PromptSources = (*PromptSources)(nil)

// behaviorEnabled resolves which behavior modules are on for a chat: the stored
// configuration with its platform and room overrides.
func (p *PromptSources) behaviorEnabled(ctx context.Context, userID int64, agentID, platform, chatID string, isGroup bool) func(string) bool {
	return behavior.NewStore(p.DB).Resolve(ctx, userID, agentID, platform, chatID, isGroup).ModuleEnabled
}

func clampText(text string, maxChars int) string {
	value := strings.TrimSpace(text)
	if value == "" || len([]rune(value)) <= maxChars {
		return value
	}
	return string([]rune(value)[:maxChars]) + "\n...[trimmed]"
}

type promptEntry struct {
	priority int
	section  string
	content  string
}

// Behavior is the agent's behavior prompt.
func (p *PromptSources) Behavior(ctx context.Context, userID int64, c ai.PromptContext) (ai.BehaviorPrompt, error) {
	audience := c.MemoryAudience
	if audience == "" {
		audience = "owner"
	}
	on := p.behaviorEnabled(ctx, userID, c.AgentID, c.Source, c.ChatID, audience == "shared")
	voice := c.LatencyProfile == "voice" || c.TriggerSource == "voice_live"
	var out ai.BehaviorPrompt
	var entries []promptEntry
	if on("persona") {
		out.Persona, out.Audience = prompts.Text, p.audienceName(ctx, userID, c, audience)
		if voice {
			out.Persona = prompts.Spoken
		}
		for _, d := range p.personaContext(ctx, userID, c, audience, voice) {
			entries = append(entries, promptEntry{80, "dynamic", d})
		}
	}
	if on("agent_identity") && c.AgentID != "" {
		if text := p.agentIdentity(ctx, userID, c.AgentID, c.TriggerSource); text != "" {
			entries = append(entries, promptEntry{60, "dynamic", text})
		}
	}
	if on("channel_style") {
		entries = append(entries, promptEntry{100, "stable", channelStyle(c, audience)})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].priority > entries[j].priority })
	for _, e := range entries {
		if e.content == "" {
			continue
		}
		if e.section == "stable" {
			out.Stable = append(out.Stable, e.content)
		} else {
			out.Dynamic = append(out.Dynamic, e.content)
		}
	}
	return out, nil
}

// channelStyle says where the reply goes. How NeoAgent sounds is the
// persona's job; this only adds what the medium and audience change.
func channelStyle(c ai.PromptContext, audience string) string {
	switch {
	case c.TriggerSource == "voice_live" || c.LatencyProfile == "voice":
		return "CHANNEL: a spoken conversation. what you write is said out loud."
	case c.PublicAudience:
		return "CHANNEL: a public thread. people other than the owner read this, so write it clean: full sentences, proper spelling and punctuation, still direct and friendly."
	case c.TriggerSource == "messaging" && audience == "shared":
		return "CHANNEL: a group chat. you're one of the people in it: chime in naturally, don't take over or narrate what you're doing. when someone asks you for something, give them the full answer."
	case c.TriggerSource == "messaging" || c.MessagingOutput:
		return "CHANNEL: a messaging app. one text, or a few when the thought has separate beats."
	}
	return "CHANNEL: the NeoAgent app chat. markdown renders here, so a list, a code block or a link shows up properly when the content needs one."
}

// audienceName is who the persona talks to: the owner by name, or everyone
// in a shared chat or public thread.
func (p *PromptSources) audienceName(ctx context.Context, userID int64, c ai.PromptContext, audience string) string {
	switch {
	case c.PublicAudience:
		return "the people in this thread"
	case audience == "shared":
		return "the people in this chat"
	}
	return p.ownerName(ctx, userID)
}

func (p *PromptSources) ownerName(ctx context.Context, userID int64) string {
	var display, username sql.NullString
	_ = p.DB.R.QueryRowContext(ctx, `SELECT display_name, username FROM users WHERE id = ?`, userID).Scan(&display, &username)
	if name := strings.TrimSpace(display.String); name != "" {
		return name
	}
	if name := strings.TrimSpace(username.String); name != "" {
		return name
	}
	return "them"
}

var spaceRun = regexp.MustCompile(`\s+`)

func cleanNote(value string, maxLength int) string {
	text := strings.TrimSpace(spaceRun.ReplaceAllString(value, " "))
	if r := []rune(text); len(r) > maxLength {
		text = string(r[:maxLength])
	}
	return text
}

func normalizeNotes(list []string, limit int) []string {
	var notes []string
	seen := map[string]bool{}
	for _, item := range list {
		note := cleanNote(item, 280)
		if note == "" || seen[strings.ToLower(note)] {
			continue
		}
		seen[strings.ToLower(note)] = true
		notes = append(notes, note)
		if len(notes) >= limit {
			break
		}
	}
	return notes
}

func splitNotes(v any) []string {
	switch n := v.(type) {
	case []any:
		var out []string
		for _, item := range n {
			out = append(out, fmt.Sprint(item))
		}
		return out
	case string:
		return regexp.MustCompile(`\n+`).Split(n, -1)
	case nil:
		return nil
	}
	return []string{fmt.Sprint(v)}
}

// collectStyleNotes accepts the freeform style blobs of identity.voice and
// ai_personality: no enum personality knobs.
func collectStyleNotes(identity *jsx.Obj, personality any, behaviorNotes string) []string {
	var notes []string
	if identity != nil {
		voice := identity.Value("voice")
		if voice == nil {
			voice = identity.Value("voice_profile")
		}
		switch v := voice.(type) {
		case string:
			notes = append(notes, v)
		case *jsx.Obj:
			switch n := v.Value("notes").(type) {
			case []any:
				for _, item := range n {
					notes = append(notes, fmt.Sprint(item))
				}
			case string:
				notes = append(notes, n)
			}
			for _, key := range v.Keys() {
				if key == "notes" {
					continue
				}
				switch val := v.Value(key).(type) {
				case string:
					if val != "" {
						notes = append(notes, key+": "+val)
					}
				case float64:
					notes = append(notes, fmt.Sprintf("%s: %v", key, jsx.Marshal(val)))
				}
			}
		}
	}
	switch v := personality.(type) {
	case *jsx.Obj:
		if list, ok := v.Value("notes").([]any); ok {
			for _, item := range list {
				notes = append(notes, fmt.Sprint(item))
			}
		}
		if s := v.Value("style_notes"); jsx.Truthy(s) {
			notes = append(notes, fmt.Sprint(s))
		}
		switch voice := v.Value("voice").(type) {
		case string:
			notes = append(notes, voice)
		case *jsx.Obj:
			if n := voice.Value("notes"); jsx.Truthy(n) {
				notes = append(notes, normalizeNotes(splitNotes(n), 12)...)
			}
		}
		for _, key := range v.Keys() {
			switch key {
			case "notes", "style_notes", "voice", "voice_profile":
				continue
			}
			if s, ok := v.Value(key).(string); ok && strings.TrimSpace(s) != "" {
				notes = append(notes, key+": "+strings.TrimSpace(s))
			}
		}
	case string:
		if strings.TrimSpace(v) != "" {
			notes = append(notes, strings.TrimSpace(v))
		}
	}
	if behaviorNotes != "" {
		notes = append(notes, behaviorNotes)
	}
	return normalizeNotes(notes, 12)
}

func formatStyleNotes(notes []string) string {
	list := normalizeNotes(notes, 12)
	if len(list) == 0 {
		return ""
	}
	lines := []string{"## Living Style Notes",
		"How this relationship usually texts. Interpret freely; do not treat as rigid knobs or scripts.",
		"They may gently shape register (tone, length, casing, humor, language mix).",
		"Safety, truth, and the current request still win. Do not announce these notes."}
	for _, n := range list {
		lines = append(lines, "- "+n)
	}
	return strings.Join(lines, "\n")
}

func (p *PromptSources) personaContext(ctx context.Context, userID int64, c ai.PromptContext, audience string, voice bool) []string {
	var dynamic []string
	if p.Memory == nil {
		return nil
	}
	shared := audience == "shared"
	behaviorNotes, _ := p.Memory.AssistantBehaviorNotes(ctx, userID, c.AgentID)
	self, _ := p.Memory.AssistantSelfState(ctx, userID, c.AgentID)
	var identity, focus *jsx.Obj
	if self.Identity != nil {
		identity = self.Identity
	}
	if self.Focus != nil && !shared {
		focus = self.Focus
	}
	var personality any
	if !shared {
		if core, err := p.Memory.CoreMemory(ctx, userID, c.AgentID); err == nil && core != nil {
			personality = core.Value("ai_personality")
		}
	}
	styleIdentity := identity
	if shared {
		styleIdentity = nil
	}
	notes := collectStyleNotes(styleIdentity, personality, behaviorNotes)
	if behaviorNotes != "" {
		dynamic = append(dynamic, strings.Join([]string{"## Assistant Behavior Notes",
			"Durable preferences for this agent/user. Interpret as guidance, not a script.",
			"System rules and the current request take priority.", behaviorNotes}, "\n"))
		var extra []string
		for _, n := range notes {
			if n != strings.TrimSpace(behaviorNotes) {
				extra = append(extra, n)
			}
		}
		notes = extra
	}
	if block := formatStyleNotes(notes); block != "" {
		dynamic = append(dynamic, block)
	}
	if !voice && !shared && !c.PublicAudience && !c.OmitSpeakingPreferences {
		if preferences, err := p.Memory.SpeakingPreferences(ctx, userID, c.AgentID); err == nil && len(preferences) > 0 {
			var lines []string
			for _, preference := range preferences {
				lines = append(lines, "- "+preference.Text)
			}
			dynamic = append(dynamic, "## Owner's standing speaking preferences\n"+
				"Use these owner-authored preferences for how you talk. The current request takes priority.\n"+
				strings.Join(lines, "\n"))
		}
	}
	shownIdentity := jsx.NewObj()
	if identity != nil {
		shownIdentity = identity.Clone()
		shownIdentity.Delete("voice")
		shownIdentity.Delete("voice_profile")
	}
	if shownIdentity.Len() > 0 || (focus != nil && focus.Len() > 0) {
		lines := []string{"## Assistant Self State"}
		if shownIdentity.Len() > 0 {
			lines = append(lines, "Identity: "+jsx.Marshal(shownIdentity))
		}
		if focus != nil && focus.Len() > 0 {
			lines = append(lines, "Focus: "+jsx.Marshal(focus))
		}
		dynamic = append(dynamic, strings.Join(lines, "\n"))
	}
	return dynamic
}

func (p *PromptSources) agentIdentity(ctx context.Context, userID int64, agentID, triggerSource string) string {
	var name, slug, description, responsibilities, instructions sql.NullString
	if err := p.DB.R.QueryRowContext(ctx, `SELECT display_name, slug, description, responsibilities, instructions FROM agents WHERE user_id = ? AND id = ?`, userID, agentID).
		Scan(&name, &slug, &description, &responsibilities, &instructions); err != nil {
		return ""
	}
	lines := []string{"## Active Agent", fmt.Sprintf("Name: %s (%s)", name.String, slug.String)}
	if description.String != "" {
		lines = append(lines, "Description: "+clampText(description.String, 600))
	}
	if responsibilities.String != "" {
		lines = append(lines, "Responsibilities: "+clampText(responsibilities.String, 1000))
	}
	if instructions.String != "" {
		lines = append(lines, "Agent instructions: "+clampText(instructions.String, 1600),
			"Tone or personality in these instructions adds to your default voice; it does not replace it.")
	}
	active := strings.Join(lines, "\n")
	if triggerSource == "agent_delegation" {
		return active
	}
	if roster := p.agentRoster(ctx, userID, agentID); roster != "" {
		return active + "\n\n" + roster
	}
	return active
}

// DelegationTarget is an agent another agent may hand work to.
type DelegationTarget struct {
	ID, Slug, Name, Description, Responsibilities string
}

func parseDelegateTargets(raw string) []string {
	var list []any
	if json.Unmarshal([]byte(raw), &list) != nil {
		return nil
	}
	var out []string
	for _, v := range list {
		if s := strings.TrimSpace(fmt.Sprint(v)); s != "" && v != nil {
			out = append(out, s)
		}
	}
	return out
}

// DelegationTargets lists the agents an agent may hand work to.
func DelegationTargets(ctx context.Context, db *dbx.DB, userID int64, sourceAgentID string) []DelegationTarget {
	var status, targets sql.NullString
	var canDelegate sql.NullInt64
	if err := db.R.QueryRowContext(ctx, `SELECT status, can_delegate, delegate_targets_json FROM agents WHERE user_id = ? AND id = ?`, userID, sourceAgentID).
		Scan(&status, &canDelegate, &targets); err != nil {
		return nil
	}
	if status.String != "active" || canDelegate.Int64 != 1 {
		return nil
	}
	allowed := parseDelegateTargets(targets.String)
	rows, err := db.R.QueryContext(ctx, `SELECT id, slug, display_name, description, responsibilities, can_be_delegated_to FROM agents
		WHERE user_id = ? AND status = 'active' AND id != ? ORDER BY is_default ASC, display_name ASC`, userID, sourceAgentID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []DelegationTarget
	for rows.Next() {
		var t DelegationTarget
		var desc, resp sql.NullString
		var canBe sql.NullInt64
		if rows.Scan(&t.ID, &t.Slug, &t.Name, &desc, &resp, &canBe) != nil {
			continue
		}
		if canBe.Valid && canBe.Int64 == 0 {
			continue
		}
		if len(allowed) > 0 && !contains(allowed, t.ID) {
			continue
		}
		t.Description, t.Responsibilities = desc.String, resp.String
		out = append(out, t)
	}
	return out
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func (p *PromptSources) agentRoster(ctx context.Context, userID int64, agentID string) string {
	roster := DelegationTargets(ctx, p.DB, userID, agentID)
	if len(roster) == 0 {
		return ""
	}
	cards := make([]string, len(roster))
	for i, a := range roster {
		responsibility := a.Responsibilities
		if responsibility == "" {
			responsibility = a.Description
		}
		if responsibility == "" {
			responsibility = "No responsibility described."
		}
		description := ""
		if a.Responsibilities != "" && a.Description != "" {
			description = " " + ai.ClampRunContext(a.Description, 160)
		}
		cards[i] = fmt.Sprintf("- %s (%s): %s%s", a.Slug, a.Name, ai.ClampRunContext(responsibility, 300), description)
	}
	return prompts.Render("runtime/agent_roster.md", map[string]string{"cards": strings.Join(cards, "\n")})
}

// MemoryContext is the memory excerpt of the system prompt.
func (p *PromptSources) MemoryContext(ctx context.Context, userID int64, agentID, audience string) (string, error) {
	if p.Memory == nil {
		return "", nil
	}
	return p.Memory.BuildContext(ctx, userID, memory.ContextOptions{AgentID: agentID, Audience: audience})
}

// UserTimeZone is the account's configured zone.
func (p *PromptSources) UserTimeZone(ctx context.Context, userID int64) (string, bool) {
	var raw sql.NullString
	if p.DB.R.QueryRowContext(ctx, `SELECT value FROM user_settings WHERE user_id = ? AND key = 'timezone'`, userID).Scan(&raw) != nil {
		return "", false
	}
	value := strings.TrimSpace(raw.String)
	var decoded string
	if json.Unmarshal([]byte(value), &decoded) == nil {
		value = decoded
	}
	return timezone.Normalize(strings.TrimSpace(value))
}

// ServerTimeZone is the host's zone.
func (p *PromptSources) ServerTimeZone() string { return ServerTimeZone() }

// ServerTimeZone is the host's IANA zone, UTC when unknown.
func ServerTimeZone() string {
	if tz := strings.TrimSpace(os.Getenv("TZ")); tz != "" {
		if zone, ok := timezone.Normalize(strings.TrimPrefix(tz, ":")); ok {
			return zone
		}
	}
	if target, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		if i := strings.Index(target, "zoneinfo/"); i >= 0 {
			if zone, ok := timezone.Normalize(target[i+len("zoneinfo/"):]); ok {
				return zone
			}
		}
	}
	return "UTC"
}

// RuntimeDetails describes the host.
func (p *PromptSources) RuntimeDetails() string {
	cwd, _ := os.Getwd()
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/bash"
	}
	name := osDescription()
	if release := osRelease(); release != "" {
		name += " " + release
	}
	return ai.FormatRuntimeDetails(runtime.GOOS, name, archName(), shell, cwd)
}

var (
	osReleaseOnce  sync.Once
	osReleaseValue string
)

// osRelease is the kernel release, as Node's os.release() reports it.
func osRelease() string {
	osReleaseOnce.Do(func() {
		if runtime.GOOS == "windows" {
			return
		}
		out, err := exec.Command("uname", "-r").Output()
		if err == nil {
			osReleaseValue = strings.TrimSpace(string(out))
		}
	})
	return osReleaseValue
}

func osDescription() string {
	switch runtime.GOOS {
	case "darwin":
		return "Darwin"
	case "linux":
		return "Linux"
	case "windows":
		return "Windows_NT"
	}
	return runtime.GOOS
}

func archName() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	}
	return runtime.GOARCH
}
