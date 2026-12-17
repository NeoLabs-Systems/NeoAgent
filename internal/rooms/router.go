package rooms

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
)

// MaxRelays is how many times agents may hand the turn to each other after
// one message from the user, so two agents cannot talk forever.
const MaxRelays = 4

// transcriptLimit bounds what one turn reads of the room.
const transcriptLimit = 30

// Turn is one member's turn to speak.
type Turn struct {
	UserID                 int64
	RoomID, AgentID, RunID string
	Title                  string
	// Text is the room since the member last spoke, one entry per speaker.
	Text string
	// Context tells the member who is in the room and how to hand over.
	Context string
	// HeardAgents marks a turn whose text holds other members' replies:
	// model output that may carry outside content, so the turn does not act
	// with the user's full trust.
	HeardAgents bool
}

// Runner runs a member's turn as a run of that agent and returns its reply.
type Runner interface {
	Run(ctx context.Context, t Turn) (string, error)
	Abort(userID int64, runID string)
}

// Router takes the user's messages into rooms and has the members answer,
// one at a time per room.
type Router struct {
	Store  *Store
	Runner Runner
	Emit   func(userID int64, event string, payload any)
	Log    *slog.Logger

	mu     sync.Mutex
	queues map[string]*queue
}

type queue struct {
	userID  int64
	pending []turn
	runID   string // the member speaking now
	agentID string
	cancel  context.CancelFunc
}

type turn struct {
	agentID string
	relays  int
}

// Activity is who is speaking in a room right now ("" when nobody).
type Activity struct {
	AgentID string `json:"agentId,omitempty"`
	RunID   string `json:"runId,omitempty"`
}

// Post adds the user's message to a room and starts the turns it asks for:
// the members it mentions, or else the member that spoke last.
func (r *Router) Post(ctx context.Context, userID int64, roomID, content string) (Message, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return Message{}, apperr.New(http.StatusBadRequest, "The message is empty.", "ROOM_MESSAGE_EMPTY")
	}
	room, err := r.Store.Room(ctx, userID, roomID)
	if err != nil {
		return Message{}, err
	}
	msg, err := r.Store.add(ctx, roomID, "", "", content)
	if err != nil {
		return Message{}, err
	}
	r.Emit(userID, "room:message", msg)
	targets := mentioned(room, content, "")
	if len(targets) == 0 {
		if last := r.Store.lastSpeaker(ctx, roomID); last != "" {
			if _, ok := room.member(last); ok {
				targets = []string{last}
			}
		}
	}
	if len(targets) == 0 && len(room.Members) > 0 {
		targets = []string{room.Members[0].AgentID}
	}
	r.enqueue(userID, roomID, targets, 0)
	return msg, nil
}

// Activity says who is speaking in a room.
func (r *Router) Activity(roomID string) Activity {
	r.mu.Lock()
	defer r.mu.Unlock()
	if q := r.queues[roomID]; q != nil {
		return Activity{AgentID: q.agentID, RunID: q.runID}
	}
	return Activity{}
}

// Stop ends the member speaking now and drops the turns after it.
func (r *Router) Stop(userID int64, roomID string) {
	r.mu.Lock()
	q := r.queues[roomID]
	if q == nil || q.userID != userID {
		r.mu.Unlock()
		return
	}
	q.pending = nil
	runID, cancel := q.runID, q.cancel
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if runID != "" {
		r.Runner.Abort(userID, runID)
	}
}

func (r *Router) enqueue(userID int64, roomID string, agentIDs []string, relays int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.queues == nil {
		r.queues = map[string]*queue{}
	}
	q := r.queues[roomID]
	start := q == nil
	if start {
		q = &queue{userID: userID}
		r.queues[roomID] = q
	}
	for _, id := range agentIDs {
		if !q.has(id) {
			q.pending = append(q.pending, turn{agentID: id, relays: relays})
		}
	}
	if start {
		go r.work(roomID, q)
	}
}

func (q *queue) has(agentID string) bool {
	for _, t := range q.pending {
		if t.agentID == agentID {
			return true
		}
	}
	return false
}

