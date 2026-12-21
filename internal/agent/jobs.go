package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
)

// Background jobs are commands a run left running on the user's computer with
// execute_command's background option: a long build, a training run, a crawl.
// The engine watches them while any runs, so the agent need not poll: when
// one ends by itself, the run that started it hears how it ended, or, once
// that run is over, a new run where it answered its user. A job the agent
// stopped itself ends quietly; one whose computer went away is reported as cut
// off. The rows outlive a restart, which settles and reports what it cut off.

// jobPollInterval is how often running jobs are checked on.
var jobPollInterval = 15 * time.Second

// jobOutputTail is how much of a finished job's output the agent is shown.
const jobOutputTail = 4000

const (
	jobLiveInstruction = "Use it in what you are doing now; there is no need to check on this process again."
	jobRunInstruction  = "Your earlier turn has ended. Carry on with the request this belongs to: tell the user what matters in your own words, or act on it, such as starting the command again if it was cut off and is still needed."
)

type jobWatch struct {
	mu sync.Mutex
	on bool
}

type backgroundJob struct {
	ID, AgentID, RunID, DeviceTarget, ProcessID, Command, Route, Status string
	UserID                                                              int64
	ExitCode                                                            sql.NullInt64
	StartedAt, FinishedAt                                               time.Time
}

// jobReport is what the agent hears about a job that ended.
type jobReport struct {
	Command, Outcome, Output string
}

func (rep jobReport) render(instruction string) string {
	return prompts.Render("runtime/background_job.md", map[string]string{"command": rep.Command, "outcome": rep.Outcome, "output": rep.Output, "instruction": instruction})
}

// answersAgain: a run on these surfaces can be followed by another that
// reaches the same person.
func answersAgain(o Options) bool {
	source := o.TriggerSource
	if source == "" {
		source = "web"
	}
	return resumableSources[source] && o.TriggerType != "agent_delegation" && o.Audience != "public" && o.Public == nil
}

// RecordBackgroundJob starts watching a process a run started in the
// background. A sub-agent's job belongs to the run that spawned it.
func (e *Engine) RecordBackgroundJob(ctx context.Context, runID, deviceTarget, processID, command string) {
	r, ok := e.RunInfo(runID)
	if !ok || e.deps.Computers == nil || processID == "" {
		return
	}
	owner := r
	if r.SubagentDepth > 0 {
		if parent, ok := e.RunInfo(r.Options.ParentRunID); ok {
			owner = parent
		}
	}
	route := "{}"
	if answersAgain(owner.Options) {
		if raw, err := json.Marshal(routeOf(owner.Options)); err == nil {
			route = string(raw)
		}
	}
	target := e.deps.Computers.Target(r.UserID, deviceTarget)
	if _, err := e.deps.DB.W.ExecContext(context.WithoutCancel(ctx), `INSERT INTO background_jobs (id, user_id, agent_id, run_id, device_target, process_id, command, route_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, uuid.NewString(), r.UserID, nullString(owner.AgentID), owner.ID, target, processID, strings.TrimSpace(command), route); err != nil {
		e.log.Warn("Recording background job failed", "run", shortID(runID), "error", err)
		return
	}
	e.watchJobs()
}

// KeepsComputerAwake reports a job still running on the user's computer.
func (e *Engine) KeepsComputerAwake(userID int64, deviceTarget string) bool {
	var one int
	return e.deps.DB.R.QueryRow(`SELECT 1 FROM background_jobs WHERE user_id = ? AND device_target = ? AND status = 'running' LIMIT 1`, userID, deviceTarget).Scan(&one) == nil
}

// ResumeBackgroundJobs takes the watch up again after a restart: jobs whose
// process is gone are settled and reported, the others watched, and reports
// the restart left owed are made.
func (e *Engine) ResumeBackgroundJobs(ctx context.Context) {
	if e.deps.Computers == nil {
		return
	}
	_ = e.Background("background_jobs", false, func(ctx context.Context) error {
		e.pollJobs(ctx)
		for _, j := range e.jobsWhere(ctx, `status IN ('exited', 'failed', 'lost') AND reported_at IS NULL ORDER BY finished_at ASC`) {
			e.deliverJobReport(ctx, j, jobReport{Command: j.Command, Outcome: describeJobEnd(j, "", j.FinishedAt.Sub(j.StartedAt)),
				Output: "Its output was not kept."})
		}
		return nil
	})
	if e.runningJobs(ctx) > 0 {
		e.watchJobs()
	}
}

// watchJobs starts the watcher unless it runs; it stops by itself once no
// job is running.
func (e *Engine) watchJobs() {
	if e.deps.Computers == nil {
		return
	}
	e.jobs.mu.Lock()
	defer e.jobs.mu.Unlock()
	if e.jobs.on {
		return
	}
	if e.Background("background_jobs", false, e.jobLoop) == nil {
		e.jobs.on = true
	}
}

func (e *Engine) jobLoop(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(jobPollInterval):
		}
		e.pollJobs(ctx)
		e.jobs.mu.Lock()
		if e.runningJobs(ctx) == 0 {
			e.jobs.on = false
			e.jobs.mu.Unlock()
			return nil
		}
		e.jobs.mu.Unlock()
	}
}

func (e *Engine) runningJobs(ctx context.Context) int {
	var n int
	_ = e.deps.DB.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM background_jobs WHERE status = 'running'`).Scan(&n)
	return n
}

