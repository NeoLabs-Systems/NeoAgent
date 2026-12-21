package tasks

import (
	"context"
	"fmt"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// A scheduled occurrence that no model could run (none available, a provider
// down or out of quota) says nothing about the routine, so it is held instead
// of failed: the owner hears once that routines are waiting, and the
// occurrence runs late once a model answers again, unless the next one comes
// first. Any run of the routine that is not an outage ends the hold.

// catchUpBackoff is how long after each held attempt the next catch-up starts.
var catchUpBackoff = []time.Duration{20 * time.Minute, time.Hour, 3 * time.Hour}

// outage reports whether a run ended because no model could carry it.
func (r *Runtime) outage(err error) bool {
	return err != nil && r.cfg.Failures != nil && r.cfg.Failures.IsOutage(err)
}

// holdable says whether a run is a scheduled occurrence that can run later.
func holdable(task *taskRow, meta execMeta) bool {
	return meta.triggerPayload == nil && !meta.manual && !meta.oneTime && meta.triggerType == "schedule" &&
		meta.scheduledAt != "" && task.OneTime.Int64 == 0
}

// hold keeps the occurrence for a catch-up and, when it is the first routine
// of the agent waiting on a model, tells the owner in their language.
func (r *Runtime) hold(ctx context.Context, task *taskRow, agentID string, meta execMeta, target *Target) {
	attempts := 0
	if meta.catchUp {
		var held int
		_ = r.repo.db.W.QueryRowContext(ctx, `SELECT held_attempts FROM scheduled_tasks WHERE id = ?`, task.ID).Scan(&held)
		attempts = held + 1
	}
	var retry any
	if attempts < len(catchUpBackoff) {
		at := r.now().Add(catchUpBackoff[attempts])
		// A catch-up the next occurrence would overtake is not worth running.
		if next, ok := r.nextOccurrence(ctx, task); !ok || at.Before(next) {
			retry = jsv.ISO(at)
		}
	}
	var waiting int
	_ = r.repo.db.W.QueryRowContext(ctx, `SELECT COUNT(*) FROM scheduled_tasks
		WHERE user_id = ? AND COALESCE(agent_id, '') = ? AND held_slot IS NOT NULL`, task.UserID, task.AgentID.String).Scan(&waiting)
	if _, err := r.repo.db.W.ExecContext(ctx, `UPDATE scheduled_tasks SET held_slot = ?, held_attempts = ?, held_retry_at = ?
		WHERE id = ? AND user_id = ?`, meta.scheduledAt, attempts, retry, task.ID, task.UserID); err != nil {
		r.log.Error("hold task occurrence failed", "task", task.ID, "error", err)
		return
	}
	if waiting == 0 && target != nil && r.cfg.Notices != nil && r.cfg.Messaging != nil {
		text := r.cfg.Notices.Fixed(ctx, task.UserID, agentID, "routinesWaiting", nil)
		if _, err := r.cfg.Messaging.Send(ctx, SendRequest{UserID: task.UserID, AgentID: agentID, Target: *target,
			Message: r.cfg.Messaging.FormatOutgoing(target.Platform, text), TaskID: task.ID}); err != nil {
			r.log.Warn("routine outage notice failed", "task", task.ID, "error", err)
		}
	}
}

// release ends a hold: the routine ran, or failed for a reason of its own.
func (r *Runtime) release(ctx context.Context, taskID, userID int64) {
	if _, err := r.repo.db.W.ExecContext(ctx, `UPDATE scheduled_tasks SET held_slot = NULL, held_attempts = 0, held_retry_at = NULL
		WHERE id = ? AND user_id = ? AND held_slot IS NOT NULL`, taskID, userID); err != nil {
		r.log.Error("release held task failed", "task", taskID, "error", err)
	}
}

// runDueCatchUps starts the held occurrences whose catch-up time has come.
// Claiming one clears its retry time, so it starts once; the run's outcome
// holds it again or releases it.
func (r *Runtime) runDueCatchUps(ctx context.Context) error {
	rows, err := r.repo.db.W.QueryContext(ctx, `SELECT id, user_id, held_slot FROM scheduled_tasks
		WHERE enabled = 1 AND held_slot IS NOT NULL AND held_retry_at IS NOT NULL AND julianday(held_retry_at) <= julianday(?)`,
		jsv.ISO(r.now()))
	if err != nil {
		return err
	}
	type due struct {
		taskID, userID int64
		slot           string
	}
	var list []due
	for rows.Next() {
		var d due
		if err := rows.Scan(&d.taskID, &d.userID, &d.slot); err != nil {
			rows.Close()
			return err
		}
		list = append(list, d)
	}
	rows.Close()
	for _, d := range list {
		if r.isRunning(d.userID, d.taskID) {
			continue
		}
		res, err := r.repo.db.W.ExecContext(ctx, `UPDATE scheduled_tasks SET held_retry_at = NULL
			WHERE id = ? AND held_slot = ? AND held_retry_at IS NOT NULL`, d.taskID, d.slot)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue
		}
		r.spawnExecution(d.taskID, d.userID, execMeta{
			scheduledAt: d.slot, triggerType: "schedule", triggerSource: "catch_up", catchUp: true,
			resumeNote: fmt.Sprintf("[This run catches up on the occurrence due at %s, which could not run then because no AI model was available. Do now what that run was for, as of now.]", d.slot),
		})
	}
	return nil
}

// nextOccurrence is when the routine's schedule next comes due.
func (r *Runtime) nextOccurrence(ctx context.Context, task *taskRow) (time.Time, bool) {
	expression := jsv.Trim(jsv.Text(pick(asObject(task.TriggerConfig), "cronExpression")))
	if expression == "" {
		expression = jsv.Trim(task.CronExpression.String)
	}
	next, ok, err := findNextRun(expression, r.now(), r.userZone(ctx, task.UserID))
	return next, ok && err == nil
}
