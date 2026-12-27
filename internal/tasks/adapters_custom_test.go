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
