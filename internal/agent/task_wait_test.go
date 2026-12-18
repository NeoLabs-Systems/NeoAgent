package agent

import (
	"context"
	"testing"
	"time"
)

func TestStatusWaitersLeaveWhenTheirWaitEnds(t *testing.T) {
	var c taskChanges
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.wait(ctx, "canceled", time.Minute)
	c.wait(context.Background(), "timed-out", time.Millisecond)
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.waiters) != 0 {
		t.Fatalf("finished waits still registered: %d", len(c.waiters))
	}
}

func TestTaskStatusReturnsAnErrorWhenUnavailable(t *testing.T) {
	st := newStack(t)
	args := map[string]any{"action": "status", "task_id": "not-present"}
	result := st.engine.AgentTaskAction(context.Background(), 1, "main-agent", "run", args)
	if result["error"] == nil || result["task"] != nil {
		t.Fatalf("unavailable task reported as available: %v", result)
	}
}
