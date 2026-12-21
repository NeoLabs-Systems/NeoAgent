package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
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
