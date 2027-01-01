package library

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

// computers are made-up computers of account 1.
type computers struct {
	mu    sync.Mutex
	list  []Computer
	files map[string][]File // by computer
	asked int
}

func (c *computers) List(_ context.Context, userID int64) []Computer {
	c.mu.Lock()
	defer c.mu.Unlock()
	if userID != 1 {
		return nil
	}
	return slices.Clone(c.list)
}

func (c *computers) Meant(_ context.Context, _ int64, target string) string {
	return cmp.Or(target, "cloud")
}

func (c *computers) have(computer string) ([]File, error) {
	c.asked++
	for _, known := range c.list {
		if known.ID == computer && known.open() {
			return c.files[computer], nil
		}
	}
	return nil, ErrNotOn
}

func (c *computers) Changed(_ context.Context, _ int64, computer string, within time.Duration) ([]File, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	files, err := c.have(computer)
	var changed []File
	for _, f := range files {
		if time.Since(f.Changed) < within {
			changed = append(changed, f)
		}
	}
	return changed, err
}

func (c *computers) Folder(_ context.Context, _ int64, computer, folder string) ([]File, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	files, err := c.have(computer)
	if err != nil {
		return nil, err
	}
	in, exists := map[string]File{}, folder == "."
	for _, f := range files {
		if path.Dir(f.Path) == folder {
			in[f.Path], exists = f, true
		}
		for dir := path.Dir(f.Path); dir != "."; dir = path.Dir(dir) {
			exists = exists || dir == folder
			if path.Dir(dir) == folder {
				in[dir] = File{Path: dir, Folder: true, Changed: f.Changed}
			}
		}
	}
	if !exists {
		return nil, errors.New("Dieser Ordner existiert nicht")
	}
	out := []File{}
	for _, f := range in {
		out = append(out, f)
	}
	return out, nil
}

func (c *computers) Read(_ context.Context, _ int64, computer, file string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	files, err := c.have(computer)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if f.Path == file {
			if f.Size > 100 {
				return nil, errors.New("This file is too large.")
			}
			return []byte("content of " + file), nil
		}
	}
	return nil, errors.New("Diese Datei existiert nicht")
}

type fixture struct {
	db        *dbx.DB
	service   *Service
	computers *computers
	told      chan int64 // the accounts whose apps heard of a change
	handler   http.Handler
	pages     []SharedPage
}

// setup is a library with two accounts. Account 1 has two chats, one of them on a
// messenger, and one run in each; the run "help" helps the one in the first.
func setup(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{db: schematest.Open(t, filepath.Join(t.TempDir(), "neoagent.db")), told: make(chan int64, 20),
		computers: &computers{list: []Computer{{ID: "cloud", State: On}, {ID: "local:mac", State: Away}}, files: map[string][]File{}}}
	f.exec(t, `INSERT INTO users (id, username, password) VALUES (1, 'u', 'x'), (2, 'v', 'x');
		INSERT INTO agents (id, user_id, slug, display_name) VALUES ('main', 1, 'main', 'Main'), ('second', 1, 'second', 'Second'), ('foreign', 2, 'main', 'Main');
		INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title) VALUES
			('trip', 1, 'main', 'web', 'trip', 'Trip to Rome'), ('sam', 1, 'second', 'telegram', '77', 'telegram — Sam'), ('secret', 2, 'foreign', 'web', 'secret', 'Secret');
		INSERT INTO agent_runs (id, user_id, agent_id, title, conversation_id, parent_run_id) VALUES
			('plan', 1, 'main', 'Plan the trip', 'trip', NULL), ('help', 1, 'main', 'Look up hotels', NULL, 'plan'), ('chat', 1, 'second', 'Answer Sam', 'sam', NULL)`)
	f.service = New(Config{DB: f.db, Computers: f.computers, Emit: func(userID int64, event string, _ any) {
		if event == "library:changed" {
			f.told <- userID
		}
	}, Sources: []Source{Artifacts{DB: f.db}, Canvases{DB: f.db, Pictures: []string{"design"}}, Transcript(f.db), Messengers(f.db), Files{DB: f.db},
		Pages{List: func(_ context.Context, userID int64) ([]SharedPage, error) {
			if userID != 1 {
				return nil, nil
			}
			return f.pages, nil
		}}}})
	t.Cleanup(f.service.Close)
	mux := http.NewServeMux()
	(&API{Library: f.service, Artifacts: Artifacts{DB: f.db}}).Routes(mux)
	store, err := sessionx.NewStore(t.Context(), f.db.W)
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := sessionx.NewManager(store, sessionx.Options{Name: "sid", Secrets: []string{"test"}})
	if err != nil {
		t.Fatal(err)
	}
	f.handler = sessions.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user := r.Header.Get("X-User"); user != "" {
			sessionx.FromContext(r.Context()).Set("userId", json.Number(user))
		}
		mux.ServeHTTP(w, r)
	}))
	return f
}

