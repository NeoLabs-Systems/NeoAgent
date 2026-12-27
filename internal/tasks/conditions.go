package tasks

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// Conditions decide whether a routine runs once a trigger fired. They are
// stored as a tree: a group { match: "all"|"any", items: [...] } holds
// conditions { kind, ... } and further groups. Every kind is one entry in
// conditionKinds, as every trigger is one adapter; "not": true turns a
// condition around.

const (
	maxConditions     = 20
	maxConditionDepth = 3
	matchAll          = "all"
	matchAny          = "any"
	// conditionPatience is how long an occurrence waits for a condition that
	// cannot be read at the moment.
	conditionPatience = 15 * time.Minute
	conditionTimeout  = 30 * time.Second
)

// Verdicts on a condition.
const (
	conditionMet   = "met"
	conditionUnmet = "unmet"
	// conditionNeutral: the condition is about another trigger's event, so it
	// says nothing here and is left out.
	conditionNeutral = "not_applicable"
	conditionUnknown = "unknown"
	// conditionUnchecked: a preview does not spend a model call.
	conditionUnchecked = "not_checked"
)

type verdict struct {
	result string
	// detail is the value the verdict rests on, or what went wrong.
	detail string
}

func verdictOf(met bool, detail string) verdict {
	if met {
		return verdict{conditionMet, detail}
	}
	return verdict{conditionUnmet, detail}
}

func (v verdict) inverted() verdict {
	switch v.result {
	case conditionMet:
		v.result = conditionUnmet
	case conditionUnmet:
		v.result = conditionMet
	}
	return v
}

// conditionKind is one kind of condition.
type conditionKind struct {
	Kind string
	// ConfigHint tells the model how to write it.
	ConfigHint string
	Validate   func(r *Runtime, vc *validation, c *jsv.Object) (*jsv.Object, error)
	Summarize  func(r *Runtime, c *jsv.Object) string
	Check      func(ctx context.Context, s *conditionCheck, c *jsv.Object) verdict
	// Costly kinds are checked last, once the others left the answer open.
	Costly bool
}

var conditionKinds []*conditionKind

// Filled here: the kinds refer to the runtime, which reads the list.
func init() {
	conditionKinds = []*conditionKind{&timeCondition, &stateCondition, &eventCondition, &aiCondition}
}

func conditionKindOf(kind string) *conditionKind {
	if i := slices.IndexFunc(conditionKinds, func(k *conditionKind) bool { return k.Kind == kind }); i >= 0 {
		return conditionKinds[i]
	}
	return nil
}

// errConditions marks a save refused because of its conditions.
type errConditions struct{ err error }

func (e *errConditions) Error() string { return e.err.Error() }
func (e *errConditions) Unwrap() error { return e.err }

// IsConditionsError reports whether a save was refused because of its conditions.
func IsConditionsError(err error) bool {
	var refused *errConditions
	return errors.As(err, &refused)
}

// ConditionHints is how the model writes each kind of condition.
func ConditionHints() string {
	lines := make([]string, len(conditionKinds))
	for i, k := range conditionKinds {
		lines[i] = k.Kind + ": " + k.ConfigHint
	}
	return strings.Join(lines, "\n")
}

// ---- checking what a request sets ----------------------------------------------

// normalizeConditions checks the conditions of a request: a group, one
// condition, or a list that must hold together. nil means there are none.
func (r *Runtime) normalizeConditions(vc *validation, v any) (*jsv.Object, error) {
	var group *jsv.Object
	switch v := v.(type) {
	case nil:
		return nil, nil
	case []any:
		group = jsv.NewObject().Set("match", matchAll).Set("items", v)
	case *jsv.Object:
		if group = v; !v.Has("items") && v.Len() > 0 {
			group = jsv.NewObject().Set("match", matchAll).Set("items", []any{v})
		}
	default:
		return nil, &errConditions{errors.New("conditions must be { match, items }.")}
	}
	left := maxConditions
	out, err := r.normalizeGroup(vc, group, 1, &left)
	if err != nil {
		return nil, &errConditions{err}
	}
	return out, nil
}

