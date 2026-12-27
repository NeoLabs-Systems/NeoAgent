package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func TestCurrentClockFollowsHistoryForPromptCache(t *testing.T) {
	st := newStack(t, llm.Event{Content: "done"})
	prior := []llm.Message{
		{Role: "user", Content: "earlier question"},
		{Role: "assistant", Content: "earlier answer"},
	}
	if _, err := st.engine.Run(context.Background(), 1, "new question", Options{
		TriggerSource: "web",
		TriggerType:   "user",
		PriorMessages: prior,
	}); err != nil {
		t.Fatal(err)
	}
	if len(st.provider.seen) == 0 {
		t.Fatal("provider did not receive messages")
	}
	msgs := st.provider.seen[0]
	historyIdx, clockIdx, userIdx := -1, -1, -1
	for i, m := range msgs {
		text := dyn.Str(m.Content)
		switch {
		case m.Role == "assistant" && text == "earlier answer":
			historyIdx = i
		case m.Role == "system" && (strings.Contains(text, "Current server clock:") || strings.Contains(text, "Current time in the user's timezone:")):
			clockIdx = i
		case m.Role == "user" && text == "new question":
			userIdx = i
		}
	}
	if historyIdx < 0 || clockIdx < 0 || userIdx < 0 {
		t.Fatalf("missing expected messages: history=%d clock=%d user=%d", historyIdx, clockIdx, userIdx)
	}
	if !(historyIdx < clockIdx && clockIdx < userIdx) {
		t.Fatalf("expected history (%d) < current clock (%d) < new user turn (%d) so the cacheable prefix stays intact across turns", historyIdx, clockIdx, userIdx)
	}
}