func (f *fixture) exec(t *testing.T, statement string, args ...any) {
	t.Helper()
	if _, err := f.db.W.ExecContext(t.Context(), statement, args...); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) get(t *testing.T, user int64, address string) (int, http.Header, string) {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, address, nil)
	if user > 0 {
		r.Header.Set("X-User", fmt.Sprint(user))
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	body, _ := io.ReadAll(w.Body)
	return w.Code, w.Header(), string(body)
}

func (f *fixture) list(t *testing.T, query string) Page {
	t.Helper()
	code, _, body := f.get(t, 1, "/api/library?"+query)
	var page Page
	if err := json.Unmarshal([]byte(body), &page); err != nil || code != http.StatusOK {
		t.Fatalf("%s: %d %s", query, code, body)
	}
	return page
}

func titles(items []Item) string {
	var out []string
	for _, item := range items {
		out = append(out, item.Title)
	}
	return strings.Join(out, " | ")
}

// fill puts one thing of every sort in the library, a minute apart, and things
// that must not be in it.
func (f *fixture) fill(t *testing.T) {
	t.Helper()
	f.pages = []SharedPage{{ID: "p", Title: "Dashboard", URL: "http://localhost:3333/s/dash", AgentID: "second", Device: "cloud", CreatedAt: "2026-05-01 10:01:00"}}
	f.exec(t, `INSERT INTO artifacts (id, user_id, kind, backend, content_type, storage_path, original_filename, byte_size, created_at, agent_id, run_id, device, series, internal, metadata_json) VALUES
			('shot1', 1, 'browser-screenshot', '', 'image/png', '', 'shot1-browser-screenshot.png', 9, '2026-05-01 09:00:00', 'main', 'help', 'cloud', 'screens:help', 0, '{}'),
			('shot2', 1, 'browser-screenshot', '', 'image/png', '', 'shot2-browser-screenshot.png', 9, '2026-05-01 10:02:00', 'main', 'help', 'cloud', 'screens:help', 0, '{}'),
			('fox', 1, 'generated-image', '', 'image/png', '', 'A red fox.png', 9, '2026-05-01 10:03:00', 'second', 'chat', '', '', 0, '{}'),
			('photo', 1, 'messaging-inbound-media', '', 'image/jpeg', '', 'photo.jpg', 9, '2026-05-01 10:04:00', '', '', '', '', 0, '{"platform":"telegram","messageId":"m1"}'),
			('log', 1, 'command-output', '', 'text/plain', '', 'log.txt', 9, '2026-05-01 10:04:30', 'main', 'plan', 'cloud', '', 1, '{}'),
			('copy', 1, 'workspace-file', '', 'text/csv', '', 'costs.csv', 9, '2026-05-01 10:05:00', 'main', 'plan', 'cloud', 'file:cloud:costs.csv', 0, '{}'),
			('left', 1, 'workspace-file', '', 'application/pdf', '', 'left.pdf', 9, '2026-05-01 10:06:00', 'main', 'plan', 'cloud', 'file:cloud:left.pdf', 0, '{}'),
			('theirs', 2, 'generated-image', '', 'image/png', '', 'theirs.png', 9, '2026-05-01 10:06:30', 'foreign', '', '', '', 0, '{}');
		INSERT INTO messages (user_id, agent_id, run_id, role, content, platform, platform_msg_id, platform_chat_id, created_at) VALUES
			(1, 'second', NULL, 'user', 'look at https://user.example', 'telegram', 'm1', '77', '2026-05-01T10:04:00.000Z'),
			(1, 'second', 'chat', 'assistant', 'Here: https://sam.example/list', 'telegram', 'm2', '77', '2026-05-01 10:07:00');
		INSERT INTO conversation_history (user_id, agent_id, agent_run_id, conversation_id, role, content, created_at) VALUES
			(1, 'main', 'plan', 'trip', 'user', 'https://user.example', '2026-05-01 10:07:30'),
			(1, 'main', 'plan', 'trip', 'assistant', 'See [the hotel](https://hotel.example/rome).' || char(10) || '**Costs**' || char(10) || '| What | Price |' || char(10) || '|---|---|' || char(10) || '| Bed | 80 |', '2026-05-01 10:08:00'),
			(2, 'foreign', NULL, 'secret', 'assistant', 'https://theirs.example', '2026-05-01 10:08:30');
		INSERT INTO canvases (id, user_id, agent_id, conversation_id, kind, title, created_at, updated_at, picture) VALUES
			('poster', 1, 'main', 'trip', 'design', 'Poster', '2026-05-01T09:00:00.000Z', '2026-05-01T10:09:00.000Z', '/api/artifacts/pic/content'),
			('bracket', 1, 'main', 'trip', 'cad', 'Bracket', '2026-05-01T09:00:00.000Z', '2026-05-01T10:10:00.000Z', ''),
			('empty', 1, 'main', 'trip', 'cad', 'Never made', '2026-05-01T09:00:00.000Z', '2026-05-01T10:10:30.000Z', '');
		INSERT INTO canvas_versions (canvas_id, version, user_id, author, files_json, values_json, created_at) VALUES
			('poster', 1, 1, 'agent', '{}', '{}', '2026-05-01T10:09:00.000Z'), ('bracket', 1, 1, 'agent', '{}', '{}', '2026-05-01T10:10:00.000Z');
		INSERT INTO workspace_files (user_id, device, path, folder, content_type, size, changed_at, agent_id, run_id) VALUES
			(1, 'cloud', 'costs.csv', 0, 'text/csv; charset=utf-8', 5, '2026-05-01T10:11:00.000Z', 'main', 'plan'),
			(1, 'local:mac', 'map.png', 0, 'image/png', 5, '2026-05-01T10:12:00.000Z', 'second', 'chat'),
			(1, 'local:mac', 'site', 1, '', 0, '2026-05-01T10:13:00.000Z', 'main', 'plan'),
			(1, 'local:sold', 'gone.txt', 0, 'text/plain', 5, '2026-05-01T10:14:00.000Z', 'main', 'plan'),
			(2, 'cloud', 'theirs.txt', 0, 'text/plain', 5, '2026-05-01T10:15:00.000Z', 'foreign', '')`)
	f.computers.files["cloud"] = []File{{Path: "costs.csv", Size: 5, Changed: time.Date(2026, 5, 1, 10, 11, 0, 0, time.UTC)}}
}

