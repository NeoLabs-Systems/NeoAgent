package tasks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// taskRow is a stored scheduled task. Latest comes from the agent run the list
// query joins in.
type taskRow struct {
	ID       int64
	UserID   int64
	AgentID  sql.NullString
	Name     string
	Triggers []triggerRow
	// Conditions must hold for the task to run; none is NULL.
	Conditions sql.NullString
	TaskType   sql.NullString
	TaskConfig sql.NullString
	Enabled    bool
	LastRun    sql.NullString
	// LastSkip says why the task last held back though a trigger fired.
	LastSkip sql.NullString
	// Wakes is the engine's record of the work the task wakes when it fires;
	// a task without one runs on its own.
	Wakes  sql.NullString
	Latest latestRun
}

// latestRun is the newest agent run of a task.
type latestRun struct{ ID, Status, Error, StartedAt sql.NullString }

const taskColumns = `scheduled_tasks.id, scheduled_tasks.user_id, scheduled_tasks.agent_id, scheduled_tasks.name,
  scheduled_tasks.conditions_json, scheduled_tasks.task_type, scheduled_tasks.task_config, scheduled_tasks.enabled,
  scheduled_tasks.last_run, scheduled_tasks.last_skip_json, scheduled_tasks.wakes_json, ` + triggersColumn

type scanner interface{ Scan(dest ...any) error }

// scanTask reads taskColumns and, after them, the columns a query adds.
func scanTask(row scanner, extra ...any) (taskRow, error) {
	var t taskRow
	var enabled sql.NullInt64
	var triggers string
	dest := []any{&t.ID, &t.UserID, &t.AgentID, &t.Name, &t.Conditions, &t.TaskType, &t.TaskConfig, &enabled,
		&t.LastRun, &t.LastSkip, &t.Wakes, &triggers}
	if err := row.Scan(append(dest, extra...)...); err != nil {
		return t, err
	}
	t.Enabled = enabled.Int64 != 0
	var err error
	t.Triggers, err = decodeTriggers(triggers)
	return t, err
}

// normalizedTask is a task as it is stored.
type normalizedTask struct {
	AgentID  string
	Name     string
	Triggers []normalizedTrigger
	// Conditions is nil when the task has none.
	Conditions *jsv.Object
	TaskType   string
	TaskConfig *jsv.Object
	Enabled    bool
	// Wakes is set once, when the task is created.
	Wakes string
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// repository reads and writes scheduled tasks and the run history around them.
type repository struct{ db *dbx.DB }

// inTx runs fn in one write transaction.
func (r repository) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := r.db.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// conditionsText is the stored form of conditions, NULL for none.
func conditionsText(conditions *jsv.Object) any {
	if conditions == nil {
		return nil
	}
	return jsv.Stringify(conditions)
}

func (r repository) create(ctx context.Context, userID int64, t normalizedTask) (int64, error) {
	var id int64
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO scheduled_tasks (
        user_id, agent_id, name, conditions_json, execution_mode, task_type, task_config, enabled, wakes_json
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			userID, t.AgentID, t.Name, conditionsText(t.Conditions), "prompt", t.TaskType, jsv.Stringify(t.TaskConfig), boolInt(t.Enabled), orNil(t.Wakes))
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		return storeTriggers(ctx, tx, id, nil, t.Triggers)
	})
	return id, err
}

