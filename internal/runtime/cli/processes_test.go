package cli

import (
	"context"
	"strings"
	"testing"
	"time"
)

func newTestProcesses(t *testing.T) *Processes {
	t.Helper()
	ps := NewProcesses(newTestExecutor(t))
	ps.StartWait = 300 * time.Millisecond
	t.Cleanup(func() { ps.exec.KillAll("test over") })
	return ps
}

func call(t *testing.T, ps *Processes, req map[string]any) map[string]any {
	t.Helper()
	out, err := ps.Handle(context.Background(), req)
	if err != nil {
		t.Fatalf("%v: %v", req, err)
	}
	return out
}

func waitStatus(t *testing.T, ps *Processes, id, want string) map[string]any {
	t.Helper()
	for i := 0; i < 100; i++ {
		for _, item := range call(t, ps, map[string]any{"action": "list"})["processes"].([]any) {
			p := item.(map[string]any)
			if p["id"] == id && p["status"] == want {
				return p
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s never became %s", id, want)
	return nil
}

func waitOutput(t *testing.T, ps *Processes, id, initial, want string) {
	t.Helper()
	got := initial
	for i := 0; i < 100 && !strings.Contains(got, want); i++ {
		time.Sleep(20 * time.Millisecond)
		got += call(t, ps, map[string]any{"action": "read", "id": id})["output"].(string)
	}
	if !strings.Contains(got, want) {
		t.Fatalf("%s output %q never contained %q", id, got, want)
	}
}

func TestBackgroundProcessRunsReadsAndTakesInput(t *testing.T) {
	ps := newTestProcesses(t)
	started := call(t, ps, map[string]any{"action": "start",
		"command": `echo ready; while read line; do echo "got $line"; done`})
	id := started["id"].(string)
	if started["status"] != "running" {
		t.Fatalf("start %v", started)
	}
	waitOutput(t, ps, id, started["output"].(string), "ready")
	if again := call(t, ps, map[string]any{"action": "read", "id": id}); again["output"] != "" {
		t.Fatalf("a second read repeats output: %q", again["output"])
	}
	replied := call(t, ps, map[string]any{"action": "input", "id": id, "input": "hello"})
	waitOutput(t, ps, id, replied["output"].(string), "got hello")
	killed := call(t, ps, map[string]any{"action": "kill", "id": id})
	if killed["status"] != "stopped" {
		t.Fatalf("kill %v", killed)
	}
}

func TestBackgroundProcessReportsItsExit(t *testing.T) {
	ps := newTestProcesses(t)
	// start usually sees a quick command finish, but a busy machine may still
	// report it running, so the exit is awaited rather than assumed.
	ok := call(t, ps, map[string]any{"action": "start", "command": "echo done"})
	if ok["status"] != "exited" {
		ok = waitStatus(t, ps, ok["id"].(string), "exited")
	}
	if ok["exitCode"] != 0 {
		t.Fatalf("quick exit %v", ok)
	}
	slow := call(t, ps, map[string]any{"action": "start", "command": "sleep 0.5; echo oops >&2; exit 3"})
	p := waitStatus(t, ps, slow["id"].(string), "failed")
	if p["exitCode"] != 3 {
		t.Fatalf("exit %v", p)
	}
	if out := call(t, ps, map[string]any{"action": "read", "id": slow["id"]})["output"]; !strings.Contains(out.(string), "oops") {
		t.Fatalf("stderr not kept: %q", out)
	}
	if _, err := ps.Handle(context.Background(), map[string]any{"action": "read", "id": "p99"}); err != ErrUnknownProcess {
		t.Fatalf("unknown id: %v", err)
	}
}

func TestBackgroundProcessKeepsOnlyRecentOutput(t *testing.T) {
	// 40 KiB of output: a read returns the newest 16 KiB and says what it skipped.
	ps := newTestProcesses(t)
	s := call(t, ps, map[string]any{"action": "start", "command": `sleep 0.4; head -c 40960 /dev/zero | tr '\0' 'x'; echo; echo END`})
	waitStatus(t, ps, s["id"].(string), "exited")
	got := call(t, ps, map[string]any{"action": "read", "id": s["id"]})
	if !strings.HasSuffix(strings.TrimSpace(got["output"].(string)), "END") || len(got["output"].(string)) > processReadLimit {
		t.Fatalf("read %d bytes", len(got["output"].(string)))
	}
	if skipped, _ := got["skippedBytes"].(int64); skipped == 0 {
		t.Fatalf("skipped bytes not reported: %v", got["skippedBytes"])
	}
}

func TestBackgroundProcessReadWaitsForOutput(t *testing.T) {
	ps := newTestProcesses(t)
	started := call(t, ps, map[string]any{"action": "start", "command": "sleep 0.8; echo later; sleep 5"})
	begun := time.Now()
	got := call(t, ps, map[string]any{"action": "read", "id": started["id"], "wait_ms": 5000.0})
	if !strings.Contains(got["output"].(string), "later") {
		t.Fatalf("read %v", got)
	}
	if waited := time.Since(begun); waited > 3*time.Second {
		t.Fatalf("waited %v after the output came", waited)
	}
}
