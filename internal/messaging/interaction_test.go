package messaging

import (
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
