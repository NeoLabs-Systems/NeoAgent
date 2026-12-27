package tasks

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// customProviderPrefix and customPollTool are how integrations people add
// themselves are named (package integrations/custom): their provider key and
// the tool that reads a trigger's current items.
const customProviderPrefix = "custom_"

func customPollTool(providerKey string) string { return providerKey + "__poll" }

const (
	customDefaultInterval = 60
	customMinInterval     = 5
	customMaxInterval     = 1440
	// customSeen is how many items of a list the checkpoint remembers.
	customSeen = 500
	// customMaxItems and customMaxContext (UTF-16 units of JSON) bound what
	// one run is given.
	customMaxItems   = 25
	customMaxContext = 40_000
)

// customIntegrationAdapter watches an API someone described in an integration
// of their own. The integration answers with the items it sees now; what is
// new is decided here, by remembering the ids of the items already seen. So it
// does not matter in which order an API lists things, whether they carry a
// time, or whether old ones disappear.
var customIntegrationAdapter = Adapter{
	Type: "custom_integration", Label: "Custom Integration", ProviderPrefix: customProviderPrefix, AppKey: "api",
	ConfigHint: "{ connectionId, trigger: id of one of the integration's triggers, params?: the trigger's parameters, checkIntervalMinutes?: 5-1440 (60), " +
		`path?: where a value is in the trigger's data ("stats.0.count"), equals? or contains?/above?/below?: condition on that value }; ` +
		"each run receives the items that are new since the last check; with a condition only items that meet it, and a single watched value fires when it starts meeting it",
	Validate: func(vc *validation, config *jsv.Object) (*jsv.Object, error) {
		c, err := vc.findConnection(config, "api", func(key string) bool { return strings.HasPrefix(key, customProviderPrefix) })
		if err != nil {
			return nil, err
		}
		trigger, err := requiredText(config.Val("trigger"), 40, "Choose one of the integration's triggers.")
		if err != nil {
			return nil, err
		}
		params := jsv.NewObject()
		given := asObject(config.Val("params"))
		for _, key := range given.Keys() {
			if v := given.Val(key); v != nil && v != "" {
				params.Set(key, v)
			}
		}
		if err := vc.checkCustomTrigger(c.Provider, trigger, params); err != nil {
			return nil, err
		}
		cond, err := readCondition(config, "equals", condEquals|condContains|condRange)
		if err != nil {
			return nil, err
		}
		out := jsv.NewObject().Set("connectionId", float64(c.ID)).Set("accountEmail", c.email()).Set("provider", c.Provider).
			Set("trigger", trigger).Set("params", params).
			Set("checkIntervalMinutes", float64(boundedInteger(orDefaultInterval(pick(config, "checkIntervalMinutes", "check_interval_minutes")),
				customDefaultInterval, customMinInterval, customMaxInterval))).
			Set("path", trimText(config.Val("path"), 300))
		cond.writeTo(out, "equals", condEquals|condContains|condRange)
		return out, nil
	},
	Summarize: func(config *jsv.Object) string {
		parts := []any{strings.TrimPrefix(str(config.Val("provider")), customProviderPrefix), config.Val("trigger"), config.Val("path")}
		parts = append(parts, conditionOf(config, "equals").summary()...)
		return summaryParts("Custom integration", append(parts, fmt.Sprintf("every %s min", str(config.Val("checkIntervalMinutes"))))...)
	},
	Poll: &Poll{
		IntervalMinutes: func(config *jsv.Object) float64 {
			if n := jsv.Number(config.Val("checkIntervalMinutes")); !math.IsNaN(n) && n >= customMinInterval {
				return n
			}
			return customDefaultInterval
		},
		Cursor:    "list",
		FetchRows: fetchCustomRows,
		Sample:    sampleCustom,
		State:     &StateSpec{EqualsKey: "equals", AnyValue: true, Read: customNow},
	},
}

// orDefaultInterval keeps an interval that was not given from reading as 0.
func orDefaultInterval(v any) any {
	if jsv.Truthy(v) {
		return v
	}
	return float64(customDefaultInterval)
}

// readCustom asks the integration for the trigger's current items. single says
// the trigger watches one value rather than a list.
func readCustom(tool ToolFunc, config *jsv.Object) (items []*jsv.Object, single bool, err error) {
	answer, err := tool(customPollTool(str(config.Val("provider"))), args("trigger", config.Val("trigger"), "params", config.Val("params")))
	if err != nil {
		return nil, false, err
	}
	list, ok := dig(answer, "items").([]any)
	if !ok {
		message := str(dig(answer, "error"))
		if message == "" || message == "no_provider_support" {
			message = "The integration is not available."
		}
		return nil, false, errors.New(message)
	}
	return objects(list), dig(answer, "single") == true, nil
}

// sampleCustom is the data a condition's path starts from: the first item's.
func sampleCustom(tool ToolFunc, config *jsv.Object) (any, error) {
	items, _, err := readCustom(tool, config)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, errNothingToSample
	}
	return items[0].Val("data"), nil
}

