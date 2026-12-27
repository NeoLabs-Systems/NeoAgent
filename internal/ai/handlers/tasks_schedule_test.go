package handlers

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
)

type stubTasks struct {
	created []dyn.Map
	wakes   string
}

func (s *stubTasks) Create(_ context.Context, _ int64, _ string, input dyn.Map, wakes string) (any, error) {
	s.created, s.wakes = append(s.created, input), wakes
	return dyn.Map{"id": 1, "name": input["name"]}, nil
}
func (s *stubTasks) List(context.Context, int64, string) ([]any, error)       { return nil, nil }
func (s *stubTasks) Update(context.Context, int64, any, dyn.Map) (any, error) { return nil, nil }
func (s *stubTasks) Delete(context.Context, int64, any) error                 { return nil }
func (s *stubTasks) ConfigHint(error) string                                  { return "" }
func (s *stubTasks) Blocks(context.Context, int64, string, string) (any, error) {
	return dyn.Map{}, nil
}
func (s *stubTasks) Preview(_ context.Context, _ int64, _ string, _ any, task dyn.Map) (any, error) {
	return task, nil
}

func TestCreateTaskRejectsPastRunAtAndReturnsResolvedClock(t *testing.T) {
	origNow := tasksNow
	defer func() { tasksNow = origNow }()
	// Monday 2026-12-21 12:00:00 UTC
	tasksNow = func() time.Time { return time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC) }

	reg, err := tools.NewRegistry(noEnv{})
	if err != nil {
		t.Fatal(err)
	}
	st := &stubTasks{}
	b := New(Deps{Tools: reg, Tasks: st})
	run := &Run{UserID: 1, AgentID: "main"}

	// Past runAt is rejected with real weekday and date.
	res, err := b.ExecuteFor(context.Background(), run, "create_task", dyn.Map{
		"name":     "Reminder",
		"triggers": []any{dyn.Map{"type": "schedule", "config": dyn.Map{"mode": "one_time", "runAt": "2026-12-18T09:00:00Z"}}},
		"prompt":   "Remind me",
	}, "s1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	errStr := dyn.Str(asMap(res)["error"])
	if !strings.Contains(errStr, "in the past") || !strings.Contains(errStr, "Monday") {
		t.Fatalf("expected past-time error with real weekday, got: %q", errStr)
	}
	if len(st.created) != 0 {
		t.Fatalf("task should not have been created for past runAt")
	}

	// Future runAt succeeds and returns resolved scheduledFor + currentTime.
	res, err = b.ExecuteFor(context.Background(), run, "create_task", dyn.Map{
		"name":     "Reminder",
		"triggers": []any{dyn.Map{"type": "schedule", "config": dyn.Map{"mode": "one_time", "runAt": "2026-12-22T09:00:00Z"}}},
		"prompt":   "Remind me",
	}, "s2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m := asMap(res)
	if m["success"] != true {
		t.Fatalf("expected success, got %#v", res)
	}
	if !strings.Contains(dyn.Str(m["scheduledFor"]), "Tuesday") || !strings.Contains(dyn.Str(m["currentTime"]), "Monday") {
		t.Fatalf("expected resolved weekday in scheduledFor/currentTime, got %#v", m)
	}

	// check_in_here outside a private chat tells the agent to omit it and retry.
	res, err = b.ExecuteFor(context.Background(), run, "create_task", dyn.Map{
		"name":          "Check in",
		"triggers":      []any{dyn.Map{"type": "schedule", "config": dyn.Map{"mode": "one_time", "runAt": "2026-12-22T09:00:00Z"}}},
		"prompt":        "Check in",
		"check_in_here": true,
	}, "s3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg := dyn.Str(asMap(res)["error"]); !strings.Contains(msg, "Omit check_in_here") {
		t.Fatalf("expected clear remedy in check_in_here error, got: %q", msg)
	}
}

// wakeEngine is an engine that knows only what a run's work is.
type wakeEngine struct {
	Engine
	origin string
}

func (e wakeEngine) WakeOrigin(string) string { return e.origin }

func TestCreateTaskWakeHere(t *testing.T) {
	reg, err := tools.NewRegistry(noEnv{})
	if err != nil {
		t.Fatal(err)
	}
	create := func(origin string, extra dyn.Map) (*stubTasks, dyn.Map) {
		t.Helper()
		st := &stubTasks{}
		args := dyn.Map{"name": "Forum", "triggers": []any{dyn.Map{"type": "web_watch", "config": dyn.Map{"url": "https://forum.example"}}},
			"prompt": "Answer new posts", "wake_here": true}
		for k, v := range extra {
			args[k] = v
		}
		res, err := New(Deps{Tools: reg, Tasks: st, Engine: wakeEngine{origin: origin}}).
			ExecuteFor(context.Background(), &Run{UserID: 1, AgentID: "main", RunID: "r"}, "create_task", args, "s1")
		if err != nil {
			t.Fatal(err)
		}
		return st, asMap(res)
	}
	if st, res := create("origin", nil); len(st.created) != 1 || st.wakes != "origin" {
		t.Fatalf("created %v waking %q: %v", st.created, st.wakes, res)
	}
	if st, res := create("", nil); len(st.created) != 0 || !strings.Contains(dyn.Str(res["error"]), "Omit it") {
		t.Fatalf("a run without a chat may set wake_here: %v", res)
	}
	if st, res := create("origin", dyn.Map{"model": "gpt"}); len(st.created) != 0 || !strings.Contains(dyn.Str(res["error"]), "no run of its own") {
		t.Fatalf("a waking routine takes a model: %v", res)
	}
}

func TestTriggersMayBeSpelledLoosely(t *testing.T) {
	got := triggerList([]any{
		dyn.Map{"type": "schedule", "cron": "0 7 * * *"},
		dyn.Map{"type": "schedule", "config": "0 8 * * *", "id": 4.0},
		dyn.Map{"trigger_type": "web_watch", "url": "https://a.example"},
		dyn.Map{"type": "phone_alarm"},
	})
	want := `[{"config":{"cron":"0 7 * * *","cronExpression":"0 7 * * *","mode":"recurring"},"type":"schedule"},` +
		`{"config":{"cronExpression":"0 8 * * *","mode":"recurring"},"id":4,"type":"schedule"},` +
		`{"config":{"url":"https://a.example"},"type":"web_watch"},{"config":{},"type":"phone_alarm"}]`
	var decoded any
	raw, _ := json.Marshal(jsonSafe(t, got))
	_ = json.Unmarshal(raw, &decoded)
	if text, _ := json.Marshal(decoded); string(text) != want {
		t.Fatalf("got  %s\nwant %s", text, want)
	}
	if single := triggerList(dyn.Map{"type": "phone_alarm"}); len(single) != 1 {
		t.Fatalf("a trigger without its list: %v", single)
	}
}

func jsonSafe(t *testing.T, v any) any {
	t.Helper()
	parsed, ok := dyn.Parse(dyn.Stringify(v))
	if !ok {
		t.Fatalf("not JSON: %v", v)
	}
	return parsed
}