// work runs a room's turns until none are left.
func (r *Router) work(roomID string, q *queue) {
	defer r.Emit(q.userID, "room:idle", map[string]any{"roomId": roomID})
	for {
		r.mu.Lock()
		if len(q.pending) == 0 {
			delete(r.queues, roomID)
			r.mu.Unlock()
			return
		}
		next := q.pending[0]
		q.pending = q.pending[1:]
		ctx, cancel := context.WithCancel(context.Background())
		q.agentID, q.runID, q.cancel = next.agentID, uuid.NewString(), cancel
		runID := q.runID
		r.mu.Unlock()
		r.speak(ctx, q.userID, roomID, runID, next)
		cancel()
	}
}

// speak has one member answer and queues the members its reply hands over to.
func (r *Router) speak(ctx context.Context, userID int64, roomID, runID string, t turn) {
	room, err := r.Store.Room(ctx, userID, roomID)
	if err != nil {
		return
	}
	self, ok := room.member(t.agentID)
	if !ok {
		return
	}
	unseen, err := r.Store.since(ctx, roomID, t.agentID, transcriptLimit)
	if err != nil || len(unseen) == 0 {
		return
	}
	r.Emit(userID, "room:turn", map[string]any{"roomId": roomID, "agentId": t.agentID, "runId": runID})
	reply, err := r.Runner.Run(ctx, Turn{UserID: userID, RoomID: roomID, AgentID: t.agentID, RunID: runID, Title: room.Title,
		Text: transcript(room, unseen), Context: roomContext(room, self),
		HeardAgents: slices.ContainsFunc(unseen, func(m Message) bool { return m.AgentID != "" })})
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		if r.Log != nil {
			r.Log.Warn("Room turn failed", "room", roomID, "agent", t.agentID, "err", err)
		}
		r.Emit(userID, "room:turn_failed", map[string]any{"roomId": roomID, "agentId": t.agentID, "runId": runID, "error": err.Error()})
		return
	}
	if reply = strings.TrimSpace(reply); reply == "" {
		return
	}
	msg, err := r.Store.add(context.WithoutCancel(ctx), roomID, t.agentID, runID, reply)
	if err != nil {
		return
	}
	r.Emit(userID, "room:message", msg)
	if t.relays < MaxRelays {
		r.enqueue(userID, roomID, mentioned(room, reply, t.agentID), t.relays+1)
	}
}

var mentionPattern = regexp.MustCompile(`(?i)(?:^|[^\w@])@([a-z0-9][a-z0-9_-]*)`)

// mentioned is the members text mentions by handle, in order, without self.
func mentioned(room Room, text, self string) []string {
	var out []string
	for _, m := range mentionPattern.FindAllStringSubmatch(text, -1) {
		for _, member := range room.Members {
			if strings.EqualFold(member.Handle, m[1]) && member.AgentID != self && !slices.Contains(out, member.AgentID) {
				out = append(out, member.AgentID)
			}
		}
	}
	return out
}

// transcript is what a member reads: one entry per message, by speaker.
func transcript(room Room, messages []Message) string {
	entries := make([]string, 0, len(messages))
	for _, m := range messages {
		speaker := "[user]"
		if m.AgentID != "" {
			member, _ := room.member(m.AgentID)
			speaker = "[@" + member.Handle + "]"
		}
		entries = append(entries, speaker+" "+m.Content)
	}
	return strings.Join(entries, "\n\n")
}

func roomContext(room Room, self Member) string {
	if len(room.Members) == 1 {
		return prompts.Render("runtime/solo-room.md", map[string]string{"title": room.Title})
	}
	var others []string
	example := ""
	for _, m := range room.Members {
		if m.AgentID == self.AgentID {
			continue
		}
		if example == "" {
			example = m.Handle
		}
		others = append(others, fmt.Sprintf("- @%s (%s)", m.Handle, m.Name))
	}
	return prompts.Render("runtime/room.md", map[string]string{"title": room.Title, "self": self.Handle,
		"members": strings.Join(others, "\n"), "example": example})
}
