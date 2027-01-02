package canvas

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// filming is a page that listens, on a canvas with a version.
type filming struct {
	*fixture
	page page
	path string
	told *bufio.Scanner
}

func film(t *testing.T) *filming {
	t.Helper()
	f := setup(t)
	id := f.create(t)
	f.change(t, id, ByAgent, write("hello"))
	api, browser := serve(t, f)
	m := &filming{fixture: f, page: browser(), path: "/canvas/" + id}
	m.page.do(t, "GET", m.path+"/?ticket="+api.access.issue(1, id, true), "")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, "GET", m.page.url+m.path+"/events", nil)
	resp, err := m.page.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	m.told = bufio.NewScanner(resp.Body)
	m.hears(t, func(all []map[string]any) bool { return len(all) == 0 })
	return m
}

// hears waits until the page is told of renders like these.
func (m *filming) hears(t *testing.T, like func([]map[string]any) bool) []map[string]any {
	t.Helper()
	for m.told.Scan() {
		if m.told.Text() != "event: renders" {
			continue
		}
		m.told.Scan()
		var all []map[string]any
		if err := json.Unmarshal([]byte(strings.TrimPrefix(m.told.Text(), "data: ")), &all); err != nil {
			t.Fatal(err)
		}
		if like(all) {
			return all
		}
	}
	t.Fatalf("the page heard nothing: %v", m.told.Err())
	return nil
}

func (m *filming) start(t *testing.T, body string) string {
	t.Helper()
	code, _, answer := m.page.do(t, "POST", m.path+"/renders", body)
	var started map[string]any
	if err := json.Unmarshal([]byte(answer), &started); err != nil || code != http.StatusOK || len(started) != 1 || started["id"] == "" {
		t.Fatalf("starting a render: %d %s", code, answer)
	}
	return started["id"].(string)
}

// ready waits until the page is told of so many finished renders and nothing else.
func (m *filming) ready(t *testing.T, count int) []map[string]any {
	t.Helper()
	return m.hears(t, func(all []map[string]any) bool {
		return len(all) == count && !slices.ContainsFunc(all, func(r map[string]any) bool { return r["ready"] != true || r["done"] != 1.0 })
	})
}

func TestPageRendersAFilm(t *testing.T) {
	t.Parallel()
	m := film(t)
	keep := m.service.cfg.Keep
	kept := make(chan File, 1)
	m.service.cfg.Keep = func(ctx context.Context, user int64, file File) (string, error) {
		kept <- file
		return keep(ctx, user, file)
	}

	id := m.start(t, `{"version": 1, "format": "film", "render": {"zoom": 2}}`)
	m.module.scenes <- 0.42
	now := m.hears(t, func(all []map[string]any) bool { return len(all) == 1 && all[0]["done"] == 0.42 })[0]
	if len(now) != 6 || now["id"] != id || now["format"] != "film" || now["version"] != 1.0 || now["ready"] != false || now["createdAt"] == "" {
		t.Errorf("the page is told %v", now)
	}
	if code, _, body := m.page.do(t, "GET", m.path+"/export/film?render="+id, ""); code != http.StatusNotFound {
		t.Errorf("half a film: %d %s", code, body)
	}

	close(m.module.scenes)
	if all := m.ready(t, 1); all[0]["id"] != id || all[0]["createdAt"] != now["createdAt"] {
		t.Errorf("the finished film: %v", all)
	}
	code, header, body := m.page.do(t, "GET", m.path+"/export/film?render="+id, "")
	if want := `film of hello{"zoom": 2}`; code != http.StatusOK || body != want || header.Get("Content-Disposition") != "" || header.Get("Accept-Ranges") != "bytes" {
		t.Errorf("the film to look at: %d %q %v", code, body, header)
	}
	if _, header, _ := m.page.do(t, "GET", m.path+"/export/film?download=1&render="+id, ""); !strings.Contains(header.Get("Content-Disposition"), "my-notes.film") {
		t.Errorf("the film to save: %v", header)
	}
	if file := <-kept; file.Internal || file.Name != "my-notes.film" || file.ContentType != "text/film" {
		t.Errorf("the library got %+v", file)
	}
	if code, _, _ := m.page.do(t, "GET", m.path+"/export/film?render=other", ""); code != http.StatusNotFound {
		t.Errorf("a render that never was: %d", code)
	}
	if code, _, body := m.page.do(t, "POST", m.path+"/renders", `{"version": 1, "format": "doc"}`); code != http.StatusBadRequest {
		t.Errorf("an unknown format: %d %s", code, body)
	}
}

func TestPageHearsWhyThereIsNoFilm(t *testing.T) {
	t.Parallel()
	m := film(t)
	m.start(t, `{"version": 1, "format": "film", "render": "backwards"}`)
	m.hears(t, func(all []map[string]any) bool {
		return len(all) == 1 && all[0]["problem"] == "a film does not run backwards"
	})
}

