package agent

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// stubComputers is one computer whose background processes the test sets.
type stubComputers struct {
	mu     sync.Mutex
	state  string
	procs  map[string]map[string]any
	output map[string]string
	lists  int
}

func newStubComputers() *stubComputers {
	return &stubComputers{state: "on", procs: map[string]map[string]any{}, output: map[string]string{}}
}

func (c *stubComputers) Target(int64, string) string { return "cloud" }

func (c *stubComputers) State(int64, string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *stubComputers) Process(_ context.Context, _ int64, _ string, req map[string]any) (map[string]any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch req["action"] {
	case "list":
		c.lists++
		var items []any
		for _, p := range c.procs {
			items = append(items, p)
		}
		return map[string]any{"processes": items}, nil
	case "read":
		id, _ := req["id"].(string)
		out := c.output[id]
		c.output[id] = ""
		return map[string]any{"id": id, "output": out}, nil
	}
	return map[string]any{"error": "unexpected"}, nil
}

func (c *stubComputers) set(id string, p map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p == nil {
		delete(c.procs, id)
		return
	}
	c.procs[id] = p
}

func (c *stubComputers) listed() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lists
}

func jobStack(t *testing.T, turns ...llm.Event) (*stack, *stubComputers) {
	t.Helper()
	previous := jobPollInterval
	jobPollInterval = 10 * time.Millisecond
	t.Cleanup(func() { jobPollInterval = previous })
	st := newStack(t, turns...)
	computers := newStubComputers()
	st.engine.deps.Computers = computers
	return st, computers
}

func (s *stack) insertJob(t *testing.T, id, runID, processID, command string) {
	t.Helper()
	if _, err := s.db.W.Exec(`INSERT INTO background_jobs (id, user_id, agent_id, run_id, device_target, process_id, command) VALUES (?, 1, 'main-agent', ?, 'cloud', ?, ?)`,
		id, runID, processID, command); err != nil {
		t.Fatal(err)
	}
}

func (s *stack) modelSaw(text string) int {
	s.provider.mu.Lock()
	defer s.provider.mu.Unlock()
	n := 0
	for _, call := range s.provider.seen {
		for _, m := range call {
			if strings.Contains(llm.ContentText(m.Content), text) {
				n++
				break
			}
		}
	}
	return n
}

// A job that ends while the run that started it still works reaches that run
// once, as a note it reads at its next turn.
func TestFinishedJobReachesItsLiveRunOnce(t *testing.T) {
	st, computers := jobStack(t, llm.Event{Content: "Training started."}, llm.Event{Content: "Training finished with loss 0.1."})
	st.provider.block = make(chan struct{})
	done := make(chan Result, 1)
	go func() {
		result, _ := st.engine.Run(context.Background(), 1, "Train the model", Options{RunID: "run-train"})
		done <- result
	}()
	waitFor(t, "run never started", func() bool {
		r, ok := st.engine.RunInfo("run-train")
		return ok && r.Status() == "running"
	})
	r, _ := st.engine.RunInfo("run-train")
	computers.set("p1", map[string]any{"id": "p1", "command": "make train", "status": "running"})
	st.engine.RecordBackgroundJob(context.Background(), "run-train", "", "p1", "make train")
	if got := st.scalar(t, `SELECT run_id || ' ' || device_target || ' ' || status FROM background_jobs`); got != "run-train cloud running" {
		t.Fatalf("job = %q", got)
	}
	if !st.engine.KeepsComputerAwake(1, "cloud") || st.engine.KeepsComputerAwake(2, "cloud") {
		t.Fatal("a running job must keep its own computer, and only that, awake")
	}
	lists := computers.listed()
	waitFor(t, "the watcher never looked", func() bool { return computers.listed() > lists+1 })
	computers.output["p1"] = "epoch 3 loss 0.1"
	computers.set("p1", map[string]any{"id": "p1", "command": "make train", "status": "exited", "exitCode": float64(0), "runningMs": float64(90000)})
	waitFor(t, "the job was never reported", func() bool {
		return st.scalar(t, `SELECT COALESCE(reported_at, '') FROM background_jobs`) != ""
	})
	close(st.provider.block)
	if result := <-done; result.Status != "completed" {
		t.Fatalf("result = %+v", result)
	}
	if r.Trust().DescribeTaint() != "background_job trigger" {
		t.Fatalf("what the command printed left the run tainted by %q", r.Trust().DescribeTaint())
	}
	if n := st.modelSaw("[Background command ended]"); n != 1 {
		t.Fatalf("the note reached the model %d times", n)
	}
	if st.modelSaw("epoch 3 loss 0.1") != 1 || st.modelSaw("It exited with code 0 after 1m30s.") != 1 {
		t.Fatal("the note lacks the outcome or the output")
	}
	if got := st.scalar(t, `SELECT status || ' ' || exit_code FROM background_jobs`); got != "exited 0" {
		t.Fatalf("job = %q", got)
	}
	if st.engine.KeepsComputerAwake(1, "cloud") {
		t.Fatal("a finished job keeps the computer awake")
	}
	if n := st.scalar(t, `SELECT COUNT(*) FROM agent_runs`); n != "1" {
		t.Fatalf("%s runs, want only the one that started the job", n)
	}
}