// pollJobs checks every running job, one process list per computer.
func (e *Engine) pollJobs(ctx context.Context) {
	type computer struct {
		userID int64
		target string
	}
	groups := map[computer][]*backgroundJob{}
	var order []computer
	for _, j := range e.jobsWhere(ctx, `status = 'running' ORDER BY started_at ASC`) {
		k := computer{j.UserID, j.DeviceTarget}
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], j)
	}
	for _, k := range order {
		if ctx.Err() != nil {
			return
		}
		e.checkJobs(ctx, k.userID, k.target, groups[k])
	}
}

func (e *Engine) checkJobs(ctx context.Context, userID int64, target string, jobs []*backgroundJob) {
	switch e.deps.Computers.State(userID, target) {
	case "away":
		// A device out of reach may still be running them; look again later.
		return
	case "off":
		for _, j := range jobs {
			e.endJob(ctx, j, "lost", nil, "", time.Since(j.StartedAt))
		}
		return
	}
	listed, err := e.deps.Computers.Process(ctx, userID, target, map[string]any{"action": "list"})
	if err != nil {
		if ctx.Err() == nil {
			e.log.Warn("Checking background jobs failed", "user", userID, "computer", target, "error", err)
		}
		return
	}
	processes := map[string]dyn.Map{}
	for _, item := range dyn.List(listed["processes"]) {
		if p := dyn.Obj(item); p != nil {
			processes[dyn.Text(p["id"])] = p
		}
	}
	for _, j := range jobs {
		p := processes[j.ProcessID]
		// The computer restarted when its list lacks the process, or holds
		// another under the same id.
		if p == nil || dyn.Text(p["command"]) != j.Command {
			e.endJob(ctx, j, "lost", nil, "", time.Since(j.StartedAt))
			continue
		}
		ran := time.Since(j.StartedAt)
		if ms, ok := dyn.Float(p["runningMs"]); ok {
			ran = time.Duration(ms) * time.Millisecond
		}
		var code *int
		if c, ok := dyn.Int(p["exitCode"]); ok {
			code = &c
		}
		switch status := dyn.Text(p["status"]); status {
		case "exited", "failed", "stopped":
			e.endJob(ctx, j, status, code, dyn.Text(p["signal"]), ran)
		}
	}
}

// endJob settles a job once and tells the agent how it ended, unless the
// agent stopped it itself.
func (e *Engine) endJob(ctx context.Context, j *backgroundJob, status string, code *int, signal string, ran time.Duration) {
	quiet := status == "stopped"
	query := `UPDATE background_jobs SET status = ?, exit_code = ?, finished_at = datetime('now')`
	if quiet {
		query += `, reported_at = datetime('now')`
	}
	exit := sql.NullInt64{}
	if code != nil {
		exit = sql.NullInt64{Int64: int64(*code), Valid: true}
	}
	res, err := e.deps.DB.W.ExecContext(ctx, query+` WHERE id = ? AND status = 'running'`, status, exit, j.ID)
	if err != nil {
		return
	}
	if n, _ := res.RowsAffected(); n != 1 || quiet {
		return
	}
	j.Status, j.ExitCode = status, exit
	rep := jobReport{Command: j.Command, Outcome: describeJobEnd(j, signal, ran)}
	if status != "lost" {
		rep.Output = e.jobOutput(ctx, j)
	}
	e.deliverJobReport(ctx, j, rep)
}

// jobOutput is the end of what the job printed that the agent has not read.
func (e *Engine) jobOutput(ctx context.Context, j *backgroundJob) string {
	read, err := e.deps.Computers.Process(ctx, j.UserID, j.DeviceTarget, map[string]any{"action": "read", "id": j.ProcessID})
	if err != nil || read == nil {
		return "Its output could not be read."
	}
	text := strings.TrimSpace(dyn.Text(read["output"]))
	if text == "" {
		return "It printed nothing you have not already read."
	}
	label := "Its output since you last read it:"
	if skipped, _ := dyn.Float(read["skippedBytes"]); skipped > 0 || len(text) > jobOutputTail {
		label = "The end of its output since you last read it:"
	}
	return label + "\n" + ai.FenceUntrusted("background_command_output", tail(text, jobOutputTail))
}

