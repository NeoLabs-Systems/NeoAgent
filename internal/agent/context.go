package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/textx"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/runledger"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

const (
	// The share of a model's input budget conversation history may start with.
	historyBudgetShare     = 0.5
	conversationToolRuns   = 3
	conversationToolLimit  = 8
	frequentToolRuns       = 100
	frequentToolMinRuns    = 3
	frequentToolLimit      = 6
	memoryMinSignal        = 0.35
	memoryRecallLimit      = 6
	memoryThreads          = 3
	memoryBudgetShare      = 0.08
	maxActionArgumentChars = 1500
)

var letterOrDigit = regexp.MustCompile(`[\p{L}\p{N}]`)

// fitHistory cuts long history to a token budget: whole turns go, oldest
// first, rather than paying for a summary before the run has done anything.
func fitHistory(history []llm.Message, budget int) ([]llm.Message, int) {
	if ai.EstimateTokenCount(history, nil) <= budget {
		return history, 0
	}
	start, used := len(history), 0
	for start > 0 {
		next := ai.EstimateTokenCount(history[start-1:start], nil)
		if used+next > budget {
			break
		}
		used += next
		start--
	}
	for start < len(history) && history[start].Role != "user" {
		start++
	}
	return history[start:], start
}

// recentConversationTools are the tools the last runs of a conversation used.
func (e *Engine) recentConversationTools(ctx context.Context, r *Run) []string {
	if r.ConversationID == "" {
		return nil
	}
	return e.usedTools(ctx, `conversation_id = ?`, []any{r.ConversationID}, r.ID, conversationToolRuns, 1, conversationToolLimit)
}

// frequentTools are the tools this agent keeps being asked to use on this
// channel, so a run has them without a turn to turn them on first. What a room
// speaker is asked for differs from what a chat is.
func (e *Engine) frequentTools(ctx context.Context, r *Run) []string {
	if r.Public != nil {
		return nil
	}
	return e.usedTools(ctx, `user_id = ? AND agent_id = ? AND trigger_source = ?`, []any{r.UserID, r.AgentID, r.TriggerSource}, r.ID,
		frequentToolRuns, frequentToolMinRuns, frequentToolLimit)
}

