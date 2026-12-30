package canvas

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type page struct {
	client *http.Client
	url    string
}

func (p page) do(t *testing.T, method, path, body string) (int, http.Header, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, p.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, string(raw)
}

func serve(t *testing.T, f *fixture) (*API, func() page) {
	t.Helper()
	api := &API{Service: f.service, Log: slog.New(slog.DiscardHandler)}
	mux := http.NewServeMux()
	api.Routes(mux)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return api, func() page {
		jar, _ := cookiejar.New(nil)
		return page{client: &http.Client{Jar: jar}, url: server.URL}
	}
}

func TestTicketsOpenOneCanvas(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id, other := f.create(t), f.create(t)
	f.change(t, id, ByAgent, write("hello"))
	api, browser := serve(t, f)
	p := browser()
	if code, _, _ := p.do(t, "GET", "/canvas/"+id+"/state", ""); code != http.StatusUnauthorized {
		t.Fatalf("without a ticket: %d", code)
	}
	ticket := api.access.issue(1, id, true)
	code, header, body := p.do(t, "GET", "/canvas/"+id+"/?theme=dark&ticket="+ticket, "")
	if code != http.StatusOK || !strings.Contains(body, "/canvas-app/page/app.js") || !strings.Contains(header.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("the page: %d %.80s", code, body)
	}
	if code, _, _ := p.do(t, "GET", "/canvas/"+id+"/state", ""); code != http.StatusOK {
		t.Errorf("with a ticket: %d", code)
	}
	for _, path := range []string{"/canvas/" + other + "/state", "/api/canvases"} {
		if code, _, _ := p.do(t, "GET", path, ""); code != http.StatusUnauthorized {
			t.Errorf("the ticket also opens %s: %d", path, code)
		}
	}
	thief := browser()
	thief.do(t, "GET", "/canvas/"+id+"/?ticket="+ticket, "")
	if code, _, _ := thief.do(t, "GET", "/canvas/"+id+"/state", ""); code != http.StatusUnauthorized {
		t.Errorf("a ticket worked twice: %d", code)
	}
}

func TestPageWorksOnTheCanvas(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	f.change(t, id, ByAgent, write("hello"))
	api, browser := serve(t, f)
	p, at := browser(), "/canvas/"+id+"/"
	p.do(t, "GET", at+"?ticket="+api.access.issue(1, id, true), "")

	var state struct {
		Version  Version
		Versions []Version
		HandEdit bool
		Build    built
	}
	load := func(body string) {
		t.Helper()
		if err := json.Unmarshal([]byte(body), &state); err != nil {
			t.Fatal(err)
		}
	}
	_, _, body := p.do(t, "GET", at+"state", "")
	load(body)
	if state.Version.Number != 1 || !state.HandEdit || len(state.Build.Controls) != 1 {
		t.Fatalf("state: %s", body)
	}
	if strings.Contains(body, "hello") {
		t.Error("the state carries the sources")
	}
	code, header, asset := p.do(t, "GET", at+"build/"+state.Build.Key+"/main", "")
	if code != 200 || asset != "hello" || !strings.Contains(header.Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("asset: %d %q %v", code, asset, header)
	}
	if code, _, body := p.do(t, "POST", at+"preview", `{"version":1,"values":{"size":3}}`); code != 200 || !strings.Contains(body, `"value":3`) {
		t.Errorf("preview: %d %s", code, body)
	}
	if _, _, body = p.do(t, "POST", at+"change", `{"hand":"typed","values":{"size":4}}`); true {
		load(body)
	}
	if state.Version.Number != 2 || state.Version.Author != ByUser || state.Build.Controls[0].Value != 4.0 {
		t.Errorf("change: %s", body)
	}
	if code, _, body := p.do(t, "POST", at+"change", `{"hand":5}`); code != http.StatusUnprocessableEntity || !strings.Contains(body, `"problem"`) {
		t.Errorf("a mistake: %d %s", code, body)
	}
	if code, _, _ := p.do(t, "POST", at+"change", `{`); code != http.StatusBadRequest {
		t.Errorf("an unreadable body: %d", code)
	}
	code, header, body = p.do(t, "GET", at+"export/txt?version=1", "")
	if code != 200 || body != "hello" || !strings.Contains(header.Get("Content-Disposition"), "my-notes.txt") {
		t.Errorf("export: %d %q %v", code, body, header)
	}
	for path, want := range map[string]int{"page/style.css": 200, "notes/viewer.js": 200, "notes/other.js": 404, "music/viewer.js": 404, "page/../api.go": 404} {
		if code, _, _ := p.do(t, "GET", "/canvas-app/"+path, ""); code != want {
			t.Errorf("%s: %d, want %d", path, code, want)
		}
	}
}

func TestPageHearsOfChanges(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	api, browser := serve(t, f)
	p := browser()
	p.do(t, "GET", "/canvas/"+id+"/?ticket="+api.access.issue(1, id, true), "")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", p.url+"/canvas/"+id+"/events", nil)
	resp, err := p.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := bufio.NewScanner(resp.Body)
	lines.Scan() // it is listening from here on
	f.change(t, id, ByAgent, write("hello"))
	for lines.Scan() {
		if lines.Text() == "data: changed" {
			return
		}
	}
	t.Fatalf("the page heard nothing: %v", lines.Err())
}
