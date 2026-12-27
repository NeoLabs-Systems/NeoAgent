package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// A routine has any number of triggers and runs when one of them fires. Each
// is stored on its own, with its own checkpoint, so changing one leaves the
// others where they were. A routine without triggers runs only when somebody
// starts it; "manual" is how a request spells that, not a stored trigger.

const (
	scheduleType = "schedule"
	manualType   = "manual"
	webhookType  = "webhook"

	// maxTriggers bounds the triggers of one routine.
	maxTriggers = 20
)

// triggerRow is a stored trigger.
type triggerRow struct {
	ID     int64  `json:"id"`
	TaskID int64  `json:"taskId"`
	Type   string `json:"type"`
	// Config is the trigger's settings as JSON text.
	Config string `json:"config"`
	// Fingerprint is the checkpoint: what the trigger last fired for or saw.
	Fingerprint     string `json:"fingerprint"`
	LastTriggeredAt string `json:"lastTriggeredAt"`
}

func (t triggerRow) config() *jsv.Object { return asObject(t.Config) }

func (t triggerRow) oneTime() bool {
	return t.Type == scheduleType && t.config().Val("mode") == "one_time"
}

// expression is a recurring schedule's cron expression, "" for anything else.
func (t triggerRow) expression() string {
	if t.Type != scheduleType || t.oneTime() {
		return ""
	}
	return jsv.Trim(jsv.Text(t.config().Val("cronExpression")))
}

// triggersColumn reads a task's triggers, in order, as one JSON column.
const triggersColumn = `(SELECT json_group_array(json_object('id', t.id, 'taskId', t.task_id, 'type', t.type, 'config', t.config,
    'fingerprint', COALESCE(t.fingerprint, ''), 'lastTriggeredAt', COALESCE(t.last_triggered_at, '')))
    FROM (SELECT * FROM task_triggers WHERE task_id = scheduled_tasks.id ORDER BY position, id) AS t)`

func decodeTriggers(text string) ([]triggerRow, error) {
	var out []triggerRow
	err := json.Unmarshal([]byte(text), &out)
	return out, err
}

// trigger is the task's trigger with that id, nil when it has none.
func (t *taskRow) trigger(id int64) *triggerRow {
	if i := slices.IndexFunc(t.Triggers, func(tr triggerRow) bool { return tr.ID == id }); i >= 0 {
		return &t.Triggers[i]
	}
	return nil
}

// firstTrigger is what the single trigger of older clients shows: the first
// one, or "manual" for a routine without any.
func (t *taskRow) firstTrigger() triggerRow {
	if len(t.Triggers) == 0 {
		return triggerRow{TaskID: t.ID, Type: manualType, Config: "{}"}
	}
	return t.Triggers[0]
}

func (t *taskRow) hasSchedule() bool {
	return slices.ContainsFunc(t.Triggers, func(tr triggerRow) bool { return tr.Type == scheduleType })
}

// lastTriggeredAt is when any of the triggers last fired.
func (t *taskRow) lastTriggeredAt() string {
	last := ""
	for _, tr := range t.Triggers {
		last = max(last, tr.LastTriggeredAt)
	}
	return last
}

// normalizedTrigger is a trigger as it is stored. ID is the stored trigger it
// changes, 0 when the request names none.
type normalizedTrigger struct {
	ID     int64
	Type   string
	Config *jsv.Object
}

// errTrigger is a refused trigger; Type is the kind whose settings were wrong.
type errTrigger struct {
	Type string
	err  error
}

func (e *errTrigger) Error() string { return e.err.Error() }
func (e *errTrigger) Unwrap() error { return e.err }

// TriggerErrorType is the trigger type a refused save was about, "" when the
// error is about something else.
func TriggerErrorType(err error) string {
	var refused *errTrigger
	if errors.As(err, &refused) {
		return refused.Type
	}
	return ""
}

