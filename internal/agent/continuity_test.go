package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// Work left in a run's ledger is where the next run of the same conversation
// starts, until the model marks it finished; it does not leak elsewhere.
func TestUnfinishedLedgerCarriesToTheNextRunOfTheConversation(t *testing.T) {
	steps := []any{map[string]any{"id": "collect sources", "status": "done"}, map[string]any{"id": "write report", "status": "pending"}}
	st := newStack(t,
		llm.Event{ToolCalls: []llm.ToolCall{toolCall("c1", "task_ledger", map[string]any{"goal": "weekly market report", "steps": steps})}},
		llm.Event{Content: "Sources collected."},
		llm.Event{ToolCalls: []llm.ToolCall{toolCall("c2", "task_ledger", map[string]any{"finished": true})}},
		llm.Event{Content: "Report written."},
		llm.Event{Content: "Hello."},
	)
	st.backend.handle = map[string]func(context.Context, *ai.Session, ai.Call) (any, error){
		"task_ledger": func(_ context.Context, s *ai.Session, call ai.Call) (any, error) {
			return st.engine.UpdateTaskLedger(s.RunID, call.Arguments), nil
		},
	}
	ctx := context.Background()
	if _, err := st.db.W.Exec(`INSERT INTO conversations (id, user_id, agent_id, platform, title) VALUES ('conv', 1, 'main-agent', 'web', 'Chat')`); err != nil {
		t.Fatal(err)
	}
	run := func(id, conversation string) []llm.Message {
		t.Helper()
		before := len(st.provider.seen)
		if _, err := st.engine.Run(ctx, 1, "go on", Options{RunID: id, ConversationID: conversation}); err != nil {
			t.Fatal(err)
		}
		return st.provider.seen[before]
	}
	carried := func(msgs []llm.Message) string {
		for _, m := range msgs {
			if text, _ := m.Content.(string); m.Role == "system" && strings.Contains(text, "[Unfinished work in this conversation]") {
				return text
			}
		}
		return ""
	}

	run("first", "conv")
	if stored := st.scalar(t, `SELECT task_ledger_json FROM conversations WHERE id = 'conv'`); !strings.Contains(stored, "write report") {
		t.Fatalf("stored ledger %q", stored)
	}
	note := carried(run("second", "conv"))
	if !strings.Contains(note, "weekly market report") || !strings.Contains(note, "write report [pending]") {
		t.Fatalf("second run saw %q", note)
	}
	if stored := st.scalar(t, `SELECT task_ledger_json FROM conversations WHERE id = 'conv'`); stored != "" {
		t.Fatalf("finished ledger still stored: %q", stored)
	}
	if note := carried(run("third", "conv")); note != "" {
		t.Fatalf("finished work carried again: %q", note)
	}
}

// A conversation longer than the messages a run sees brings its summary along.
// Others may have written part of what it sums up, so nothing in it counts as
// the owner's word.
func TestLongConversationsBringTheirSummary(t *testing.T) {
	st := newStack(t)
	ctx := context.Background()
	mm, err := memory.New(ctx, memory.Config{DB: st.db})
	if err != nil {
		t.Fatal(err)
	}
	st.engine.deps.Memory = mm
	if _, err := st.db.W.Exec(`INSERT INTO conversations (id, user_id, agent_id, working_state_json) VALUES
		('c', 1, 'main-agent', '{"summary":"They plan a move to Lisbon; the mover is at +351 912 345 678.","open_commitments":["compare three movers"]}');
		INSERT INTO conversation_messages (conversation_id, role, content) VALUES
		('c', 'user', 'one'), ('c', 'assistant', 'two'), ('c', 'user', 'three'), ('c', 'assistant', 'four')`); err != nil {
		t.Fatal(err)
	}
	if summary, messages := st.engine.ConversationContext(ctx, "c", 20); summary != "" || len(messages) != 4 {
		t.Errorf("a conversation shown in full was summed up: %q, %d messages", summary, len(messages))
	}
	summary, _ := st.engine.ConversationContext(ctx, "c", 2)
	if !strings.Contains(summary, "move to Lisbon") || !strings.Contains(summary, "Still open: compare three movers") {
		t.Errorf("summary %q", summary)
	}
	// What is older than any stored message is told in a short conversation too.
	if _, err := st.db.W.Exec(`UPDATE conversations SET summary = 'They met in Porto.'`); err != nil {
		t.Fatal(err)
	}
	if older, _ := st.engine.ConversationContext(ctx, "c", 20); !strings.Contains(older, "Before that: They met in Porto.") || strings.Contains(older, "Lisbon") {
		t.Errorf("older summary %q", older)
	}
	if _, err := st.db.W.Exec(`UPDATE conversations SET working_state_json = json_object('summary', ?)`, "+351 912 345 678 "+strings.Repeat("and so on ", 900)); err != nil {
		t.Fatal(err)
	}
	long, _ := st.engine.ConversationContext(ctx, "c", 2)
	for _, text := range []string{summary, long} {
		trust := NewTrust("owner", false, "web", []llm.Message{{Role: "user", Content: ai.SummaryCarrier(text).Content}}, nil, nil)
		if len(trust.trustedNumbers) > 0 {
			t.Error("a number from the summary counts as the owner's")
		}
	}
}

