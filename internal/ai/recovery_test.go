package ai

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

func TestIdenticalFailingCallInSameTurnIsPrevented(t *testing.T) {
	// Two identical failing execute_command calls inside a single assistant turn.
	sameTurnDup := turn{tools: []scriptedCall{
		{name: "execute_command", args: dyn.Map{"command": "python -V"}},
		{name: "execute_command", args: dyn.Map{"command": "python -V"}},
	}}

	r := newRig(t, []turn{
		sameTurnDup,
		say("Could not run python."),
		say("Still blocked."),
	}, map[string]func(dyn.Map) any{
		"execute_command": fixedResult(dyn.Map{"exitCode": float64(127), "stderr": "python: command not found"}),
	})

	r.run(t)
	if len(r.backend.calls) != 1 {
		t.Fatalf("identical failing call in the same turn should be blocked, got %d executions", len(r.backend.calls))
	}
	if !strings.Contains(lastToolMessage(r.session), "already failed in this turn") {
		t.Fatalf("expected same-turn duplicate failure block message, got %s", lastToolMessage(r.session))
	}
}

// A failure goes back to the model as the tool result; its answer about it is
// delivered as written, with nothing turned back or appended.
func TestAnswerAfterAFailureIsTheModels(t *testing.T) {
	r := newRig(t, []turn{
		{tools: []scriptedCall{{name: "execute_command", args: dyn.Map{"command": "python -V"}}}},
		say("Python is not installed here, so I could not run it."),
	}, map[string]func(dyn.Map) any{
		"execute_command": fixedResult(dyn.Map{"exitCode": float64(127), "stderr": "python: command not found"}),
	})
	r.session.EvidenceChecked = true
	res := r.run(t)
	if res.Content != "Python is not installed here, so I could not run it." {
		t.Fatalf("answer was changed: %q", res.Content)
	}
}
