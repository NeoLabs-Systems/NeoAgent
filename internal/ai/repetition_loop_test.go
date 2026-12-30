package ai

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/textx"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func TestAFailingCommandRunsAgainAfterAChange(t *testing.T) {
	test := call("execute_command", dyn.Map{"command": "npm test"})
	edit := call("edit_file", dyn.Map{"path": "a.js", "edits": []any{dyn.Map{"oldText": "a", "newText": "b"}}})
	failing := map[string]func(dyn.Map) any{"execute_command": fixedResult(dyn.Map{"stdout": "1 failing", "exitCode": float64(1)})}

	r := newRig(t, []turn{test, test, edit, test, say("done"), say("done")}, failing)
	r.run(t)
	if got := r.backend.names(); len(got) != 4 {
		t.Errorf("the test should run again after the edit: %v", got)
	}

	// With nothing changed in between, the third attempt is still stopped.
	r = newRig(t, []turn{test, test, test, say("done"), say("done")}, failing)
	r.run(t)
	if got := r.backend.names(); len(got) != 2 {
		t.Errorf("an unchanged third attempt should not run: %v", got)
	}
}

func TestAHeldBackCallSaysWhy(t *testing.T) {
	for _, c := range []struct {
		tool         string
		args, result dyn.Map
		repeats      int
		want         string
	}{
		{"read_file", dyn.Map{"path": "a"}, dyn.Map{"content": "hello"}, 2, "that result stands"},
		{"read_files", dyn.Map{"files": []any{dyn.Map{"path": "a"}}}, dyn.Map{"count": 1.0, "results": []any{dyn.Map{"path": "a", "content": "hello"}}}, 2, "that result stands"},
		{"search_files", dyn.Map{"query": "x"}, dyn.Map{"count": 1.0, "matches": []any{dyn.Map{"file": "a", "line": 1.0}}}, 2, "that result stands"},
		{"read_file", dyn.Map{"path": "gone"}, dyn.Map{"error": "no such file"}, 3, "already failed twice with: no such file"},
		{"execute_command", dyn.Map{"command": "make x"}, dyn.Map{"exitCode": 2.0, "stderr": "boom"}, 3, "already failed twice with"},
	} {
		script := []turn{say("done"), say("done")}
		for range c.repeats {
			script = append([]turn{call(c.tool, c.args)}, script...)
		}
		r := newRig(t, script, map[string]func(dyn.Map) any{c.tool: fixedResult(c.result)})
		r.run(t)
		if got := lastToolMessage(r.session); !strings.Contains(got, c.want) || strings.Contains(got, "empty_result") {
			t.Errorf("%s: the model should read why the call was held back, got %s", c.tool, got)
		}
	}
}

func TestCompactedCodingGuidanceComesBack(t *testing.T) {
	r := newRig(t, nil, nil)
	s := r.session
	s.codingGuidanceSent = true
	s.adoptCompacted([]llm.Message{{Role: "system", Content: codingGuidance()}})
	if !s.codingGuidanceSent {
		t.Error("guidance that survived compaction would be sent twice")
	}
	s.adoptCompacted([]llm.Message{{Role: "system", Content: textx.Head("system prompt", 100)}})
	if s.codingGuidanceSent {
		t.Error("guidance that was summarised away is not sent again")
	}
}