func TestEverythingIsInOneList(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.fill(t)
	for query, want := range map[string]string{
		"":                      "site | map.png | costs.csv | Bracket | Poster | the hotel | Costs | sam.example/list | left.pdf | photo.jpg | A red fox.png | Look up hotels | Dashboard",
		"kind=image":            "map.png | Poster | photo.jpg | A red fox.png | Look up hotels",
		"kind=file":             "site | costs.csv | Bracket | Costs | left.pdf",
		"kind=link":             "the hotel | sam.example/list | Dashboard",
		"agentId=second":        "map.png | sam.example/list | A red fox.png | Dashboard",
		"device=local%3Amac":    "site | map.png",
		"device=cloud":          "costs.csv | left.pdf | Look up hotels | Dashboard",
		"conversationId=trip":   "site | costs.csv | Bracket | Poster | the hotel | Costs | left.pdf | Look up hotels",
		"conversationId=sam":    "map.png | sam.example/list | photo.jpg | A red fox.png",
		"q=ROME":                "site | costs.csv | Bracket | Poster | the hotel | Costs | left.pdf | Look up hotels",
		"q=bed":                 "Costs",
		"q=100%25":              "",
		"q=fox&kind=image":      "A red fox.png",
		"agentId=foreign":       "",
		"conversationId=secret": "",
	} {
		if got := titles(f.list(t, query).Items); got != want {
			t.Errorf("%s:\n got %s\nwant %s", query, got, want)
		}
	}
}

