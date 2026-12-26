package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neoagent/internal/timezone"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

var taskHandlers = map[string]handler{
	"create_task": createTask,
	"list_tasks":  listTasks,
	"delete_task": deleteTask,
	"update_task": updateTask,
}

var (
	cron5Field  = regexp.MustCompile(`^(\S+\s+){4}\S+$`)
	zonelessISO = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?$`)
	tasksNow    = time.Now
)

func userTimeLocation(ctx context.Context, db *dbx.DB, userID int64) (*time.Location, string) {
	if db != nil && userID > 0 {
		var raw sql.NullString
		if db.R.QueryRowContext(ctx, `SELECT value FROM user_settings WHERE user_id = ? AND key = 'timezone'`, userID).Scan(&raw) == nil && raw.String != "" {
			var value string
			if json.Unmarshal([]byte(raw.String), &value) != nil {
				value = raw.String
			}
			if zone, ok := timezone.Normalize(strings.TrimSpace(value)); ok {
				if loc, err := time.LoadLocation(zone); err == nil {
					return loc, zone
				}
			}
		}
	}
	if time.Local != nil {
		return time.Local, time.Local.String()
	}
	return time.UTC, "UTC"
}

func formatClockTime(t time.Time, loc *time.Location, tzName string) string {
	lt := t.In(loc)
	if tzName == "" {
		tzName = loc.String()
	}
	return fmt.Sprintf("%s %s (%s)", lt.Weekday().String(), lt.Format("2006-01-02 15:04:05 -07:00"), tzName)
}

func parseRunAtInLocation(raw string, loc *time.Location) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	if zonelessISO.MatchString(raw) {
		normalized := strings.Replace(raw, " ", "T", 1)
		for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05", "2006-01-02T15:04"} {
			if t, err := time.ParseInLocation(layout, normalized, loc); err == nil {
				return t, true
			}
		}
	}
	return jsv.ParseDate(raw)
}

func checkOneTimeSchedule(now time.Time, loc *time.Location, tzName string, config any) (scheduledFor, errMsg string) {
	obj, ok := orderedObject(config)
	if !ok || obj.Get("mode") != "one_time" {
		return "", ""
	}
	raw := strings.TrimSpace(dyn.Str(obj.Get("runAt")))
	if raw == "" {
		return "", ""
	}
	parsed, ok := parseRunAtInLocation(raw, loc)
	if !ok {
		return "", ""
	}
	scheduledFor = formatClockTime(parsed, loc, tzName)
	current := formatClockTime(now, loc, tzName)
	if parsed.Before(now.Add(-time.Minute)) {
		return "", fmt.Sprintf("The scheduled runAt (%s) is in the past; the current time is %s. Recompute runAt from the current date and weekday.", scheduledFor, current)
	}
	return scheduledFor, ""
}

// coerceScheduleConfig: models pass the schedule as a JSON string, or as a bare
// cron expression or ISO date instead of an object.
func coerceScheduleConfig(input any) any {
	s, ok := input.(string)
	if !ok {
		return input
	}
	raw := trimSpaceJS(s)
	if raw == "" {
		return input
	}
	if strings.HasPrefix(raw, "{") || strings.HasPrefix(raw, "[") {
		if parsed, ok := dyn.Parse(raw); ok {
			return parsed
		}
		return input
	}
	if cron5Field.MatchString(raw) {
		return dyn.Ordered{{Key: "mode", Value: "recurring"}, {Key: "cronExpression", Value: raw}}
	}
	if _, ok := parseJSDate(raw); ok {
		return dyn.Ordered{{Key: "mode", Value: "one_time"}, {Key: "runAt", Value: raw}}
	}
	return input
}

// normalizeScheduleConfig reads the spellings of mode, cron and run time.
func normalizeScheduleConfig(input any) any {
	coerced := coerceScheduleConfig(input)
	obj, ok := orderedObject(coerced)
	if !ok {
		return coerced
	}
	var schedule dyn.Map
	if m, ok := obj.Get("schedule").(dyn.Map); ok {
		schedule = m
	}
	get := func(key string) any { return obj.Get(key) }
	pick := func(keys []string, scheduleKeys []string) any {
		for _, k := range keys {
			if dyn.Truthy(get(k)) {
				return get(k)
			}
		}
		for _, k := range scheduleKeys {
			if schedule != nil && dyn.Truthy(schedule[k]) {
				return schedule[k]
			}
		}
		return nil
	}
	modeCandidate := pick([]string{"mode", "type", "scheduleType", "schedule_type"}, nil)
	mode := ""
	if modeCandidate != nil {
		mode = dyn.String(modeCandidate)
	} else if dyn.Truthy(get("oneTime")) || dyn.Truthy(get("one_time")) {
		mode = "one_time"
	}
	mode = strings.ToLower(trimSpaceJS(mode))
	if mode == "once" {
		obj = obj.Set("mode", "one_time")
	} else if mode == "one_time" || mode == "recurring" {
		obj = obj.Set("mode", mode)
	}
	if cron := pick([]string{"cronExpression", "cron_expression", "cron"}, []string{"cronExpression", "cron_expression", "cron"}); cron != nil {
		obj = obj.Set("cronExpression", trimSpaceJS(dyn.String(cron)))
	}
	if runAt := pick([]string{"runAt", "run_at", "at", "when"}, []string{"runAt", "run_at", "at", "when"}); runAt != nil {
		obj = obj.Set("runAt", trimSpaceJS(dyn.String(runAt)))
	}
	if !dyn.Truthy(obj.Get("mode")) {
		if dyn.Truthy(obj.Get("runAt")) {
			obj = obj.Set("mode", "one_time")
		} else {
			obj = obj.Set("mode", "recurring")
		}
	}
	out := dyn.Ordered{}
	for _, kv := range obj {
		if kv.Key != "schedule" {
			out = append(out, kv)
		}
	}
	return out
}

// orderedObject reads a plain object, keeping its key order when it has one.
func orderedObject(v any) (dyn.Ordered, bool) {
	switch x := v.(type) {
	case dyn.Ordered:
		return append(dyn.Ordered{}, x...), true
	case dyn.Map:
		out := dyn.Ordered{}
		for _, k := range dyn.SortedKeys(x) {
			out = append(out, dyn.KV{Key: k, Value: x[k]})
		}
		return out, true
	}
	return nil, false
}

func normalizeTriggerInput(triggerType string, config any) any {
	if strings.TrimSpace(triggerType) != "schedule" {
		return config
	}
	if !dyn.Truthy(config) {
		config = dyn.Map{}
	}
	return normalizeScheduleConfig(config)
}

type resolvedTrigger struct {
	triggerType string
	config      any
	hasType     bool
	hasConfig   bool
	// configDefined is false where Node's config was undefined (a null
	// trigger_config is defined; trigger.config ?? ... can come out undefined).
	configDefined bool
}

// resolveTriggerArgs reads trigger.type/config or trigger_type/trigger_config.
func resolveTriggerArgs(args dyn.Map, fallbackType string) resolvedTrigger {
	triggerType := strings.TrimSpace(fallbackType)
	_, hasType := args["trigger_type"]
	if hasType {
		triggerType = strings.TrimSpace(dyn.Str(args["trigger_type"]))
	}
	config, hasConfig := args["trigger_config"]
	defined := hasConfig
	if trigger, ok := args["trigger"].(dyn.Map); ok {
		unified := firstNonNil(trigger, "type", "triggerType", "trigger_type")
		if unified != nil && strings.TrimSpace(dyn.String(unified)) != "" {
			triggerType = strings.TrimSpace(dyn.String(unified))
			hasType = true
		}
		_, a := trigger["config"]
		_, b := trigger["triggerConfig"]
		_, c := trigger["trigger_config"]
		if a || b || c {
			config = firstNonNil(trigger, "config", "triggerConfig", "trigger_config")
			hasConfig, defined = true, config != nil
		}
	}
	r := resolvedTrigger{triggerType: triggerType, hasType: hasType, hasConfig: hasConfig}
	if hasConfig {
		normalizeType := triggerType
		if normalizeType == "" {
			normalizeType = fallbackType
		}
		if normalizeType == "" {
			normalizeType = "schedule"
		}
		r.config = normalizeTriggerInput(normalizeType, config)
		r.configDefined = defined || normalizeType == "schedule"
	}
	return r
}

func firstNonNil(m dyn.Map, keys ...string) any {
	for _, k := range keys {
		if v := m[k]; v != nil {
			return v
		}
	}
	return nil
}

func (c *call) taskError(err error, triggerType string) any {
	if c.b.d.Tasks != nil {
		if hint := c.b.d.Tasks.ConfigHint(strings.TrimSpace(triggerType), err); hint != "" {
			return dyn.Ordered{{Key: "error", Value: err.Error()}, {Key: "expectedConfig", Value: strings.TrimSpace(triggerType) + ": " + hint}}
		}
	}
	return errResult(err.Error())
}

func createTask(ctx context.Context, c *call) (any, error) {
	tasks := c.b.d.Tasks
	if tasks == nil {
		return errResult("Task runtime not available"), nil
	}
	r := resolveTriggerArgs(c.args, "schedule")
	if !r.hasType || r.triggerType == "" {
		return errResult("Task trigger type is required (use trigger.type or trigger_type)."), nil
	}
	config := r.config
	if !r.hasConfig || !r.configDefined {
		if r.triggerType == "manual" {
			config = dyn.Map{}
		} else {
			return errResult("Task trigger config is required (use trigger.config or trigger_config)."), nil
		}
	}
	input := dyn.Map{
		"name":          c.args["name"],
		"triggerType":   r.triggerType,
		"triggerConfig": config,
		"prompt":        c.args["prompt"],
		"enabled":       c.args["enabled"] != false,
		"model":         truthyOrNil(c.args["model"]),
		"agentId":       c.run.AgentID,
	}
	if checks, ok := c.args["checks"]; ok {
		input["checks"] = checks
	}
	if until, ok := c.args["until"]; ok {
		input["until"] = until
	}
	if c.args["check_in_here"] == true {
		inbound := c.run.Inbound
		if c.run.Public != nil || c.run.Tainted || !c.run.PrivateOwnerChat || inbound == nil || inbound.Platform == "" || inbound.ChatID == "" {
			return errResult("check_in_here is only available inside the owner's private messaging chat (not in this session). Omit check_in_here and call create_task again without it."), nil
		}
		if normalized, _ := orderedObject(config); r.triggerType != "schedule" || normalized.Get("mode") != "one_time" {
			return errResult("A check-in here needs a one-time schedule and the agreed time."), nil
		}
		input["taskConfig"] = dyn.Map{"notifyPlatform": inbound.Platform, "notifyTo": inbound.ChatID, "checkInHere": true}
	}
	if expiry := strings.TrimSpace(dyn.Str(c.args["check_in_expires_at"])); expiry != "" {
		taskConfig, ok := input["taskConfig"].(dyn.Map)
		if !ok {
			return errResult("check_in_expires_at applies only when check_in_here is true."), nil
		}
		taskConfig["checkInExpiresAt"] = expiry
	}
	wakes := ""
	if c.args["wake_here"] == true {
		if c.args["check_in_here"] == true || c.args["checks"] != nil || dyn.Truthy(c.args["model"]) {
			return errResult("wake_here gives the routine no run of its own, so it takes no check_in_here, checks or model."), nil
		}
		if c.b.d.Engine != nil {
			wakes = c.b.d.Engine.WakeOrigin(c.run.RunID)
		}
		if wakes == "" {
			return errResult("wake_here works only in a chat with the user, which this run is not. Omit it and the routine runs on its own."), nil
		}
	}
	now := tasksNow()
	loc, tzName := userTimeLocation(ctx, c.b.d.DB, c.run.UserID)
	var scheduledFor string
	if r.triggerType == "schedule" {
		var errMsg string
		scheduledFor, errMsg = checkOneTimeSchedule(now, loc, tzName, config)
		if errMsg != "" {
			return errResult(errMsg), nil
		}
	}
	task, err := tasks.Create(ctx, c.run.UserID, c.run.AgentID, input, wakes)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return c.taskError(err, r.triggerType), nil
	}
	out := dyn.Ordered{{Key: "success", Value: true}, {Key: "task", Value: task}, {Key: "message", Value: `Task "` + str(c.args["name"]) + `" created.`}}
	if scheduledFor != "" {
		out = append(out, dyn.KV{Key: "scheduledFor", Value: scheduledFor}, dyn.KV{Key: "currentTime", Value: formatClockTime(now, loc, tzName)})
	}
	return out, nil
}

func listTasks(ctx context.Context, c *call) (any, error) {
	tasks := c.b.d.Tasks
	if tasks == nil {
		return errResult("Task runtime not available"), nil
	}
	list, err := tasks.List(ctx, c.run.UserID, c.run.AgentID)
	if err != nil {
		return nil, err
	}
	filtered := []any{}
	for _, t := range list {
		if c.run.AgentID == "" || dyn.Get(asMap(t), "agentId") == c.run.AgentID {
			filtered = append(filtered, t)
		}
	}
	return dyn.Ordered{{Key: "tasks", Value: filtered}, {Key: "count", Value: len(filtered)}}, nil
}

// taskOwner is the agent and trigger type of a task of the user.
func (c *call) taskOwner(ctx context.Context, taskID any) (agentID, triggerType string, ok bool, err error) {
	if c.b.d.DB == nil {
		return "", "", false, errors.New("Database is unavailable.")
	}
	var agent, trigger sql.NullString
	err = c.b.d.DB.R.QueryRowContext(ctx, `SELECT agent_id, trigger_type FROM scheduled_tasks WHERE id = ? AND user_id = ?`, sqlArg(taskID), c.run.UserID).Scan(&agent, &trigger)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	return agent.String, trigger.String, true, nil
}

// sqlArg binds a JSON value the way better-sqlite3 did: whole numbers as
// integers.
func sqlArg(v any) any {
	if f, ok := v.(float64); ok && f == float64(int64(f)) {
		return int64(f)
	}
	return v
}

func deleteTask(ctx context.Context, c *call) (any, error) {
	tasks := c.b.d.Tasks
	if tasks == nil {
		return errResult("Task runtime not available"), nil
	}
	agentID, _, ok, err := c.taskOwner(ctx, c.args["task_id"])
	if err != nil {
		return failure(ctx, err)
	}
	if !ok || agentID != c.run.AgentID {
		return errResult("Task not found for this agent."), nil
	}
	if err := tasks.Delete(ctx, c.run.UserID, c.args["task_id"]); err != nil {
		return failure(ctx, err)
	}
	return dyn.Ordered{{Key: "success", Value: true}, {Key: "deleted", Value: c.args["task_id"]}}, nil
}

func updateTask(ctx context.Context, c *call) (any, error) {
	tasks := c.b.d.Tasks
	if tasks == nil {
		return errResult("Task runtime not available"), nil
	}
	agentID, triggerType, ok, err := c.taskOwner(ctx, c.args["task_id"])
	if err != nil {
		return failure(ctx, err)
	}
	if !ok || agentID != c.run.AgentID {
		return errResult("Task not found for this agent."), nil
	}
	if triggerType == "" {
		triggerType = "schedule"
	}
	r := resolveTriggerArgs(c.args, triggerType)
	updates := dyn.Map{}
	if v, ok := c.args["name"]; ok {
		updates["name"] = v
	}
	if r.hasType && r.triggerType != "" {
		updates["triggerType"] = r.triggerType
	}
	if r.hasConfig && r.configDefined {
		updates["triggerConfig"] = r.config
	}
	if v, ok := c.args["prompt"]; ok {
		updates["prompt"] = v
	}
	if v, ok := c.args["enabled"]; ok {
		updates["enabled"] = v
	}
	if v, ok := c.args["model"]; ok {
		updates["model"] = truthyOrNil(v)
	}
	if v, ok := c.args["checks"]; ok {
		updates["checks"] = v
	}
	if v, ok := c.args["until"]; ok {
		updates["until"] = v
	}
	updated, err := tasks.Update(ctx, c.run.UserID, c.args["task_id"], updates)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return c.taskError(err, r.triggerType), nil
	}
	return dyn.Ordered{{Key: "success", Value: true}, {Key: "task", Value: updated}}, nil
}