// An interrupted run resumes however long the server was down, unless its
// conversation went on without it.
func TestInterruptedRunsResumeUnlessTheConversationMovedOn(t *testing.T) {
	st := newStack(t)
	meta := `{"resume":{"message":"Original ask","options":{"triggerSource":"web","agentId":"main-agent"}}}`
	insert := func(id, conversation, status, created string) {
		t.Helper()
		if _, err := st.db.W.Exec(`INSERT INTO agent_runs (id, user_id, agent_id, title, status, runtime_state, version, trigger_type, trigger_source, metadata_json, heartbeat_at, conversation_id, created_at)
			VALUES (?, 1, 'main-agent', 'x', ?, 'interrupted', 1, 'user', 'web', ?, ?, ?, ?)`, id, status, meta, created, conversation, created); err != nil {
			t.Fatal(err)
		}
	}
	insert("days-old", "quiet", "interrupted", "2026-12-01 08:00:00")
	insert("superseded", "busy", "interrupted", "2026-12-01 08:00:00")
	insert("newer", "busy", "completed", "2026-12-01 09:00:00")
	if n := st.engine.CountResumableRuns(context.Background()); n != 1 {
		t.Fatalf("%d resumable runs, want only the one whose conversation did not move on", n)
	}
	note := st.engine.interruptedRunNote(context.Background(), "days-old", "", "")
	if !strings.Contains(note, "It stopped at 2026-12-01 08:00:00 UTC") {
		t.Fatalf("note %q", note)
	}
}

// A delegated task may take as many runs as it keeps moving: only runs in a
// row that leave its result unchanged count toward giving up.
func TestDelegatedTaskAttemptsCountOnlyRunsWithoutProgress(t *testing.T) {
	st := newStack(t)
	if _, err := st.db.W.Exec(`INSERT INTO agent_delegations (id, user_id, parent_agent_id, target_agent_id, task, status, child_run_id, attempts, awaiting_reply, result_summary)
		VALUES ('t1', 1, 'main-agent', 'main-agent', 'long survey', 'working', 'r1', 5, 1, 'part one')`); err != nil {
		t.Fatal(err)
	}
	st.engine.settleOwnerRun("t1", "r1", Result{Status: "completed", Content: "part two"}, taskBrief{})
	if got := st.scalar(t, `SELECT attempts FROM agent_delegations WHERE id = 't1'`); got != "0" {
		t.Fatalf("attempts after progress = %s", got)
	}
	st.db.W.Exec(`UPDATE agent_delegations SET status = 'working', child_run_id = 'r2', attempts = 5 WHERE id = 't1'`)
	st.engine.settleOwnerRun("t1", "r2", Result{Status: "completed", Content: "part two"}, taskBrief{})
	if got := st.scalar(t, `SELECT attempts FROM agent_delegations WHERE id = 't1'`); got != "5" {
		t.Fatalf("attempts after a run that changed nothing = %s", got)
	}
}

// A cleared conversation starts over: the next run reads nothing of what was
// said, summed up or left to do before. A command started before it still
// reports back there.
func TestClearedConversationStartsOverAndStillGetsItsReports(t *testing.T) {
	st, computers := jobStack(t,
		llm.Event{ToolCalls: []llm.ToolCall{
			toolCall("c1", "task_ledger", map[string]any{"goal": "ledger of the pelican site", "steps": []any{map[string]any{"id": "deploy", "status": "pending"}}}),
			toolCall("c2", "execute_command", map[string]any{"command": "make site", "background": true}),
		}},
		llm.Event{Content: "Building the pelican site."},
		llm.Event{Content: "The build passed."},
		llm.Event{Content: "Hello."},
	)
	st.backend.handle = map[string]func(context.Context, *ai.Session, ai.Call) (any, error){
		"task_ledger": func(_ context.Context, s *ai.Session, call ai.Call) (any, error) {
			return st.engine.UpdateTaskLedger(s.RunID, call.Arguments), nil
		},
		"execute_command": func(ctx context.Context, s *ai.Session, _ ai.Call) (any, error) {
			computers.set("p1", map[string]any{"id": "p1", "command": "make site", "status": "running"})
			st.engine.RecordBackgroundJob(ctx, s.RunID, "", "p1", "make site")
			return map[string]any{"status": "running"}, nil
		},
	}
	ctx := context.Background()
	mm, err := memory.New(ctx, memory.Config{DB: st.db})
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := mm.EnsureConversation(ctx, 1, memory.ConversationParams{Platform: "web", PlatformChatID: "chat", AgentID: "main-agent"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.engine.Run(ctx, 1, "Build the pelican site", Options{RunID: "before", ConversationID: conversation, TriggerSource: "web"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.W.Exec(`UPDATE conversations SET working_state_json = '{"summary":"They talked about a pelican."}' WHERE id = ?`, conversation); err != nil {
		t.Fatal(err)
	}

	if err := mm.ClearConversation(ctx, conversation); err != nil {
		t.Fatal(err)
	}
	before := st.modelSaw("pelican")
	computers.set("p1", map[string]any{"id": "p1", "command": "make site", "status": "exited", "exitCode": float64(0)})
	const reported = `SELECT COUNT(*) FROM conversation_messages WHERE conversation_id = ? AND role = 'assistant' AND content = 'The build passed.'`
	waitFor(t, "the command's end never reached the conversation", func() bool { return st.scalar(t, reported, conversation) == "1" })
	if _, err := st.engine.Run(ctx, 1, "Good morning", Options{RunID: "after", ConversationID: conversation, TriggerSource: "web"}); err != nil {
		t.Fatal(err)
	}
	if n := st.modelSaw("pelican") - before; n != 0 {
		t.Errorf("%d model calls after the clear still read the old conversation", n)
	}
	if st.modelSaw("The build passed.") != 1 {
		t.Error("the next run does not know what was reported since")
	}
}