func TestWhatAnEntrySays(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.fill(t)
	page := f.list(t, "")
	raw, err := json.Marshal(page.Items)
	if err != nil {
		t.Fatal(err)
	}
	trip := `"chat":{"id":"trip","title":"Trip to Rome"}`
	for _, want := range []string{
		`{"id":"file:local:mac:site","type":"folder","kind":"file","title":"site","name":"site","at":"2026-05-01T10:13:00.000Z","agentId":"main","runId":"plan",` + trip + `,"device":"local:mac","path":"site"}`,
		`{"id":"file:local:mac:map.png","type":"file","kind":"image","title":"map.png","name":"map.png","contentType":"image/png","size":5,"at":"2026-05-01T10:12:00.000Z","agentId":"second","runId":"chat","chat":{"id":"sam","title":"Sam"},"device":"local:mac","path":"map.png","content":"/api/library/file?device=local%3Amac\u0026path=map.png","preview":"/api/library/file?device=local%3Amac\u0026path=map.png\u0026width=480"}`,
		`{"id":"canvas:poster","type":"canvas","kind":"image","title":"Poster","at":"2026-05-01T10:09:00.000Z","agentId":"main",` + trip + `,"preview":"/api/artifacts/pic/content?width=480","canvas":"design","canvasId":"poster"}`,
		`{"id":"link:https://hotel.example/rome","type":"link","kind":"link","title":"the hotel","at":"2026-05-01T10:08:00.000Z","agentId":"main","runId":"plan",` + trip + `,"url":"https://hotel.example/rome"}`,
		`"type":"table","kind":"file","title":"Costs","name":"Costs.csv","contentType":"text/csv","size":18,"at":"2026-05-01T10:08:00.000Z","agentId":"main","runId":"plan",` + trip + `,"text":"What,Price\nBed,80\n"}`,
		`{"id":"artifact:shot2","type":"artifact","kind":"image","title":"Look up hotels","name":"browser-screenshot.png","contentType":"image/png","size":9,"at":"2026-05-01T10:02:00.000Z","agentId":"main","runId":"help",` + trip + `,"device":"cloud","content":"/api/artifacts/shot2/content","preview":"/api/artifacts/shot2/content?width=480","count":2}`,
		`{"id":"page:p","type":"page","kind":"link","title":"Dashboard","at":"2026-05-01T10:01:00.000Z","agentId":"second","device":"cloud","url":"http://localhost:3333/s/dash"}`,
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("missing %s\nin %s", want, raw)
		}
	}
	if want := []Computer{{ID: "cloud", State: On}, {ID: "local:mac", State: Away}}; !slices.Equal(page.Computers, want) {
		t.Errorf("computers %+v", page.Computers)
	}
	code, _, body := f.get(t, 1, "/api/library/series/shot2")
	if code != http.StatusOK || !strings.Contains(body, `"artifact:shot2"`) || !strings.Contains(body, `"artifact:shot1"`) || strings.Contains(body, "fox") {
		t.Errorf("series: %d %s", code, body)
	}
}

// Paging gives every entry once, also where many are of the same time.
func TestPages(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.fill(t)
	var links strings.Builder
	for i := range 25 {
		fmt.Fprintf(&links, "https://many.example/%02d ", i)
	}
	f.exec(t, `INSERT INTO conversation_history (user_id, agent_id, conversation_id, role, content, created_at) VALUES (1, 'main', 'trip', 'assistant', ?, '2026-05-01 10:04:00')`, links.String())
	for i := range 12 {
		f.exec(t, `INSERT INTO artifacts (id, user_id, kind, backend, storage_path, original_filename, byte_size, created_at) VALUES (?, 1, 'x', '', '', ?, 1, '2026-05-01 10:04:00')`,
			fmt.Sprintf("same%d", i), fmt.Sprintf("same%d.bin", i))
	}
	for _, query := range []string{"", "&kind=link", "&kind=file", "&kind=image"} {
		whole := f.list(t, "limit=100"+query)
		if whole.Next != "" {
			t.Fatalf("%q does not fit on a page", query)
		}
		var pieces []Item
		for next, pages := "", 0; pages == 0 || next != ""; pages++ {
			page := f.list(t, "limit=4"+query+"&after="+url.QueryEscape(next))
			if (page.Computers != nil) != (pages == 0) {
				t.Errorf("computers on page %d", pages)
			}
			pieces, next = append(pieces, page.Items...), page.Next
		}
		if got, want := titles(pieces), titles(whole.Items); got != want {
			t.Errorf("%q:\n got %s\nwant %s", query, got, want)
		}
	}
}

func TestRequestsThatMakeNoSense(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.fill(t)
	for _, c := range []struct {
		user    int64
		address string
		code    int
	}{
		{0, "/api/library", http.StatusUnauthorized},
		{0, "/api/library/file?device=cloud&path=costs.csv", http.StatusUnauthorized},
		{1, "/api/library?after=nonsense", http.StatusBadRequest},
		{1, "/api/library?kind=nonsense", http.StatusBadRequest},
		{1, "/api/library/folder?path=x", http.StatusBadRequest},
		{1, "/api/library/file?path=x", http.StatusBadRequest},
		{1, "/api/library/file?device=local%3Amac&path=map.png", http.StatusConflict},
		{1, "/api/library/folder?device=local%3Amac&path=site", http.StatusConflict},
		{1, "/api/library/file?device=cloud&path=never.txt", http.StatusNotFound},
		{1, "/api/library/folder?device=cloud&path=never/there", http.StatusNotFound},
		{0, "/api/library/named?run=plan&path=costs.csv", http.StatusUnauthorized},
	} {
		if code, _, body := f.get(t, c.user, c.address); code != c.code {
			t.Errorf("%s: %d %s", c.address, code, body)
		}
	}
}
