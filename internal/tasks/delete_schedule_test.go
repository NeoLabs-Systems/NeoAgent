package tasks

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

func TestDeleteFailureKeepsRoutineScheduled(t *testing.T) {
	ctx := context.Background()
	rt, db, _ := newTestRuntime(t, &stubEngine{})
	defer rt.Stop()
	task, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().
		Set("name", "Weekly check").Set("triggerType", "schedule").
		Set("triggerConfig", jsv.NewObject().Set("cronExpression", "0 9 * * 1")).
		Set("prompt", "Check status").Set("enabled", true))
	if err != nil {
		t.Fatal(err)
	}
	id := int64(jsv.Number(task.Val("id")))
	mux := http.NewServeMux()
	rt.Routes(mux)
	deleteRoutine := func() int {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/tasks/%d", id), nil))
		return rec.Code
	}
	checkState := func(wantJobs int, wantStored bool) {
		t.Helper()
		row, err := rt.repo.get(ctx, id, 1)
		if err != nil || (row != nil && row.Enabled) != wantStored || (row != nil) != wantStored {
			t.Fatalf("stored state mismatch: row=%v, err=%v", row, err)
		}
		if got := rt.Status().ScheduledJobs; got != wantJobs {
			t.Fatalf("registered jobs = %d, want %d", got, wantJobs)
		}
	}
	checkState(1, true)
	if _, err := db.W.ExecContext(ctx, "CREATE TRIGGER reject_test_delete BEFORE DELETE ON scheduled_tasks BEGIN SELECT RAISE(ABORT, 'delete rejected'); END"); err != nil {
		t.Fatal(err)
	}
	if got := deleteRoutine(); got != http.StatusBadRequest {
		t.Fatalf("rejected delete returned %d", got)
	}
	checkState(1, true)
	if _, err := db.W.ExecContext(ctx, "DROP TRIGGER reject_test_delete"); err != nil {
		t.Fatal(err)
	}
	if got := deleteRoutine(); got != http.StatusOK {
		t.Fatalf("retry returned %d", got)
	}
	checkState(0, false)
}
