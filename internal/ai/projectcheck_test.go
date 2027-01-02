package ai

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
)

// changedRepo is a workspace with one repository that declares a check. Every
// write_file changes it.
type changedRepo struct{ unchecked bool }

func (c *changedRepo) Begin(_ context.Context, _ *Session, call Call, _ tools.Meta) any {
	return call.Name
}
func (c *changedRepo) Record(_ context.Context, _ *Session, started any) {
	c.unchecked = c.unchecked || started == "write_file"
}
func (*changedRepo) NoteUncovered(Call, tools.Meta) {}
func (c *changedRepo) Unchecked(context.Context) []string {
	if c.unchecked {
		return []string{"/home/neo/workspace/app"}
	}
	return nil
}
func (c *changedRepo) Checked(string) { c.unchecked = false }

// checkResults answers run_tests with one result after the other.
func checkResults(results ...dyn.Map) map[string]func(dyn.Map) any {
	return map[string]func(dyn.Map) any{"run_tests": func(dyn.Map) any {
		next := results[0]
		if len(results) > 1 {
			results = results[1:]
		}
		return next
	}}
}

var (
	checkPassed = dyn.Map{"status": "unknown", "exitCode": 0}
	checkBroken = dyn.Map{"status": "failed", "exitCode": 1, "output_tail": "gofmt needed: a.go"}
)

func edit(content string) turn {
	return call("write_file", dyn.Map{"path": "app/a.go", "content": content})
}

func count(names []string, name string) int {
	n := 0
	for _, other := range names {
		if other == name {
			n++
		}
	}
	return n
}

func checkNotes(s *Session) []string {
	var out []string
	for _, m := range s.Messages {
		if text := dyn.Str(m.Content); m.Role == "system" && strings.HasPrefix(text, "[Project check failed]") {
			out = append(out, text)
		}
	}
	return out
}

func TestARunThatChangedARepositoryRunsItsCheck(t *testing.T) {
	save := scriptedCall{"memory_save", dyn.Map{"content": "x"}}
	for _, tc := range []struct {
		name    string
		script  []turn
		results map[string]func(dyn.Map) any
		answer  string
		checks  int
		notes   int
	}{
		{"nothing changed", []turn{say("Hi.")}, checkResults(checkBroken), "Hi.", 0, 0},
		{"it passes", []turn{edit("1"), say("Done.")}, checkResults(checkPassed), "Done.", 1, 0},
		{"it fails, is fixed and passes", []turn{edit("1"), say("Done."), edit("2"), say("Fixed.")}, checkResults(checkBroken, checkPassed), "Fixed.", 2, 1},
		{"it cannot be fixed", []turn{edit("1"), say("Done."), say("The check fails.")}, checkResults(checkBroken), "The check fails.", 1, 1},
		{"it keeps failing after each change", []turn{edit("1"), say("Done."), edit("2"), say("Done now."), say("Still failing.")}, checkResults(checkBroken), "Still failing.", 2, 2},
		{"the model just ran it itself", []turn{edit("1"), call("run_tests", dyn.Map{"command": "./.neoagent/check", "cwd": "/home/neo/workspace/app"}), say("Done."), say("It fails."), say("The check fails.")},
			checkResults(checkBroken), "The check fails.", 2, 1},
		{"the reply came with the last action", []turn{edit("1"), withReply("Saved.", save), say("The check fails.")}, checkResults(checkBroken), "The check fails.", 1, 1},
		{"a question is not the end", []turn{edit("1"), call("ask_user", dyn.Map{"question": "Which one?"})},
			map[string]func(dyn.Map) any{"ask_user": fixedResult(dyn.Map{"success": true, "content": "Which one?"}), "run_tests": fixedResult(checkBroken)}, "Which one?", 0, 0},
		{"it could not run", []turn{edit("1"), say("Done."), say("Not checked.")}, checkResults(dyn.Map{"error": "No computer."}), "Not checked.", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.script, tc.results)
			r.session.Env.Checkpoints = &changedRepo{}
			got := r.run(t)
			if got.Type != "answer" || got.Content != tc.answer {
				t.Fatalf("%+v", got)
			}
			if n := count(r.backend.names(), "run_tests"); n != tc.checks {
				t.Errorf("the check ran %d times, want %d", n, tc.checks)
			}
			notes := checkNotes(r.session)
			if len(notes) != tc.notes {
				t.Fatalf("%d notes, want %d: %q", len(notes), tc.notes, notes)
			}
			if tc.name == "it cannot be fixed" && (!strings.Contains(notes[0], "/home/neo/workspace/app") || !strings.Contains(notes[0], "gofmt needed: a.go")) {
				t.Errorf("the note leaves out what failed: %s", notes[0])
			}
		})
	}
}

func TestTheCheckRunsLikeAnyOtherCommand(t *testing.T) {
	r := newRig(t, []turn{edit("1"), say("Done."), say("The check was refused.")}, checkResults(checkPassed))
	r.session.Env.Checkpoints = &changedRepo{}
	r.session.Env.Gate = refusingGate{tool: "run_tests", reason: "The owner said no."}
	if got := r.run(t); got.Content != "The check was refused." {
		t.Fatalf("%+v", got)
	}
	if slices.Contains(r.backend.names(), "run_tests") {
		t.Error("a refused check ran")
	}
	if notes := checkNotes(r.session); len(notes) != 1 || !strings.Contains(notes[0], "The owner said no.") {
		t.Errorf("notes %q", notes)
	}
}

type refusingGate struct{ tool, reason string }

func (g refusingGate) BeforeToolCall(_ context.Context, _ *Session, call Call, _ tools.Meta) (bool, string) {
	return call.Name == g.tool, g.reason
}
func (refusingGate) WorkspaceBusy(*Session) bool { return false }

// A pause or a stop cuts the check off; the repository is still unchecked then.
func TestAnInterruptedCheckIsStillOwed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := newRig(t, nil, map[string]func(dyn.Map) any{"run_tests": func(dyn.Map) any {
		cancel()
		return dyn.Map{"error": "killed", "killed": true}
	}})
	repo := &changedRepo{unchecked: true}
	r.session.Env.Checkpoints = repo
	if r.session.finished(ctx) || !repo.unchecked || len(checkNotes(r.session)) != 0 {
		t.Errorf("unchecked %v, notes %q", repo.unchecked, checkNotes(r.session))
	}
}

func TestAMessageThatArrivesDuringTheCheckIsRead(t *testing.T) {
	r := newRig(t, nil, nil)
	r.session.Env.Checkpoints = &changedRepo{unchecked: true}
	r.backend.results = map[string]func(dyn.Map) any{"run_tests": func(dyn.Map) any {
		if r.controls.intakeClosed {
			t.Error("the run no longer listens while the check runs")
		}
		r.controls.pendingSteering = true
		return checkPassed
	}}
	if r.session.finished(context.Background()) {
		t.Error("the run would end with a message unread")
	}
}
