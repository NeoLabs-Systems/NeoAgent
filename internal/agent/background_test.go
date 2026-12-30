package agent

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// Work that moved to the background leaves its chat free, says so with every
// event, and still takes what the user writes for it.
func TestBackgroundWorkStaysReachable(t *testing.T) {
	st := newStack(t,
		llm.Event{ToolCalls: []llm.ToolCall{toolCall("c1", "task_ledger", map[string]any{"goal": "a"})}},
		llm.Event{Content: "All done"},
	)
	changes := 0
	st.engine.deps.ChatsChanged = func(int64) { changes++ }
	if _, err := st.engine.deps.DB.W.Exec(`INSERT INTO conversations (id, user_id, platform) VALUES ('chat', 1, 'web')`); err != nil {
		t.Fatal(err)
	}
	release := st.startBlocked(t, Options{RunID: "run-bg", TriggerSource: "web", ConversationID: "chat"})
	if waited, works := st.engine.Working(1)["chat"]; !waited || !works {
		t.Fatal("the user waits for a run that just started")
	}

	before := changes
	r, _ := st.engine.RunInfo("run-bg")
	if !st.engine.moveToBackground(r) {
		t.Fatal("not moved")
	}
	if changes == before {
		t.Error("the chat list was not told")
	}
	if waited, works := st.engine.Working(1)["chat"]; waited || !works {
		t.Errorf("waited %v, works %v", waited, works)
	}
	if st.engine.FindSteerableRun(1, "web", "chat") != nil {
		t.Error("an ordinary message would still go to the background work")
	}
	if !st.engine.TakesFollowUps(1, "chat", "run-bg") || st.engine.EnqueueSteering("run-bg", "Also do B", nil) != 1 {
		t.Error("the work takes no message of its own")
	}
	if st.engine.TakesFollowUps(2, "chat", "run-bg") || st.engine.TakesFollowUps(1, "other", "run-bg") {
		t.Error("someone else's message, or another chat's, would reach the work")
	}

	if result := release(); result.Status != "completed" {
		t.Fatalf("%+v", result)
	}
	if st.engine.TakesFollowUps(1, "chat", "run-bg") {
		t.Error("a finished run takes messages")
	}
	moved := false
	for _, event := range st.events.events {
		if event.name == "run:background" {
			moved = true
		}
		if strings.HasPrefix(event.name, "run:") && event.payload["runId"] == "run-bg" && (event.payload["background"] == true) != moved {
			t.Errorf("%s: background = %v", event.name, event.payload["background"])
		}
	}
}