func (r *Runtime) normalizeGroup(vc *validation, group *jsv.Object, depth int, left *int) (*jsv.Object, error) {
	if depth > maxConditionDepth {
		return nil, fmt.Errorf("Condition groups nest at most %d deep.", maxConditionDepth)
	}
	match := strings.ToLower(trimText(group.Val("match"), 10))
	if match == "" {
		match = matchAll
	}
	if match != matchAll && match != matchAny {
		return nil, errors.New(`A condition group's match must be "all" or "any".`)
	}
	list, ok := group.Val("items").([]any)
	if !ok && group.Val("items") != nil {
		return nil, errors.New("A condition group's items must be a list.")
	}
	items := []any{}
	for _, v := range list {
		o, ok := v.(*jsv.Object)
		if !ok {
			return nil, errors.New("Each condition must be an object { kind, ... }.")
		}
		var next *jsv.Object
		var err error
		if o.Has("items") {
			next, err = r.normalizeGroup(vc, o, depth+1, left)
		} else {
			if *left--; *left < 0 {
				return nil, fmt.Errorf("A routine takes at most %d conditions.", maxConditions)
			}
			next, err = r.normalizeCondition(vc, o)
		}
		if err != nil {
			return nil, err
		}
		if next != nil {
			items = append(items, next)
		}
	}
	if len(items) == 0 {
		return nil, nil
	}
	return jsv.NewObject().Set("match", match).Set("items", items), nil
}

func (r *Runtime) normalizeCondition(vc *validation, c *jsv.Object) (*jsv.Object, error) {
	name := jsv.Trim(jsv.Text(c.Val("kind")))
	kind := conditionKindOf(name)
	if kind == nil {
		known := make([]string, len(conditionKinds))
		for i, k := range conditionKinds {
			known[i] = k.Kind
		}
		return nil, fmt.Errorf("Unsupported condition kind: %q. Use one of: %s.", name, strings.Join(known, ", "))
	}
	settings, err := kind.Validate(r, vc, c)
	if err != nil {
		return nil, err
	}
	out := jsv.NewObject().Set("kind", name)
	if normalizeBoolean(c.Val("not"), false) {
		out.Set("not", true)
	}
	return out.Assign(settings), nil
}

// summarizeConditions is the conditions in a few words.
func (r *Runtime) summarizeConditions(node *jsv.Object) string {
	if node == nil {
		return ""
	}
	items, isGroup := node.Val("items").([]any)
	if !isGroup {
		kind := conditionKindOf(jsv.Text(node.Val("kind")))
		if kind == nil {
			return ""
		}
		text := kind.Summarize(r, node)
		if node.Val("not") == true {
			text = "not (" + text + ")"
		}
		return text
	}
	var parts []string
	for _, item := range objects(items) {
		text := r.summarizeConditions(item)
		if item.Has("items") && len(items) > 1 {
			text = "(" + text + ")"
		}
		parts = append(parts, text)
	}
	if node.Val("match") == matchAny {
		return strings.Join(parts, " or ")
	}
	return strings.Join(parts, " and ")
}

// ---- checking whether they hold ------------------------------------------------

// conditionCheck is one check of a task's conditions.
type conditionCheck struct {
	r       *Runtime
	userID  int64
	agentID string
	// trigger is the type that fired; event is what it told, nil for schedules.
	trigger string
	event   *jsv.Object
	now     time.Time
	// preview checks every condition and asks no model.
	preview bool
	// leaves are the conditions checked, notes what the run must judge itself.
	leaves []conditionLeaf
	notes  []string
}

type conditionLeaf struct {
	condition *jsv.Object
	path      string
	verdict
}

func costly(node *jsv.Object) bool {
	if items := objects(node.Val("items")); items != nil {
		return slices.ContainsFunc(items, costly)
	}
	kind := conditionKindOf(jsv.Text(node.Val("kind")))
	return kind != nil && kind.Costly
}

