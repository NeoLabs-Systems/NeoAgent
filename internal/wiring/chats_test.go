package wiring

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/chats"
	"github.com/NeoLabs-Systems/neoagent/internal/commands"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
	"github.com/NeoLabs-Systems/neoagent/internal/voice"
)

// gatedModel answers a message once its gate opens. seen gets the request that
// waits at a gate. Naming a chat passes: it is no work the user waits for.
func gatedModel(t *testing.T, gates map[string]chan struct{}, seen chan<- string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			_, _ = io.WriteString(w, `{"data":[{"id":"gpt-5.5"}]}`)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		answer := "ok"
		for name, gate := range gates {
			if !strings.Contains(string(raw), "Work on "+name) || strings.Contains(string(raw), "Name a chat for the list") {
				continue
			}
			answer = "Finished " + name
			select {
			case seen <- string(raw):
			default:
			}
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
		}
		chunk, _ := json.Marshal(map[string]any{"id": "c", "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": answer}}}})
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	t.Cleanup(srv.Close)
	return srv
}

type chatApp struct {
	*App
	chats   *chats.Service
	agentID string
}

func newChatApp(t *testing.T, model *httptest.Server) chatApp {
	t.Helper()
	t.Setenv("OPENAI_API_KEY", "k")
	t.Setenv("OPENAI_BASE_URL", model.URL)
	app := assemble(t)
	if _, err := app.db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'neo', 'x')`); err != nil {
		t.Fatal(err)
	}
	agentID, err := app.models.catalog.store.Agents.Resolve(context.Background(), 1, "")
	if err != nil {
		t.Fatal(err)
	}
	a := chatApp{App: app, agentID: agentID}
	for _, api := range app.Routes {
		if c, ok := api.(*chats.API); ok {
			a.chats = c.Chats
		}
	}
	return a
}

func (a chatApp) open(t *testing.T) string {
	t.Helper()
	chat, err := a.chats.Create(context.Background(), 1, a.agentID, "")
	if err != nil {
		t.Fatal(err)
	}
	return chat.ID
}

// send writes in a chat as the app does and hands back when the run ended.
func (a chatApp) send(t *testing.T, chatID, text string) <-chan agent.Result {
	t.Helper()
	ctx := context.Background()
	if err := a.chats.AddUserMessage(ctx, chats.Entry{UserID: 1, AgentID: a.agentID, ChatID: chatID, Content: text}); err != nil {
		t.Fatal(err)
	}
	done := make(chan agent.Result, 1)
	go func() {
		result, _ := a.engine.RunOnRoute(ctx, 1, text, agent.Options{AgentID: a.agentID, ConversationID: chatID, TriggerSource: "web"})
		done <- result
	}()
	return done
}

func (a chatApp) state(t *testing.T, id string) string {
	t.Helper()
	chat, err := a.chats.Chat(context.Background(), 1, id)
	if err != nil {
		t.Fatal(err)
	}
	return chat.State
}

func (a chatApp) transcript(t *testing.T, id string) string {
	t.Helper()
	recent, err := a.chats.Recent(context.Background(), 1, id, 50)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, m := range recent {
		lines = append(lines, m["content"].(string))
	}
	return strings.Join(lines, "|")
}

func wait[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(20 * time.Second):
		t.Fatal("timed out waiting for " + what)
		panic("unreachable")
	}
}

// A call shows in the chat it was started from. One that comes from nowhere the
// app shows, such as a routine, or from a device that names no chat, joins the
// chat the user was last in.
func TestCallsJoinAChat(t *testing.T) {
	ctx := context.Background()
	db := schematest.Open(t, filepath.Join(t.TempDir(), "calls.db"))
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'neo', 'x');
		INSERT INTO agents (id, user_id, slug, display_name) VALUES ('a1', 1, 'main', 'Main');
		INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title) VALUES ('routine', 1, 'a1', 'tasks', 'task:1', 'News')`); err != nil {
		t.Fatal(err)
	}
	calls := callChats{&chats.Service{DB: db}}
	chatFor := func(conversationID string) string {
		t.Helper()
		id, err := calls.ForCall(ctx, 1, "a1", conversationID)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := chatFor("")
	for _, m := range []voice.ChatMessage{{Role: "user", Content: "What's the weather?"}, {Role: "assistant", Content: "Sunny."}} {
		m.UserID, m.AgentID, m.ChatID, m.Metadata = 1, "a1", first, map[string]any{"platform": "voice_live"}
		if err := calls.Add(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	said, err := calls.chats.Recent(ctx, 1, first, 10)
	if err != nil || len(said) != 2 || said[0]["role"] != "user" || said[1]["content"] != "Sunny." {
		t.Fatalf("transcript %v, %v", said, err)
	}
	if chat, err := calls.chats.Chat(ctx, 1, first); err != nil || chat.Title != "What's the weather?" || chat.Unread {
		t.Errorf("the call's chat: %+v, %v", chat, err)
	}
	other, err := calls.chats.Create(ctx, 1, "a1", "Trip")
	if err != nil {
		t.Fatal(err)
	}
	for from, want := range map[string]string{other.ID: other.ID, "": first, "routine": first, "gone": first} {
		if got := chatFor(from); got != want {
			t.Errorf("a call from %q joins %s, want %s", from, got, want)
		}
	}
}

// Two chats with one agent work at the same time: the second finishes while the
// first is still at it, and each answer lands in its own chat.
func TestTwoChatsWithOneAgentRunAtTheSameTime(t *testing.T) {
	slow, quick, seen := make(chan struct{}), make(chan struct{}), make(chan string, 8)
	a := newChatApp(t, gatedModel(t, map[string]chan struct{}{"slow": slow, "quick": quick}, seen))
	first, second := a.open(t), a.open(t)

	firstDone := a.send(t, first, "Work on slow")
	wait(t, "the first run", seen)
	secondDone := a.send(t, second, "Work on quick")
	request := wait(t, "the second run", seen)
	if strings.Contains(request, `"content":"Work on slow"`) {
		t.Error("the second chat was given the first one's transcript")
	}
	if a.state(t, first) != chats.StateRunning || a.state(t, second) != chats.StateRunning {
		t.Fatalf("states %s, %s", a.state(t, first), a.state(t, second))
	}
	if r := a.engine.FindSteerableRun(1, "web", second); r == nil || r.ConversationID != second {
		t.Fatalf("a follow-up in the second chat would reach %+v", r)
	}

	close(quick)
	if r := wait(t, "the second answer", secondDone); r.Content != "Finished quick" {
		t.Fatalf("second result %+v", r)
	}
	if a.state(t, first) != chats.StateRunning || a.state(t, second) != chats.StateIdle {
		t.Fatalf("after the second: %s, %s", a.state(t, first), a.state(t, second))
	}
	close(slow)
	wait(t, "the first answer", firstDone)
	if got := a.transcript(t, first); got != "Work on slow|Finished slow" {
		t.Errorf("first chat: %s", got)
	}
	if got := a.transcript(t, second); got != "Work on quick|Finished quick" {
		t.Errorf("second chat: %s", got)
	}
}

// /stop, /new and deleting a chat leave the run next door alone.
func TestStopNewAndDeleteLeaveOtherChatsAlone(t *testing.T) {
	gates := map[string]chan struct{}{"kept": make(chan struct{}), "stopped": make(chan struct{}), "deleted": make(chan struct{})}
	seen := make(chan string, 8)
	a := newChatApp(t, gatedModel(t, gates, seen))
	ctx := context.Background()
	kept, stopped, deleted := a.open(t), a.open(t), a.open(t)
	keptDone := a.send(t, kept, "Work on kept")
	wait(t, "the kept run", seen)
	stoppedDone := a.send(t, stopped, "Work on stopped")
	wait(t, "the run to stop", seen)
	deletedDone := a.send(t, deleted, "Work on deleted")
	wait(t, "the run to delete", seen)

	in := func(chat string) commands.Context {
		return commands.Context{UserID: 1, AgentID: a.agentID, Source: "http", ConversationID: chat}
	}
	if _, err := a.commands.Dispatch(ctx, "/stop", in(stopped)); err != nil {
		t.Fatal(err)
	}
	if r := wait(t, "the stop", stoppedDone); r.Status != "stopped" {
		t.Fatalf("stopped run: %+v", r)
	}
	if _, err := a.commands.Dispatch(ctx, "/new", in(stopped)); err != nil {
		t.Fatal(err)
	}
	if err := a.chats.Delete(ctx, 1, deleted); err != nil {
		t.Fatal(err)
	}
	wait(t, "the deleted chat's run", deletedDone)
	var left int
	if err := a.db.R.QueryRow(`SELECT (SELECT COUNT(*) FROM conversation_history WHERE conversation_id = ?1) + (SELECT COUNT(*) FROM conversation_messages WHERE conversation_id = ?1)`, deleted).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d messages of the deleted chat left, %v", left, err)
	}
	if got := a.transcript(t, stopped); got != "" {
		t.Errorf("the cleared chat shows %s", got)
	}

	if a.state(t, kept) != chats.StateRunning {
		t.Fatal("the other chat's run ended too")
	}
	close(gates["kept"])
	if r := wait(t, "the kept answer", keptDone); r.Status != "completed" {
		t.Fatalf("kept run: %+v", r)
	}
	if got := a.transcript(t, kept); got != "Work on kept|Finished kept" {
		t.Errorf("kept chat: %s", got)
	}
}
