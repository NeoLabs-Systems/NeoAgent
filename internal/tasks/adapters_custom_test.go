package tasks

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// poll runs one check against an answer and returns the data of what is new
// and the checkpoint to keep.
func pollCustom(t *testing.T, answer, checkpoint string) (string, string) {
	t.Helper()
	config := jsv.NewObject().Set("provider", "custom_shop").Set("trigger", "new_order")
	rows, err := fetchCustomRows(func(name string, _ *jsv.Object) (any, error) {
		if name != "custom_shop__poll" {
			t.Fatalf("called %s", name)
		}
		return jsv.Decode([]byte(answer))
	}, config, checkpoint, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		return "", checkpoint
	}
	if rows[0].Silent {
		return "silent", rows[0].Fingerprint
	}
	var data []string
	for _, item := range objects(dig(rows[0].Context, "triggerEvent", "items")) {
		data = append(data, jsv.String(item.Val("data")))
	}
	return strings.Join(data, ","), rows[0].Fingerprint
}

func list(ids ...string) string {
	items := make([]string, len(ids))
	for i, id := range ids {
		items[i] = fmt.Sprintf(`{"id":%q,"data":%q}`, id, id)
	}
	return `{"single":false,"items":[` + strings.Join(items, ",") + `]}`
}

func TestCustomTriggerFindsWhatIsNew(t *testing.T) {
	single := func(state string) string { return strings.Replace(list(state), "false", "true", 1) }
	for name, steps := range map[string][][2]string{
		"newest first":                {{list("b", "a"), "silent"}, {list("c", "b", "a"), "c"}, {list("c", "b", "a"), ""}},
		"starts empty":                {{list(), "silent"}, {list("a"), "a"}},
		"last item deleted":           {{list("a", "b"), "silent"}, {list("a"), ""}, {list("a", "c", "d"), "c,d"}},
		"item comes back":             {{list("a", "b"), "silent"}, {list("b", "c"), "c"}, {list("a", "b", "c"), ""}},
		"one value, back and forth":   {{single("on"), "silent"}, {single("on"), ""}, {single("off"), "off"}, {single("on"), "on"}},
		"the same id twice is one":    {{list(), "silent"}, {list("a", "a"), "a"}},
		"a value that becomes a list": {{single("a"), "silent"}, {list("a", "b"), "b"}},
	} {
		t.Run(name, func(t *testing.T) {
			checkpoint, got := "", ""
			for i, step := range steps {
				if got, checkpoint = pollCustom(t, step[0], checkpoint); got != step[1] {
					t.Fatalf("check %d found %q, want %q", i+1, got, step[1])
				}
			}
		})
	}
}

func TestCustomTriggerBoundsWhatARunGets(t *testing.T) {
	_, checkpoint := pollCustom(t, list(), "")
	ids := make([]string, 100)
	for i := range ids {
		ids[i] = fmt.Sprintf("i%d", i)
	}
	got, next := pollCustom(t, list(ids...), checkpoint)
	if n := len(strings.Split(got, ",")); n != customMaxItems {
		t.Errorf("a run got %d items", n)
	}
	if again, _ := pollCustom(t, list(ids...), next); again != "" {
		t.Errorf("reported again: %s", again)
	}
	if got, _ := pollCustom(t, list(strings.Repeat("x", 1<<20)), checkpoint); len(got) > customMaxContext+10 {
		t.Errorf("a run got %d bytes", len(got))
	}
}

func TestCustomTriggerReportsFailures(t *testing.T) {
	_, err := fetchCustomRows(func(string, *jsv.Object) (any, error) {
		return jsv.Decode([]byte(`{"error":"Shop refused this request (HTTP 403)."}`))
	}, jsv.NewObject().Set("provider", "custom_shop"), "", time.Now())
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("got %v", err)
	}
}

