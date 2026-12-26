package wiring

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/mcpserver"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
)

// capabilityHealth reports the capabilities that need the model's attention
// (capabilityHealth.js summarizeCapabilityHealth): only a configured one that
// is unhealthy or degraded gets a line. Command, files, memory, search, skills
// and tasks are healthy whenever configured; Android reads a snapshot that
// never carries a start error; integrations are reported with the
// connected-integration line instead.
type capabilityHealth struct {
	computer  *runtime.Manager
	messaging *messaging.Manager
	mcp       *mcpserver.Manager
}

func (c capabilityHealth) Summary(ctx context.Context, userID int64, agentID, triggerSource, platform, deviceTarget string) string {
	var lines []string
	if line := c.devicesLine(ctx, userID); line != "" {
		lines = append(lines, line)
	}
	if line := c.computerLine(ctx, userID, deviceTarget); line != "" {
		lines = append(lines, line)
	}
	if line := c.messagingLine(ctx, userID, agentID, platform); line != "" {
		lines = append(lines, line)
	}
	if line := c.mcpLine(userID, agentID); line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func formatPlatformOS(p *string) string {
	if p == nil {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(*p)) {
	case "darwin", "macos":
		return "macOS"
	case "windows", "win32":
		return "Windows"
	case "linux":
		return "Linux"
	case "android":
		return "Android phone"
	default:
		return strings.TrimSpace(*p)
	}
}

func (c capabilityHealth) devicesLine(ctx context.Context, userID int64) string {
	if c.computer == nil {
		return ""
	}
	var active []desktop.Device
	if reg := c.computer.LocalRegistry(); reg != nil {
		for _, d := range reg.ListDevices(ctx, userID) {
			if d.RevokedAt == nil {
				active = append(active, d)
			}
		}
	}
	def := c.computer.DefaultTarget(userKey(userID))
	sandbox := c.computer.Sandbox().Usable(ctx, userKey(userID))
	if len(active) == 0 && !sandbox && !def.IsSandbox() {
		return ""
	}
	origin := desktop.OriginDeviceFromContext(ctx)
	lines := []string{"Devices (omit device to use the default computer; pass device=\"<name>\" only to target another):"}
	cloudTags := []string{"cloud"}
	if c.cloudUnavailable(userID) {
		cloudTags = append(cloudTags, "unavailable")
	}
	if def.IsCloud() {
		cloudTags = append(cloudTags, "default")
	}
	lines = append(lines, "- Cloud ("+strings.Join(cloudTags, ", ")+")")
	if sandbox || def.IsSandbox() {
		tags := []string{"cloud sandbox, deleted with its files when idle", "no interactive desktop; shell and files only"}
		if !sandbox {
			tags = append(tags, "unavailable")
		}
		if def.IsSandbox() {
			tags = append(tags, "default")
		}
		lines = append(lines, "- Sandbox ("+strings.Join(tags, ", ")+")")
	}
	for _, d := range active {
		var tags []string
		if osName := formatPlatformOS(d.Platform); osName != "" {
			tags = append(tags, osName)
		}
		switch {
		case !d.Online:
			tags = append(tags, "offline")
		case d.Paused:
			tags = append(tags, "paused")
		default:
			tags = append(tags, "online")
		}
		switch {
		case !d.HasScreen():
			tags = append(tags, "no interactive desktop; shell and files only")
		case !d.Can("shell") && !d.Can("files"):
			tags = append(tags, "touch screen only: click taps, drag swipes, keys back/home/recents/enter, apps open by name; no commands or files")
		}
		if def.IsLocal() && (def.DeviceID == d.DeviceID || (def.DeviceID == "" && len(active) == 1)) {
			tags = append(tags, "default")
		}
		if origin != "" && origin == d.DeviceID {
			tags = append(tags, "user is here")
		}
		label := strings.TrimSpace(d.Label)
		if label == "" {
			label = d.DeviceID
		}
		lines = append(lines, fmt.Sprintf("- %s (%s)", label, strings.Join(tags, ", ")))
	}
	return strings.Join(lines, "\n")
}

func (c capabilityHealth) cloudUnavailable(userID int64) bool {
	if c.computer == nil {
		return false
	}
	snapshot, err := c.computer.CapabilitySnapshot(userKey(userID), runtime.ProviderCloud)
	if err != nil || snapshot == nil {
		return false
	}
	var computer map[string]any
	snapshot.Decode("computer", &computer)
	if fmt.Sprint(computer["state"]) == "error" {
		return true
	}
	if readiness, ok := computer["readiness"].(map[string]any); ok {
		if ready, ok := readiness["ready"].(bool); ok && !ready {
			return true
		}
	}
	return false
}

// computerLine tells why the run's computer is unusable, and what the agent
// has to do without while no other computer of the user's stands in.
func (c capabilityHealth) computerLine(ctx context.Context, userID int64, deviceTarget string) string {
	if c.computer == nil {
		return ""
	}
	summary := c.computerError(userID, deviceTarget)
	if !c.computer.RunsCommands(ctx, userKey(userID), deviceTarget) {
		if summary == "" {
			summary = "The cloud computer's runtime is not installed on this server."
		}
		summary += " Until that changes you have no shell, code execution or browser; the file tools still work in your workspace."
	}
	if summary == "" {
		return ""
	}
	return "computer: unhealthy - " + summary
}

// computerError is why the computer last failed, or "".
func (c capabilityHealth) computerError(userID int64, deviceTarget string) string {
	snapshot, err := c.computer.CapabilitySnapshot(userKey(userID), deviceTarget)
	if err != nil || snapshot == nil {
		return ""
	}
	var computer map[string]any
	snapshot.Decode("computer", &computer)
	if fmt.Sprint(computer["state"]) != "error" {
		return ""
	}
	for _, key := range []string{"error", "lastError"} {
		if s, ok := computer[key].(string); ok && s != "" {
			return s
		}
	}
	return "Cloud computer failed to start."
}

// messagingLine: the platform this run's message came through is proof it
// works right now, whatever a snapshot taken mid-reconnect says.
func (c capabilityHealth) messagingLine(ctx context.Context, userID int64, agentID, source string) string {
	if c.messaging == nil {
		return ""
	}
	statuses := map[string]string{}
	for name, v := range c.messaging.GetAllStatuses(ctx, userID, agentID) {
		status := "unknown"
		if m, ok := v.(map[string]any); ok {
			if s, ok := m["status"].(string); ok && s != "" {
				status = s
			}
		}
		statuses[name] = status
	}
	return messagingSummary(statuses, source)
}

func messagingSummary(statuses map[string]string, source string) string {
	if source != "" {
		statuses[source] = "connected"
	}
	if len(statuses) == 0 {
		return ""
	}
	names := make([]string, 0, len(statuses))
	for name := range statuses {
		names = append(names, name)
	}
	sort.Strings(names)
	connected, degraded := 0, false
	var parts []string
	for _, name := range names {
		status := statuses[name]
		parts = append(parts, name+": "+status)
		if status == "connected" {
			connected++
		}
		if s := strings.ToLower(status); s == "error" || s == "disconnected" {
			degraded = true
		}
	}
	if source != "" {
		parts = append(parts, "this conversation is on "+source)
	}
	healthy := connected > 0
	if healthy && !degraded {
		return ""
	}
	state := "unhealthy"
	if healthy {
		state = "degraded"
	}
	return "messaging: " + state + " - " + strings.Join(parts, "; ")
}

func (c capabilityHealth) mcpLine(userID int64, agentID string) string {
	if c.mcp == nil {
		return ""
	}
	statuses := c.mcp.Status(userID, agentID)
	if len(statuses) == 0 {
		return ""
	}
	running, degraded := 0, false
	for _, s := range statuses {
		if s.Status == "running" {
			running++
		} else if s.Status != "" {
			degraded = true
		}
	}
	healthy := running > 0
	if healthy && !degraded {
		return ""
	}
	state := "unhealthy"
	if healthy {
		state = "degraded"
	}
	return fmt.Sprintf("mcp: %s - %d/%d MCP servers are running.", state, running, len(statuses))
}
