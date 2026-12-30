package agent

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/behavior"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/timezone"
)

// VoicePersonaSections is the persona for a live voice call, where the live
// model talks and runs do the work: the same persona, the owner's additions,
// and what it knows about the owner (buildVoicePersonaSections).
func (p *PromptSources) VoicePersonaSections(ctx context.Context, userID int64, agentID, query string) ([]string, error) {
	persona, _ := prompts.Persona(prompts.Spoken, p.ownerName(ctx, userID))
	language := strings.Join(nonEmpty(prompts.Language(), ownerLanguage(ctx, p.DB, p.Memory, userID, agentID)), "\n")
	sections := []string{persona, language}
	var additions []string
	if agentID != "" {
		var instructions sql.NullString
		if p.DB.R.QueryRowContext(ctx, `SELECT instructions FROM agents WHERE user_id = ? AND id = ?`, userID, agentID).Scan(&instructions) == nil && instructions.String != "" {
			additions = append(additions, behavior.Truncate(instructions.String, 1600))
		}
	}
	if p.Memory != nil {
		notes := p.ownerStyleNotes(ctx, userID, agentID)
		if len(notes) > 8 {
			notes = notes[:8]
		}
		additions = append(additions, notes...)
	}
	if len(additions) > 0 {
		sections = append(sections, strings.Join(append([]string{"## from the owner (adds to how you talk; it doesn't replace it)"}, additions...), "\n"))
	}
	memorySections, err := p.voiceMemory(ctx, userID, agentID, query)
	if err != nil {
		return nil, err
	}
	return append(sections, memorySections...), nil
}

// ownerStyleNotes are the style notes for the owner's own audience.
func (p *PromptSources) ownerStyleNotes(ctx context.Context, userID int64, agentID string) []string {
	behaviorNotes, _ := p.Memory.AssistantBehaviorNotes(ctx, userID, agentID)
	self, _ := p.Memory.AssistantSelfState(ctx, userID, agentID)
	var personality any
	if core, err := p.Memory.CoreMemory(ctx, userID, agentID); err == nil && core != nil {
		personality = core.Value("ai_personality")
	}
	return collectStyleNotes(self.Identity, personality, behaviorNotes)
}

// voiceMemory is what a friend would know: the owner's brief, the memories
// that relate to what was just said, and their other chats lately.
func (p *PromptSources) voiceMemory(ctx context.Context, userID int64, agentID, query string) ([]string, error) {
	if p.Memory == nil {
		return nil, nil
	}
	brief, _ := p.Memory.Brief(ctx, userID, agentID)
	facts := brief.Lines
	if strings.TrimSpace(query) != "" {
		recalled, err := p.Memory.RecallMemory(ctx, userID, query, memoryRecallLimit, memory.RecallOptions{AgentID: agentID, Exclude: brief.IDs})
		if err != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		for _, m := range recalled {
			if directSignal(m.ScoreBreakdown) >= memoryMinSignal {
				facts = append(facts, behavior.Truncate(m.Content, 240))
			}
		}
	}
	var sections []string
	if len(facts) > 0 {
		sections = append(sections, "## what you know about them\n- "+strings.Join(facts, "\n- "))
	}
	if threads, _ := p.Memory.RecentThreads(ctx, userID, agentID, "", memoryThreads); len(threads) > 0 {
		sections = append(sections, "## your other chats lately\n"+memory.ThreadLines(threads))
	}
	return sections, nil
}

// LocalNow is the owner's current local time as a voice prompt shows it
// ("Thu 5 Mar, 08:04").
func (p *PromptSources) LocalNow(ctx context.Context, userID int64, now time.Time) string {
	zone, ok := p.UserTimeZone(ctx, userID)
	if !ok {
		zone = timezone.Host()
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	return now.In(loc).Format("Mon 2 Jan, 15:04")
}