// When the run that started a job is over, the job's end starts a new run.
func TestFinishedJobStartsARunOnceItsRunEnded(t *testing.T) {
	st, computers := jobStack(t, llm.Event{Content: "The crawl is done; 120 pages saved."})
	st.insertJob(t, "job-1", "run-gone", "p2", "python crawl.py")
	computers.output["p2"] = "saved 120 pages"
	computers.set("p2", map[string]any{"id": "p2", "command": "python crawl.py", "status": "failed", "exitCode": float64(3)})
	st.engine.watchJobs()
	waitFor(t, "no run was started for the job", func() bool { return st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE status = 'completed'`) == "1" })
	if got := st.scalar(t, `SELECT trigger_type FROM agent_runs`); got != "background_job" {
		t.Fatalf("trigger = %q", got)
	}
	if st.modelSaw("It exited with code 3") != 1 || st.modelSaw("saved 120 pages") != 1 || st.modelSaw("Your earlier turn has ended") != 1 {
		t.Fatal("the new run was not told how the job ended")
	}
	time.Sleep(50 * time.Millisecond)
	if n := st.scalar(t, `SELECT COUNT(*) FROM agent_runs`); n != "1" {
		t.Fatalf("the job was reported in %s runs", n)
	}
}

// A job the agent stopped itself ends quietly.
func TestStoppedJobIsNotReported(t *testing.T) {
	st, computers := jobStack(t)
	st.insertJob(t, "job-1", "run-gone", "p1", "npm run dev")
	ended := make(chan EndedJob, 1)
	st.engine.deps.JobEnded = func(job EndedJob) { ended <- job }
	computers.set("p1", map[string]any{"id": "p1", "command": "npm run dev", "status": "stopped", "signal": "SIGTERM", "runningMs": 90000})
	st.engine.watchJobs()
	waitFor(t, "the job was never settled", func() bool {
		return st.scalar(t, `SELECT status FROM background_jobs`) == "stopped"
	})
	time.Sleep(50 * time.Millisecond)
	if n := st.scalar(t, `SELECT COUNT(*) FROM agent_runs`); n != "0" {
		t.Fatalf("a stopped job started %s runs", n)
	}
	if st.scalar(t, `SELECT COALESCE(reported_at, '') FROM background_jobs`) == "" {
		t.Fatal("a stopped job is still owed a report")
	}
	if got, want := <-ended, (EndedJob{UserID: 1, AgentID: "main-agent", RunID: "run-gone", Computer: "cloud", Took: 90 * time.Second}); got != want {
		t.Fatalf("ended: %+v", got)
	}
}

// A process the computer no longer knows, or a computer that went off, means
// the job was cut off; the agent hears that, also after a restart.
func TestVanishedJobIsReportedAsCutOff(t *testing.T) {
	st, computers := jobStack(t, llm.Event{Content: "The build was cut off."}, llm.Event{Content: "The import was cut off."})
	st.insertJob(t, "job-1", "run-gone", "p1", "make build")
	computers.set("p1", map[string]any{"id": "p1", "command": "something else", "status": "running"})
	st.engine.watchJobs()
	waitFor(t, "the vanished job was never reported", func() bool {
		return st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE status = 'completed'`) == "1"
	})
	if got := st.scalar(t, `SELECT status FROM background_jobs WHERE id = 'job-1'`); got != "lost" {
		t.Fatalf("status = %q", got)
	}
	if st.modelSaw("It was cut off and did not finish") != 1 {
		t.Fatal("the agent was not told the job was cut off")
	}

	// The server restarted and the computer is off.
	computers.mu.Lock()
	computers.state = "off"
	computers.mu.Unlock()
	st.insertJob(t, "job-2", "run-gone", "p2", "python import.py")
	st.engine.ResumeBackgroundJobs(context.Background())
	waitFor(t, "the job a restart cut off was never reported", func() bool {
		return st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE status = 'completed'`) == "2"
	})
	if got := st.scalar(t, `SELECT status FROM background_jobs WHERE id = 'job-2'`); got != "lost" {
		t.Fatalf("status = %q", got)
	}
	if st.modelSaw("python import.py") != 1 {
		t.Fatal("the restart's lost job was not reported")
	}
}
