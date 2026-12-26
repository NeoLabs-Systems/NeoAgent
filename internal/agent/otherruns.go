package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
)

// An agent works in several places at once: chats, and routines with a
// conversation of their own. What a run has to know about the others is what
// they already did to the outside world, or it does the same again, and which
// routines wait for something it may be the first to hear.

const (
	otherRunsWindow  = "-24 hours"
	otherRunsActions = 8
	actionChars      = 300
)

// seesOtherRuns: only the owner's own runs may read what the agent did
// elsewhere, and a sub-agent gets its context from its parent.
func (r *Run) seesOtherRuns() bool {
	return r.Public == nil && r.Options.MemoryAudience != "shared" && r.SubagentDepth == 0
}

// otherRunsNote lists the latest calls of the agent's other runs that changed
// something outside, or "".
func (e *Engine) otherRunsNote(ctx context.Context, r *Run, catalog []tools.Definition) string {
	if !r.seesOtherRuns() {
		return ""
	}
	rows, err := e.deps.DB.R.QueryContext(ctx, `SELECT s.tool_name, s.tool_input, strftime('%Y-%m-%d %H:%M', s.started_at)
		FROM agent_steps s JOIN agent_runs a ON a.id = s.run_id
		WHERE a.user_id = ? AND a.agent_id = ? AND a.id != ? AND a.created_at >= datetime('now', ?) AND s.status = 'completed'
		ORDER BY s.started_at DESC, s.step_index DESC LIMIT 400`, r.UserID, r.AgentID, r.ID, otherRunsWindow)
	if err != nil {
		return ""
	}
	defer rows.Close()
	registry := e.deps.Tools.Registry()
	var lines []string
	for rows.Next() && len(lines) < otherRunsActions {
		var name, input, at sql.NullString
		if rows.Scan(&name, &input, &at) != nil {
			continue
		}
		var definition *tools.Definition
		if i := slices.IndexFunc(catalog, func(d tools.Definition) bool { return d.Name == name.String }); i >= 0 {
			definition = &catalog[i]
		}
		meta := registry.Meta(name.String, definition)
		var args map[string]any
		if json.Unmarshal([]byte(input.String), &args) != nil || meta.SideEffect != "external" || tools.CallAccess(meta, args) != "write" {
			continue
		}
		lines = append(lines, "- "+at.String+" UTC "+name.String+" "+describeAction(args))
	}
	if len(lines) == 0 {
		return ""
	}
	slices.Reverse(lines)
	return prompts.Render("runtime/other_runs.md", map[string]string{"actions": ai.FenceUntrusted("your_actions", strings.Join(lines, "\n"))})
}

// describeAction is a call's target and content in short, without headers,
// which may carry a key.
func describeAction(args map[string]any) string {
	rest := map[string]any{}
	for k, v := range args {
		if !slices.Contains([]string{"method", "url", "headers", "timeout_ms"}, k) {
			rest[k] = v
		}
	}
	// A form body is readable only once decoded.
	if body, ok := rest["body"].(string); ok && !strings.ContainsAny(body, " \n{") {
		if decoded, err := url.QueryUnescape(body); err == nil {
			rest["body"] = decoded
		}
	}
	target := strings.TrimSpace(dyn.Str(args["method"]) + " " + dyn.Str(args["url"]))
	return ai.ClampRunContext(strings.TrimSpace(target+" "+dyn.Stringify(rest)), actionChars)
}

// waitingRoutinesNote lists the agent's running routines that end when
// something happens: a chat is where the agent usually learns that it did.
func (e *Engine) waitingRoutinesNote(ctx context.Context, r *Run) string {
	if !r.seesOtherRuns() || r.Options.TaskID != 0 {
		return ""
	}
	rows, err := e.deps.DB.R.QueryContext(ctx, `SELECT id, name, json_extract(task_config, '$.until') FROM scheduled_tasks
		WHERE user_id = ? AND agent_id = ? AND enabled = 1 AND COALESCE(json_extract(task_config, '$.until'), '') != ''
		ORDER BY id DESC LIMIT 10`, r.UserID, r.AgentID)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var id int64
		var name, until string
		if rows.Scan(&id, &name, &until) == nil {
			lines = append(lines, fmt.Sprintf("- %d: %s, until: %s", id, ai.ClampRunContext(name, 120), ai.ClampRunContext(until, 240)))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return prompts.Render("runtime/waiting_routines.md", map[string]string{"routines": ai.FenceUntrusted("routines", strings.Join(lines, "\n"))})
}
