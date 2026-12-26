package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// sentText is every message the model was sent in its latest turn.
func (st *stack) sentText() string {
	var b strings.Builder
	for _, m := range st.provider.seen[len(st.provider.seen)-1] {
		fmt.Fprintln(&b, m.Content)
	}
	return b.String()
}

// What one run did outside reaches the next run elsewhere: the post, but not the
// reads and never a header.
func TestRunsSeeWhatOtherRunsDidOutside(t *testing.T) {
	st := newStack(t,
		llm.Event{ToolCalls: []llm.ToolCall{
			toolCall("c1", "http_request", map[string]any{"method": "GET", "url": "https://village.test/feed"}),
			toolCall("c2", "http_request", map[string]any{"method": "POST", "url": "https://village.test/post",
				"headers": map[string]any{"Authorization": "Bearer s3cret"}, "body": "message=Walter+brings+a+generator"}),
		}},
		llm.Event{Content: "Posted."}, llm.Event{Content: "Hi."}, llm.Event{Content: "Hi."})
	ctx := context.Background()
	if _, err := st.engine.Run(ctx, 1, "Tell the village", Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.engine.Run(ctx, 1, "What now?", Options{}); err != nil {
		t.Fatal(err)
	}
	sent := st.sentText()
	if !strings.Contains(sent, "POST https://village.test/post") || !strings.Contains(sent, "Walter brings a generator") {
		t.Fatalf("the post is missing from the next run's context:\n%s", sent)
	}
	if strings.Contains(sent, "village.test/feed") || strings.Contains(sent, "s3cret") {
		t.Fatalf("a read or a header leaked into the note:\n%s", sent)
	}
	if _, err := st.engine.Run(ctx, 1, "What now?", Options{MemoryAudience: "shared"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(st.sentText(), "village.test") {
		t.Fatal("a shared chat was told what the agent did for its owner")
	}
}

func TestChatsKnowTheRoutinesThatWaitForSomething(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Welcome back."})
	for id, config := range map[int]string{1: `{"until":"Marta is back"}`, 2: `{}`} {
		if _, err := st.db.W.Exec(`INSERT INTO scheduled_tasks (id, user_id, agent_id, name, trigger_type, task_config, enabled) VALUES (?, 1, 'main-agent', ?, 'schedule', ?, 1)`,
			id, fmt.Sprintf("Watch %d", id), config); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.engine.Run(context.Background(), 1, "I'm back", Options{}); err != nil {
		t.Fatal(err)
	}
	if sent := st.sentText(); !strings.Contains(sent, "1: Watch 1, until: Marta is back") || strings.Contains(sent, "Watch 2") {
		t.Fatalf("context:\n%s", sent)
	}
}

// A routine that ticked off every step still finds its notes on the next run,
// without the finished steps; a chat's done work is dropped.
func TestRoutineKeepsItsNotesBetweenRuns(t *testing.T) {
	ledger := map[string]any{"goal": "Watch the feed", "observations": []any{"last seen post 41"},
		"steps": []any{map[string]any{"id": "read-feed", "status": "done"}, map[string]any{"id": "call-hanne", "status": "pending"}}}
	for name, tc := range map[string]struct {
		taskID   int64
		finished bool
		steps    []any
		kept     bool
	}{
		"routine":           {taskID: 7, steps: ledger["steps"].([]any)[:1], kept: true},
		"routine, finished": {taskID: 7, finished: true},
		"chat":              {steps: ledger["steps"].([]any)[:1]},
		"chat, unfinished":  {steps: ledger["steps"].([]any), kept: true},
	} {
		t.Run(name, func(t *testing.T) {
			in := map[string]any{"goal": ledger["goal"], "observations": ledger["observations"], "steps": tc.steps, "finished": tc.finished}
			got := (&Run{Options: Options{TaskID: tc.taskID}}).carriedLedger(in)
			if (got != nil) != tc.kept {
				t.Fatalf("carried %v", got)
			}
			if tc.taskID != 0 && tc.kept && len(dyn.List(got["steps"])) != 0 {
				t.Fatalf("done steps carried over: %v", got["steps"])
			}
			if len(dyn.List(in["steps"])) != len(tc.steps) {
				t.Fatal("the run's own ledger was changed")
			}
		})
	}
}
