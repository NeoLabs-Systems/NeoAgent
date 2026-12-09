package ai

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

func TestCallToolRunsLikeAModelCallAndAnswersInFull(t *testing.T) {
	long := strings.Repeat("x", 20000)
	r := newRig(t, nil, map[string]func(dyn.Map) any{"web_search": fixedResult(dyn.Map{"text": long})})
	s := r.session

	got := s.CallTool(context.Background(), "web_search", dyn.Map{"query": "cats"})
	if dyn.Str(dyn.Get(got, "text")) != long {
		t.Fatalf("the script should get the whole result, got %d chars", len(dyn.Str(dyn.Get(got, "text"))))
	}
	if names := r.backend.names(); len(names) != 1 || names[0] != "web_search" {
		t.Fatalf("backend saw %v", names)
	}
	if len(r.journal.steps) != 1 || len(s.Executions) != 1 || s.StepIndex != 1 {
		t.Fatalf("steps %d executions %d index %d", len(r.journal.steps), len(s.Executions), s.StepIndex)
	}

	for _, name := range []string{"ask_user", "execute_code", "no_such_tool"} {
		if msg := dyn.Str(dyn.Get(s.CallTool(context.Background(), name, nil), "error")); msg == "" {
			t.Fatalf("%s should be refused", name)
		}
	}
	if len(r.backend.calls) != 1 {
		t.Fatalf("a refused call reached the backend: %v", r.backend.names())
	}
}
