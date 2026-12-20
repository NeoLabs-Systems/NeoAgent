package tasks

import (
	"context"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neolabs-go/cron"
)

type checkInEngine func(context.Context, RunRequest) (RunResult, error)

func (f checkInEngine) RunTask(ctx context.Context, req RunRequest) (RunResult, error) {
	return f(ctx, req)
}

// checkInSender implements only the check-in path; no account or service is involved.
type checkInSender struct {
	Messaging
	sent []SendRequest
}

func (*checkInSender) IsRefusedSharedRecipient(int64, string, Target) bool { return false }
func (*checkInSender) ReachableSharedTarget(_ int64, _ string, target Target) Target {
	return target
}
func (*checkInSender) CheckInContext(context.Context, int64, string, Target) (ChatContext, error) {
	return ChatContext{}, nil
}
func (*checkInSender) FormatOutgoing(_ string, text string) string { return text }
func (s *checkInSender) Send(_ context.Context, req SendRequest) (any, error) {
	s.sent = append(s.sent, req)
	return nil, nil
}

func TestOneTimeCheckInExpiration(t *testing.T) {
	due := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	target := Target{Platform: "discord", To: "private-test-chat"}
	for _, tc := range []struct {
		name      string
		expiry    time.Duration
		null      bool
		start     time.Duration
		duration  time.Duration
		wantRuns  int
		wantSends int
	}{
		{name: "expiry omitted", wantRuns: 1, wantSends: 1},
		{name: "expiry null", null: true, wantRuns: 1, wantSends: 1},
		{name: "within explicit expiry", expiry: 10 * time.Minute, wantRuns: 1, wantSends: 1},
		{name: "expires before start", expiry: time.Minute, start: time.Minute},
		{name: "expires during run", expiry: time.Minute, duration: time.Minute, wantRuns: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			clock := cron.NewManualClock(due.Add(tc.start))
			sender := &checkInSender{}
			var runs int
			engine := checkInEngine(func(_ context.Context, req RunRequest) (RunResult, error) {
				runs++
				if !req.CheckInHere {
					t.Error("check-in flag not passed to engine")
				}
				clock.Advance(tc.duration)
				return RunResult{RunID: "test-run", Result: jsv.NewObject().Set("content", "Did you finish the test?")}, nil
			})
			rt, _, _ := newTestRuntime(t, engine)
			rt.cfg.Clock, rt.cfg.Messaging = clock, sender

			config := jsv.NewObject().Set("checkInHere", true).
				Set("notifyPlatform", target.Platform).Set("notifyTo", target.To)
			if tc.null {
				config.Set("checkInExpiresAt", nil)
			} else if tc.expiry > 0 {
				config.Set("checkInExpiresAt", jsv.ISO(due.Add(tc.expiry)))
			}
			task, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().
				Set("name", "Check-in").Set("triggerType", "schedule").
				Set("triggerConfig", jsv.NewObject().Set("mode", "one_time").Set("runAt", jsv.ISO(due))).
				Set("taskConfig", config).Set("prompt", "Ask about the test"))
			if err != nil {
				t.Fatal(err)
			}
			if err := rt.runDueOneTimeTasks(ctx); err != nil {
				t.Fatal(err)
			}
			rt.Wait()
			if runs != tc.wantRuns || len(sender.sent) != tc.wantSends {
				t.Fatalf("got %d engine runs and %d sends, want %d and %d", runs, len(sender.sent), tc.wantRuns, tc.wantSends)
			}
			if tc.wantSends == 1 && (sender.sent[0].Target != target || sender.sent[0].DeliveryScope == "") {
				t.Fatalf("incorrect check-in delivery: %+v", sender.sent[0])
			}
			id := int64(jsv.Number(task.Val("id")))
			if row, err := rt.repo.get(ctx, id, 1); err != nil || row != nil {
				t.Fatalf("one-time task should be retired: row present = %t, err = %v", row != nil, err)
			}
		})
	}
}
