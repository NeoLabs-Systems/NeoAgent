package chats

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"

	"github.com/NeoLabs-Systems/neoagent/internal/agentscope"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
)

// fakeRuns works in the conversations it is told to.
type fakeRuns struct {
	mu      sync.Mutex
	working map[string]bool
	stopped []string
}

func (f *fakeRuns) Working(int64) map[string]bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.working
}

func (f *fakeRuns) StopConversation(_ int64, id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = append(f.stopped, id)
}

type event struct {
	user    int64
	payload map[string]any
}

type fixture struct {
	db     *dbx.DB
	chats  *Service
	runs   *fakeRuns
	events chan event
	mux    http.Handler
}

// newFixture has alice (1) with agents a1 and a2, and bob (2) with b1.
func newFixture(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	db := schematest.Open(t, filepath.Join(t.TempDir(), "chats.db"))
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'alice', 'x'), (2, 'bob', 'x');
		INSERT INTO agents (id, user_id, slug, display_name, is_default) VALUES ('a1', 1, 'main', 'Main', 1), ('a2', 1, 'research', 'Research', 0), ('b1', 2, 'main', 'Main', 1)`); err != nil {
		t.Fatal(err)
	}
	mem, err := memory.New(ctx, memory.Config{DB: db})
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{db: db, runs: &fakeRuns{}, events: make(chan event, 32)}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f.chats = &Service{DB: db, MainChat: mem.DefaultWebConversationID, Runs: f.runs, Log: log,
		Emit: func(user int64, name string, payload any) {
			if name == ChangedEvent {
				f.events <- event{user, payload.(map[string]any)}
			}
		}}
	store, err := sessionx.NewStore(ctx, db.W)
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := sessionx.NewManager(store, sessionx.Options{Name: "sid", Secrets: []string{"test"}})
	if err != nil {
		t.Fatal(err)
	}
	routes := http.NewServeMux()
	(&API{Chats: f.chats, Agents: agentscope.Resolver{DB: db}, Log: log}).Routes(routes)
	f.mux = sessions.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, _ := strconv.ParseInt(r.Header.Get("X-Test-User"), 10, 64); user > 0 {
			sessionx.FromContext(r.Context()).Set("userId", user)
		}
		routes.ServeHTTP(w, r)
	}))
	return f
}

// call sends a request as user; 0 is nobody.
func (f fixture) call(t *testing.T, user int64, method, path, body string) (int, string) {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-Test-User", strconv.FormatInt(user, 10))
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)
	return w.Code, strings.TrimSpace(w.Body.String())
}

func (f fixture) list(t *testing.T, user int64) []Chat {
	t.Helper()
	list, err := f.chats.List(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func (f fixture) create(t *testing.T, agentID string) Chat {
	t.Helper()
	chat, err := f.chats.Create(context.Background(), 1, agentID, "")
	if err != nil {
		t.Fatal(err)
	}
	return chat
}

func (f fixture) chat(t *testing.T, id string) Chat {
	t.Helper()
	chat, err := f.chats.Chat(context.Background(), 1, id)
	if err != nil {
		t.Fatal(err)
	}
	return chat
}

func (f fixture) say(t *testing.T, chat Chat, text string) {
	t.Helper()
	if err := f.chats.AddUserMessage(context.Background(), Entry{UserID: 1, AgentID: chat.AgentID, ChatID: chat.ID, Content: text, Metadata: map[string]any{"platform": "web"}}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) reply(t *testing.T, chat Chat, runID, text string) {
	t.Helper()
	if err := f.chats.AddReply(context.Background(), Entry{UserID: 1, AgentID: chat.AgentID, RunID: runID, ChatID: chat.ID, Content: text}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.db.W.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

// transcript is a chat as the app reads it.
func (f fixture) transcript(t *testing.T, query string) string {
	t.Helper()
	code, body := f.call(t, 1, "GET", "/api/agents/chat-history?"+query, "")
	if code != http.StatusOK {
		t.Fatalf("history: %d %s", code, body)
	}
	var page struct {
		Messages []struct {
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range page.Messages {
		out = append(out, m.Content)
	}
	return strings.Join(out, "|")
}

// What an agent's chat held before there were several is its main chat, also
// for an app that knows of no other.
func TestTheOldChatIsTheMainChat(t *testing.T) {
	f := newFixture(t)
	f.exec(t, `INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title) VALUES ('old', 1, 'a1', 'web', 'primary', 'Web chat'), ('task', 1, 'a1', 'tasks', 'task:1', 'T')`)
	f.exec(t, `INSERT INTO conversation_history (user_id, agent_id, conversation_id, role, content, created_at) VALUES
		(1, 'a1', NULL, 'user', 'before', '2026-01-01 10:00:00'), (1, 'a1', 'old', 'assistant', 'answer', '2026-01-01 10:01:00'),
		(1, 'a1', 'task', 'assistant', 'routine', '2026-01-01 10:02:00'), (1, 'a1', 'gone', 'assistant', 'lost', '2026-01-01 10:03:00')`)
	extra := f.create(t, "a1")
	f.say(t, extra, "only here")

	chats := f.list(t, 1)
	if len(chats) != 3 || !chats[0].Main || !chats[1].Main || chats[2] != f.chat(t, extra.ID) {
		t.Fatalf("chats %+v", chats)
	}
	main := f.chat(t, "old")
	if want := (Chat{ID: "old", AgentID: "a1", Main: true, State: StateIdle, UpdatedAt: "2026-01-01 10:03:00"}); main != want {
		t.Fatalf("main chat %+v, want %+v", main, want)
	}
	const all = "before|answer|routine|lost"
	for _, query := range []string{"", "agentId=a1", "conversationId=old"} {
		if got := f.transcript(t, query); got != all {
			t.Errorf("history?%s = %s", query, got)
		}
	}
	if got := f.transcript(t, "conversationId="+extra.ID); got != "only here" {
		t.Errorf("new chat shows %s", got)
	}
}

func TestChatRoutes(t *testing.T) {
	f := newFixture(t)
	code, body := f.call(t, 1, "POST", "/api/chats", `{"agentId":"a2"}`)
	var chat Chat
	if err := json.Unmarshal([]byte(body), &chat); err != nil || code != http.StatusCreated || chat.AgentID != "a2" || chat.Main || chat.Title != "" {
		t.Fatalf("create: %d %s", code, body)
	}
	want := `{"id":"` + chat.ID + `","agentId":"a2","title":"","main":false,"state":"idle","unread":false,"updatedAt":"` + chat.UpdatedAt + `"}`
	if body != want {
		t.Errorf("chat %s, want %s", body, want)
	}
	path := "/api/chats/" + chat.ID
	if code, body := f.call(t, 1, "PATCH", path, `{"title":"  Trip \n to Rome "}`); code != 200 || !strings.Contains(body, `"title":"Trip to Rome"`) {
		t.Errorf("rename: %d %s", code, body)
	}
	if code, body := f.call(t, 1, "PATCH", path, `{"title":" "}`); code != 400 || body != `{"code":"CHAT_TITLE_REQUIRED","error":"A chat needs a name."}` {
		t.Errorf("rename to nothing: %d %s", code, body)
	}
	if code, _ := f.call(t, 0, "GET", "/api/chats", ""); code != 401 {
		t.Errorf("signed out: %d", code)
	}

	// Another account neither sees nor reaches the chat.
	if _, body := f.call(t, 2, "GET", "/api/chats", ""); strings.Contains(body, chat.ID) || strings.Contains(body, `"a`) && strings.Contains(body, `"agentId":"a`) {
		t.Errorf("bob sees %s", body)
	}
	for _, c := range [][2]string{{"PATCH", path}, {"DELETE", path}, {"POST", path + "/read"}, {"GET", "/api/agents/chat-history?conversationId=" + chat.ID}} {
		if code, body := f.call(t, 2, c[0], c[1], `{"title":"mine"}`); code != 404 || body != `{"code":"CHAT_NOT_FOUND","error":"Chat not found."}` {
			t.Errorf("bob %s %s: %d %s", c[0], c[1], code, body)
		}
	}

	for _, c := range f.list(t, 1) {
		if !c.Main {
			continue
		}
		if code, body := f.call(t, 1, "DELETE", "/api/chats/"+c.ID, ""); code != 409 || !strings.Contains(body, "MAIN_CHAT") {
			t.Errorf("delete main: %d %s", code, body)
		}
	}
	f.say(t, chat, "hello")
	if code, body := f.call(t, 1, "DELETE", path, ""); code != 200 || body != `{"success":true}` {
		t.Errorf("delete: %d %s", code, body)
	}
	if code, _ := f.call(t, 1, "DELETE", path, ""); code != 404 {
		t.Errorf("delete twice: %d", code)
	}
}

func TestTitles(t *testing.T) {
	for message, want := range map[string]string{
		"Plan a trip":                       "Plan a trip",
		"\n---\n## Fix the `login` **bug**": "Fix the login bug",
		"Compare the three offers for the new office and tell me which": "Compare the three offers for the new office…",
		strings.Repeat("x", 80): strings.Repeat("x", 47) + "…",
		"???":                   "",
	} {
		if got := titleFrom(message); got != want {
			t.Errorf("titleFrom(%q) = %q, want %q", message, got, want)
		}
	}

	f := newFixture(t)
	chat := f.create(t, "a1")
	title := func() string { t.Helper(); return f.chat(t, chat.ID).Title }
	f.say(t, chat, "First question")
	f.say(t, chat, "Second question")
	if title() != "First question" {
		t.Fatalf("title %q", title())
	}
	if err := f.chats.Clear(context.Background(), 1, chat.ID); err != nil || title() != "" {
		t.Fatalf("title after clearing %q, %v", title(), err)
	}
	if _, err := f.chats.Rename(context.Background(), 1, chat.ID, "Mine"); err != nil {
		t.Fatal(err)
	}
	f.say(t, chat, "Third question")
	if err := f.chats.Clear(context.Background(), 1, chat.ID); err != nil || title() != "Mine" {
		t.Fatalf("the user's name was lost: %q, %v", title(), err)
	}
	// The main chat keeps its place without a name of its own.
	main := f.list(t, 1)[0]
	f.say(t, main, "Hello")
	if got := f.chat(t, main.ID).Title; got != "" {
		t.Fatalf("main chat named %q", got)
	}
}

func TestStateAndUnread(t *testing.T) {
	f := newFixture(t)
	var main Chat
	for _, c := range f.list(t, 1) {
		if c.AgentID == "a1" {
			main = c
		}
	}
	chat, other := f.create(t, "a1"), f.create(t, "a1")
	f.runs.working = map[string]bool{chat.ID: true}
	if f.chat(t, chat.ID).State != StateRunning || f.chat(t, other.ID).State != StateIdle || f.chat(t, main.ID).State != StateIdle {
		t.Fatalf("%+v", f.list(t, 1))
	}
	f.runs.working = map[string]bool{chat.ID: false}
	if got := f.chat(t, chat.ID).State; got != StateBackground {
		t.Fatalf("chat with background work: %s", got)
	}
	f.runs.working = nil

	f.say(t, chat, "ask me")
	f.reply(t, chat, "run-q", "Which one?")
	f.exec(t, `INSERT INTO agent_runs (id, user_id, agent_id, conversation_id, status) VALUES ('run-q', 1, 'a1', ?, 'completed'), ('run-a', 1, 'a1', ?, 'running'), ('run-room', 1, 'a1', 'room-c', 'running')`, chat.ID, other.ID)
	f.exec(t, `INSERT INTO agent_runs (id, user_id, agent_id, parent_run_id, status) VALUES ('run-sub', 1, 'a1', 'run-a', 'running')`)
	openSurface(t, f, chat.ID)
	const approve = `INSERT INTO pending_approvals (id, user_id, run_id, tool_name, tool_args_json, category, status, expires_at) VALUES (?, 1, ?, 'x', '{}', 'x', 'pending', ?)`
	soon := time.Now().Add(time.Minute).UTC().Format("2006-01-02T15:04:05.000Z")
	f.exec(t, approve, "p1", "run-sub", soon)
	if got := f.chat(t, chat.ID); got.State != StateQuestion || !got.Unread {
		t.Fatalf("chat with a question: %+v", got)
	}
	if got := f.chat(t, other.ID); got.State != StateApproval || got.Unread {
		t.Fatalf("chat with a sub-agent's approval: %+v", got)
	}
	if got := f.chat(t, main.ID); got.State != StateIdle {
		t.Fatalf("main chat: %+v", got)
	}
	f.exec(t, `UPDATE pending_approvals SET expires_at = '2020-01-01T00:00:00.000Z'`)
	if got := f.chat(t, other.ID); got.State != StateIdle {
		t.Fatalf("expired approval: %+v", got)
	}

	if code, _ := f.call(t, 1, "POST", "/api/chats/"+chat.ID+"/read", ""); code != 200 || f.chat(t, chat.ID).Unread {
		t.Fatal("still unread")
	}
	f.reply(t, chat, "run-2", "News")
	if !f.chat(t, chat.ID).Unread {
		t.Fatal("a later answer is not new")
	}
	f.say(t, chat, "thanks")
	if f.chat(t, chat.ID).Unread {
		t.Fatal("unread although the user wrote after it")
	}
}

func openSurface(t *testing.T, f fixture, chatID string) {
	t.Helper()
	f.exec(t, `INSERT INTO ui_surfaces (id, user_id, agent_id, run_id, conversation_id, channel, status, surface_json, signature) VALUES ('s1', 1, 'a1', 'run-q', ?, 'web', 'open', '{}', '')`, chatID)
}

// Deleting stops the chat's work, and what that work still writes is dropped.
func TestDeleteDuringARun(t *testing.T) {
	f := newFixture(t)
	chat, other := f.create(t, "a1"), f.create(t, "a1")
	f.say(t, chat, "work")
	f.say(t, other, "stay")
	f.runs.working = map[string]bool{chat.ID: true}
	if err := f.chats.Delete(context.Background(), 1, chat.ID); err != nil {
		t.Fatal(err)
	}
	f.reply(t, chat, "late", "too late")
	if len(f.runs.stopped) == 0 || f.runs.stopped[0] != chat.ID {
		t.Fatalf("stopped %v", f.runs.stopped)
	}
	if got := f.transcript(t, "agentId=a1"); got != "" {
		t.Fatalf("the deleted chat's messages moved to the main chat: %s", got)
	}
	if got := f.transcript(t, "conversationId="+other.ID); got != "stay" {
		t.Fatalf("the other chat lost its messages: %s", got)
	}
}

// The apps hear of what changed, and of nothing else.
func TestChangesAreAnnounced(t *testing.T) {
	f := newFixture(t)
	next := func() event {
		t.Helper()
		select {
		case e := <-f.events:
			return e
		case <-time.After(5 * time.Second):
			t.Fatal("no event")
			return event{}
		}
	}
	f.list(t, 1)
	chat := f.create(t, "a1")
	if e := next(); e.user != 1 || len(e.payload["chats"].([]Chat)) != 3 {
		t.Fatalf("first event %+v", e)
	}
	f.say(t, chat, "Hello")
	changed := next().payload["chats"].([]Chat)
	if len(changed) != 1 || changed[0].ID != chat.ID || changed[0].Title != "Hello" {
		t.Fatalf("changed %+v", changed)
	}
	f.chats.Refresh(1) // nothing happened
	if err := f.chats.Delete(context.Background(), 1, chat.ID); err != nil {
		t.Fatal(err)
	}
	if deleted := next().payload["deleted"].([]string); len(deleted) != 1 || deleted[0] != chat.ID {
		t.Fatalf("deleted %v", deleted)
	}
	select {
	case e := <-f.events:
		t.Fatalf("event for nothing: %+v", e)
	case <-time.After(4 * refreshDelay):
	}
}
