package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/runledger"
)

type recordingMessaging struct{ sent []SendRequest }

func (m *recordingMessaging) Send(_ context.Context, req SendRequest) (SendResult, error) {
	m.sent = append(m.sent, req)
	return SendResult{Success: true, PlatformMessageID: "m"}, nil
}
func (m *recordingMessaging) SendTyping(context.Context, int64, string, string, string) {}
func (m *recordingMessaging) Normalize(_, content string) string                        { return strings.TrimSpace(content) }
func (m *recordingMessaging) NormalizeInterim(_, content string) string {
	return strings.TrimSpace(content)
}
func (m *recordingMessaging) Split(_, content string) []string { return []string{content} }
func (m *recordingMessaging) Guide(string) string              { return "" }

// The final reply of a messaging run, after whatever the run already sent in
// its own chat, goes out exactly when it is owed: decided by what the model
// declared and what it read since, not by how similar the texts look.
func TestFinalReplyAfterAnExplicitSend(t *testing.T) {
	type step func(d *Delivery)
	sendReply := func(text string, final bool) step {
		return func(d *Delivery) {
			d.MarkSent(text)
			d.Lock()
			d.LastWordSent, d.LastWordFinal = true, final
			d.Unlock()
		}
	}
	toolTurn := func(d *Delivery) { d.afterToolTurn(false, false) }
	newInput := func(d *Delivery) { d.reopen() }

	for _, tc := range []struct {
		name      string
		steps     []step
		final     string
		delivered bool
	}{
		{"declared final send, then the same answer again", []step{sendReply("The report is ready.", true)}, "The report is ready, uploaded to the folder.", false},
		{"declared final send survives later tool work", []step{sendReply("The report is ready.", true), toolTurn}, "Saved that to memory as well.", false},
		{"progress, then more work, then the result", []step{sendReply("Looking into it now.", false), toolTurn}, "Found it: the disk was full at 02:00.", true},
		{"the exact same text again is not resent", []step{sendReply("Deploy complete.", false), toolTurn}, "deploy complete", false},
		{"a correction always goes out", []step{sendReply("The deployment is ready.", false), toolTurn}, "The deployment is not ready.", true},
		{"a changed number always goes out", []step{sendReply("Meeting at 3pm.", false), toolTurn}, "Meeting at 4pm.", true},
		{"new input after a final send is answered", []step{sendReply("Done.", true), newInput}, "And the second file is done too.", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := newStack(t)
			chat := &recordingMessaging{}
			st.engine.deps.Messaging = chat
			r := &Run{ID: "run-1", UserID: 1, AgentID: "main-agent", TriggerSource: "messaging", MessagingPlatform: "telegram", MessagingChatID: "chat", Delivery: &Delivery{}}
			r.runCtx = context.Background()
			for _, s := range tc.steps {
				s(r.Delivery)
			}
			sent, _, err := st.engine.deliverMessagingFinal(context.Background(), r, &runledger.Run{ID: "run-1", UserID: 1, AgentID: "main-agent"}, "telegram", "chat", tc.final)
			if err != nil {
				t.Fatal(err)
			}
			if sent != tc.delivered || (len(chat.sent) == 1) != tc.delivered {
				t.Fatalf("delivered=%v (%d sends), want %v", sent, len(chat.sent), tc.delivered)
			}
		})
	}
}

// Every surface that starts a run gives the same delivery instruction, and it
// never asks the model to send its answer itself.
func TestReplyDeliveryInstructionIsOneContract(t *testing.T) {
	guide := prompts.ReplyDelivery("telegram", "42", "Stay silent only when asked.")
	for _, want := range []string{`platform="telegram" to="42"`, "delivered", "Stay silent only when asked."} {
		if !strings.Contains(guide, want) {
			t.Fatalf("guide lacks %q: %s", want, guide)
		}
	}
	if strings.Contains(guide, "Respond with send_message") || strings.Contains(guide, "Reply with send_message") {
		t.Fatalf("guide asks for an explicit send: %s", guide)
	}
}
