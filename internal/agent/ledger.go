package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
)

// The state a long run must not lose: what it is doing, what it has verified
// and what it changed. The model keeps the ledger with task_ledger; the harness
// adds only what it saw itself. It survives compaction word for word.

var stepStatuses = map[string]bool{"pending": true, "active": true, "done": true, "blocked": true}

func textList(v any, limit, maxChars int) []any {
	out := []any{}
	for _, item := range dyn.List(v) {
		if len(out) >= limit {
			break
		}
		if text := ai.ClampRunContext(item, maxChars); text != "" {
			out = append(out, text)
		}
	}
	return out
}

func normalizeSteps(v any) []any {
	out := []any{}
	for i, step := range dyn.List(v) {
		if len(out) >= 24 {
			break
		}
		entry := dyn.Obj(step)
		if s, ok := step.(string); ok {
			entry = dyn.Map{"id": s}
		}
		id := firstOf(entry["id"], entry["step"], entry["title"])
		if id == nil {
			id = fmt.Sprintf("step_%d", i+1)
		}
		status := strings.ToLower(fmtAny(firstOf(entry["status"])))
		if !stepStatuses[status] {
			status = "pending"
		}
		out = append(out, map[string]any{"id": ai.ClampRunContext(id, 120), "status": status})
	}
	return out
}

// UpdateTaskLedger is task_ledger: sent fields replace what the ledger held,
// anything left out stays.
func (e *Engine) UpdateTaskLedger(runID string, args map[string]any) map[string]any {
	r, ok := e.RunInfo(runID)
	if !ok {
		return map[string]any{"error": "The run is no longer active."}
	}
	r.mu.Lock()
	next := map[string]any{}
	for k, v := range r.ledger {
		next[k] = v
	}
	if dyn.Truthy(args["goal"]) {
		next["goal"] = ai.ClampRunContext(args["goal"], 400)
	}
	if dyn.Truthy(args["constraints"]) {
		next["constraints"] = textList(args["constraints"], 12, 240)
	}
	if dyn.Truthy(args["steps"]) {
		next["steps"] = normalizeSteps(args["steps"])
	}
	if dyn.Truthy(args["observations"]) {
		next["observations"] = textList(args["observations"], 20, 240)
	}
	if dyn.Truthy(args["blockers"]) {
		next["blockers"] = textList(args["blockers"], 12, 240)
	}
	// Recording more work reopens a ledger marked finished.
	if dyn.Truthy(args["finished"]) {
		next["finished"] = true
	} else {
		delete(next, "finished")
	}
	r.ledger = next
	r.mu.Unlock()
	e.PersistMetadata(runID, map[string]any{"ledger": next})
	return map[string]any{"recorded": true}
}

func joinTexts(v any, sep string) string {
	var parts []string
	for _, item := range dyn.List(v) {
		parts = append(parts, fmtAny(item))
	}
	return strings.Join(parts, sep)
}

func (r *Run) taskGoal(s *ai.Session) string {
	r.mu.Lock()
	goal := fmtAny(r.ledger["goal"])
	r.mu.Unlock()
	if goal != "" {
		return goal
	}
	request := r.Options.Context.RawUserMessage
	if request == "" {
		request = s.UserMessage
	}
	return ai.ClampRunContext(request, 400)
}

func (r *Run) taskStateLines() []string {
	r.mu.Lock()
	ledger := r.ledger
	changed := append([]string(nil), r.changedPaths...)
	r.mu.Unlock()
	for _, p := range r.checkpointChangedPaths() {
		if !contains(changed, p) {
			changed = append(changed, p)
		}
	}
	var lines []string
	if l := dyn.List(ledger["constraints"]); len(l) > 0 {
		lines = append(lines, "Constraints: "+joinTexts(l, "; "))
	}
	if steps := dyn.List(ledger["steps"]); len(steps) > 0 {
		var parts []string
		for _, step := range steps {
			m := dyn.Obj(step)
			parts = append(parts, fmt.Sprintf("%v [%v]", m["id"], m["status"]))
		}
		lines = append(lines, "Steps: "+strings.Join(parts, ", "))
	}
	if l := dyn.List(ledger["observations"]); len(l) > 0 {
		lines = append(lines, "Your notes (not checked by anything): "+joinTexts(l, "; "))
	}
	if l := dyn.List(ledger["blockers"]); len(l) > 0 {
		lines = append(lines, "Blockers: "+joinTexts(l, "; "))
	}
	if len(changed) > 0 {
		if len(changed) > 30 {
			changed = changed[len(changed)-30:]
		}
		lines = append(lines, "Recorded: files changed in this run: "+strings.Join(changed, ", "))
	}
	return lines
}

