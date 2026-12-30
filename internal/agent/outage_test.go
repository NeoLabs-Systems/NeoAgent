package agent

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func overloaded() error { return &llm.Error{Provider: "fake", Status: 503, Message: "busy"} }

// The only provider goes down mid-run and comes back: the run waits and goes on
// with the turn it was at, keeping the work it had done.
func TestRunWaitsOutAnOutageAndKeepsItsWork(t *testing.T) {
	st := newStack(t)
	st.engine.deps.Failures.Cooldowns.Recovery = 50 * time.Millisecond
	calls := 0
	st.provider.respond = func(context.Context, []llm.Message) (llm.Event, error) {
		calls++
		switch {
		case calls == 1:
			return llm.Event{ToolCalls: []llm.ToolCall{toolCall("c1", "memory_recall", map[string]any{"query": "x"})}}, nil
		case calls <= 5: // more than one round of retries
			return llm.Event{}, overloaded()
		}
		return llm.Event{Content: "Done."}, nil
	}
	res, err := st.engine.Run(context.Background(), 1, "Look it up", Options{})
	if err != nil || res.Status != "completed" || res.Content != "Done." {
		t.Fatalf("result %+v, err %v", res, err)
	}
	if len(st.backend.calls) != 1 {
		t.Fatalf("tool calls %v, want the finished one kept", st.backend.calls)
	}
}

// A message that arrives while the provider rests is answered once it is back.
func TestMessageDuringAnOutageIsAnswered(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Here."})
	st.engine.deps.Failures.Cooldowns.Recovery = 50 * time.Millisecond
	st.engine.deps.Failures.RecordFailure(context.Background(), 1, "main-agent", "fake::model-1", overloaded())
	res, err := st.engine.Run(context.Background(), 1, "Anyone there?", Options{})
	if err != nil || res.Content != "Here." {
		t.Fatalf("result %+v, err %v", res, err)
	}
}

// Pausing while the first wait is on pauses the run instead of failing it.
func TestPauseDuringAnOutage(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Here."})
	st.engine.deps.Failures.Cooldowns.Recovery = time.Second
	st.engine.deps.Failures.RecordFailure(context.Background(), 1, "main-agent", "fake::model-1", overloaded())
	done := make(chan Result, 1)
	go func() {
		result, err := st.engine.Run(context.Background(), 1, "Anyone there?", Options{RunID: "run-wait"})
		if err != nil {
			t.Errorf("run failed: %v", err)
		}
		done <- result
	}()
	reached := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("never " + what)
			}
		}
	}
	reached("paused", func() bool { return st.engine.PauseRun("run-wait", 1, "hold on") })
	reached("stopped at a boundary", func() bool { return st.scalar(t, `SELECT status FROM agent_runs WHERE id = 'run-wait'`) == "paused" })
	reached("resumed", func() bool { return st.engine.ResumeRun("run-wait", 1) })
	select {
	case result := <-done:
		if result.Status != "completed" || result.Content != "Here." {
			t.Fatalf("result %+v", result)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not finish after resume")
	}
}

// A provider can be back just between finding no model and asking when there
// will be one. The run goes on, wherever in that sequence the rest ends.
func TestRestEndingDuringSelectionDoesNotFailTheRun(t *testing.T) {
	for looks := int64(0); looks <= 6; looks++ {
		st := newStack(t)
		failures := st.engine.deps.Failures
		failures.Cooldowns.Recovery = 20 * time.Millisecond
		start := time.Now()
		failures.Now = func() time.Time { return start }
		failures.RecordFailure(context.Background(), 1, "main-agent", "fake::model-1", overloaded())
		var seen atomic.Int64
		failures.Now = func() time.Time { // the rest is over after this many looks at the clock
			if seen.Add(1) <= looks {
				return start
			}
			return start.Add(time.Minute)
		}
		selected, err := st.engine.selectWhenReady(context.Background(), &Run{ID: "run-1", UserID: 1, AgentID: "main-agent"}, start)
		if err != nil || selected.SelectionID != "fake::model-1" {
			t.Errorf("back after %d looks: selected %q, err %v", looks, selected.SelectionID, err)
		}
	}
}

// Waiting helps neither with a rejected key nor with an outage that outlasts
// the limit.
func TestRunFailsAtOnceWhenWaitingIsNoUse(t *testing.T) {
	for name, tc := range map[string]struct {
		recovery time.Duration
		err      error
	}{
		"rejected key": {time.Millisecond, &llm.Error{Provider: "fake", Status: 401, Message: "bad key"}},
		"long outage":  {time.Hour, overloaded()},
	} {
		t.Run(name, func(t *testing.T) {
			st := newStack(t)
			st.engine.deps.Failures.Cooldowns.Recovery = tc.recovery
			st.provider.respond = func(context.Context, []llm.Message) (llm.Event, error) { return llm.Event{}, tc.err }
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if _, err := st.engine.Run(ctx, 1, "Hi", Options{}); !errors.Is(err, tc.err) {
				t.Fatalf("err %v, want %v", err, tc.err)
			}
		})
	}
}

// Background work that finds the provider down leaves it to the runs, and what
// it spends is on its run's bill even after that run has ended.
func TestBackgroundInferenceLeavesTheProviderAndIsMetered(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Hello."}, llm.Event{Content: `{"decision":"ignore"}`, Usage: &llm.Usage{InputTokens: 7, OutputTokens: 3}})
	res, err := st.engine.Run(context.Background(), 1, "Hi", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.engine.InferStructured(context.Background(), StructuredRequest{UserID: 1, AgentID: "main-agent", Prompt: "Review", RunID: res.RunID, Phase: "skill_learning", Background: true}); err != nil {
		t.Fatal(err)
	}
	if got := st.scalar(t, `SELECT total_tokens FROM agent_model_usage WHERE run_id = ? AND phase = 'skill_learning'`, res.RunID); got != "10" {
		t.Fatalf("recorded %q tokens, want 10", got)
	}

	st.engine.deps.Models = fakeModels{failingChat{st.provider}}
	for _, background := range []bool{true, false} {
		_, err := st.engine.InferStructured(context.Background(), StructuredRequest{UserID: 1, AgentID: "main-agent", Prompt: "Review", Background: background})
		if _, resting := st.engine.deps.Failures.RecoversAt(context.Background(), 1, "main-agent"); err == nil || resting == background {
			t.Fatalf("background %v: err %v, provider resting %v", background, err, resting)
		}
	}
}

type failingChat struct{ *scriptedProvider }

func (failingChat) Chat(context.Context, []llm.Message, []llm.Tool, llm.Options) (*llm.Result, error) {
	return nil, overloaded()
}
