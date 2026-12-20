package messaging

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMatchReply(t *testing.T) {
	in := Interaction{Options: []InteractionOption{{ID: "a", Label: "✅ Allow", Words: []string{"yes"}}, {ID: "b", Label: "Friday 19:00"}}}
	for typed, want := range map[string]string{"1": "a", " 2 ": "b", "allow": "a", "ALLOW!": "a", "yes": "a", "friday 19 00": "b", "maybe": "", "3": ""} {
		if got := strings.Join(in.MatchReply(typed, true), ","); got != want {
			t.Errorf("%q: got %q want %q", typed, got, want)
		}
	}
	if in.MatchReply("1", false) != nil {
		t.Fatal("a number only answers options that were shown numbered")
	}
	in.Multi = true
	if got := strings.Join(in.MatchReply("1, friday 19:00", true), ","); got != "a,b" {
		t.Fatalf("multi %q", got)
	}
	if in.MatchReply("1, nope", true) != nil {
		t.Fatal("a reply with something else in it is a message, not a pick")
	}
}

func TestInteractionText(t *testing.T) {
	in := Interaction{Title: "Table", Body: []Block{{Text: "Which one?"}, {Kind: BlockNote, Text: "Reply with a number"}},
		Options: []InteractionOption{{ID: "0", Label: "Window"}, {ID: "1", Label: "Bar"}}}
	if got := in.Text(); got != "Table\n\nWhich one?\n\nReply with a number\n\n1. Window\n2. Bar" {
		t.Fatalf("%q", got)
	}
	if got := in.Prompt(); got != "Table\n\nWhich one?\n\nReply with a number" {
		t.Fatalf("%q", got)
	}
}

type interactionDeliveryPlatform struct {
	toolPlatform
	result SendResult
	err    error
}

func (p *interactionDeliveryPlatform) SendMessage(context.Context, string, string, SendOptions) (SendResult, error) {
	return p.result, p.err
}

func TestTextDeliveryResult(t *testing.T) {
	ctx := context.Background()
	in := Interaction{Title: "Choose a seat", Options: []InteractionOption{{ID: "front", Label: "Front"}}}
	transport := errors.New("could not contact mail server")
	for _, test := range []struct {
		name      string
		result    SendResult
		err       error
		wantError string
	}{
		{name: "accepted with message id", result: SendResult{Success: true, MessageID: "message-1"}},
		{name: "accepted without message id", result: SendResult{Success: true}},
		{name: "friendly refusal", result: SendResult{Error: "The recipient address is invalid.", Reason: "invalid_recipient"}, wantError: "The recipient address is invalid."},
		{name: "refusal code only", result: SendResult{Reason: "recipient_not_allowed"}, wantError: "recipient_not_allowed"},
		{name: "unexplained refusal", result: SendResult{}, wantError: "platform rejected the message"},
		{name: "transport error", err: transport, wantError: transport.Error()},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := &interactionDeliveryPlatform{result: test.result, err: test.err}
			m, db, events := agentToolsManager(t, &p.toolPlatform)
			m.conns[connKey{userID: 1, agentID: "main", platform: "email"}] = &managedConn{platform: p}
			checkErr := func(label string, err error, preservesTransport bool) {
				t.Helper()
				if test.wantError == "" {
					if err != nil {
						t.Errorf("%s: unexpected error %v", label, err)
					}
				} else if err == nil || err.Error() != test.wantError {
					t.Errorf("%s: got error %v, want %q", label, err, test.wantError)
				} else if test.err != nil && preservesTransport && !errors.Is(err, test.err) {
					t.Errorf("%s: transport error identity lost", label)
				}
			}

			ref, err := m.SendInteraction(ctx, 1, "main", "email", "friendly@example.test", in)
			checkErr("SendInteraction", err, true)
			wantRef := InteractionRef{}
			if test.wantError == "" {
				wantRef = InteractionRef{MessageID: test.result.MessageID, Numbered: true}
			}
			if ref != wantRef {
				t.Errorf("SendInteraction: unexpected reference %+v, want %+v", ref, wantRef)
			}
			checkErr("SendPlain", m.SendPlain(ctx, 1, "main", "email", "friendly@example.test", "Your question expired."), true)
			outcome, err := m.SendAgentMessage(ctx, AgentSend{UserID: 1, Platform: "email", To: "friendly@example.test", Interaction: &in})
			checkErr("SendAgentMessage", err, false)
			var count int
			if err := db.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM messages WHERE platform = 'email'").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if test.wantError != "" {
				if outcome != nil || count != 0 || len(events.events) != 0 {
					t.Errorf("refused interaction recorded as delivered: result=%v rows=%d events=%v", outcome, count, events.events)
				}
			} else if outcome["success"] != true || count != 1 || len(events.events) != 1 {
				t.Errorf("accepted interaction no longer recorded: result=%v rows=%d events=%v", outcome, count, events.events)
			}
		})
	}
}