// usedTools are the tools at least minRuns of the last runs matching where
// used, most used first. Those every run starts with anyway are left out.
func (e *Engine) usedTools(ctx context.Context, where string, args []any, runID string, lastRuns, minRuns, limit int) []string {
	rows, err := e.deps.DB.R.QueryContext(ctx, `SELECT tool_name FROM agent_steps WHERE tool_name IS NOT NULL AND run_id IN (
		SELECT id FROM agent_runs WHERE `+where+` AND id != ? ORDER BY created_at DESC LIMIT ?)
		GROUP BY tool_name HAVING COUNT(DISTINCT run_id) >= ? ORDER BY COUNT(DISTINCT run_id) DESC, tool_name`,
		append(args, runID, lastRuns, minRuns)...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	registry := e.deps.Tools.Registry()
	var out []string
	for rows.Next() && len(out) < limit {
		var name string
		if rows.Scan(&name) != nil {
			continue
		}
		if selection := registry.Meta(name, nil).Selection; selection != "always" && selection != "default" {
			out = append(out, name)
		}
	}
	return out
}

type historyRow struct {
	ai.StoredMessageRow
	runID string
}

// ConversationContext is what came before in a conversation: its latest
// messages, with each earlier run's lasting actions after its request, and a
// summary once it holds more than those.
func (e *Engine) ConversationContext(ctx context.Context, conversationID string, limit int) (string, []llm.Message) {
	rows, err := e.deps.DB.R.QueryContext(ctx, `SELECT role, content, tool_calls, tool_call_id, name, run_id FROM conversation_messages
		WHERE conversation_id = ? ORDER BY created_at DESC, id DESC LIMIT ?`, conversationID, limit)
	if err != nil {
		return "", nil
	}
	var recent []historyRow
	for rows.Next() {
		var role string
		var content, calls, callID, name, runID sql.NullString
		if rows.Scan(&role, &content, &calls, &callID, &name, &runID) != nil {
			continue
		}
		recent = append([]historyRow{{ai.StoredMessageRow{Role: role, Content: content.String, ToolCalls: calls.String, ToolCallID: callID.String, Name: name.String}, runID.String}}, recent...)
	}
	rows.Close()
	summary := e.conversationSummary(ctx, conversationID, len(recent) == limit)
	withActions := e.withRunActions(ctx, recent)
	return summary, ai.SanitizeConversationMessages(ai.NormalizeHistoryRows(withActions))
}

// conversationSummary is a conversation as the background writer last summed it
// up, for a long one, and what it was about before its first stored message, as
// older versions kept it. Both also draw on what others said there, so they
// count as their text: fenced, and never as something the owner asked for.
func (e *Engine) conversationSummary(ctx context.Context, conversationID string, long bool) string {
	var lines []string
	if long && e.deps.Memory != nil {
		if state, err := e.deps.Memory.ConversationState(ctx, conversationID); err == nil && state.String("summary") != "" {
			lines = append(lines, state.String("summary"))
			for _, open := range stringList(state.Value("open_commitments"), 8) {
				lines = append(lines, "Still open: "+open.(string))
			}
		}
	}
	var older sql.NullString
	_ = e.deps.DB.R.QueryRowContext(ctx, `SELECT summary FROM conversations WHERE id = ?`, conversationID).Scan(&older)
	if older.String != "" {
		lines = append(lines, "Before that: "+older.String)
	}
	if len(lines) == 0 {
		return ""
	}
	// Shortened in here, so that the fence around it stays whole.
	return ai.FenceUntrusted("external_conversation_summary", textx.Head(strings.Join(lines, "\n"), ai.MaxSummaryChars-100))
}

type actionStep struct {
	id, runID, tool, input, status, result, errText string
}

func (e *Engine) isLastingAction(step actionStep) bool {
	meta := e.deps.Tools.Registry().Meta(step.tool, nil)
	if meta.StepType == "note" {
		return false
	}
	if meta.SideEffect == "workspace" && !tools.IsShellCall(meta) {
		return false
	}
	return !canRepeat(meta, stepArguments(step.input))
}

// canRepeat: reads and run-local control or navigation repeat without
// reconciliation; appends, edits and commands may not be idempotent.
func canRepeat(meta tools.Meta, args map[string]any) bool {
	if tools.IsShellCall(meta) {
		return false
	}
	if tools.IsReadOnlyCall(meta, args) {
		return true
	}
	return meta.SideEffect == "none" || meta.SideEffect == "navigation"
}

// readsNote says that the reads an earlier run made are missing from its
// replayed actions. Without it a model sees only its own writes and concludes
// that it acted without looking.
func readsNote(reads int) string {
	if reads == 0 {
		return ""
	}
	return fmt.Sprintf("Replayed from the log, which lists only calls that change something. That run also made read calls (%d) and saw their results; they are not repeated here.", reads)
}

func actionReceipt(step actionStep, note string) string {
	status := step.status
	var result map[string]any
	_ = json.Unmarshal([]byte(step.result), &result)
	if status == "completed" && (result["ambiguous"] == true || result["deliveryAmbiguous"] == true) {
		status = "ambiguous"
	}
	if status == "running" || status == "pending" || status == "interrupted" {
		status = "unknown"
	}
	out := dyn.Ordered{{Key: "status", Value: status}}
	if result != nil {
		if code, ok := result["exitCode"]; ok && code != nil {
			out = append(out, dyn.KV{Key: "exitCode", Value: code})
		}
		if sb, ok := result["stdoutBytes"]; ok && sb != nil {
			out = append(out, dyn.KV{Key: "stdoutBytes", Value: sb})
		}
		if eb, ok := result["stderrBytes"]; ok && eb != nil {
			out = append(out, dyn.KV{Key: "stderrBytes", Value: eb})
		}
	}
	if step.errText != "" {
		out = append(out, dyn.KV{Key: "error", Value: ai.ClampRunContext(step.errText, 300)})
	}
	if status == "completed" {
		out = append(out, dyn.KV{Key: "payload_omitted", Value: true})
	}
	if note != "" {
		out = append(out, dyn.KV{Key: "note", Value: note})
	}
	return dyn.Stringify(out)
}

func clampArguments(input string) string {
	out := map[string]any{}
	for k, v := range stepArguments(input) {
		if s, ok := v.(string); ok {
			out[k] = ai.ClampRunContext(s, maxActionArgumentChars)
		} else {
			out[k] = v
		}
	}
	return dyn.Stringify(out)
}

// withRunActions puts each earlier run's lasting actions right after the
// request that started it: a later run sees what was done from the ledger.
func (e *Engine) withRunActions(ctx context.Context, rows []historyRow) []ai.StoredMessageRow {
	var runIDs []any
	seen := map[string]bool{}
	for _, row := range rows {
		if row.Role == "user" && row.runID != "" && !seen[row.runID] {
			seen[row.runID] = true
			runIDs = append(runIDs, row.runID)
		}
	}
	plain := func() []ai.StoredMessageRow {
		out := make([]ai.StoredMessageRow, len(rows))
		for i, r := range rows {
			out[i] = r.StoredMessageRow
		}
		return out
	}
	if len(runIDs) == 0 {
		return plain()
	}
	q, err := e.deps.DB.R.QueryContext(ctx, `SELECT id, run_id, tool_name, tool_input, status, result, error FROM agent_steps
		WHERE tool_name IS NOT NULL AND run_id IN (`+strings.TrimSuffix(strings.Repeat("?, ", len(runIDs)), ", ")+`) ORDER BY step_index`, runIDs...)
	if err != nil {
		return plain()
	}
	byRun, reads := map[string][]actionStep{}, map[string]int{}
	for q.Next() {
		var s actionStep
		var input, status, result, errText sql.NullString
		if q.Scan(&s.id, &s.runID, &s.tool, &input, &status, &result, &errText) != nil {
			continue
		}
		s.input, s.status, s.result, s.errText = input.String, status.String, result.String, errText.String
		if e.isLastingAction(s) {
			byRun[s.runID] = append(byRun[s.runID], s)
		} else if s.status == "completed" && tools.IsReadOnlyCall(e.deps.Tools.Registry().Meta(s.tool, nil), stepArguments(s.input)) {
			reads[s.runID]++
		}
	}
	q.Close()
	var out []ai.StoredMessageRow
	for _, row := range rows {
		out = append(out, row.StoredMessageRow)
		steps := byRun[row.runID]
		if row.Role != "user" || len(steps) == 0 {
			continue
		}
		delete(byRun, row.runID)
		calls := make([]map[string]any, len(steps))
		for i, s := range steps {
			calls[i] = map[string]any{"id": s.id, "type": "function", "function": map[string]any{"name": s.tool, "arguments": clampArguments(s.input)}}
		}
		encoded, _ := json.Marshal(calls)
		out = append(out, ai.StoredMessageRow{Role: "assistant", Content: "", ToolCalls: string(encoded)})
		for i, s := range steps {
			// Once per run, so it survives when older turns are cut.
			note := ""
			if i == 0 {
				note = readsNote(reads[s.runID])
			}
			out = append(out, ai.StoredMessageRow{Role: "tool", ToolCallID: s.id, Name: s.tool, Content: actionReceipt(s, note)})
		}
	}
	return out
}

func directSignal(b memory.ScoreBreakdown) float64 {
	return math.Max(math.Max(b.Semantic, b.Lexical), math.Max(b.Entity, b.Relation))
}

func memoryTokens(message string) int {
	if message == "" {
		return 0
	}
	return ai.EstimateTokenCount([]llm.Message{{Role: "system", Content: message}}, nil)
}

// memoryRecall is the memory relevant to the request, found by direct search
// and handed to the agent before its first turn.
func (e *Engine) memoryRecall(ctx context.Context, r *Run, query string, vector *requestVector) string {
	started := time.Now()
	record := func(payload map[string]any) {
		payload["duration_ms"] = time.Since(started).Milliseconds()
		e.RecordEvent(r.UserID, r.ID, r.AgentID, runledger.EventMemoryRecall, payload)
	}
	if !letterOrDigit.MatchString(strings.TrimSpace(query)) {
		record(map[string]any{"trigger": "no_content", "recalled": false, "candidates": 0, "kept": 0, "tokens": 0})
		return ""
	}
	if e.deps.Memory == nil {
		return ""
	}
	// The system prompt's brief shows its memories already.
	brief, _ := e.deps.Memory.Brief(ctx, r.UserID, r.AgentID)
	options := memory.RecallOptions{AgentID: r.AgentID, NoReinforce: true, Exclude: brief.IDs}
	if vector != nil {
		options.QueryEmbedding = []float32{}
		if v := vector.wait(ctx); v != nil {
			options.QueryEmbedding, options.QueryEmbeddingProvider, options.QueryEmbeddingModel = v.Vector, v.Provider, v.Model
		}
	}
	found, err := e.deps.Memory.RecallMemory(ctx, r.UserID, query, memoryRecallLimit, options)
	if err != nil {
		if ctx.Err() == nil {
			e.log.Warn("Memory recall failed", "error", err)
		}
		return ""
	}
	var kept []memory.RecallResult
	cues := 0
	for _, m := range found {
		if directSignal(m.ScoreBreakdown) < memoryMinSignal {
			continue
		}
		if m.Metadata.Value("conversationCue") == true {
			if !r.Options.privateOwnerText() || m.Category != "episodic" || m.Provenance != "verified" || cues >= 2 {
				continue
			}
			cues++
		}
		kept = append(kept, m)
	}
	if cues == 0 && len(kept) < memoryRecallLimit && r.Options.privateOwnerText() {
		if hint := e.callbackContext(ctx, r); hint != "" && hint != query {
			// The text of the earlier turn supplies a lexical search anchor.
			// No extra provider call is needed and these matches are tentative.
			candidates, _ := e.deps.Memory.RecallMemory(ctx, r.UserID, hint, min(2, memoryRecallLimit-len(kept)), memory.RecallOptions{
				AgentID: r.AgentID, NoReinforce: true, ConversationCuesOnly: true, QueryEmbedding: []float32{},
			})
			for _, candidate := range candidates {
				if candidate.Provenance == "verified" && directSignal(candidate.ScoreBreakdown) >= memoryMinSignal {
					candidate.FromContext = true
					kept = append(kept, candidate)
					cues++
				}
			}
		}
	}
	var threads []memory.Thread
	if r.Options.privateOwnerText() {
		threads, _ = e.deps.Memory.RecentThreads(ctx, r.UserID, r.AgentID, r.ConversationID, memoryThreads)
	}
	message := e.deps.Memory.BuildRecallMessage(ctx, r.UserID, query, memory.RecallMessageOptions{AgentID: r.AgentID, Recalled: emptyIfNil(kept), Threads: threads})
	scores := make([]float64, len(kept))
	for i, m := range kept {
		scores[i] = math.Round(m.Score*1000) / 1000
	}
	cosines := make([]float64, len(found))
	for i, m := range found {
		cosines[i] = math.Round(m.ScoreBreakdown.Cosine*1000) / 1000
	}
	record(map[string]any{"trigger": "default", "recalled": true, "candidates": len(found), "kept": len(kept), "callbacks": cues, "dropped": max(0, len(found)-len(kept)),
		"brief": len(brief.IDs), "threads": len(threads),
		"scores": scores, "cosines": cosines, "tokens": memoryTokens(message)})
	return message
}

func (e *Engine) callbackContext(ctx context.Context, r *Run) string {
	if quote := r.Options.Context.ReplyTo; quote != "" {
		return clampText(quote, 360)
	}
	if r.ConversationID == "" || r.Options.SkipConversationHistory {
		return ""
	}
	var prior sql.NullString
	_ = e.deps.DB.R.QueryRowContext(ctx, `SELECT m.content FROM conversation_messages m JOIN conversations c ON c.id = m.conversation_id
		WHERE c.id = ? AND c.user_id = ? AND c.agent_id = ? AND m.role = 'user' AND COALESCE(m.run_id, '') != ?
		ORDER BY m.id DESC LIMIT 1`, r.ConversationID, r.UserID, r.AgentID, r.ID).Scan(&prior)
	return clampText(prior.String, 360)
}

func emptyIfNil(list []memory.RecallResult) []memory.RecallResult {
	if list == nil {
		return []memory.RecallResult{}
	}
	return list
}

// userTurn is the request as the model sees it, with any images attached.
func userTurn(message string, attachments []Attachment) llm.Message {
	if len(attachments) == 0 {
		return llm.Message{Role: "user", Content: message}
	}
	parts := []any{map[string]any{"type": "text", "text": message}}
	for _, a := range attachments {
		if (a.Type != "image" && a.Type != "video") || a.Path == "" {
			continue
		}
		data, err := os.ReadFile(a.Path)
		if err != nil {
			continue
		}
		parts = append(parts, ai.ImagePart(ImageMIMEType(a.Path, ""), data))
	}
	if len(parts) == 1 {
		return llm.Message{Role: "user", Content: message}
	}
	return llm.Message{Role: "user", Content: parts}
}

// requestText is what the person wrote, without what the harness put around it.
func requestText(o Options, s *ai.Session) string {
	if o.Context.RawUserMessage != "" {
		return o.Context.RawUserMessage
	}
	return s.UserMessage
}

// openTasksNote is implemented with agent tasks.

// assembleContext builds what the model sees on its first turn, in the order
// that keeps the most of it cacheable: stable policy, per-run state, the tool
// catalog, what holds only right now, history, the memory relevant to this
// request, and the request.
func (e *Engine) assembleContext(ctx context.Context, r *Run, s *ai.Session, settings dyn.Map, sections ai.PromptSections, startedAt time.Time, providerMs int64, vector *requestVector, recall <-chan string) {
	o := r.Options
	r.journal.Phase("context", "Gathering context")
	window := o.HistoryWindow
	if window <= 0 {
		window, _ = dyn.Int(settings["chat_history_window"])
	}
	if window <= 0 {
		window = 20
	}

	builtIn := e.deps.Tools.Available(ctx, r.catalogRequest())
	var external []tools.Definition
	if r.Public == nil {
		external = e.deps.Tools.External(ctx, r.UserID, r.AgentID)
	}
	registry := e.deps.Tools.Registry()
	var all []tools.Definition
	for _, t := range append(builtIn, external...) {
		if contains(o.DisallowedToolNames, t.Name) {
			continue
		}
		if o.AllowedToolNames != nil && !contains(o.AllowedToolNames, t.Name) && t.Name != "task_ledger" {
			continue
		}
		if o.ReadOnly && t.Name != "task_ledger" && !tools.IsReadOnlyCall(registry.Meta(t.Name, &t), nil) {
			continue
		}
		all = append(all, t)
	}

	recalled := ""
	if recall != nil {
		recalled = <-recall
	}

	var summary string
	var stored []llm.Message
	takePrior := func() []llm.Message {
		prior := o.PriorMessages
		if len(prior) > window {
			prior = prior[len(prior)-window:]
		}
		var out []llm.Message
		for _, m := range prior {
			if m.Role != "" && dyn.Truthy(m.Content) {
				out = append(out, m)
			}
		}
		return out
	}
	if r.ConversationID != "" && !o.SkipConversationHistory {
		summary, stored = e.ConversationContext(ctx, r.ConversationID, window)
		if summary == "" {
			summary = o.PriorSummary
		}
		if len(stored) == 0 {
			stored = takePrior()
		}
	} else {
		summary, stored = o.PriorSummary, takePrior()
	}
	budget := ai.ContextBudgetFor(s.Model.Provider.ContextWindow(s.Model.Model), o.MaxTokens)
	history, dropped := fitHistory(stored, int(math.Floor(float64(budget.InputBudget)*historyBudgetShare)))
	overBudget := memoryTokens(recalled) > max(120, int(math.Floor(float64(budget.InputBudget)*memoryBudgetShare)))
	if overBudget {
		recalled = ""
	}

	var runtimeStatus *llm.Message
	if r.Public == nil {
		capability := ""
		if e.deps.Health != nil {
			platform := ""
			if r.TriggerSource == "messaging" {
				platform = o.Source
			}
			capability = e.deps.Health.Summary(desktop.WithOriginDevice(ctx, r.OriginDeviceID), r.UserID, r.AgentID, r.TriggerSource, platform, r.CurrentDeviceTarget())
		}
		connected := ""
		if e.deps.Integrations != nil {
			connected = e.deps.Integrations.ConnectedProviderLabels(ctx, r.UserID, r.AgentID)
		}
		if capability != "" || connected != "" {
			lines := []string{"[Runtime status]"}
			if connected != "" {
				lines = append(lines, "Connected integrations: "+connected+". search_tools returns their tools with usage notes.")
			}
			if capability != "" {
				lines = append(lines, "Needs attention:\n"+capability)
			}
			runtimeStatus = &llm.Message{Role: "system", Content: strings.Join(lines, "\n")}
		}
	}
	var background []BackgroundRun
	if r.BackgroundEligible {
		background = e.ListBackgroundRuns(r.UserID, r.AgentID, r.ID, false)
	}

	request := requestText(o, s)
	var preferred []string
	for _, name := range []string{"neorecall_list_daily_summaries", "neorecall_search", "neorecall_list_conversations"} {
		if containsTool(all, name) {
			preferred = append(preferred, name)
		}
	}
	if len(background) > 0 {
		preferred = append(preferred, "background_task")
	}
	sel := selector{registry}
	selectStarted := time.Now()
	retrieved := e.retrieveTools(registry, all, request, vector.wait(ctx), r.UserID, r.AgentID)
	active, candidates := sel.selectCandidates(all, request, e.recentConversationTools(ctx, r), preferred, e.frequentTools(ctx, r), retrieved)
	selection := map[string]Candidate{}
	candidatePayload := make([]map[string]any, len(candidates))
	for i, c := range candidates {
		c.Rank = i + 1
		selection[c.Name] = c
		entry := map[string]any{"name": c.Name, "rank": c.Rank, "source": c.Source, "score": c.Score}
		if c.Similarity != nil {
			entry["similarity"] = *c.Similarity
		}
		candidatePayload[i] = entry
	}
	r.mu.Lock()
	r.toolCatalog, r.activeTools, r.selection = all, active, selection
	r.mu.Unlock()
	s.Tools, s.Catalog = active, all
	unknown := 0
	for i := range all {
		if !registry.Meta(all[i].Name, &all[i]).Known {
			unknown++
		}
	}
	e.RecordEvent(r.UserID, r.ID, r.AgentID, runledger.EventToolsSelected, map[string]any{
		"kind": "initial", "duration_ms": time.Since(selectStarted).Milliseconds(), "retrieval_ms": 0,
		"selection": map[string]any{"catalog_size": len(registry.StaticNames()) + unknown, "eligible_count": len(all), "candidate_count": len(candidates),
			"active_count": len(active), "schema_limit": maxTools},
		"candidates": candidatePayload,
	})

	discovery := []string{"[Tool discovery]"}
	if summary := sel.discoverySummary(all, active); summary != "" {
		discovery = append(discovery, summary)
	}
	if slices.Contains(names(all), "execute_command") {
		discovery = append(discovery, prompts.Render("runtime/shell.md", nil))
	}
	discovery = append(discovery, prompts.Render("runtime/tool_discovery.md", nil))
	if notes := e.DescribeIntegrations(r.ID, active); notes != "" {
		discovery = append(discovery, notes)
	}
	discoveryNote := llm.Message{Role: "system", Content: strings.Join(discovery, "\n")}

	var messages []llm.Message
	if sections.Stable != "" {
		messages = append(messages, llm.Message{Role: "system", Content: sections.Stable})
	}
	if sections.Dynamic != "" {
		messages = append(messages, llm.Message{Role: "system", Content: sections.Dynamic})
	}
	notes := []llm.Message{discoveryNote}
	if runtimeStatus != nil {
		notes = append(notes, *runtimeStatus)
	}
	if note := backgroundRunsNote(background); note != "" {
		notes = append(notes, llm.Message{Role: "system", Content: note})
	}
	tasksNote := e.openTasksNote(ctx, r.UserID, r.AgentID, r.ID)
	if tasksNote != "" {
		notes = append(notes, llm.Message{Role: "system", Content: tasksNote})
	}
	ledgerNote := e.carryLedger(ctx, r)
	otherRuns, waiting := e.otherRunsNote(ctx, r, all), e.waitingRoutinesNote(ctx, r)
	for _, note := range []string{ledgerNote, otherRuns, waiting} {
		if note != "" {
			notes = append(notes, llm.Message{Role: "system", Content: note})
		}
	}
	messages = append(messages, notes...)
	if carrier := ai.SummaryCarrier(summary); carrier != nil {
		messages = append(messages, *carrier)
	}
	messages = append(messages, history...)
	if sections.Current != "" {
		messages = append(messages, llm.Message{Role: "system", Content: sections.Current})
	}
	if recalled != "" {
		messages = append(messages, llm.Message{Role: "system", Content: recalled})
	}
	turn := userTurn(s.UserMessage, o.MediaAttachments)
	messages = append(messages, turn)
	r.requestTurn = &turn
	s.Messages = ai.SanitizeConversationMessages(messages)

	// The trust record reads only what the owner wrote: the tool catalog and the
	// notes on agents' tasks and on other runs are third-party or harness text.
	harnessText := nonEmpty(discoveryNote.Content.(string), tasksNote, ledgerNote, otherRuns, waiting)
	var trustMessages []llm.Message
	for _, m := range messages {
		if text, _ := m.Content.(string); m.Role == "system" && slices.Contains(harnessText, text) {
			continue
		}
		trustMessages = append(trustMessages, m)
	}
	trust := o.ParentTrust
	if trust == nil {
		audience := o.Audience
		if r.Public != nil {
			audience = "public"
		}
		var origin *TrustOrigin
		if r.TriggerSource == "messaging" {
			origin = &TrustOrigin{Platform: o.Source, ChatID: o.ChatID}
			if social := o.Context.Social; social != nil {
				origin.IsGroup = social.IsGroup
				if social.Message != nil {
					origin.SenderID = social.Message.Sender
				}
			}
		}
		var media []string
		for _, a := range o.MediaAttachments {
			media = append(media, a.Path)
		}
		trust = NewTrust(audience, r.Public == nil && o.ApprovedSpeaker, o.openedBy(), trustMessages, origin, media)
		if o.TaskID != 0 || o.TriggerType == "routine_fired" {
			trust.Routine = &TrustRoutine{Name: r.Title}
			if target := r.Delivery.NotifyTarget; target != nil {
				trust.Routine.Platform, trust.Routine.ChatID = target.Platform, target.To
			}
		}
	}
	r.mu.Lock()
	r.trust = trust
	r.mu.Unlock()

	metrics := estimatePromptMetrics(s.Messages, s.LLMTools())
	var version any
	if sections.PromptVersion.Digest != "" {
		version = sections.PromptVersion.Digest
		e.PersistMetadata(r.ID, map[string]any{"promptVersion": sections.PromptVersion})
	}
	e.RecordEvent(r.UserID, r.ID, r.AgentID, runledger.EventContextBuilt, map[string]any{
		"startup_ms": time.Since(startedAt).Milliseconds(), "provider_ms": providerMs, "prompt_version": version,
		"sections": map[string]any{"system_tokens": metrics.System, "tool_schema_tokens": metrics.ToolSchema, "tool_catalog_tokens": metrics.ToolCatalog,
			"history_tokens": metrics.History, "memory_tokens": metrics.Memory, "runtime_note_tokens": metrics.RuntimeNotes, "total_tokens": metrics.Total},
		"budget": map[string]any{"input_tokens": budget.InputBudget, "history_messages": len(history), "history_dropped": dropped, "memory_over_budget": overBudget},
	})
}

func containsTool(list []tools.Definition, name string) bool {
	for _, t := range list {
		if t.Name == name {
			return true
		}
	}
	return false
}