// customNow tells whether the integration has an item now that meets the
// condition; without one, whether it has any.
func customNow(_ context.Context, src stateSource, config *jsv.Object) (stateReading, error) {
	items, single, err := readCustom(src.tool, config)
	if err != nil {
		return stateReading{}, err
	}
	path, cond := jsv.Text(config.Val("path")), conditionOf(config, "equals")
	if path == "" && !cond.set() {
		return stateReading{len(items) > 0, fmt.Sprint(len(items))}, nil
	}
	reading := stateReading{}
	for _, item := range items {
		value, ok := jsonAt(item.Val("data"), path)
		if !ok {
			if single {
				return reading, fmt.Errorf("The integration's answer has nothing at %q.", path)
			}
			continue
		}
		text := valueText(value)
		if value != nil && cond.matches(text) {
			return stateReading{true, text}, nil
		}
		reading.value = cmpText(reading.value, text)
	}
	return reading, nil
}

// fetchCustomRows returns at most one row: everything new since the last
// check, with the checkpoint that remembers it. The first check only takes
// stock, so a task does not start with everything that is already there.
//
// The task may narrow this to a value at a path and a condition on it. In a
// list only items that meet the condition count, so one that meets it later is
// new then.
func fetchCustomRows(tool ToolFunc, config *jsv.Object, checkpoint string, now time.Time) ([]Row, error) {
	items, single, err := readCustom(tool, config)
	if err != nil {
		return nil, err
	}
	path, cond := jsv.Text(config.Val("path")), conditionOf(config, "equals")
	if single && (path != "" || cond.set()) {
		if len(items) == 0 {
			return nil, nil // nothing to judge; the last state stands
		}
		return watchCustomValue(items[0], path, cond, config, checkpoint, now)
	}
	if cond.set() {
		items = slices.DeleteFunc(items, func(item *jsv.Object) bool {
			value, ok := jsonAt(item.Val("data"), path)
			return !ok || !cond.matches(valueText(value))
		})
	}

	current := make([]string, 0, len(items))
	var fresh []*jsv.Object
	seen := strings.Split(strings.TrimPrefix(checkpoint, customCheckpoint), ",")
	for _, item := range items {
		mark := itemMark(str(item.Val("id")))
		if slices.Contains(current, mark) {
			continue
		}
		current = append(current, mark)
		if !slices.Contains(seen, mark) {
			fresh = append(fresh, item)
		}
	}
	first := !strings.HasPrefix(checkpoint, customCheckpoint)
	if !first && len(fresh) == 0 {
		return nil, nil
	}
	// A list remembers what left it, so an item that comes back is not news. A
	// single watched value is compared with its last state only.
	if !first && !single {
		for _, mark := range seen {
			if len(current) >= customSeen {
				break
			}
			if mark != "" && !slices.Contains(current, mark) {
				current = append(current, mark)
			}
		}
	}
	row := Row{Fingerprint: customCheckpoint + strings.Join(current, ","), Timestamp: jsv.ISO(now), Silent: first}
	if first {
		return []Row{row}, nil
	}
	list, size := []any{}, 0
	for _, item := range fresh {
		data := item.Val("data")
		text := jsv.Stringify(data)
		size += jsv.Units(text)
		if len(list) == customMaxItems || len(list) > 0 && size > customMaxContext {
			break
		}
		if size > customMaxContext { // one huge item: its start
			data = jsv.Slice(text, customMaxContext) + "…"
		}
		entry := jsv.NewObject().Set("data", data)
		if ts := item.Val("timestamp"); jsv.Truthy(ts) {
			entry.Set("timestamp", ts)
		}
		list = append(list, entry)
	}
	pairs := []any{"eventType", config.Val("trigger"), "count", float64(len(fresh)), "items", list}
	if left := len(fresh) - len(list); left > 0 {
		pairs = append(pairs, "omitted", float64(left))
	}
	row.Context = event(str(config.Val("provider")), pairs...)
	return []Row{row}, nil
}

// watchCustomValue reports the value at path of a trigger that watches one
// thing: each change of it, or with a condition when it starts meeting it.
func watchCustomValue(item *jsv.Object, path string, cond valueCondition, config *jsv.Object, checkpoint string, now time.Time) ([]Row, error) {
	value, ok := jsonAt(item.Val("data"), path)
	if !ok {
		return nil, fmt.Errorf("The integration's answer has nothing at %q.", path)
	}
	text := valueText(value)
	shown := value
	if jsv.Units(text) > customMaxContext {
		shown = jsv.Slice(text, customMaxContext) + "…"
	}
	return edgeRows(cond.set(), cond.matches(text), itemMark(text), checkpoint, jsv.ISO(now),
		event(str(config.Val("provider")), "eventType", config.Val("trigger"), "path", orNil(path), "value", shown)), nil
}

// customCheckpoint starts the checkpoints fetchCustomRows writes.
const customCheckpoint = "seen:"

// itemMark is an item's id in the checkpoint, short and without separators.
func itemMark(id string) string {
	sum := sha256.Sum256([]byte(id))
	return base64.RawURLEncoding.EncodeToString(sum[:8])
}
