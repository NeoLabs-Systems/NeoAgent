package tasks

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// stubWeb answers every address with what the test last put there.
type stubWeb struct {
	mu    sync.Mutex
	pages map[string]string
	codes map[string]int
}

func (w *stubWeb) set(url, body string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pages == nil {
		w.pages = map[string]string{}
	}
	w.pages[url] = body
}

func (w *stubWeb) Fetch(_ context.Context, url string) (WebResponse, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	body, ok := w.pages[url]
	if !ok {
		return WebResponse{}, errors.New("unreachable")
	}
	status := 200
	if code, ok := w.codes[url]; ok {
		status = code
	}
	return WebResponse{Status: status, URL: url, Body: body}, nil
}

func (w *stubWeb) Read(ctx context.Context, url string) (WebPage, error) {
	resp, err := w.Fetch(ctx, url)
	return WebPage{URL: url, Title: "Page", Content: resp.Body}, err
}

// watchRuntime creates one web_watch routine and returns a poll that runs it
// once against the stub web, as the minute poller would.
func watchRuntime(t *testing.T, config *jsv.Object) (*stubWeb, *stubEngine, func()) {
	t.Helper()
	eng := &stubEngine{resp: RunResult{RunID: "run", Result: jsv.NewObject().Set("content", "ok")}}
	rt, _, _ := newTestRuntime(t, eng)
	web := &stubWeb{}
	rt.cfg.Web = web
	ctx := context.Background()
	if _, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().Set("name", "Watch").
		Set("triggerType", "web_watch").Set("triggerConfig", config).
		Set("taskConfig", jsv.NewObject().Set("prompt", "Tell me")).Set("enabled", true)); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	return web, eng, func() {
		rt.mu.Lock()
		clear(rt.polledAt)
		rt.mu.Unlock()
		if err := rt.pollTriggers(ctx); err != nil {
			t.Fatal(err)
		}
		rt.Wait()
	}
}

func runCount(eng *stubEngine) int {
	eng.mu.Lock()
	defer eng.mu.Unlock()
	return len(eng.runs)
}

func lastContext(eng *stubEngine) *jsv.Object {
	eng.mu.Lock()
	defer eng.mu.Unlock()
	ev, _ := eng.runs[len(eng.runs)-1].Context.Val("triggerEvent").(*jsv.Object)
	return ev
}

func TestWebWatchPageFiresOnChange(t *testing.T) {
	web, eng, poll := watchRuntime(t, jsv.NewObject().Set("url", "https://example.com/status"))
	steps := []struct {
		body string
		runs int
	}{
		{"All systems normal", 0}, // the first read is the baseline
		{"All  systems\nnormal", 0},
		{"Degraded performance", 1},
		{"Degraded performance", 1},
		{"All systems normal", 2},
	}
	for i, s := range steps {
		web.set("https://example.com/status", s.body)
		poll()
		if got := runCount(eng); got != s.runs {
			t.Fatalf("step %d (%q): runs = %d, want %d", i, s.body, got, s.runs)
		}
	}
	if got := jsv.Text(lastContext(eng).Val("content")); got != "All systems normal" {
		t.Errorf("run saw %q", got)
	}
}

func TestWebWatchJSONFiresOnceWhenTheValueCrosses(t *testing.T) {
	web, eng, poll := watchRuntime(t, jsv.NewObject().Set("url", "https://shop.example/api").Set("mode", "json").
		Set("path", "product.price").Set("below", 100))
	for i, s := range []struct {
		price string
		runs  int
	}{
		{"129", 0}, {"119", 0}, {"95", 1}, {"89", 1}, {"120", 1}, {"99", 2},
	} {
		web.set("https://shop.example/api", `{"product":{"price":`+s.price+`}}`)
		poll()
		if got := runCount(eng); got != s.runs {
			t.Fatalf("step %d (price %s): runs = %d, want %d", i, s.price, got, s.runs)
		}
	}
	if got := jsv.Number(lastContext(eng).Val("value")); got != 99 {
		t.Errorf("run saw value %v", got)
	}
}

func feedXML(items ...[2]string) string {
	var b strings.Builder
	b.WriteString(`<rss><channel><title>Blog</title>`)
	for _, it := range items {
		b.WriteString(`<item><guid>` + it[0] + `</guid><title>` + it[0] + `</title><pubDate>` + it[1] + `</pubDate></item>`)
	}
	b.WriteString(`</channel></rss>`)
	return b.String()
}

func TestWebWatchFeedHandsNewItemsToOneRun(t *testing.T) {
	web, eng, poll := watchRuntime(t, jsv.NewObject().Set("url", "https://blog.example/feed").Set("mode", "feed").Set("contains", "release"))
	old := [2]string{"old release", "Mon, 01 Dec 2026 10:00:00 GMT"}
	web.set("https://blog.example/feed", feedXML(old))
	poll()
	web.set("https://blog.example/feed", feedXML(old,
		[2]string{"new release 1", "Tue, 02 Dec 2026 10:00:00 GMT"},
		[2]string{"coffee notes", "Tue, 02 Dec 2026 11:00:00 GMT"},
		[2]string{"new release 2", "Tue, 02 Dec 2026 12:00:00 GMT"}))
	poll()
	poll()
	if got := runCount(eng); got != 1 {
		t.Fatalf("runs = %d, want 1", got)
	}
	items, _ := lastContext(eng).Val("items").([]any)
	if len(items) != 2 {
		t.Fatalf("items = %v, want the two releases", items)
	}
}

func TestWebWatchRefusesWhatItCannotRead(t *testing.T) {
	eng := &stubEngine{}
	rt, _, _ := newTestRuntime(t, eng)
	for _, config := range []*jsv.Object{
		jsv.NewObject(),
		jsv.NewObject().Set("url", "http://127.0.0.1/admin"),
		jsv.NewObject().Set("url", "https://example.com").Set("path", "a.b"),
		jsv.NewObject().Set("url", "https://example.com").Set("below", 5),
		jsv.NewObject().Set("url", "https://example.com").Set("mode", "json").Set("equals", "x").Set("below", 5),
	} {
		if _, err := rt.CreateTask(context.Background(), 1, "main", jsv.NewObject().Set("name", "W").
			Set("triggerType", "web_watch").Set("triggerConfig", config).
			Set("taskConfig", jsv.NewObject().Set("prompt", "p"))); err == nil {
			t.Errorf("%s was accepted", jsv.Stringify(config))
		}
	}
}

func TestEdgeRowsFireOnlyWhenTheConditionStartsHolding(t *testing.T) {
	ctx := jsv.NewObject()
	cases := []struct {
		conditioned, matched bool
		checkpoint           string
		fires                bool
	}{
		{false, true, "", true},
		{true, true, "idle:a", true},
		{true, true, "match:a", false},
		{true, false, "match:a", false},
	}
	for _, c := range cases {
		rows := edgeRows(c.conditioned, c.matched, "b", c.checkpoint, time.Now().String(), ctx)
		if got := !rows[0].Silent; got != c.fires {
			t.Errorf("%+v: fires = %v", c, got)
		}
	}
	cond := valueCondition{above: 10.0}
	if !cond.matches("11") || cond.matches("10") || cond.matches("ten") {
		t.Error("range condition misread")
	}
	if !(valueCondition{contains: "Down"}).matches("server is down") {
		t.Error("contains must ignore case")
	}
}