// holds answers for a condition or group; path names it in the tree.
func (s *conditionCheck) holds(ctx context.Context, node *jsv.Object, path string) string {
	if !node.Has("items") {
		kind := conditionKindOf(jsv.Text(node.Val("kind")))
		v := verdict{conditionUnknown, "This kind of condition is not supported."}
		if kind != nil {
			if v = kind.Check(ctx, s, node); node.Val("not") == true {
				v = v.inverted()
			}
		}
		s.leaves = append(s.leaves, conditionLeaf{node, path, v})
		return v.result
	}
	items := objects(node.Val("items"))
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return boolInt(costly(items[a])) - boolInt(costly(items[b])) })
	// One verdict settles the group; of the rest an open question outweighs
	// the others.
	settles, otherwise := conditionUnmet, conditionMet
	if node.Val("match") == matchAny {
		settles, otherwise = conditionMet, conditionUnmet
	}
	seen := map[string]bool{}
	for _, i := range order {
		result := s.holds(ctx, items[i], strings.TrimPrefix(path+"."+strconv.Itoa(i), "."))
		if seen[result] = true; result == settles && !s.preview {
			return result
		}
	}
	for _, result := range []string{settles, conditionUnknown, conditionUnchecked, otherwise} {
		if seen[result] {
			return result
		}
	}
	return conditionNeutral
}

// report lists checked conditions with their verdicts.
func (s *conditionCheck) report(results ...string) []any {
	out := []any{}
	for _, leaf := range s.leaves {
		if len(results) == 0 || slices.Contains(results, leaf.result) {
			out = append(out, jsv.NewObject().Set("path", leaf.path).Set("condition", leaf.condition).
				Set("summary", s.r.summarizeConditions(leaf.condition)).Set("result", leaf.result).Set("detail", orNil(leaf.detail)))
		}
	}
	return out
}

// checkConditions says whether the task may run for this firing: nil when it
// may, otherwise the result that ends it. notes are conditions no model could
// judge, left to the run itself.
func (r *Runtime) checkConditions(ctx context.Context, task *taskRow, agentID string, meta execMeta) (held *jsv.Object, notes []string) {
	conditions := jsv.ParseObject(task.Conditions.String)
	if conditions == nil || meta.manual || meta.catchUp || meta.resumedFromRunID != "" {
		return nil, nil
	}
	s := &conditionCheck{r: r, userID: task.UserID, agentID: agentID, trigger: meta.triggerType, event: eventData(meta.triggerPayload), now: r.now()}
	result := s.holds(ctx, conditions, "")
	if ctx.Err() != nil {
		return skippedResult("runtime_stopping"), nil
	}
	if result == conditionMet || result == conditionNeutral {
		return nil, s.notes
	}
	// What cannot be read now may be readable in a minute, so an event or a
	// one-time run waits for it a while.
	held, final := skippedResult("conditions_not_met"), true
	if result == conditionUnknown {
		held = skippedResult("condition_unreadable")
		due, ok := jsv.ParseDate(meta.scheduledAt)
		final = !meta.canWait() || !ok || r.now().Sub(due) > conditionPatience
	}
	held.Set("consumed", final)
	if err := r.repo.markSkipped(ctx, task.ID, jsv.NewObject().Set("at", jsv.ISO(r.now())).Set("reason", held.Val("reason")).
		Set("triggerType", meta.triggerType).Set("conditions", s.report(conditionUnmet, conditionUnknown))); err != nil {
		r.log.Error("mark task skipped failed", "task", task.ID, "error", err)
	}
	if result == conditionUnknown && final {
		r.record(ctx, lifecycle{userID: task.UserID, taskID: task.ID, name: orString(task.Name, fmt.Sprintf("Task %d", task.ID)),
			agentID: agentID, kind: "task_skipped", reason: "condition_unreadable", meta: meta})
	}
	r.emit(task.UserID, "tasks:task_skipped", jsv.NewObject().Set("taskId", float64(task.ID)).
		Set("reason", held.Val("reason")).Set("timestamp", jsv.ISO(r.now())))
	return held, nil
}

// consumed reports whether a held-back occurrence is over, not waiting.
func consumed(result any) bool {
	o, _ := result.(*jsv.Object)
	return o.Val("consumed") == true
}

// eventData is what a condition reads of a trigger's payload: the event
// itself, without the wrapper the run is shown.
func eventData(payload *jsv.Object) *jsv.Object {
	if payload == nil {
		return nil
	}
	for _, key := range []string{"triggerEvent", "webhook"} {
		if o, ok := payload.Val(key).(*jsv.Object); ok {
			return o
		}
	}
	return payload
}

