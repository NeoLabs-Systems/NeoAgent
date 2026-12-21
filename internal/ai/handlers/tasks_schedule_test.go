package handlers

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
)

type stubTasks struct {
	created []dyn.Map
}

func (s *stubTasks) Create(_ context.Context, _ int64, _ string, input dyn.Map) (any, error) {
	s.created = append(s.created, input)
	return dyn.Map{"id": 1, "name": input["name"]}, nil
}
func (s *stubTasks) List(context.Context, int64, string) ([]any, error)       { return nil, nil }
func (s *stubTasks) Update(context.Context, int64, any, dyn.Map) (any, error) { return nil, nil }
func (s *stubTasks) Delete(context.Context, int64, any) error                 { return nil }
func (s *stubTasks) ConfigHint(string, error) string                          { return "" }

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
		"name":           "Reminder",
		"trigger_type":   "schedule",
		"trigger_config": dyn.Map{"mode": "one_time", "runAt": "2026-12-18T09:00:00Z"},
		"prompt":         "Remind me",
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
		"name":           "Reminder",
		"trigger_type":   "schedule",
		"trigger_config": dyn.Map{"mode": "one_time", "runAt": "2026-12-22T09:00:00Z"},
		"prompt":         "Remind me",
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
		"name":           "Check in",
		"trigger_type":   "schedule",
		"trigger_config": dyn.Map{"mode": "one_time", "runAt": "2026-12-22T09:00:00Z"},
		"prompt":         "Check in",
		"check_in_here":  true,
	}, "s3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg := dyn.Str(asMap(res)["error"]); !strings.Contains(msg, "Omit check_in_here") {
		t.Fatalf("expected clear remedy in check_in_here error, got: %q", msg)
	}
}
