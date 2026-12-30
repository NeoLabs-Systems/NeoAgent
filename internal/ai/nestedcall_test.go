package ai

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

func TestNestedCallRunsLikeAModelCallAndAnswersInFull(t *testing.T) {
	long := strings.Repeat("x", 20000)
	r := newRig(t, nil, map[string]func(dyn.Map) any{"web_search": fixedResult(dyn.Map{"text": long})})
	s := r.session

	got := nestedResults(t, s, NestedCall{"web_search", dyn.Map{"query": "cats"}})[0].Result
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
		if got := nestedResults(t, s, NestedCall{Name: name})[0]; got.Refused == "" {
			t.Fatalf("%s should be refused", name)
		}
	}
	if len(r.backend.calls) != 1 {
		t.Fatalf("a refused call reached the backend: %v", r.backend.names())
	}
}

func nestedResults(t *testing.T, s *Session, calls ...NestedCall) []NestedResult {
	t.Helper()
	results, err := s.CallTools(context.Background(), calls)
	if err != nil || len(results) != len(calls) {
		t.Fatalf("%d results for %d calls: %v", len(results), len(calls), err)
	}
	return results
}

func TestNestedCallsRepeatWhatTheModelMayNot(t *testing.T) {
	r := newRig(t, []turn{call("read_file", dyn.Map{"path": "a"}), say("done")}, map[string]func(dyn.Map) any{
		"read_file":    fixedResult(dyn.Map{"content": "hello"}),
		"http_request": fixedResult(dyn.Map{"status": 503.0, "body": "starting"}),
	})
	read := NestedCall{"read_file", dyn.Map{"path": "a"}}
	poll := NestedCall{"http_request", dyn.Map{"url": "https://example.com/health"}}
	for range 2 {
		if got := nestedResults(t, r.session, read)[0]; dyn.Get(got.Result, "content") != "hello" {
			t.Fatalf("a script never saw an earlier result, so it needs this one: %+v", got)
		}
		if got := nestedResults(t, r.session, poll)[0]; dyn.Get(got.Result, "body") != "starting" || got.Refused != "" || !got.Failed {
			t.Fatalf("a script may poll: %+v", got)
		}
	}
	// The model has not seen what the script read.
	r.run(t)
	if got := lastToolMessage(r.session); !strings.Contains(got, "hello") {
		t.Fatalf("the model's own read was held back: %s", got)
	}
}

func TestNestedReadsOverlapAndSayWhatActed(t *testing.T) {
	var together sync.WaitGroup
	together.Add(2)
	r := newRig(t, nil, map[string]func(dyn.Map) any{
		// Each search returns only once both are running.
		"web_search":  func(dyn.Map) any { together.Done(); together.Wait(); return dyn.Map{"results": []any{}} },
		"create_task": fixedResult(dyn.Map{"success": true}),
	})
	got := nestedResults(t, r.session,
		NestedCall{"web_search", dyn.Map{"query": "a"}}, NestedCall{"web_search", dyn.Map{"query": "b"}},
		NestedCall{"create_task", dyn.Map{"name": "x", "prompt": "y", "triggers": []any{}}}, NestedCall{"create_task", nil})
	if got[0].Acted || got[1].Acted || !got[2].Acted {
		t.Errorf("only the task changed something: %+v", got)
	}
	if got[3].Acted || !strings.Contains(got[3].Refused, "Nothing ran") {
		t.Errorf("a call without its arguments should be refused: %+v", got[3])
	}
}