// ---- time ------------------------------------------------------------------------

var clockPattern = regexp.MustCompile(`^([01]?\d|2[0-3]):([0-5]\d)$`)

var conditionDays = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// clockMinutes reads "HH:MM" as minutes of the day, -1 for none.
func clockMinutes(v any) (int, error) {
	text := jsv.Trim(jsv.Text(v))
	if text == "" {
		return -1, nil
	}
	m := clockPattern.FindStringSubmatch(text)
	if m == nil {
		return -1, fmt.Errorf("%q is not a time of day; write it as HH:MM.", text)
	}
	hours, _ := strconv.Atoi(m[1])
	minutes, _ := strconv.Atoi(m[2])
	return hours*60 + minutes, nil
}

func clockText(minutes int) any {
	if minutes < 0 {
		return nil
	}
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// weekday is a day as 0 (Monday) to 6.
func weekday(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }

func readDays(v any) ([]any, error) {
	list, _ := v.([]any)
	days := []any{}
	for i, name := range conditionDays {
		if slices.ContainsFunc(list, func(d any) bool {
			text := strings.ToLower(jsv.Trim(jsv.Text(d)))
			return len(text) >= 3 && text[:3] == name || d == float64(i+1)
		}) {
			days = append(days, name)
		}
	}
	if len(list) > 0 && len(days) == 0 {
		return nil, errors.New("days takes mon, tue, wed, thu, fri, sat and sun.")
	}
	if len(days) == len(conditionDays) {
		days = []any{}
	}
	return days, nil
}

var timeCondition = conditionKind{
	Kind:       "time",
	ConfigHint: `{ kind: "time", after?: "HH:MM", before?: "HH:MM", days?: ["mon", ...] }; the user's timezone; a window may cross midnight and then belongs to the day it starts on`,
	Validate: func(_ *Runtime, _ *validation, c *jsv.Object) (*jsv.Object, error) {
		after, err := clockMinutes(c.Val("after"))
		if err != nil {
			return nil, err
		}
		before, err := clockMinutes(c.Val("before"))
		if err != nil {
			return nil, err
		}
		days, err := readDays(c.Val("days"))
		if err != nil {
			return nil, err
		}
		if after < 0 && before < 0 && len(days) == 0 {
			return nil, errors.New("A time condition needs a time of day or weekdays.")
		}
		if after >= 0 && after == before {
			return nil, errors.New("A time window needs a start and an end that differ.")
		}
		return jsv.NewObject().Set("after", clockText(after)).Set("before", clockText(before)).Set("days", days), nil
	},
	Summarize: func(_ *Runtime, c *jsv.Object) string {
		days, _ := c.Val("days").([]any)
		names := make([]string, len(days))
		for i, d := range days {
			names[i] = jsv.String(d)
		}
		return strings.Join(slices.DeleteFunc([]string{when(c.Val("after"), "after "+str(c.Val("after"))),
			when(c.Val("before"), "before "+str(c.Val("before"))), when(len(names) > 0, "on "+strings.Join(names, ", "))},
			func(s string) bool { return s == "" }), " ")
	},
	Check: func(ctx context.Context, s *conditionCheck, c *jsv.Object) verdict {
		now := s.now.In(cmpZone(s.r.userZone(ctx, s.userID)))
		after, _ := clockMinutes(c.Val("after"))
		before, _ := clockMinutes(c.Val("before"))
		minutes, day := now.Hour()*60+now.Minute(), weekday(now)
		inside := (after < 0 || minutes >= after) && (before < 0 || minutes < before)
		if after >= 0 && before >= 0 && after > before { // across midnight
			inside = minutes >= after || minutes < before
			if minutes < before {
				day = (day + 6) % 7
			}
		}
		days, _ := c.Val("days").([]any)
		inside = inside && (len(days) == 0 || slices.Contains(days, any(conditionDays[day])))
		return verdictOf(inside, fmt.Sprintf("%s %02d:%02d", conditionDays[weekday(now)], now.Hour(), now.Minute()))
	},
}

func cmpZone(zone *time.Location) *time.Location {
	if zone == nil {
		return time.Local
	}
	return zone
}

// ---- the event -------------------------------------------------------------------

var eventCondition = conditionKind{
	Kind: "event",
	ConfigHint: `{ kind: "event", path: a value of the event ("subject"; "items.*.title" is any entry of a list), equals? or contains?/above?/below?, trigger?: only for events of this trigger type }; ` +
		"left out when the trigger that fired brings no such event, such as a schedule",
	Validate: func(r *Runtime, _ *validation, c *jsv.Object) (*jsv.Object, error) {
		path, err := requiredText(c.Val("path"), 300, "Choose which value of the event to look at.")
		if err != nil {
			return nil, err
		}
		trigger := trimText(c.Val("trigger"), 80)
		if trigger != "" && r.adapter(trigger) == nil {
			return nil, fmt.Errorf("Unsupported trigger type: %s.", trigger)
		}
		const kinds = condEquals | condContains | condRange
		cond, err := readCondition(c, "equals", kinds)
		if err != nil {
			return nil, err
		}
		if !cond.set() {
			return nil, errors.New("Say what the event's value must be: equals, contains, above or below.")
		}
		out := jsv.NewObject().Set("trigger", trigger).Set("path", path)
		cond.writeTo(out, "equals", kinds)
		return out, nil
	},
	Summarize: func(_ *Runtime, c *jsv.Object) string {
		return strings.ReplaceAll(summaryParts("event "+str(c.Val("path")), conditionOf(c, "equals").summary()...), " · ", " ")
	},
	Check: func(_ context.Context, s *conditionCheck, c *jsv.Object) verdict {
		wanted := jsv.Text(c.Val("trigger"))
		if s.event == nil || wanted != "" && wanted != s.trigger {
			return verdict{result: conditionNeutral}
		}
		cond := conditionOf(c, "equals")
		values := valuesAt(s.event, jsv.Text(c.Val("path")))
		shown := ""
		for _, value := range values {
			text := valueText(value)
			if cond.matches(text) {
				return verdictOf(true, shortValue(text))
			}
			shown = cmpText(shown, shortValue(text))
		}
		return verdictOf(false, shown)
	},
}

// valuesAt is jsonAt with "*" for every entry of a list.
func valuesAt(doc any, path string) []any {
	head, rest, found := strings.Cut(path, ".*")
	if !found || rest != "" && rest[0] != '.' {
		if value, ok := jsonAt(doc, path); ok && value != nil {
			return []any{value}
		}
		return nil
	}
	list, _ := jsonAt(doc, head)
	entries, _ := list.([]any)
	var out []any
	for _, entry := range entries {
		if rest == "" {
			out = append(out, entry)
		} else {
			out = append(out, valuesAt(entry, rest[1:])...)
		}
	}
	return out
}

func shortValue(text string) string {
	if jsv.Units(text) > sampleMaxText {
		return jsv.Slice(text, sampleMaxText) + "…"
	}
	return text
}

// ---- the present state -------------------------------------------------------------

// StateSpec lets a trigger that watches a value serve as a condition on it.
type StateSpec struct {
	// EqualsKey is the setting that names the wanted value.
	EqualsKey string
	// AnyValue: the settings may leave the value open; that something is there
	// is condition enough.
	AnyValue bool
	// Read tells whether what the settings describe holds now.
	Read func(ctx context.Context, src stateSource, config *jsv.Object) (stateReading, error)
}

// stateSource is what a state is read from: an account's tools or the web.
type stateSource struct {
	tool ToolFunc
	web  Web
}

type stateReading struct {
	met   bool
	value string
}

var stateCondition = conditionKind{
	Kind:       "state",
	ConfigHint: `{ kind: "state", type: a trigger type that watches a value (home_assistant_state_changed, web_watch in page or json mode, custom_integration), config: that trigger's settings with the wanted value }; read at the moment the trigger fires`,
	Validate: func(r *Runtime, vc *validation, c *jsv.Object) (*jsv.Object, error) {
		typ := jsv.Trim(jsv.Text(c.Val("type")))
		a := r.adapter(typ)
		if a == nil || a.Poll == nil || a.Poll.State == nil {
			var known []string
			for _, a := range r.adapterList {
				if a.Poll != nil && a.Poll.State != nil {
					known = append(known, a.Type)
				}
			}
			return nil, fmt.Errorf("A state condition reads one of: %s.", strings.Join(known, ", "))
		}
		config, err := a.Validate(vc, asObject(c.Val("config")))
		if err != nil {
			return nil, err
		}
		if config.Val("mode") == watchModeFeed {
			return nil, errors.New("A feed has no present state; use it as a trigger.")
		}
		if !a.Poll.State.AnyValue && !conditionOf(config, a.Poll.State.EqualsKey).set() {
			return nil, errors.New("Say what the value must be for the condition to hold.")
		}
		return jsv.NewObject().Set("type", typ).Set("config", config), nil
	},
	Summarize: func(r *Runtime, c *jsv.Object) string {
		return r.summarizeTrigger(jsv.Text(c.Val("type")), asObject(c.Val("config")))
	},
	Check: func(ctx context.Context, s *conditionCheck, c *jsv.Object) verdict {
		a := s.r.adapter(jsv.Text(c.Val("type")))
		if a == nil || a.Poll == nil || a.Poll.State == nil || !s.r.canPoll(a.Poll) {
			return verdict{conditionUnknown, "The source of this condition is not available."}
		}
		ctx, cancel := context.WithTimeout(ctx, conditionTimeout)
		defer cancel()
		config := asObject(c.Val("config"))
		src := stateSource{web: s.r.cfg.Web}
		if s.r.cfg.Integrations != nil {
			src.tool = s.r.accountTools(ctx, s.userID, s.agentID, config)
		}
		reading, err := a.Poll.State.Read(ctx, src, config)
		if err != nil {
			return verdict{conditionUnknown, shortValue(err.Error())}
		}
		return verdictOf(reading.met, shortValue(reading.value))
	},
}

// ---- in the owner's own words --------------------------------------------------------

// Judge decides whether something a person wrote holds.
type Judge interface {
	// Holds answers whether statement is true given facts, with a short reason.
	Holds(ctx context.Context, userID int64, agentID, statement, facts string) (holds bool, reason string, err error)
}

const maxJudgedFacts = 12_000

var aiCondition = conditionKind{
	Kind:       "ai",
	Costly:     true,
	ConfigHint: `{ kind: "ai", text: "what must be true, judged from the event and the time" }; costs a small model call each time a trigger fires, so prefer the other kinds where they can say it`,
	Validate: func(_ *Runtime, _ *validation, c *jsv.Object) (*jsv.Object, error) {
		text, err := requiredText(c.Val("text"), 1000, "Write what must be true for the routine to run.")
		if err != nil {
			return nil, err
		}
		return jsv.NewObject().Set("text", text), nil
	},
	Summarize: func(_ *Runtime, c *jsv.Object) string { return strconv.Quote(jsv.Text(c.Val("text"))) },
	Check: func(ctx context.Context, s *conditionCheck, c *jsv.Object) verdict {
		if s.preview {
			return verdict{result: conditionUnchecked}
		}
		statement := jsv.Text(c.Val("text"))
		facts := "Current time: " + s.now.In(cmpZone(s.r.userZone(ctx, s.userID))).Format("Monday 2006-01-02 15:04 -07:00")
		if s.event != nil {
			facts += "\n" + triggerEventText(s.event)
		}
		err := errors.New("no model")
		if s.r.cfg.Judge != nil {
			var holds bool
			var reason string
			judging, cancel := context.WithTimeout(ctx, conditionTimeout)
			holds, reason, err = s.r.cfg.Judge.Holds(judging, s.userID, s.agentID, statement, jsv.Slice(facts, maxJudgedFacts))
			cancel()
			if err == nil {
				return verdictOf(holds, shortValue(reason))
			}
		}
		if ctx.Err() == nil {
			s.r.log.Warn("condition left to the run", "error", err)
		}
		// The run judges it then: a model that is down must not decide that
		// nothing happened.
		rule := "Go on only if this is true: "
		if c.Val("not") == true {
			rule = "Go on only if this is not true: "
		}
		s.notes = append(s.notes, rule+statement)
		return verdictOf(c.Val("not") != true, "")
	},
}
