package chats

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"

	"github.com/NeoLabs-Systems/neoagent/internal/agentscope"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
)

// fakeRuns works in the conversations it is told to.
type fakeRuns struct {
	mu      sync.Mutex
	working map[string]bool
	stopped []string
	since   string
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

func (f *fakeRuns) StopSince(_ context.Context, _ int64, id string, since time.Time) {
	f.since = id + " " + since.Format(time.DateTime)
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
	f := fixture{db: db, runs: &fakeRuns{}, events: make(chan event, 32)}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f.chats = &Service{DB: db, Runs: f.runs, Log: log,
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

// A request that names no chat means the one the user last said something in,
// for reading and sending alike.
func TestTheCurrentChat(t *testing.T) {
	f := newFixture(t)
	current := func(agentID string) string {
		t.Helper()
		chat, err := f.chats.Current(context.Background(), 1, agentID)
		if err != nil {
			t.Fatal(err)
		}
		return chat.ID
	}
	first := current("a1")
	if f.chat(t, first).AgentID != "a1" || current("a1") != first {
		t.Fatal("an agent without a chat gets a new one each time")
	}
	f.say(t, f.chat(t, first), "in the first")
	second := f.create(t, "a1")
	f.say(t, second, "in the second")
	other := f.create(t, "a2")
	f.say(t, other, "to the other agent")
	// What the agent reports on its own does not move the user elsewhere.
	if err := f.chats.OpenForWork(context.Background(), 1, "a1", "task-1", "Research"); err != nil {
		t.Fatal(err)
	}
	f.reply(t, f.chat(t, "task-1"), "r", "Done")
	if got := current("a1"); got != second.ID || f.transcript(t, "agentId=a1") != "in the second" || f.transcript(t, "") != "in the second" {
		t.Fatalf("current chat %s", got)
	}
	if got := f.transcript(t, "agentId=a2"); got != "to the other agent" {
		t.Fatalf("the other agent's chat shows %s", got)
	}
	f.say(t, f.chat(t, first), "back again")
	if current("a1") != first {
		t.Fatal("the user went back to the first chat")
	}
	if err := f.chats.Delete(context.Background(), 1, first); err != nil || current("a1") != second.ID {
		t.Fatalf("after deleting it: %v", err)
	}
}

// Work brings the id of its chat, so all of it lands in one, also after the
// user deleted that.
func TestAChatForWork(t *testing.T) {
	f := newFixture(t)
	open := func() {
		t.Helper()
		if err := f.chats.OpenForWork(context.Background(), 1, "a1", "task-1", "Compare the offers\nand more"); err != nil {
			t.Fatal(err)
		}
	}
	open()
	open()
	if chat := f.chat(t, "task-1"); chat.Title != "Compare the offers" || chat.Unread || len(f.list(t, 1)) != 1 {
		t.Fatalf("chats %+v", f.list(t, 1))
	}
	f.reply(t, f.chat(t, "task-1"), "r1", "The first is cheapest.")
	if !f.chat(t, "task-1").Unread {
		t.Fatal("the result is not new")
	}
	if err := f.chats.Delete(context.Background(), 1, "task-1"); err != nil {
		t.Fatal(err)
	}
	open()
	if got := f.transcript(t, "conversationId=task-1"); got != "" {
		t.Fatalf("deleted messages are back: %s", got)
	}
}

// Conversations on messengers are listed to be read; they are changed where
// they take place.
func TestMessengerChats(t *testing.T) {
	f := newFixture(t)
	f.chats.Addresses = func(_ context.Context, _ int64, _, platform, id string) []string {
		if platform == "whatsapp" {
			return []string{id, "49170"}
		}
		return []string{id}
	}
	f.exec(t, `INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title) VALUES
		('sam', 1, 'a1', 'telegram', '77', 'telegram — Sam'), ('max', 1, 'a1', 'whatsapp', 'lid-1', 'whatsapp — Max'),
		('routine', 1, 'a1', 'tasks', 'task:1', 'News'), ('quiet', 1, 'a1', 'slack', 'C1', 'slack — Team')`)
	f.exec(t, `INSERT INTO messages (user_id, agent_id, role, content, platform, platform_chat_id, created_at) VALUES
		(1, 'a1', 'user', 'hi from Sam', 'telegram', '77', '2026-01-01T10:00:00.000Z'), (1, 'a1', 'assistant', 'hello Sam', 'telegram', '77', '2026-01-01 10:01:00'),
		(1, 'a1', 'user', 'someone else', 'telegram', '78', '2026-01-01 10:02:00'),
		(1, 'a1', 'user', 'by number', 'whatsapp', '49170', '2026-01-01 10:03:00'), (1, 'a1', 'assistant', 'by lid', 'whatsapp', 'lid-1', '2026-01-01 10:04:00'),
		(1, 'a2', 'user', 'to a2', 'telegram', '77', '2026-01-01 10:05:00'), (2, 'b1', 'user', 'to bob', 'telegram', '77', '2026-01-01 10:06:00')`)
	f.exec(t, `INSERT INTO conversation_history (user_id, agent_id, conversation_id, role, content, metadata, created_at) VALUES
		(1, 'a1', 'sam', 'assistant', 'on the phone', '{"platform":"voice_live"}', '2026-01-01 10:00:30')`)
	want := []Chat{
		{ID: "max", AgentID: "a1", Platform: "whatsapp", Title: "Max", State: StateIdle, UpdatedAt: "2026-01-01 10:04:00", address: "lid-1"},
		{ID: "sam", AgentID: "a1", Platform: "telegram", Title: "Sam", State: StateIdle, UpdatedAt: "2026-01-01 10:01:00", address: "77"},
	}
	if got := f.list(t, 1); !slices.Equal(got, want) {
		t.Fatalf("chats %+v, want %+v", got, want)
	}
	for id, want := range map[string]string{"sam": "hi from Sam|on the phone|hello Sam", "max": "by number|by lid"} {
		if got := f.transcript(t, "conversationId="+id); got != want {
			t.Errorf("%s shows %s, want %s", id, got, want)
		}
	}
	for _, c := range [][2]string{{"PATCH", ""}, {"DELETE", ""}, {"POST", "/read"}} {
		if code, body := f.call(t, 1, c[0], "/api/chats/sam"+c[1], `{"title":"mine"}`); code != 409 || !strings.Contains(body, "CHAT_ELSEWHERE") {
			t.Errorf("%s: %d %s", c[0], code, body)
		}
	}
	if err := f.chats.Clear(context.Background(), 1, "sam"); err == nil {
		t.Error("the app emptied a chat on Telegram")
	}
	current, err := f.chats.Current(context.Background(), 1, "a1")
	if err != nil || current.Platform != appPlatform {
		t.Errorf("a messenger chat became the current one: %+v, %v", current, err)
	}
}

// The list is read on every change, so it must not go through all messages for
// every room.
func TestTheListLooksMessagesUpByPlatform(t *testing.T) {
	f := newFixture(t)
	rows, err := f.db.R.Query(`EXPLAIN QUERY PLAN `+chatsQuery, sql.Named("userId", 1), sql.Named("chatId", ""))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	lookups := 0
	for rows.Next() {
		var id, parent, unused int
		var step string
		if err := rows.Scan(&id, &parent, &unused, &step); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(step, "SEARCH m ") || strings.HasPrefix(step, "SCAN m") {
			lookups++
			if !strings.Contains(step, "(platform=?") {
				t.Errorf("messages are read with %q", step)
			}
		}
	}
	if lookups != 2 {
		t.Errorf("%d lookups of messages in the plan", lookups)
	}
}

func TestChatRoutes(t *testing.T) {
	f := newFixture(t)
	code, body := f.call(t, 1, "POST", "/api/chats", `{"agentId":"a2"}`)
	var chat Chat
	if err := json.Unmarshal([]byte(body), &chat); err != nil || code != http.StatusCreated || chat.AgentID != "a2" || chat.Title != "" {
		t.Fatalf("create: %d %s", code, body)
	}
	want := `{"id":"` + chat.ID + `","agentId":"a2","platform":"web","title":"","state":"idle","unread":false,"updatedAt":"` + chat.UpdatedAt + `"}`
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

	f.say(t, chat, "hello")
	if code, body := f.call(t, 1, "DELETE", path, ""); code != 200 || body != `{"success":true}` {
		t.Errorf("delete: %d %s", code, body)
	}
	if code, _ := f.call(t, 1, "DELETE", path, ""); code != 404 {
		t.Errorf("delete twice: %d", code)
	}
	// An agent can do without any chat.
	if _, body := f.call(t, 1, "GET", "/api/chats", ""); body != `{"chats":[]}` {
		t.Errorf("chats left: %s", body)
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
}

func TestStateAndUnread(t *testing.T) {
	f := newFixture(t)
	chat, other, idle := f.create(t, "a1"), f.create(t, "a1"), f.create(t, "a1")
	f.runs.working = map[string]bool{chat.ID: true}
	if f.chat(t, chat.ID).State != StateRunning || f.chat(t, other.ID).State != StateIdle || f.chat(t, idle.ID).State != StateIdle {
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
	if got := f.chat(t, idle.ID); got.State != StateIdle {
		t.Fatalf("chat without work: %+v", got)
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
	if chats := f.list(t, 1); len(chats) != 1 {
		t.Fatalf("the late answer opened a chat: %+v", chats)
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
	chat := f.create(t, "a1")
	if e := next(); e.user != 1 || len(e.payload["chats"].([]Chat)) != 1 {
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

func TestAStoredMessageIsKnownByTheIDTheAppGaveIt(t *testing.T) {
	f := newFixture(t)
	chat, other := f.create(t, "a1"), f.create(t, "a1")
	if err := f.chats.AddUserMessage(t.Context(), Entry{UserID: 1, AgentID: "a1", ChatID: chat.ID, Content: "hi", Metadata: map[string]any{"messageId": "m1"}}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		user     int64
		chat, id string
		want     bool
	}{{1, chat.ID, "m1", true}, {1, chat.ID, "m2", false}, {1, other.ID, "m1", false}, {2, chat.ID, "m1", false}} {
		if got, err := f.chats.HasUserMessage(t.Context(), c.user, c.chat, c.id); err != nil || got != c.want {
			t.Errorf("user %d, chat %s, id %s: %v %v", c.user, c.chat, c.id, got, err)
		}
	}
}

// What came with a message stays known to the agent in later messages, and the
// user's text stays as it was written.
func TestRecentNamesTheFilesOfAMessage(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	chat := f.create(t, "a1")
	if err := f.chats.AddUserMessage(ctx, Entry{UserID: 1, AgentID: "a1", ChatID: chat.ID, Content: "Look",
		Metadata: map[string]any{"attachments": []map[string]any{{"id": "x", "name": "a.png", "mimeType": "image/png", "path": "inbox/1_a.png"}}}}); err != nil {
		t.Fatal(err)
	}
	recent, err := f.chats.Recent(ctx, 1, chat.ID, 5)
	if err != nil || len(recent) != 1 || !strings.Contains(recent[0]["content"].(string), "- inbox/1_a.png (image/png)") {
		t.Fatalf("%v %v", recent, err)
	}
	if _, page := f.call(t, 1, "GET", "/api/agents/chat-history?conversationId="+chat.ID, ""); !strings.Contains(page, `"content":"Look"`) {
		t.Fatal(page)
	}
}
