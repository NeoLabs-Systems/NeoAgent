package rooms

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

type parallelRoomGate struct {
	reply   string
	release chan struct{}
	idle    chan struct{}
	once    sync.Once
}

func (g *parallelRoomGate) unblock() {
	g.once.Do(func() { close(g.release) })
}

type parallelRoomRunner struct {
	entered chan Turn
	gates   map[string]*parallelRoomGate
}

func (r parallelRoomRunner) Run(ctx context.Context, turn Turn) (string, error) {
	r.entered <- turn
	gate := r.gates[turn.RoomID]
	select {
	case <-gate.release:
		return gate.reply, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (parallelRoomRunner) Abort(int64, string) {}

func TestSameOwnerSoloRoomsCanFinishIndependently(t *testing.T) {
	f := setup(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	const owner int64 = 1
	ownerRoom := func(title string) Room {
		t.Helper()
		room, err := f.router.Store.Create(ctx, owner, title, []string{"a"})
		if err != nil {
			t.Fatal(err)
		}
		return room
	}
	first, second := ownerRoom("Synthetic first"), ownerRoom("Synthetic second")
	firstGate := &parallelRoomGate{reply: "reply one", release: make(chan struct{}), idle: make(chan struct{})}
	secondGate := &parallelRoomGate{reply: "reply two", release: make(chan struct{}), idle: make(chan struct{})}
	fake := parallelRoomRunner{entered: make(chan Turn, 2), gates: map[string]*parallelRoomGate{first.ID: firstGate, second.ID: secondGate}}
	f.router.Runner = fake
	f.router.Emit = func(_ int64, event string, payload any) {
		if event == "room:idle" {
			roomID := payload.(map[string]any)["roomId"].(string)
			close(fake.gates[roomID].idle)
		}
	}

	var posted []*parallelRoomGate
	defer func() {
		for _, gate := range posted {
			gate.unblock()
		}
		for _, gate := range posted {
			select {
			case <-gate.idle:
			case <-time.After(2 * time.Second):
				t.Error("room worker did not exit")
			}
		}
	}()
	post := func(room Room, input string, gate *parallelRoomGate) Turn {
		t.Helper()
		if _, err := f.router.Post(ctx, owner, room.ID, input); err != nil {
			t.Fatal(err)
		}
		posted = append(posted, gate)
		select {
		case turn := <-fake.entered:
			if turn.UserID != owner || turn.RoomID != room.ID || turn.AgentID != "a" ||
				turn.Text != "[user] "+input || !strings.Contains(turn.Context, room.Title) || turn.HeardAgents || turn.RunID == "" {
				t.Fatalf("unexpected synthetic turn: %+v", turn)
			}
			return turn
		case <-ctx.Done():
			t.Fatalf("%s could not start before the other room was released", room.Title)
			return Turn{}
		}
	}
	messages := func(room Room) []Message {
		t.Helper()
		m, err := f.router.Store.Messages(ctx, owner, room.ID, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	checkReply := func(room Room, input string, turn Turn, gate *parallelRoomGate) {
		t.Helper()
		select {
		case <-gate.idle:
		case <-ctx.Done():
			t.Fatalf("%s did not independently finish", room.Title)
		}
		got := messages(room)
		if len(got) != 2 || got[0].RoomID != room.ID || got[0].AgentID != "" || got[0].Content != input ||
			got[1].RoomID != room.ID || got[1].AgentID != "a" || got[1].Content != gate.reply || got[1].RunID != turn.RunID {
			t.Fatalf("unexpected history for %s: %+v", room.Title, got)
		}
	}

	a := post(first, "one", firstGate)
	b := post(second, "two", secondGate)
	if a.RunID == b.RunID || f.router.Activity(first.ID).RunID != a.RunID || f.router.Activity(second.ID).RunID != b.RunID {
		t.Fatal("the room turns were not simultaneously active and independently identified")
	}
	secondGate.unblock()
	checkReply(second, "two", b, secondGate)
	if got := messages(first); len(got) != 1 || got[0].Content != "one" || f.router.Activity(first.ID).RunID != a.RunID {
		t.Fatal("the first room should still be independently pending")
	}
	firstGate.unblock()
	checkReply(first, "one", a, firstGate)
}
