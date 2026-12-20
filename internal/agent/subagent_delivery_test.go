package agent

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// Two sub-agents run in parallel, one succeeds and one fails. The parent
// answers while both still run; its loop waits instead of ending, and each
// outcome reaches it once as a note, without any wait_subagent call.
func TestSubagentResultsReachTheParentWithoutPolling(t *testing.T) {
	st := newStack(t)
	release, spawned := make(chan struct{}), make(chan struct{})
	parentAnswered := make(chan struct{})
	var once sync.Once
	st.provider.respond = func(ctx context.Context, msgs []llm.Message) (llm.Event, error) {
		first := ""
		for _, m := range msgs {
			if m.Role == "user" {
				first = llm.ContentText(m.Content)
				break
			}
		}
		switch {
		case strings.Contains(first, "Goal: Read the logs"), strings.Contains(first, "Goal: Read the traces"):
			select {
			case <-release:
			case <-ctx.Done():
				return llm.Event{}, ctx.Err()
			}
			if strings.Contains(first, "traces") {
				return llm.Event{}, errors.New("traces are unreadable")
			}
			return llm.Event{Content: `{"status":"completed","findings":["disk full at 02:00"],"evidence":[],"artifacts":[],"confidence":"high","remaining_blockers":[]}`}, nil
		}
		// The parent's first call waits until both sub-agents exist.
		select {
		case <-spawned:
		case <-ctx.Done():
			return llm.Event{}, ctx.Err()
		}
		notes := 0
		for _, m := range msgs {
			if m.Role == "system" && strings.Contains(llm.ContentText(m.Content), "[Sub-agent finished]") {
				notes++
			}
		}
		once.Do(func() { close(parentAnswered) })
		return llm.Event{Content: "Answer after " + string(rune('0'+notes)) + " reports"}, nil
	}

	var result Result
	var runErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		result, runErr = st.engine.Run(context.Background(), 1, "Find out why the job failed", Options{RunID: "run-parent"})
	}()
	waitFor(t, "parent never started", func() bool {
		r, ok := st.engine.RunInfo("run-parent")
		return ok && r.Status() == "running"
	})
	for _, task := range []string{"Read the logs", "Read the traces"} {
		if child, err := st.engine.SpawnSubagent(context.Background(), 1, "run-parent", task, SubagentOptions{}); err != nil || child["handle"] == nil {
			t.Fatal(child, err)
		}
	}
	close(spawned)

	// The parent has answered, yet it keeps running for its sub-agents.
	select {
	case <-parentAnswered:
	case <-time.After(5 * time.Second):
		t.Fatal("parent never answered")
	}
	time.Sleep(50 * time.Millisecond)
	if r, ok := st.engine.RunInfo("run-parent"); !ok || r.Status() != "running" {
		t.Fatal("the parent ended while its sub-agents were running")
	}
	close(release)

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("parent never finished")
	}
	if runErr != nil {
		t.Fatal(runErr)
	}
	if result.Content != "Answer after 2 reports" {
		t.Fatalf("final answer = %q, want it written after both reports", result.Content)
	}
	last := st.provider.seen[len(st.provider.seen)-1]
	var completed, failed int
	for _, m := range last {
		if m.Role != "system" || !strings.Contains(llm.ContentText(m.Content), "[Sub-agent finished]") {
			continue
		}
		switch {
		case strings.Contains(llm.ContentText(m.Content), `"status":"completed"`) && strings.Contains(llm.ContentText(m.Content), "disk full"):
			completed++
		case strings.Contains(llm.ContentText(m.Content), `"status":"failed"`) && strings.Contains(llm.ContentText(m.Content), "traces are unreadable"):
			failed++
		default:
			t.Fatalf("unexpected report: %s", llm.ContentText(m.Content))
		}
	}
	if completed != 1 || failed != 1 {
		t.Fatalf("reports: %d completed, %d failed; want one of each", completed, failed)
	}
}

// A sub-agent its parent stopped is not reported back to it.
func TestCancelledSubagentIsNotReported(t *testing.T) {
	st := newStack(t)
	st.provider.block = make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = st.engine.Run(context.Background(), 1, "Plan", Options{RunID: "run-parent"})
	}()
	waitFor(t, "parent never started", func() bool {
		r, ok := st.engine.RunInfo("run-parent")
		return ok && r.Status() == "running"
	})
	spawned, err := st.engine.SpawnSubagent(context.Background(), 1, "run-parent", "Read the logs", SubagentOptions{})
	if err != nil {
		t.Fatal(err)
	}
	st.engine.CancelSubagent(spawned["handle"].(string), "run-parent")
	r, _ := st.engine.RunInfo("run-parent")
	r.mu.Lock()
	queued := len(r.systemSteering)
	r.mu.Unlock()
	if queued != 0 {
		t.Fatalf("%d notes queued for a sub-agent the parent stopped", queued)
	}
	st.engine.Abort("run-parent", 1, "")
	<-done
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal(what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A sub-agent works on the task its parent run was given, so the restrictions
// of whoever asked for that task reach it too.
func TestSubagentKeepsTheRestrictionsOfItsParentsTask(t *testing.T) {
	st := newStack(t)
	for _, q := range []string{
		`INSERT INTO agents (id, user_id, slug, display_name) VALUES ('helper', 1, 'helper', 'Helper')`,
		`INSERT INTO agent_runs (id, user_id, agent_id, title, trigger_type) VALUES ('run-requester', 1, 'main-agent', 'Ask', 'user')`,
		`INSERT INTO agent_runs (id, user_id, agent_id, title, trigger_type, parent_run_id) VALUES
			('run-task', 1, 'helper', 'Task', 'agent_delegation', 'run-requester'),
			('run-sub', 1, 'helper', 'Part', 'subagent', 'run-task'),
			('run-other-sub', 1, 'main-agent', 'Part', 'subagent', 'run-requester')`,
		`INSERT INTO agent_delegations (id, user_id, parent_agent_id, target_agent_id, parent_run_id, child_run_id, task, tool_restrictions_json)
			VALUES ('task-1', 1, 'main-agent', 'helper', 'run-requester', 'run-task', 'Task', '{"shell":"deny"}')`,
	} {
		if _, err := st.db.W.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ run, agent, want string }{
		{"run-task", "helper", "deny"},
		{"run-sub", "helper", "deny"},
		{"run-requester", "main-agent", ""},
		{"run-other-sub", "main-agent", ""},
	} {
		if got := RestrictionForRun(context.Background(), st.db, 1, tc.agent, tc.run, "shell"); got != tc.want {
			t.Errorf("%s: restriction = %q, want %q", tc.run, got, tc.want)
		}
	}
}
