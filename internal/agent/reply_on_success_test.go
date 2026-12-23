package agent

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// A reply given in the turn of its actions was not sent by any tool, so every
// surface has to deliver it like an ordinary final answer, and only once.
func TestReplyGivenWithActionsIsDeliveredEverywhere(t *testing.T) {
	const reply = "Hab ich mir gemerkt."
	for _, tc := range []struct {
		name string
		opts Options
	}{
		{"web", Options{TriggerSource: "web"}},
		{"messaging", Options{TriggerSource: "messaging", Source: "telegram", ChatID: "42"}},
		{"voice", Options{TriggerSource: "voice_live", Source: "voice_live", ChatID: "call-1", VoiceSessionID: "call-1"}},
		{"a2a", Options{TriggerSource: "a2a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := newStack(t, llm.Event{ToolCalls: []llm.ToolCall{
				toolCall("c1", "memory_save", map[string]any{"content": "tea"}),
				toolCall("c2", "reply_on_success", map[string]any{"reply": reply}),
			}})
			chat := &chatSends{}
			st.engine.deps.Messaging = chat
			tc.opts.RunID = "run-" + tc.name
			result, err := st.engine.Run(context.Background(), 1, "Merk dir: Tee", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != "completed" || result.Content != reply || len(st.provider.seen) != 1 {
				t.Fatalf("result = %+v after %d model calls", result, len(st.provider.seen))
			}
			if got := st.scalar(t, `SELECT final_response FROM agent_runs WHERE id = ?`, tc.opts.RunID); got != reply {
				t.Fatalf("final_response = %q", got)
			}
			switch tc.name {
			case "web":
				if complete := st.events.first("run:complete"); complete["content"] != reply {
					t.Fatalf("run:complete = %v", complete)
				}
			case "messaging":
				if len(chat.sent) != 1 || chat.sent[0].Content != reply || chat.sent[0].ChatID != "42" {
					t.Fatalf("chat got %+v", chat.sent)
				}
			}
		})
	}
}