// update stores a changed task. One given to another agent no longer wakes the
// work of the agent that set it up.
func (r repository) update(ctx context.Context, existing *taskRow, t normalizedTask) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE scheduled_tasks
       SET wakes_json = CASE WHEN agent_id = ? THEN wakes_json END, last_skip_json = NULL,
           agent_id = ?, name = ?, conditions_json = ?, execution_mode = ?, task_type = ?, task_config = ?, enabled = ?
       WHERE id = ? AND user_id = ?`,
			t.AgentID, t.AgentID, t.Name, conditionsText(t.Conditions), "prompt", t.TaskType, jsv.Stringify(t.TaskConfig),
			boolInt(t.Enabled), existing.ID, existing.UserID); err != nil {
			return err
		}
		return storeTriggers(ctx, tx, existing.ID, existing.Triggers, t.Triggers)
	})
}

// storeTriggers replaces a task's triggers. One that stays the same keeps its
// id and checkpoint; a changed one keeps its id when the request named it, and
// starts over.
func storeTriggers(ctx context.Context, tx *sql.Tx, taskID int64, stored []triggerRow, next []normalizedTrigger) error {
	left := slices.Clone(stored)
	take := func(match func(triggerRow) bool) *triggerRow {
		i := slices.IndexFunc(left, match)
		if i < 0 {
			return nil
		}
		t := left[i]
		left = slices.Delete(left, i, i+1)
		return &t
	}
	same := func(t normalizedTrigger) func(triggerRow) bool {
		config := jsv.Stringify(t.Config)
		return func(s triggerRow) bool { return s.Type == t.Type && jsv.Stringify(s.config()) == config }
	}
	kept := make([]*triggerRow, len(next))
	for i, t := range next {
		kept[i] = take(same(t))
	}
	for i, t := range next {
		if kept[i] != nil {
			if _, err := tx.ExecContext(ctx, `UPDATE task_triggers SET position = ? WHERE id = ?`, i, kept[i].ID); err != nil {
				return err
			}
			continue
		}
		var err error
		if changed := take(func(s triggerRow) bool { return s.ID == t.ID }); changed != nil {
			_, err = tx.ExecContext(ctx, `UPDATE task_triggers SET position = ?, type = ?, config = ?, fingerprint = NULL WHERE id = ?`,
				i, t.Type, jsv.Stringify(t.Config), changed.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO task_triggers (task_id, position, type, config) VALUES (?, ?, ?, ?)`,
				taskID, i, t.Type, jsv.Stringify(t.Config))
		}
		if err != nil {
			return err
		}
	}
	for _, t := range left {
		if _, err := tx.ExecContext(ctx, `DELETE FROM task_triggers WHERE id = ?`, t.ID); err != nil {
			return err
		}
	}
	return nil
}

func (r repository) delete(ctx context.Context, taskID, userID int64) error {
	_, err := r.db.W.ExecContext(ctx, `DELETE FROM scheduled_tasks WHERE id = ? AND user_id = ?`, taskID, userID)
	return err
}