// A condition belongs to the task: what the integration answers is the same.
func TestCustomTriggerConditions(t *testing.T) {
	single := func(data string) string {
		return `{"single":true,"items":[{"id":` + fmt.Sprintf("%q", data) + `,"data":` + data + `}]}`
	}
	count := func(n string) string { return single(`[{"count":` + n + `}]`) }
	items := func(prices ...string) string {
		out := make([]string, len(prices))
		for i, p := range prices {
			out[i] = fmt.Sprintf(`{"id":"%d","data":{"price":%s}}`, i, p)
		}
		return `{"single":false,"items":[` + strings.Join(out, ",") + `]}`
	}
	for name, c := range map[string]struct {
		path  string
		set   []any
		steps [][2]string
	}{
		"fires when it falls below, once": {"0.count", []any{"below", 20.0},
			[][2]string{{count("30"), "silent"}, {count("19"), "19"}, {count("12"), ""}, {count("20"), "silent"}, {count("5"), "5"}}},
		"an empty answer in between changes nothing": {"0.count", []any{"below", 20.0},
			[][2]string{{count("30"), "silent"}, {count("19"), "19"}, {`{"single":true,"items":[]}`, ""}, {count("18"), ""}}},
		"already below at the start": {"0.count", []any{"below", 20.0}, [][2]string{{count("3"), ""}, {count("4"), ""}}},
		"no number is not below":     {"0.count", []any{"below", 20.0}, [][2]string{{count("30"), "silent"}, {count(`""`), "silent"}, {count("null"), "silent"}}},
		"equals":                     {"0.count", []any{"equals", "open"}, [][2]string{{count(`"shut"`), "silent"}, {count(`"open"`), "open"}}},
		"a value without a condition": {"0.count", nil,
			[][2]string{{count("1"), "1"}, {single(`[{"count":1,"at":"later"}]`), ""}, {count("2"), "2"}}},
		"list: only what matches, also later": {"price", []any{"below", 10.0},
			[][2]string{{items("5", "20"), "silent"}, {items("5", "20", "30"), ""}, {items("5", "9", "30", "8"), `{"price":9},{"price":8}`}, {items("5", "9", "30", "8"), ""}}},
	} {
		t.Run(name, func(t *testing.T) {
			config := jsv.NewObject().Set("provider", "custom_shop").Set("trigger", "t").Set("path", c.path)
			for i := 0; i < len(c.set); i += 2 {
				config.Set(c.set[i].(string), c.set[i+1])
			}
			checkpoint := ""
			for i, step := range c.steps {
				rows, err := fetchCustomRows(func(string, *jsv.Object) (any, error) { return jsv.Decode([]byte(step[0])) }, config, checkpoint, time.Now())
				if err != nil {
					t.Fatal(err)
				}
				got := ""
				if len(rows) == 1 && rows[0].Fingerprint != checkpoint {
					row := rows[0]
					if checkpoint = row.Fingerprint; row.Silent {
						got = "silent"
					} else if list := objects(dig(row.Context, "triggerEvent", "items")); len(list) > 0 {
						var data []string
						for _, item := range list {
							data = append(data, jsv.Stringify(item.Val("data")))
						}
						got = strings.Join(data, ",")
					} else {
						got = jsv.Text(dig(row.Context, "triggerEvent", "value"))
					}
				}
				// Keeping to pass only moves the checkpoint.
				if got == "silent" && step[1] == "" {
					got = ""
				}
				if i == 0 && step[1] == "" {
					continue // the runtime never fires on the first check
				}
				if got != step[1] {
					t.Fatalf("check %d: %q, want %q", i+1, got, step[1])
				}
			}
		})
	}

	config := jsv.NewObject().Set("provider", "custom_shop").Set("path", "gone").Set("below", 1.0)
	if _, err := fetchCustomRows(func(string, *jsv.Object) (any, error) { return jsv.Decode([]byte(count("1"))) }, config, "", time.Now()); err == nil || !strings.Contains(err.Error(), `"gone"`) {
		t.Errorf("a missing value: %v", err)
	}
}

// Every path offered must lead back to its value.
func TestSampleValuesNameTheirPaths(t *testing.T) {
	doc, err := jsv.Decode([]byte(`{"long":[1,2],"a.b":{"/c":"x"},"":true,"n":null,"deep":{"list":[{"count":4}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	values := sampleValues(doc)
	if got := fmt.Sprint(values); got != `[{/ true} {n null} {long.0 1} {long.1 2} {/a.b/~1c x} {deep.list.0.count 4}]` {
		t.Errorf("got %s", got)
	}
	for _, v := range values {
		if at, ok := jsonAt(doc, v.Path); !ok || valueText(at) != v.Value {
			t.Errorf("%q leads to %v", v.Path, at)
		}
	}
	many := make([]any, 5000)
	for i := range many {
		many[i] = strings.Repeat("x", 500)
	}
	if got := sampleValues(many); len(got) != sampleMaxValues || len(got[0].Value) > sampleMaxText+10 {
		t.Errorf("%d values of %d bytes", len(got), len(got[0].Value))
	}
}
