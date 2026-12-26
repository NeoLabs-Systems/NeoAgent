package skilllearning

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neoagent/internal/skills"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

type rig struct {
	*Service
	asked  []Request
	review map[string]any
}

const learnedSkill = "check-the-feed"

// newRig is a service with one learned skill.
func newRig(t *testing.T) *rig {
	t.Helper()
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "learning.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'neo', 'x')`); err != nil {
		t.Fatal(err)
	}
	r := &rig{Service: &Service{DB: db, Skills: skills.NewRunner(skills.RunnerConfig{DB: db, Dir: t.TempDir()})}}
	r.Infer = func(_ context.Context, req Request) (map[string]any, error) {
		r.asked = append(r.asked, req)
		if req.Phase == "skill_review" {
			return r.review, nil
		}
		return map[string]any{"approved": true, "skill": map[string]any{"name": learnedSkill, "description": "Check the feed", "trigger": "feed checks",
			"workflowKey": "feed", "steps": []any{"Open the corrected address"}, "verification": []any{"The feed answers"}}}, nil
	}
	meta := workspace.Obj{}.With("auto_created", true).With("source", "learned").With("learning", workspace.Obj{}.With("managed", true).With("workflowKey", "feed"))
	if saved, err := r.Skills.Create(ctx, 1, learnedSkill, "Check the feed", "Open the old address", meta); err != nil || !saved.Success {
		t.Fatalf("create: %+v, %v", saved, err)
	}
	return r
}

// observeRun has a finished run reviewed; opened is the skill it loaded.
func (r *rig) observeRun(t *testing.T, id, trigger, opened string) {
	t.Helper()
	if _, err := r.DB.W.Exec(`INSERT INTO agent_runs (id, user_id, title, status) VALUES (?, 1, 'x', 'completed')`, id); err != nil {
		t.Fatal(err)
	}
	inputs := []string{`{"url":"a"}`, `{"url":"b"}`, `{"url":"c"}`}
	names := []string{"http_request", "http_request", "http_request"}
	if opened != "" {
		names, inputs = append(names, "list_skills"), append(inputs, `{"name":"`+opened+`"}`)
	}
	for i := range names {
		if _, err := r.DB.W.Exec(`INSERT INTO agent_steps (id, run_id, step_index, type, status, tool_name, tool_input) VALUES (?, ?, ?, 'tool', 'completed', ?, ?)`,
			fmt.Sprintf("%s-%d", id, i), id, i, names[i], inputs[i]); err != nil {
			t.Fatal(err)
		}
	}
	run := CompletedRun{UserID: 1, RunID: id, TriggerType: trigger, Task: strings.Repeat("Check the feed. ", 60), FinalContent: "Done."}
	if trigger != "user" {
		run.TaskID = 7
	}
	if err := r.observe(context.Background(), run); err != nil {
		t.Fatal(err)
	}
}

func (r *rig) instructions() string {
	sk, _ := r.Skills.GetSkill(learnedSkill, 1)
	return sk.Instructions
}

// A routine is not reviewed for repeating itself; it may only correct a learned
// skill it followed.
func TestRoutineRunsOnlyCorrectSkillsTheyUsed(t *testing.T) {
	r := newRig(t)
	r.review = map[string]any{"decision": "update", "existingSkillName": learnedSkill, "workflowKey": "feed"}
	r.observeRun(t, "run-1", "schedule", "")
	r.observeRun(t, "run-2", "schedule", "some-other-skill")
	if len(r.asked) != 0 {
		t.Fatalf("a model was asked about routines without a learned skill: %+v", r.asked)
	}
	r.observeRun(t, "run-3", "schedule", learnedSkill)
	if !strings.Contains(r.instructions(), "corrected address") {
		t.Fatalf("the used skill was not corrected: %s", r.instructions())
	}
	for i, phase := range []string{"skill_review", "skill_synthesis"} {
		if r.asked[i].Phase != phase || r.asked[i].RunID != "run-3" {
			t.Fatalf("call %d cannot be metered: %+v", i, r.asked[i])
		}
	}

	r.asked, r.review = nil, map[string]any{"decision": "create", "workflowKey": "new", "title": "New", "summary": "New"}
	r.observeRun(t, "run-4", "schedule", learnedSkill)
	if len(r.asked) != 1 || len(r.Skills.GetAll(1)) != 1 {
		t.Fatalf("a routine taught a new skill: %+v", r.asked)
	}
}

// No run rewrites a learned skill it never opened, however the model names it.
func TestUnopenedSkillsAreLeftAlone(t *testing.T) {
	for name, review := range map[string]map[string]any{
		"update":        {"decision": "update", "existingSkillName": learnedSkill, "workflowKey": "feed"},
		"same workflow": {"decision": "create", "workflowKey": "feed", "title": "Feed", "summary": "Feed"},
		"same name":     {"decision": "create", "workflowKey": "other", "title": "Feed", "summary": "Feed"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			before := r.instructions()
			r.review = review
			r.observeRun(t, "run-1", "user", "")
			if len(r.asked) == 0 {
				t.Fatal("the run was not reviewed")
			}
			if got := r.instructions(); got != before || len(r.Skills.GetAll(1)) != 1 {
				t.Fatalf("skills changed: %s", got)
			}
		})
	}
}