// NoteChangedPath records a file a run's tool changed.
func (e *Engine) NoteChangedPath(runID, path string) {
	r, ok := e.RunInfo(runID)
	if !ok || path == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !contains(r.changedPaths, path) {
		r.changedPaths = append(r.changedPaths, path)
	}
}

// CreatedAgentInRun says whether the run already created an agent.
func (e *Engine) CreatedAgentInRun(runID string) bool {
	r, ok := e.RunInfo(runID)
	if !ok {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.createdAgent != ""
}

// AgentCreated records an agent create_agent made.
func (e *Engine) AgentCreated(runID string, userID int64, agentID, createdID string) {
	if r, ok := e.RunInfo(runID); ok {
		r.mu.Lock()
		r.createdAgent = createdID
		r.mu.Unlock()
	}
	e.RecordEvent(userID, runID, agentID, "agent.created", map[string]any{"agent_id": createdID})
	e.Emit(userID, "agents:changed", map[string]any{"agentId": createdID})
}

// A ledger with work left outlives its run: it is kept on the conversation and
// the next run there starts from it, so work spread over many runs (a
// routine's wake-ups share one conversation) keeps one plan. Runs that only
// borrow a conversation (sub-agents, delegated tasks) neither read nor keep it.

func (r *Run) carriesLedger() bool {
	return r.ConversationID != "" && !r.Options.SkipConversationHistory && r.SubagentDepth == 0
}

// carriedLedger is what of a ledger the next run starts from, nil for nothing.
// A routine ticks off its steps on every run and still needs what it noted, so
// its notes stay until the model marks the ledger finished.
func (r *Run) carriedLedger(ledger map[string]any) map[string]any {
	if r.Options.TaskID == 0 {
		if !unfinished(ledger) {
			return nil
		}
		return ledger
	}
	if dyn.Truthy(ledger["finished"]) {
		return nil
	}
	next := maps.Clone(ledger)
	next["steps"] = slices.DeleteFunc(slices.Clone(dyn.List(ledger["steps"])), func(step any) bool { return dyn.Obj(step)["status"] == "done" })
	return next
}

// unfinished says whether a ledger still has work: a step not done or a
// blocker, and the model did not mark it finished.
func unfinished(ledger map[string]any) bool {
	if len(ledger) == 0 || dyn.Truthy(ledger["finished"]) {
		return false
	}
	if len(dyn.List(ledger["blockers"])) > 0 {
		return true
	}
	for _, step := range dyn.List(ledger["steps"]) {
		if dyn.Obj(step)["status"] != "done" {
			return true
		}
	}
	return false
}

// carryLedger starts the run from its conversation's unfinished ledger and
// returns the note that shows it to the model, or "".
func (e *Engine) carryLedger(ctx context.Context, r *Run) string {
	if !r.carriesLedger() {
		return ""
	}
	var raw sql.NullString
	if e.deps.DB.R.QueryRowContext(ctx, `SELECT task_ledger_json FROM conversations WHERE id = ?`, r.ConversationID).Scan(&raw) != nil || raw.String == "" {
		return ""
	}
	var ledger map[string]any
	if json.Unmarshal([]byte(raw.String), &ledger) != nil || r.carriedLedger(ledger) == nil {
		return ""
	}
	r.mu.Lock()
	if len(r.ledger) == 0 {
		r.ledger = ledger
	}
	r.mu.Unlock()
	lines := append([]string{"Goal: " + fmtAny(ledger["goal"])}, r.taskStateLines()...)
	note := "runtime/carried_ledger.md"
	if r.Options.TaskID != 0 {
		note = "runtime/routine_ledger.md"
	}
	return prompts.Render(note, map[string]string{"ledger": ai.FenceUntrusted("task_ledger", strings.Join(lines, "\n"))})
}

// keepLedger stores on the conversation what the next run starts from, and
// clears it once the work is done or dropped.
func (e *Engine) keepLedger(ctx context.Context, r *Run) {
	if !r.carriesLedger() {
		return
	}
	r.mu.Lock()
	ledger := r.ledger
	r.mu.Unlock()
	if len(ledger) == 0 {
		return
	}
	var stored any
	if carried := r.carriedLedger(ledger); carried != nil {
		encoded, _ := json.Marshal(carried)
		stored = string(encoded)
	}
	e.execDB(ctx, `UPDATE conversations SET task_ledger_json = ? WHERE id = ?`, stored, r.ConversationID)
}