func describeJobEnd(j *backgroundJob, signal string, ran time.Duration) string {
	took := ran.Round(time.Second).String()
	switch {
	case j.Status == "lost":
		return fmt.Sprintf("It was cut off and did not finish: the computer it ran on was shut down or restarted. It was started %s ago.", took)
	case signal != "":
		return fmt.Sprintf("It was ended by signal %s after %s.", signal, took)
	case j.ExitCode.Valid:
		return fmt.Sprintf("It exited with code %d after %s.", j.ExitCode.Int64, took)
	}
	return fmt.Sprintf("It %s after %s.", j.Status, took)
}

// tail is the last n bytes of text, cut on a character boundary.
func tail(text string, n int) string {
	if len(text) <= n {
		return text
	}
	return strings.ToValidUTF8(text[len(text)-n:], "")
}

// deliverJobReport tells the run that started the job, or the run a restart
// resumed it as, while it is going; otherwise a new run on its route.
func (e *Engine) deliverJobReport(ctx context.Context, j *backgroundJob, rep jobReport) {
	runID := j.RunID
	if _, ok := e.RunInfo(runID); !ok {
		var next sql.NullString
		_ = e.deps.DB.R.QueryRowContext(ctx, `SELECT json_extract(metadata_json, '$.resumedAs') FROM agent_runs WHERE id = ?`, runID).Scan(&next)
		if next.String != "" {
			runID = next.String
		}
	}
	if r, ok := e.RunInfo(runID); ok && !r.Aborted() &&
		e.enqueueNote(runID, rep.render(jobLiveInstruction), "background_job", map[string]any{"backgroundJobId": j.ID, "backgroundJobReport": rep}) {
		e.execDB(ctx, `UPDATE background_jobs SET reported_at = datetime('now') WHERE id = ?`, j.ID)
		return
	}
	e.startJobReportRun(ctx, j, rep)
}

func (e *Engine) startJobReportRun(ctx context.Context, j *backgroundJob, rep jobReport) {
	if e.ShuttingDown() {
		return
	}
	res, err := e.deps.DB.W.ExecContext(ctx, `UPDATE background_jobs SET reported_at = datetime('now') WHERE id = ? AND reported_at IS NULL`, j.ID)
	if err != nil {
		return
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return
	}
	id := j.ID
	e.startRunOnRoute(ctx, reportRun{userID: j.UserID, route: j.Route, agentID: j.AgentID, triggerType: "background_job",
		title: "Background command ended: " + ai.ClampRunContext(j.Command, 60), message: rep.render(jobRunInstruction)}, func(err error) {
		e.log.Error("Reporting background job failed", "job", id, "error", err)
		e.execDB(context.Background(), `UPDATE background_jobs SET reported_at = NULL WHERE id = ?`, id)
	})
}

// onJobRunEnded reports, in a new run, what a run was told about its jobs but
// never read.
func (e *Engine) onJobRunEnded(r *Run) {
	ctx := context.Background()
	r.mu.Lock()
	unread := r.systemSteering
	r.mu.Unlock()
	for _, item := range unread {
		id, _ := item.metadata["backgroundJobId"].(string)
		rep, ok := item.metadata["backgroundJobReport"].(jobReport)
		if id == "" || !ok {
			continue
		}
		e.execDB(ctx, `UPDATE background_jobs SET reported_at = NULL WHERE id = ?`, id)
		if jobs := e.jobsWhere(ctx, `id = ?`, id); len(jobs) == 1 {
			e.startJobReportRun(ctx, jobs[0], rep)
		}
	}
}

func (e *Engine) jobsWhere(ctx context.Context, where string, args ...any) []*backgroundJob {
	rows, err := e.deps.DB.R.QueryContext(ctx, `SELECT id, user_id, agent_id, run_id, device_target, process_id, command, route_json, status, exit_code, started_at, finished_at
		FROM background_jobs WHERE `+where, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []*backgroundJob
	for rows.Next() {
		var j backgroundJob
		var agent, started, finished sql.NullString
		if rows.Scan(&j.ID, &j.UserID, &agent, &j.RunID, &j.DeviceTarget, &j.ProcessID, &j.Command, &j.Route, &j.Status, &j.ExitCode, &started, &finished) != nil {
			continue
		}
		j.AgentID = agent.String
		j.StartedAt, _ = time.Parse(time.DateTime, started.String)
		j.FinishedAt, _ = time.Parse(time.DateTime, finished.String)
		out = append(out, &j)
	}
	return out
}
