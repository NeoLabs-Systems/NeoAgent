package ai

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

func TestClassifyToolFailure(t *testing.T) {
	cases := []struct {
		name   string
		tool   string
		errMsg string
		result any
		want   FailureClass
	}{
		{"missing binary exit 127", "execute_command", "python: command not found", dyn.Map{"exitCode": float64(127)}, FailureEnvironment},
		{"timeout flag", "execute_command", "Command timed out", dyn.Map{"timedOut": true}, FailureTimeout},
		{"rate limit", "execute_command", "HTTP 429 Too Many Requests", dyn.Map{"exitCode": float64(1)}, FailureRateLimit},
		{"permission", "read_file", "permission denied", dyn.Map{"error": "EACCES: permission denied"}, FailurePermission},
		{"network", "http_request", "dial tcp: connection refused", dyn.Map{"error": "ECONNREFUSED"}, FailureNetwork},
		{"empty result", "github_get_content", "returned no content", dyn.Map{"status": "empty_result"}, FailureEmptyResult},
	}
	for _, tc := range cases {
		if got := ClassifyToolFailure(tc.tool, tc.errMsg, tc.result); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestMissingRuntimeTriggersAlternativeInterpreterBeforeBlocker(t *testing.T) {
	pyMissing := call("execute_command", dyn.Map{"command": "python -c 'print(1)'"})
	py3Works := call("execute_command", dyn.Map{"command": "python3 -c 'print(1)'"})

	r := newRig(t, []turn{
		pyMissing,
		say("Blocked: python is missing."), // Model tries to give up immediately
		py3Works,                           // After recovery nudge, tries python3
		say("Computed result: 1"),
	}, map[string]func(dyn.Map) any{
		"execute_command": func(args dyn.Map) any {
			cmd := dyn.Str(args["command"])
			if strings.HasPrefix(cmd, "python ") {
				return dyn.Map{"exitCode": float64(127), "stderr": "bash: python: command not found"}
			}
			return dyn.Map{"exitCode": float64(0), "stdout": "1\n"}
		},
	})

	res := r.run(t)
	if res.Type != "answer" || res.Content != "Computed result: 1" {
		t.Fatalf("expected recovered answer, got %+v", res)
	}
	if len(r.backend.calls) != 2 {
		t.Fatalf("expected 2 tool calls (python then python3), got %d", len(r.backend.calls))
	}
	if r.session.Recovery.RetriesUsed() != 1 {
		t.Fatalf("expected 1 recovery retry used, got %d", r.session.Recovery.RetriesUsed())
	}
	// Verify the system nudge suggested python3.
	foundNudge := false
	for _, msg := range r.session.Messages {
		text := dyn.Str(msg.Content)
		if msg.Role == "system" && strings.Contains(text, "python3") && strings.Contains(text, "environment") {
			foundNudge = true
			break
		}
	}
	if !foundNudge {
		t.Fatal("expected recovery system prompt suggesting python3")
	}
}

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
	r.session.Guards.Policy.FailureRetryBudget = 0

	r.run(t)
	if len(r.backend.calls) != 1 {
		t.Fatalf("identical failing call in the same turn should be blocked, got %d executions", len(r.backend.calls))
	}
	if !strings.Contains(lastToolMessage(r.session), "already failed in this turn") {
		t.Fatalf("expected same-turn duplicate failure block message, got %s", lastToolMessage(r.session))
	}
}

func TestRetryBudgetConfigurableAndBlockerListsAttemptedPaths(t *testing.T) {
	policy := BuildLoopPolicy(nil, dyn.Map{"failureRetryBudget": 1})
	if policy.FailureRetryBudget != 1 {
		t.Fatalf("expected configurable FailureRetryBudget=1, got %d", policy.FailureRetryBudget)
	}

	pyMissing := call("execute_command", dyn.Map{"command": "python script.py"})
	nodeMissing := call("execute_command", dyn.Map{"command": "node script.js"})

	r := newRig(t, []turn{
		pyMissing,
		say("Blocked after python."),  // Retry 1 of 1 triggers nudge
		nodeMissing,                   // Alternative also fails
		say("Unable to run script."),  // Budget exhausted -> evidence check or blocker
		say("Unable to run script."),
	}, map[string]func(dyn.Map) any{
		"execute_command": fixedResult(dyn.Map{"exitCode": float64(127), "stderr": "command not found"}),
	})
	r.session.Guards.Policy.FailureRetryBudget = 1
	r.session.EvidenceChecked = true // Isolate FailureRecovery budget & blocker formatting.

	res := r.run(t)
	if res.Type != "answer" {
		t.Fatalf("expected final blocker answer, got %+v", res)
	}
	if r.session.Recovery.RetriesUsed() != 1 {
		t.Fatalf("expected budget of 1 enforced, got %d retries", r.session.Recovery.RetriesUsed())
	}
	for _, want := range []string{"Attempted paths:", "python script.py", "node script.js"} {
		if !strings.Contains(res.Content, want) {
			t.Fatalf("blocker message missing %q:\n%s", want, res.Content)
		}
	}
}