// requestedTriggers reads the triggers a request asks for. It takes the list
// ("triggers"), or changes to it ("addTriggers", "removeTriggers"), or the
// one trigger older clients know, which stands for the first of the list.
func requestedTriggers(input *jsv.Object, existing *taskRow) ([]any, error) {
	if v, ok := firstSet(input, "triggers"); ok {
		list, ok := v.([]any)
		if !ok {
			return nil, errors.New("triggers must be a list of { type, config }.")
		}
		return list, nil
	}
	var stored []any
	if existing != nil {
		for _, t := range existing.Triggers {
			stored = append(stored, jsv.NewObject().Set("id", float64(t.ID)).Set("type", t.Type).Set("config", t.config()))
		}
	}
	add, _ := input.Val("addTriggers").([]any)
	remove, _ := input.Val("removeTriggers").([]any)
	if len(add)+len(remove) > 0 {
		for _, id := range remove {
			i := slices.IndexFunc(stored, func(v any) bool { return v.(*jsv.Object).Val("id") == jsv.Number(id) })
			if i < 0 {
				return nil, fmt.Errorf("The routine has no trigger with id %s.", jsv.String(id))
			}
			stored = slices.Delete(stored, i, i+1)
		}
		return append(stored, add...), nil
	}
	return singleTrigger(input, existing, stored), nil
}

// singleTrigger applies the one trigger of an older client to the first of
// the stored ones.
func singleTrigger(input *jsv.Object, existing *taskRow, stored []any) []any {
	typ := jsv.Trim(jsv.Text(pick(input, "triggerType", "trigger_type")))
	config, hasConfig := firstSet(input, "triggerConfig", "trigger_config")
	schedule := legacySchedule(input)
	if existing != nil && typ == "" && !hasConfig && schedule == nil {
		return stored
	}
	first := triggerRow{Type: scheduleType}
	if existing != nil {
		first = existing.firstTrigger()
	}
	if typ == manualType {
		return []any{}
	}
	if !hasConfig {
		switch {
		case schedule != nil && (typ == "" || typ == scheduleType):
			config = schedule
		case typ == "" || typ == first.Type:
			config = first.config()
		}
	}
	one := jsv.NewObject().Set("type", orString(typ, first.Type)).Set("config", asObject(config))
	if len(stored) == 0 {
		return []any{one}
	}
	return append([]any{one.Set("id", float64(first.ID))}, stored[1:]...)
}

// legacySchedule is a time written beside the trigger instead of in its
// settings, nil when there is none.
func legacySchedule(input *jsv.Object) *jsv.Object {
	cron, runAt := pick(input, "cronExpression", "cron_expression"), pick(input, "runAt", "run_at")
	if !jsv.Truthy(cron) && !jsv.Truthy(runAt) {
		return nil
	}
	return jsv.NewObject().Set("cronExpression", orNil(cron)).Set("runAt", orNil(runAt))
}

// normalizeTriggers checks the triggers a request asks for.
func (r *Runtime) normalizeTriggers(ctx context.Context, userID int64, agentID string, input *jsv.Object, existing *taskRow) ([]normalizedTrigger, error) {
	requested, err := requestedTriggers(input, existing)
	if err != nil {
		return nil, err
	}
	taskID := int64(0)
	if existing != nil {
		taskID = existing.ID
	}
	vc := r.validation(ctx, userID, agentID, taskID)
	out := []normalizedTrigger{}
	for _, v := range requested {
		o, ok := v.(*jsv.Object)
		if !ok {
			return nil, errors.New("Each trigger must be an object { type, config }.")
		}
		typ := jsv.Trim(jsv.Text(pick(o, "type", "triggerType", "trigger_type")))
		if typ == "" {
			typ = scheduleType
		}
		if typ == manualType {
			continue
		}
		config, err := r.checkTrigger(vc, typ, asObject(pick(o, "config", "triggerConfig", "trigger_config")))
		if err != nil {
			return nil, err
		}
		next := normalizedTrigger{Type: typ, Config: config}
		if id := jsv.Number(o.Val("id")); jsv.IsInteger(id) && id > 0 {
			next.ID = int64(id)
		}
		if !slices.ContainsFunc(out, func(t normalizedTrigger) bool {
			return t.Type == next.Type && jsv.Stringify(t.Config) == jsv.Stringify(next.Config)
		}) {
			out = append(out, next)
		}
	}
	if len(out) > maxTriggers {
		return nil, fmt.Errorf("A routine takes at most %d triggers.", maxTriggers)
	}
	webhooks := 0
	for _, t := range out {
		if t.Type == webhookType {
			webhooks++
		}
	}
	if webhooks > 1 {
		return nil, errors.New("A routine has one webhook address, so it takes one webhook trigger.")
	}
	return out, nil
}

