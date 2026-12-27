package ai

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestScheduleToolCallsParallelAndOrderedCommit(t *testing.T) {
	calls := []int{1, 2, 3, 4}
	var running, maxRunning atomic.Int32
	var committed []int

	err := ScheduleToolCalls(context.Background(), calls,
		func(int) bool { return true },
		func(_ context.Context, n int) (int, error) {
			cur := running.Add(1)
			for {
				prev := maxRunning.Load()
				if cur <= prev || maxRunning.CompareAndSwap(prev, cur) {
					break
				}
			}
			// Reverse sleep so later calls finish earlier, verifying ordered commit.
			time.Sleep(time.Duration(5-n) * 10 * time.Millisecond)
			running.Add(-1)
			return n * 10, nil
		},
		func(res int, _ int) { committed = append(committed, res) },
		4,
	)
	if err != nil {
		t.Fatal(err)
	}
	if maxRunning.Load() < 2 {
		t.Fatalf("expected concurrent execution, maxRunning=%d", maxRunning.Load())
	}
	if want := []int{10, 20, 30, 40}; !slices.Equal(committed, want) {
		t.Fatalf("committed = %v, want %v", committed, want)
	}
}

func TestScheduleToolCallsCancelsSiblingsOnError(t *testing.T) {
	boom := errors.New("boom")
	started := make(chan struct{})
	var siblingCanceled atomic.Bool

	err := ScheduleToolCalls(context.Background(), []int{1, 2},
		func(int) bool { return true },
		func(ctx context.Context, n int) (int, error) {
			if n == 1 {
				<-started
				return 0, boom
			}
			close(started)
			select {
			case <-ctx.Done():
				siblingCanceled.Store(true)
				return 0, ctx.Err()
			case <-time.After(2 * time.Second):
				return 2, nil
			}
		},
		nil,
		2,
	)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
	if !siblingCanceled.Load() {
		t.Fatal("expected sibling worker context to be canceled after error")
	}
}

func TestScheduleToolCallsRecoversPanic(t *testing.T) {
	err := ScheduleToolCalls(context.Background(), []int{1, 2},
		func(int) bool { return true },
		func(_ context.Context, n int) (int, error) {
			if n == 2 {
				panic("unexpected crash")
			}
			return n, nil
		},
		nil,
		2,
	)
	if err == nil {
		t.Fatal("expected recovered panic error, got nil")
	}
}
