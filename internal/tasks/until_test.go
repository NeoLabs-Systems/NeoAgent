package tasks

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// A routine is told on every run what ends it; an update can change that or
// clear it without touching the rest.
func TestRoutineIsToldWhatEndsIt(t *testing.T) {
	eng := &scriptedEngine{}
	rt, db, _ := newTestRuntime(t, eng)
	eng.db = db
	ctx := context.Background()
	created, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().Set("name", "Watch").Set("triggerType", "manual").
		Set("until", "Marta is back").Set("taskConfig", jsv.NewObject().Set("prompt", "Watch the feed")))
	if err != nil {
		t.Fatal(err)
	}
	id := int64(jsv.Number(created.Val("id")))
	run := func() string {
		if _, err := rt.RunTaskNow(ctx, id, 1); err != nil {
			t.Fatal(err)
		}
		rt.Wait()
		return eng.prompts[len(eng.prompts)-1]
	}
	if prompt := run(); !strings.Contains(prompt, "runs until: Marta is back") {
		t.Fatalf("prompt:\n%s", prompt)
	}
	for _, step := range []struct {
		updates *jsv.Object
		told    bool
	}{
		{jsv.NewObject().Set("name", "Watch the feed"), true},
		{jsv.NewObject().Set("until", ""), false},
	} {
		if _, err := rt.UpdateTask(ctx, id, 1, step.updates); err != nil {
			t.Fatal(err)
		}
		if prompt := run(); strings.Contains(prompt, "runs until:") != step.told || !strings.Contains(prompt, "Watch the feed") {
			t.Fatalf("told %v expected, prompt:\n%s", step.told, prompt)
		}
	}
}