// consumeOneTime removes a one-time trigger whose occurrence is over, unless
// it has been given another time since, and with the last trigger the task. It
// reports whether the trigger and whether the task went.
func (r repository) consumeOneTime(ctx context.Context, t triggerRow) (consumed, deleted bool, err error) {
	err = r.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM task_triggers WHERE id = ? AND type = ? AND config = ?`, t.ID, t.Type, t.Config)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if consumed = n > 0; err != nil || !consumed {
			return err
		}
		res, err = tx.ExecContext(ctx, `DELETE FROM scheduled_tasks
			WHERE id = ? AND NOT EXISTS (SELECT 1 FROM task_triggers WHERE task_id = scheduled_tasks.id)`, t.TaskID)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		deleted = n > 0
		return err
	})
	return consumed, deleted, err
}

// get returns the task, or nil when the user has none with that id.
func (r repository) get(ctx context.Context, taskID, userID int64) (*taskRow, error) {
	t, err := scanTask(r.db.W.QueryRowContext(ctx, `SELECT `+taskColumns+` FROM scheduled_tasks WHERE id = ? AND user_id = ?`, taskID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &t, err
}

const latestRunJoin = `
      SELECT
        ` + taskColumns + `,
        latest_run.id AS last_run_id,
        latest_run.status AS last_run_status,
        latest_run.error AS last_run_error,
        latest_run.created_at AS last_run_started_at
      FROM scheduled_tasks
      LEFT JOIN agent_runs AS latest_run ON latest_run.id = (
        SELECT candidate.id
        FROM agent_runs AS candidate
        WHERE candidate.user_id = scheduled_tasks.user_id
          AND json_valid(candidate.metadata_json)
          AND CAST(json_extract(candidate.metadata_json, '$.taskId') AS TEXT) = CAST(scheduled_tasks.id AS TEXT)
        ORDER BY candidate.created_at DESC, candidate.rowid DESC
        LIMIT 1
      )`

// listForAgent returns the agent's tasks, newest first, with the latest run of
// each. The main agent also owns tasks that predate agents.
func (r repository) listForAgent(ctx context.Context, userID int64, agentID string, includeLegacyMain bool) ([]taskRow, error) {
	query := latestRunJoin + ` WHERE scheduled_tasks.user_id = ? AND scheduled_tasks.agent_id = ? ORDER BY scheduled_tasks.created_at DESC`
	if includeLegacyMain {
		query = latestRunJoin + ` WHERE scheduled_tasks.user_id = ? AND (scheduled_tasks.agent_id = ? OR scheduled_tasks.agent_id IS NULL) ORDER BY scheduled_tasks.created_at DESC`
	}
	rows, err := r.db.W.QueryContext(ctx, query, userID, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []taskRow
	for rows.Next() {
		var run latestRun
		t, err := scanTask(rows, &run.ID, &run.Status, &run.Error, &run.StartedAt)
		if err != nil {
			return nil, err
		}
		t.Latest = run
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r repository) query(ctx context.Context, query string, args ...any) ([]taskRow, error) {
	rows, err := r.db.W.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []taskRow
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r repository) listEnabled(ctx context.Context) ([]taskRow, error) {
	return r.query(ctx, `SELECT `+taskColumns+` FROM scheduled_tasks WHERE enabled = 1`)
}

// firing is a trigger with the task it belongs to.
type firing struct {
	task    taskRow
	trigger triggerRow
}

// listFirings lists the triggers of enabled tasks that match a condition on
// task_triggers and scheduled_tasks.
func (r repository) listFirings(ctx context.Context, where string, args ...any) ([]firing, error) {
	rows, err := r.db.W.QueryContext(ctx, `SELECT `+taskColumns+`, task_triggers.id FROM task_triggers
       JOIN scheduled_tasks ON scheduled_tasks.id = task_triggers.task_id
       WHERE scheduled_tasks.enabled = 1 AND `+where+` ORDER BY task_triggers.task_id, task_triggers.position`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []firing
	for rows.Next() {
		var triggerID int64
		task, err := scanTask(rows, &triggerID)
		if err != nil {
			return nil, err
		}
		if t := task.trigger(triggerID); t != nil {
			out = append(out, firing{task, *t})
		}
	}
	return out, rows.Err()
}

// listDueOneTime lists one-time triggers whose time has come. runAt is
// compared as a time, not as text: ISO values ("...T05:00:00.000Z") sort after
// SQLite's "... 09:00:00" on the same day as strings.
func (r repository) listDueOneTime(ctx context.Context) ([]firing, error) {
	return r.listFirings(ctx, `task_triggers.type = 'schedule'
         AND json_extract(task_triggers.config, '$.mode') = 'one_time'
         AND julianday(json_extract(task_triggers.config, '$.runAt')) <= julianday('now')`)
}

func (r repository) listByTriggerTypes(ctx context.Context, types []string) ([]firing, error) {
	if len(types) == 0 {
		return nil, nil
	}
	args := make([]any, len(types))
	for i, t := range types {
		args[i] = t
	}
	return r.listFirings(ctx, `task_triggers.type IN (`+strings.TrimSuffix(strings.Repeat("?, ", len(types)), ", ")+`)`, args...)
}

// listForEvent lists the user's triggers of one type; an empty agentID matches
// every agent.
func (r repository) listForEvent(ctx context.Context, userID int64, agentID, triggerType string) ([]firing, error) {
	return r.listFirings(ctx, `scheduled_tasks.user_id = ? AND (? = '' OR scheduled_tasks.agent_id = ?) AND task_triggers.type = ?`,
		userID, agentID, agentID, triggerType)
}

func (r repository) markTriggered(ctx context.Context, triggerID int64, fingerprint string) error {
	_, err := r.db.W.ExecContext(ctx, `UPDATE task_triggers
       SET last_triggered_at = datetime('now'), fingerprint = ? WHERE id = ?`, fingerprint, triggerID)
	return err
}

// markSkipped remembers why the task held back.
func (r repository) markSkipped(ctx context.Context, taskID int64, skip *jsv.Object) error {
	_, err := r.db.W.ExecContext(ctx, `UPDATE scheduled_tasks SET last_skip_json = ? WHERE id = ?`, jsv.Stringify(skip), taskID)
	return err
}

func (r repository) markRun(ctx context.Context, taskID, userID int64) error {
	_, err := r.db.W.ExecContext(ctx, `UPDATE scheduled_tasks SET last_run = datetime('now'), last_skip_json = NULL WHERE id = ? AND user_id = ?`, taskID, userID)
	return err
}

func (r repository) markRunFailed(ctx context.Context, runID string, userID int64, message string) error {
	if message == "" {
		message = "Routine execution failed."
	}
	_, err := r.db.W.ExecContext(ctx, `UPDATE agent_runs
       SET status = 'failed',
           error = ?,
           updated_at = datetime('now'),
           completed_at = COALESCE(completed_at, datetime('now'))
       WHERE id = ? AND user_id = ?`, message, runID, userID)
	return err
}

func (r repository) updateConfig(ctx context.Context, taskID, userID int64, config *jsv.Object) error {
	_, err := r.db.W.ExecContext(ctx, `UPDATE scheduled_tasks SET task_config = ? WHERE id = ? AND user_id = ?`, jsv.Stringify(config), taskID, userID)
	return err
}

// averageRunSeconds is the average wall-clock duration of the most recent
// completed runs of one task; ok is false when it has none yet.
func (r repository) averageRunSeconds(ctx context.Context, taskID, userID int64) (float64, bool, error) {
	var avg sql.NullFloat64
	err := r.db.W.QueryRowContext(ctx, `SELECT AVG(duration_seconds) AS average_seconds
       FROM (
         SELECT (julianday(completed_at) - julianday(created_at)) * 86400 AS duration_seconds
         FROM agent_runs
         WHERE user_id = ?
           AND status = 'completed'
           AND completed_at IS NOT NULL
           AND json_valid(metadata_json)
           AND CAST(json_extract(metadata_json, '$.taskId') AS TEXT) = ?
         ORDER BY created_at DESC, rowid DESC
         LIMIT ?
       )`, userID, fmt.Sprint(taskID), runSampleSize).Scan(&avg)
	return avg.Float64, err == nil && avg.Valid && avg.Float64 > 0, err
}

// lastRun is the latest run of a task with the messages it delivered.
type lastRun struct {
	Status       string
	Error        sql.NullString
	Final        sql.NullString
	CreatedAt    string
	SentMessages []string
}

func (r repository) lastTaskRun(ctx context.Context, userID, taskID int64, excludeRunID string) (*lastRun, error) {
	var exclude any
	if excludeRunID != "" {
		exclude = excludeRunID
	}
	var id string
	run := lastRun{}
	err := r.db.W.QueryRowContext(ctx, `SELECT id, status, error, final_response, created_at
       FROM agent_runs
       WHERE user_id = ?
         AND json_valid(metadata_json)
         AND CAST(json_extract(metadata_json, '$.taskId') AS TEXT) = ?
         AND id IS NOT ?
       ORDER BY created_at DESC, rowid DESC
       LIMIT 1`, userID, fmt.Sprint(taskID), exclude).Scan(&id, &run.Status, &run.Error, &run.Final, &run.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := r.db.W.QueryContext(ctx, `SELECT content FROM messages WHERE run_id = ? AND role = 'assistant' ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var content sql.NullString
		if err := rows.Scan(&content); err != nil {
			return nil, err
		}
		run.SentMessages = append(run.SentMessages, content.String)
	}
	return &run, rows.Err()
}