func TestRendersCanBeStopped(t *testing.T) {
	t.Parallel()
	m := film(t)
	id := m.start(t, `{"version": 1, "format": "film"}`)
	// One more has to wait for its turn, and can be stopped as well.
	waiting := m.start(t, `{"version": 1, "format": "film"}`)
	for _, render := range []string{waiting, id} {
		if code, _, body := m.page.do(t, "DELETE", m.path+"/renders/"+render, ""); code != http.StatusOK || body != `{"success":true}`+"\n" && body != `{"success":true}` {
			t.Errorf("stopping: %d %q", code, body)
		}
	}
	m.hears(t, func(all []map[string]any) bool { return len(all) == 0 })
}

func TestFilmOfTheAgentCanBeOpened(t *testing.T) {
	t.Parallel()
	m := film(t)
	canvas := strings.TrimPrefix(m.path, "/canvas/")
	m.module.scenes = make(chan float64, 1)
	m.module.scenes <- 0.5
	close(m.module.scenes)
	answer, err := m.tools().Export(t.Context(), me, canvas, ExportRequest{Format: "film"})
	if err != nil || !answer.Success || answer.Path != "/kept/my-notes.film?film of hello" || answer.Picture != "/kept/my-notes.png?scenes" {
		t.Errorf("the agent gets %+v, %v", answer, err)
	}
	first := m.ready(t, 1)[0]["id"].(string)
	if _, _, body := m.page.do(t, "GET", m.path+"/export/film?render="+first, ""); body != "film of hello" {
		t.Errorf("the page opens %q", body)
	}

	// The next one comes first. Both are still there for a server that starts anew.
	m.change(t, canvas, ByUser, write("bye"))
	if _, err := m.tools().Export(t.Context(), me, canvas, ExportRequest{Format: "film"}); err != nil {
		t.Fatal(err)
	}
	all, err := New(m.service.cfg).Renders(t.Context(), canvas)
	if err != nil || len(all) != 2 || all[0].Version != 2 || all[1].ID != first || all[1].Version != 1 {
		t.Errorf("there are %+v, %v", all, err)
	}
	if err := m.service.Remove(t.Context(), 1, canvas); err != nil {
		t.Fatal(err)
	}
	if all, err := m.service.Renders(t.Context(), canvas); err != nil || len(all) != 0 {
		t.Errorf("a deleted canvas has %+v, %v", all, err)
	}
}

// TestFileIsNoRender: what is saved without rendering has no button to open it.
func TestFileIsNoRender(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	f.change(t, id, ByAgent, write("hello"))
	if answer, err := f.tools().Export(t.Context(), me, id, ExportRequest{Format: "txt"}); err != nil || answer.Path == "" {
		t.Fatalf("the agent gets %+v, %v", answer, err)
	}
	if all, err := f.service.Renders(t.Context(), id); err != nil || len(all) != 0 {
		t.Errorf("there are %+v, %v", all, err)
	}
}

func TestUserStopsARenderOfTheAgent(t *testing.T) {
	t.Parallel()
	m := film(t)
	canvas := strings.TrimPrefix(m.path, "/canvas/")
	answers := make(chan *Answer, 1)
	go func() {
		answer, err := m.tools().Export(t.Context(), me, canvas, ExportRequest{Format: "film"})
		if err != nil {
			t.Error(err)
		}
		answers <- answer
	}()
	all := m.hears(t, func(all []map[string]any) bool { return len(all) == 1 })
	m.page.do(t, "DELETE", m.path+"/renders/"+all[0]["id"].(string), "")
	if answer := <-answers; answer.Success || !strings.Contains(answer.Error, "the user stopped") {
		t.Errorf("the agent is told %+v", answer)
	}
}

func TestRendersBelongToTheirAccount(t *testing.T) {
	t.Parallel()
	m := film(t)
	canvas := strings.TrimPrefix(m.path, "/canvas/")
	id := m.start(t, `{"version": 1, "format": "film"}`)
	_, started := m.service.StartRender(t.Context(), 2, canvas, 0, ExportRequest{Format: "film"})
	_, _, fetched := m.service.Rendered(t.Context(), 2, canvas, id)
	for _, err := range []error{started, fetched, m.service.StopRender(t.Context(), 2, canvas, id)} {
		if err == nil {
			t.Error("somebody else gets at a render")
		}
	}
	if all := m.service.renders.list(canvas); len(all) != 1 || slices.ContainsFunc(all, func(r Render) bool { return r.Problem != "" }) {
		t.Errorf("there is %+v", all)
	}
	if err := m.service.StopRender(t.Context(), 1, canvas, id); err != nil {
		t.Fatal(err)
	}
}

func TestEndOfARenderIsExplained(t *testing.T) {
	t.Parallel()
	late, cancel := context.WithTimeout(t.Context(), 0)
	defer cancel()
	<-late.Done()
	var mistake *SourceError
	if err := ended(late, late.Err()); !errors.As(err, &mistake) || !strings.Contains(err.Error(), "smaller") {
		t.Errorf("out of time: %v", err)
	}
}