func (r *Runtime) checkTrigger(vc *validation, typ string, config *jsv.Object) (*jsv.Object, error) {
	a := r.adapter(typ)
	if a == nil {
		known := make([]string, len(r.adapterList))
		for i, a := range r.adapterList {
			known[i] = a.Type
		}
		return nil, fmt.Errorf(`Unsupported trigger type: %s. Use one of: %s. A time, once or repeating, is "schedule" with config.mode "one_time" or "recurring".`, typ, strings.Join(known, ", "))
	}
	checked, err := a.Validate(vc, config)
	if err != nil {
		return nil, &errTrigger{Type: typ, err: err}
	}
	return checked, nil
}

// startCheckpoints gives triggers that begin at a point in time that point:
// the ones that have no checkpoint, and all of them when the routine was off.
func (r *Runtime) startCheckpoints(ctx context.Context, task *taskRow, wasOff bool) error {
	for i := range task.Triggers {
		t := &task.Triggers[i]
		a := r.adapter(t.Type)
		if a == nil || a.Poll == nil || a.Poll.InitialCheckpoint == nil || t.Fingerprint != "" && !wasOff {
			continue
		}
		if err := r.repo.markTriggered(ctx, t.ID, a.Poll.InitialCheckpoint()); err != nil {
			return err
		}
	}
	return nil
}

// serializeTriggers is the triggers as the routes show them.
func (r *Runtime) serializeTriggers(ctx context.Context, row taskRow) []any {
	out := []any{}
	for _, t := range row.Triggers {
		config := t.config()
		o := jsv.NewObject().Set("id", float64(t.ID)).Set("type", t.Type).Set("config", config).
			Set("summary", r.summarizeTrigger(t.Type, config))
		if t.Type == scheduleType {
			o.Set("nextRun", isoOrNil(r.nextOf(ctx, row.UserID, t)))
		}
		out = append(out, o)
	}
	return out
}

// summarizeTriggers is every trigger in a few words.
func (r *Runtime) summarizeTriggers(row *taskRow) string {
	if len(row.Triggers) == 0 {
		return r.summarizeTrigger(manualType, jsv.NewObject())
	}
	parts := make([]string, len(row.Triggers))
	for i, t := range row.Triggers {
		parts[i] = r.summarizeTrigger(t.Type, t.config())
	}
	return strings.Join(parts, " or ")
}

// describe is what a checked routine waits for, in a few words.
func (r *Runtime) describe(t normalizedTask) string {
	parts := make([]string, len(t.Triggers))
	for i, trigger := range t.Triggers {
		parts[i] = r.summarizeTrigger(trigger.Type, trigger.Config)
	}
	text := strings.Join(parts, " or ")
	if text == "" {
		text = r.summarizeTrigger(manualType, jsv.NewObject())
	}
	if t.Conditions != nil {
		text += ", only if " + r.summarizeConditions(t.Conditions)
	}
	return text
}

func (r *Runtime) summarizeTrigger(triggerType string, config *jsv.Object) string {
	if a := r.adapter(triggerType); a != nil && a.Summarize != nil {
		if s := a.Summarize(config); s != "" {
			return s
		}
	}
	return triggerType
}

func isoOrNil(t time.Time, ok bool) any {
	if !ok {
		return nil
	}
	return jsv.ISO(t)
}

// nextOf is when a schedule trigger comes due next.
func (r *Runtime) nextOf(ctx context.Context, userID int64, t triggerRow) (time.Time, bool) {
	if t.oneTime() {
		return jsv.ParseDate(t.config().Val("runAt"))
	}
	next, ok, err := findNextRun(t.expression(), r.now(), r.userZone(ctx, userID))
	return next, ok && err == nil
}

// nextOccurrence is when the first of the routine's schedules comes due.
func (r *Runtime) nextOccurrence(ctx context.Context, task *taskRow) (time.Time, bool) {
	var first time.Time
	for _, t := range task.Triggers {
		if t.Type != scheduleType {
			continue
		}
		if next, ok := r.nextOf(ctx, task.UserID, t); ok && (first.IsZero() || next.Before(first)) {
			first = next
		}
	}
	return first, !first.IsZero()
}