// taskConversation is the id of the conversation a task keeps, or "" if none.
func (r repository) taskConversation(ctx context.Context, userID int64, agentID, platform, chatID string) (string, error) {
	var id string
	err := r.db.W.QueryRowContext(ctx, `SELECT id FROM conversations WHERE user_id = ? AND agent_id = ? AND platform = ? AND platform_chat_id = ?`,
		userID, agentID, platform, chatID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

func (r repository) createTaskConversation(ctx context.Context, id string, userID int64, agentID, platform, chatID, title string) error {
	_, err := r.db.W.ExecContext(ctx, `INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title) VALUES (?, ?, ?, ?, ?, ?)`,
		id, userID, agentID, platform, chatID, title)
	return err
}

func (r repository) recentMessageTargets(ctx context.Context, userID int64, agentID string, limit int) ([]Target, error) {
	rows, err := r.db.W.QueryContext(ctx, `SELECT platform, platform_chat_id
       FROM messages
       WHERE user_id = ?
         AND agent_id = ?
         AND platform IS NOT NULL
         AND platform_chat_id IS NOT NULL
       ORDER BY id DESC
       LIMIT ?`, userID, agentID, max(1, min(limit, 100)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Target
	for rows.Next() {
		var t Target
		if err := rows.Scan(&t.Platform, &t.To); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r repository) userSetting(ctx context.Context, userID int64, key string) (string, bool, error) {
	return r.setting(ctx, `SELECT value FROM user_settings WHERE user_id = ? AND key = ?`, userID, key)
}

func (r repository) setting(ctx context.Context, query string, args ...any) (string, bool, error) {
	var value sql.NullString
	err := r.db.W.QueryRowContext(ctx, query, args...).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return value.String, err == nil, err
}
