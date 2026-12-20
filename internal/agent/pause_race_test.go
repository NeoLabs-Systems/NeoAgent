package agent

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// The run can reach its next boundary, and pause there, while the pause is
// still being requested.
func TestRunThatPausedDuringThePauseRequestCanBeResumed(t *testing.T) {
	st := newStack(t)
	e := st.engine
	// Other runs write all the time, so the request waits for its turn between
	// storing the pause and returning.
	busy, idle := context.WithCancel(context.Background())
	var others sync.WaitGroup
	for range 6 {
		others.Add(1)
		go func() {
			defer others.Done()
			for busy.Err() == nil {
				_, _ = st.db.W.ExecContext(busy, `UPDATE users SET username = username WHERE id = 1`)
			}
		}()
	}
	defer others.Wait()
	defer idle()
	for i := range 100 {
		id := fmt.Sprintf("run-%d", i)
		if _, err := st.db.W.Exec(`INSERT INTO agent_runs (id, user_id, agent_id, status) VALUES (?, 1, 'main-agent', 'running')`, id); err != nil {
			t.Fatal(err)
		}
		runCtx, cancel := context.WithCancelCause(context.Background())
		r := &Run{ID: id, UserID: 1, AgentID: "main-agent", status: "running", pauseAvailable: true, runCtx: runCtx, runCancel: cancel}
		e.mu.Lock()
		e.runs[id] = r
		e.mu.Unlock()
		done := make(chan string, 1)
		go func() {
			for e.pendingControl(runCtx, id) == nil && runCtx.Err() == nil {
			}
			done <- e.checkpoint(runCtx, r, "model", 1, 0)
		}()

		if !e.PauseRun(id, 1, "") {
			t.Fatal("pause refused")
		}
		waitFor(t, "the pause", func() bool {
			return st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE status = 'paused'`) == "1"
		})
		if !e.ResumeRun(id, 1) {
			t.Fatalf("pause %d: resume refused, the run is stored as paused and held as %q", i, r.Status())
		}
		select {
		case end := <-done:
			if end != "" || r.Status() != "running" {
				t.Fatalf("pause %d: run ended with %q, status %q", i, end, r.Status())
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the run never went on")
		}
		e.mu.Lock()
		delete(e.runs, id)
		e.mu.Unlock()
		cancel(nil)
	}
}
