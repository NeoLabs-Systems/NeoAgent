package ai

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

func TestGroundingGateEvaluationCases(t *testing.T) {
	t.Run("grounded reply passes untouched", func(t *testing.T) {
		g := NewGroundingTracker()
		g.RecordContentRead("read_file", dyn.Map{"path": "internal/plugin/handler.go"}, dyn.Map{"content": "package plugin\nfunc Run() {}"}, true)

		draft := "I checked the code, the plugin lives in `internal/plugin/handler.go`."
		var warnings []GroundingViolation
		got, violations := g.Apply(draft, func(v GroundingViolation) { warnings = append(warnings, v) })
		if got != draft {
			t.Fatalf("grounded reply should pass untouched, got %q", got)
		}
		if len(violations) != 0 || len(warnings) != 0 {
			t.Fatalf("expected no violations, got %+v", violations)
		}
	})

	t.Run("ungrounded claim naming unread file is rewritten and warns", func(t *testing.T) {
		g := NewGroundingTracker()
		draft := "I checked the code, the plugin lives in `internal/plugin/handler.go`."
		var warnings []GroundingViolation
		got, violations := g.Apply(draft, func(v GroundingViolation) { warnings = append(warnings, v) })
		if got == draft || !strings.Contains(got, "Could not read or verify") {
			t.Fatalf("expected ungrounded claim to be downgraded, got %q", got)
		}
		if len(violations) != 1 || len(warnings) != 1 {
			t.Fatalf("expected 1 violation/warning, got %+v", violations)
		}
		if warnings[0].MissingRef != "internal/plugin/handler.go" || warnings[0].Claim != draft {
			t.Fatalf("warning lacks context: %+v", warnings[0])
		}
	})

	t.Run("empty or failed read cannot satisfy the gate", func(t *testing.T) {
		g := NewGroundingTracker()
		g.RecordContentRead("read_file", dyn.Map{"path": "internal/plugin/handler.go"}, dyn.Map{"content": ""}, true)
		g.RecordContentRead("github_get_content", dyn.Map{"owner": "acme", "repo": "app", "path": "docs/arch.md"}, dyn.Map{"error": "404 Not Found"}, false)

		draft := "The file contains the retry loop in `internal/plugin/handler.go`."
		got, violations := g.Apply(draft, nil)
		if len(violations) != 1 || !strings.Contains(got, "Could not read or verify") {
			t.Fatalf("empty/failed read should not satisfy gate: got=%q violations=%+v", got, violations)
		}
	})

	t.Run("correctly stated limitation passes untouched", func(t *testing.T) {
		g := NewGroundingTracker()
		draft := "I could not read `internal/plugin/handler.go` because the tool returned no content."
		got, violations := g.Apply(draft, nil)
		if got != draft || len(violations) != 0 {
			t.Fatalf("limitation statement should not be rewritten: got=%q violations=%+v", got, violations)
		}
	})

	t.Run("non-code integration reply passes untouched", func(t *testing.T) {
		g := NewGroundingTracker()
		draft := "I checked your calendar and you are free at 3pm."
		got, violations := g.Apply(draft, nil)
		if got != draft || len(violations) != 0 {
			t.Fatalf("calendar reply should not be rewritten: got=%q violations=%+v", got, violations)
		}
	})

	t.Run("bulk read_files registers paths for grounding", func(t *testing.T) {
		g := NewGroundingTracker()
		g.RecordContentRead("read_files", dyn.Map{}, dyn.Map{
			"results": []any{
				dyn.Map{"path": "cmd/app/main.go", "content": "package main\nfunc main() {}"},
				dyn.Map{"path": "empty.go", "content": ""},
			},
		}, true)
		draft := "I reviewed `main.go` and verified the entry point."
		got, violations := g.Apply(draft, nil)
		if got != draft || len(violations) != 0 {
			t.Fatalf("bulk read_files should satisfy grounding for main.go: got=%q violations=%+v", got, violations)
		}
		emptyDraft := "I reviewed `empty.go` and it defines a server."
		if _, v := g.Apply(emptyDraft, nil); len(v) != 1 {
			t.Fatalf("empty entry in read_files should not satisfy grounding, got %+v", v)
		}
	})
}

func TestGroundingGateInAgentLoop(t *testing.T) {
	readEmpty := call("read_file", dyn.Map{"path": "internal/secret/config.go"})
	r := newRig(t, []turn{
		readEmpty,
		say("I inspected `internal/secret/config.go` and the implementation uses Redis."),
	}, map[string]func(dyn.Map) any{
		"read_file": fixedResult(dyn.Map{"content": ""}),
	})

	res := r.run(t)
	if res.Type != "answer" {
		t.Fatalf("expected answer, got %+v", res)
	}
	if strings.Contains(res.Content, "uses Redis") || !strings.Contains(res.Content, "Could not read or verify internal/secret/config.go") {
		t.Fatalf("expected ungrounded claim to be rewritten in loop result, got %q", res.Content)
	}
}
