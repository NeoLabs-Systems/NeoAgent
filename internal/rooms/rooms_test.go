package rooms

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"

	"github.com/NeoLabs-Systems/neoagent/internal/schema"
)

// scriptRunner answers each turn with the agent's next scripted reply and
// records what it was given; "block" waits until the turn is stopped.
type scriptRunner struct {
	mu      sync.Mutex
	replies map[string][]string
	turns   []Turn
	aborted []string
}

func (s *scriptRunner) Run(ctx context.Context, t Turn) (string, error) {
	s.mu.Lock()
	s.turns = append(s.turns, t)
	var reply string
	if list := s.replies[t.AgentID]; len(list) > 0 {
		reply, s.replies[t.AgentID] = list[0], list[1:]
	}
	s.mu.Unlock()
	if reply == "block" {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return reply, nil
}

func (s *scriptRunner) Abort(_ int64, runID string) {
	s.mu.Lock()
	s.aborted = append(s.aborted, runID)
	s.mu.Unlock()
}

func (s *scriptRunner) spoke() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, t := range s.turns {
		out = append(out, t.AgentID)
	}
	return out
}

type fixture struct {
	router *Router
	runner *scriptRunner
	room   Room
	idle   chan struct{}
}

func setup(t *testing.T, replies map[string][]string) fixture {
	t.Helper()
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "rooms.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'owner', 'x'), (2, 'other', 'x');
		INSERT INTO agents (id, user_id, slug, display_name) VALUES ('a', 1, 'ada', 'Ada'), ('b', 1, 'bob', 'Bob'), ('c', 1, 'cy', 'Cy'), ('x', 2, 'xena', 'Xena')`); err != nil {
		t.Fatal(err)
	}
	f := fixture{runner: &scriptRunner{replies: replies}, idle: make(chan struct{}, 8)}
	f.router = &Router{Store: &Store{DB: db}, Runner: f.runner, Emit: func(_ int64, event string, _ any) {
		if event == "room:idle" {
			f.idle <- struct{}{}
		}
	}}
	if f.room, err = f.router.Store.Create(ctx, 1, "", []string{"a", "b", "c"}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f fixture) post(t *testing.T, text string) {
	t.Helper()
	if _, err := f.router.Post(context.Background(), 1, f.room.ID, text); err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.idle:
	case <-time.After(5 * time.Second):
		t.Fatal("the room never went idle")
	}
}

func TestRoomsBelongToTheirAccount(t *testing.T) {
	f := setup(t, nil)
	if f.room.Title != "Ada, Bob, Cy" || len(f.room.Members) != 3 || f.room.Members[1].Handle != "bob" {
		t.Fatalf("room = %+v", f.room)
	}
	store := f.router.Store
	if _, err := store.Create(context.Background(), 1, "Pair", []string{"a", "x"}); err == nil {
		t.Fatal("another account's agent joined a room")
	}
	if _, err := store.Create(context.Background(), 1, "Empty", nil); err == nil {
		t.Fatal("a room without an agent was made")
	}
	if _, err := store.Room(context.Background(), 2, f.room.ID); err == nil {
		t.Fatal("another account opened the room")
	}
	if _, err := f.router.Post(context.Background(), 2, f.room.ID, "hi"); err == nil {
		t.Fatal("another account posted in the room")
	}
}

func TestMentionsPickWhoAnswers(t *testing.T) {
	f := setup(t, map[string][]string{"a": {"Hello from Ada", "Again"}, "b": {"Bob here"}, "c": {"Cy here", "Cy again"}})
	f.post(t, "hi all")
	f.post(t, "@bob and @CY, your turn")
	f.post(t, "and you?")
	if got := strings.Join(f.runner.spoke(), ","); got != "a,b,c,c" {
		t.Fatalf("spoke = %s", got)
	}
	// Cy reads everything since it last spoke, by speaker.
	last := f.runner.turns[3]
	if !strings.Contains(last.Text, "[user] and you?") || strings.Contains(last.Text, "[@ada]") || last.HeardAgents {
		t.Fatalf("turn = %+v", last)
	}
	first := f.runner.turns[2]
	if !strings.Contains(first.Text, "[@ada] Hello from Ada") || !strings.Contains(first.Text, "[@bob] Bob here") ||
		!strings.Contains(first.Context, "@ada (Ada)") || strings.Contains(first.Context, "@cy (Cy)") ||
		!first.HeardAgents {
		t.Fatalf("Cy's first turn = %+v", first)
	}
	messages, err := f.router.Store.Messages(context.Background(), 1, f.room.ID, 0, 100)
	if err != nil || len(messages) != 7 || messages[1].AgentID != "a" || messages[1].RunID == "" {
		t.Fatalf("messages = %+v, %v", messages, err)
	}
}

func TestAgentsHandOverUpToTheLimit(t *testing.T) {
	ping := make([]string, 10)
	pong := make([]string, 10)
	for i := range ping {
		ping[i], pong[i] = "over to @bob", "back to @ada"
	}
	f := setup(t, map[string][]string{"a": ping, "b": pong})
	f.post(t, "@ada start")
	turns := f.runner.spoke()
	if len(turns) != MaxRelays+1 || turns[1] != "b" || turns[2] != "a" {
		t.Fatalf("spoke = %v", turns)
	}
	if f.runner.turns[0].HeardAgents || !f.runner.turns[1].HeardAgents {
		t.Fatal("turns that read a reply are not marked")
	}
}

func TestStopEndsTheTurnAndDropsTheRest(t *testing.T) {
	f := setup(t, map[string][]string{"a": {"block"}, "b": {"never"}})
	if _, err := f.router.Post(context.Background(), 1, f.room.ID, "@ada @bob go"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for f.router.Activity(f.room.ID).AgentID != "a" || len(f.runner.spoke()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("Ada never started")
		}
		time.Sleep(10 * time.Millisecond)
	}
	f.router.Stop(1, f.room.ID)
	select {
	case <-f.idle:
	case <-time.After(5 * time.Second):
		t.Fatal("the room never went idle")
	}
	if got := f.runner.spoke(); len(got) != 1 || len(f.runner.aborted) != 1 {
		t.Fatalf("spoke = %v, aborted = %v", got, f.runner.aborted)
	}
	if err := f.router.Store.Delete(context.Background(), 1, f.room.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.router.Store.Messages(context.Background(), 1, f.room.ID, 0, 10); err == nil {
		t.Fatal("a deleted room still has messages")
	}
}

func TestIndependentSoloSessions(t *testing.T) {
	f := setup(t, map[string][]string{"a": {"first reply", "second reply"}})
	ctx := context.Background()
	rooms := make([]Room, 2)
	for i, title := range []string{"Work", "Home"} {
		room, err := f.router.Store.Create(ctx, 1, title, []string{"a", "a"})
		if err != nil || len(room.Members) != 1 {
			t.Fatalf("create solo room: %+v, %v", room, err)
		}
		rooms[i] = room
		f.room = room
		f.post(t, title)
	}
	for i, room := range rooms {
		got, err := f.router.Store.Messages(ctx, 1, room.ID, 0, 100)
		if err != nil || len(got) != 2 || got[0].Content != room.Title {
			t.Fatalf("wrong history for %s: %+v, %v", room.Title, got, err)
		}
		turn := f.runner.turns[i]
		if turn.RoomID != room.ID || turn.AgentID != "a" || turn.Text != "[user] "+room.Title ||
			turn.HeardAgents || strings.Contains(turn.Context, "Group room") {
			t.Fatalf("wrong turn for %s: %+v", room.Title, turn)
		}
		if _, err := f.router.Store.Messages(ctx, 2, room.ID, 0, 100); err == nil {
			t.Fatal("other account read a solo room")
		}
	}
}
