package tasks

import (
	"errors"
	"math"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// A watched value — a Home Assistant state, a JSON field, a page — can carry
// a condition. With one, its trigger fires when the value starts passing it,
// not on every reading while it keeps passing; without one, every change
// fires.

// conditionKinds are the tests a trigger offers.
type conditionKinds uint8

const (
	condEquals conditionKinds = 1 << iota
	condContains
	condRange
)

// valueCondition is a test a watched value passes or fails. Above and below
// are nil when unset.
type valueCondition struct {
	equals, contains string
	above, below     any
}

func (c valueCondition) set() bool {
	return c.equals != "" || c.contains != "" || c.above != nil || c.below != nil
}

// matches tests a value: equality is exact, contains ignores case, and a
// range needs the value to read as a number.
func (c valueCondition) matches(value string) bool {
	if c.equals != "" {
		return value == c.equals
	}
	if c.contains != "" && !strings.Contains(strings.ToLower(value), strings.ToLower(c.contains)) {
		return false
	}
	numeric := jsv.Number(value)
	if jsv.Trim(value) == "" {
		numeric = math.NaN() // JavaScript reads empty text as 0
	}
	if c.above != nil && !(numeric > jsv.Number(c.above)) {
		return false
	}
	if c.below != nil && !(numeric < jsv.Number(c.below)) {
		return false
	}
	return true
}

// conditionOf is the condition stored in a trigger's settings, the equality
// test under equalsKey.
func conditionOf(config *jsv.Object, equalsKey string) valueCondition {
	return valueCondition{
		equals: jsv.Text(config.Val(equalsKey)), contains: jsv.Text(config.Val("contains")),
		above: config.Val("above"), below: config.Val("below"),
	}
}

// readCondition checks the condition a request sets, allowing only kinds.
func readCondition(config *jsv.Object, equalsKey string, kinds conditionKinds) (valueCondition, error) {
	var c valueCondition
	var err error
	c.equals = trimText(pick(config, equalsKey, toSnake(equalsKey)), 200)
	c.contains = trimText(config.Val("contains"), 200)
	if c.above, err = optionalNumber(config.Val("above")); err != nil {
		return c, err
	}
	if c.below, err = optionalNumber(config.Val("below")); err != nil {
		return c, err
	}
	hasRange := c.above != nil || c.below != nil
	switch {
	case c.equals != "" && kinds&condEquals == 0:
		return c, errors.New("This trigger cannot compare for an exact value; use contains instead.")
	case c.contains != "" && kinds&condContains == 0:
		return c, errors.New("This trigger cannot test for contained text.")
	case hasRange && kinds&condRange == 0:
		return c, errors.New("This trigger cannot test a numeric range.")
	case c.equals != "" && (hasRange || c.contains != ""):
		return c, errors.New("Use either a target value or a contains/range test, not both.")
	}
	return c, nil
}

// writeTo stores the condition's allowed kinds in a trigger's settings.
func (c valueCondition) writeTo(out *jsv.Object, equalsKey string, kinds conditionKinds) {
	if kinds&condEquals != 0 {
		out.Set(equalsKey, c.equals)
	}
	if kinds&condContains != 0 {
		out.Set("contains", c.contains)
	}
	if kinds&condRange != 0 {
		out.Set("above", c.above).Set("below", c.below)
	}
}

// summary is the condition in a few words, for a trigger's summary.
func (c valueCondition) summary() []any {
	return []any{when(c.equals, "is "+c.equals), when(c.contains, "contains "+c.contains),
		when(c.above != nil, "above "+str(c.above)), when(c.below != nil, "below "+str(c.below))}
}

// edgeRows is the row a poll reports for a watched value identified by id.
// A value that fails the condition, or keeps passing it, only moves the
// checkpoint; one that starts passing it fires with ctx. Without a condition
// every new id fires.
func edgeRows(conditioned, matched bool, id, checkpoint, timestamp string, ctx *jsv.Object) []Row {
	kind := "idle"
	if matched {
		kind = "match"
	}
	row := Row{Fingerprint: kind + ":" + id, Timestamp: timestamp}
	if !matched || (conditioned && strings.HasPrefix(checkpoint, "match:")) {
		row.Silent = true
	} else {
		row.Context = ctx
	}
	return []Row{row}
}

// valueText is a JSON value as a condition reads it.
func valueText(v any) string {
	if text, ok := v.(string); ok {
		return text
	}
	return jsv.Stringify(v)
}

// toSnake is the snake_case spelling a request may use for a camelCase key.
func toSnake(key string) string {
	var b strings.Builder
	for _, r := range key {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('_')
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}
