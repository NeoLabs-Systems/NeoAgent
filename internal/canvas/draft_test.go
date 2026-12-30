package canvas

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// live is what the page of a canvas gets to see.
type live struct {
	Making  bool
	Version Version
	Build   *struct{ Key string }
}

type drafting struct {
	*fixture
	agent   *AgentTools
	id      string
	page    page
	changed <-chan struct{}
}

func openedByAPage(t *testing.T) *drafting {
	t.Helper()
	d := &drafting{fixture: setup(t)}
	d.agent = &AgentTools{Service: d.service, Keep: func(context.Context, int64, File) (string, error) { return "/kept", nil }}
	d.id = d.create(t)
	api, browser := serve(t, d.fixture)
	d.page = browser()
	d.page.do(t, "GET", "/canvas/"+d.id+"/?ticket="+api.access.issue(1, d.id, true), "")
	changed, stop := d.service.watch.add(d.id)
	t.Cleanup(stop)
	d.changed = changed
	return d
}

// TestStoppedBeforeAnything: a canvas nobody works on any more does not say that
// something is coming.
func TestStoppedBeforeAnything(t *testing.T) {
	d := openedByAPage(t)
	by := Caller{Owner: Owner{UserID: 1, AgentID: "a"}, RunID: "stopped"}
	made, err := d.agent.Open(t.Context(), by, OpenRequest{Kind: "notes", Title: "Mine"})
	if err != nil {
		t.Fatal(err)
	}
	if !d.service.unfinished(made.ID) {
		t.Error("a canvas that was just opened for work is finished")
	}
	if d.service.RunEnded("stopped"); d.service.unfinished(made.ID) {
		t.Error("the canvas waits for a run that is over")
	}
}

// look loads the state as the page does, and the text of what is shown.
func (d *drafting) look(t *testing.T) (live, string) {
	t.Helper()
	status, _, body := d.page.do(t, "GET", "/canvas/"+d.id+"/state", "")
	var seen live
	if err := json.Unmarshal([]byte(body), &seen); err != nil || status != http.StatusOK {
		t.Fatalf("state %d: %s", status, body)
	}
	if seen.Build == nil {
		return seen, ""
	}
	status, _, text := d.page.do(t, "GET", "/canvas/"+d.id+"/build/"+seen.Build.Key+"/main", "")
	if status != http.StatusOK {
		t.Fatalf("asset %d: %s", status, text)
	}
	return seen, text
}

// until waits for a text to be on show.
func (d *drafting) until(t *testing.T, want string) live {
	t.Helper()
	limit := time.After(5 * time.Second)
	for {
		seen, text := d.look(t)
		if text == want {
			return seen
		}
		select {
		case <-d.changed:
		case <-limit:
			t.Fatalf("the page shows %q, want %q", text, want)
		}
	}
}

func TestPageSeesWhatTheAgentIsWriting(t *testing.T) {
	t.Parallel()
	d := openedByAPage(t)
	by := Caller{Owner: Owner{UserID: 1, AgentID: "ada"}, RunID: "run"}
	if seen, _ := d.look(t); seen.Making {
		t.Error("nobody is at work yet")
	}
	d.agent.Draft(t.Context(), by, "half-an-i", write("one"))
	d.agent.Draft(t.Context(), by, d.id, write("one"))
	if seen := d.until(t, "one"); !seen.Making || seen.Version.Number != 0 {
		t.Errorf("a first draft is shown as %+v", seen)
	}
	d.agent.Draft(t.Context(), by, "", write("one broken"))
	d.agent.Draft(t.Context(), by, "", write("one two"))
	d.until(t, "one two")

	answer, err := d.agent.Edit(t.Context(), by, d.id, write("one two three"))
	if err != nil || answer.Version != 1 {
		t.Fatalf("%+v, %v", answer, err)
	}
	if seen, text := d.look(t); !seen.Making || seen.Version.Number != 1 || text != "one two three" {
		t.Errorf("between two versions the page shows %q as %+v", text, seen)
	}
	// What an agent works on is stored only once it is whole.
	if state, err := d.service.Open(t.Context(), 1, d.id, 0); err != nil || len(state.Versions) != 1 {
		t.Errorf("%+v, %v", state, err)
	}

	d.agent.Draft(t.Context(), by, d.id, write("never finished"))
	d.until(t, "never finished")
	d.agent.RunEnded("another")
	if seen, _ := d.look(t); !seen.Making {
		t.Error("the end of another run ends this one's work")
	}
	d.agent.RunEnded("run")
	if seen, text := d.look(t); seen.Making || text != "one two three" {
		t.Errorf("after the run the page shows %q as %+v", text, seen)
	}
}

func TestDraftsNeedSomebodyWhoLooks(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	agent := &AgentTools{Service: f.service}
	agent.Draft(t.Context(), Caller{Owner: Owner{UserID: 1}, RunID: "run"}, id, write("one"))
	if f.service.drafts.open[id].stop != nil {
		t.Error("a draft is drawn for nobody")
	}
	if len(f.events) == 0 || f.events[len(f.events)-1]["runs"] == nil {
		t.Error("the app does not hear that the canvas is worked on")
	}
}

func TestACanvasIsUnfinishedWhileAnyRunIsAtIt(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	var over atomic.Value
	over.Store("")
	f.service.cfg.Working = func(run string) bool { return run != over.Load() }
	agent := &AgentTools{Service: f.service}
	draft := func(run, helper string) {
		agent.Draft(t.Context(), Caller{Owner: Owner{UserID: 1}, RunID: run, HelperID: helper}, id, write("one"))
	}
	draft("run", "helper")
	agent.RunEnded("helper")
	if !f.service.unfinished(id) {
		t.Error("the run whose helper is done goes on")
	}
	agent.RunEnded("run")
	if f.service.unfinished(id) {
		t.Error("everyone is done")
	}
	over.Store("run")
	draft("run", "helper") // it works in the background, after the answer
	if !f.service.unfinished(id) {
		t.Error("the helper goes on")
	}
	over.Store("helper")
	agent.RunEnded("helper")
	if draft("helper", ""); f.service.unfinished(id) {
		t.Error("a run that is over keeps the canvas unfinished for good")
	}
}
