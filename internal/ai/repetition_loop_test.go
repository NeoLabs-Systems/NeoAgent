package ai

import (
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
