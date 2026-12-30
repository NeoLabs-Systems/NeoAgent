package agent

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
)

// What the app's chats need from the engine: which conversations are being
// worked in, stopping one of them, answers in their transcript, and a chat for
// work that has none.

// chat is the conversation whose chat shows the run.
func (r *Run) chat() string { return orText(r.ConversationID, r.Options.ShownIn) }

// Working are a user's conversations with a run going in them, each with
// whether the user waits for it: background work leaves a chat free. Sub-agents
// do not count.
func (e *Engine) Working(userID int64) map[string]bool {
	working := map[string]bool{}
	for _, r := range e.activeRuns() {
		if r.UserID != userID || r.chat() == "" || r.SubagentDepth > 0 {
			continue
		}
		working[r.chat()] = working[r.chat()] || !r.InBackground()
	}
	return working
}

// StopConversation stops every active run in a user's conversation, background
// work included.
func (e *Engine) StopConversation(userID int64, conversationID string) {
	for _, r := range e.activeRuns() {
		if conversationID != "" && r.UserID == userID && r.chat() == conversationID {
			e.StopRun(r.ID, "")
		}
	}
}

// stopPatience is how long StopSince waits for the runs to end. A tool that
// does not let go must not hold up the user for longer.
const stopPatience = 5 * time.Second

// StopSince stops the run a user waits for in a conversation and the ones
// started there since, and waits until they have written their last. Background
// work from before goes on.
func (e *Engine) StopSince(ctx context.Context, userID int64, conversationID string, since time.Time) {
	stopping := map[string]bool{}
	for _, r := range e.activeRuns() {
		if conversationID != "" && r.UserID == userID && r.chat() == conversationID && (!r.InBackground() || !r.StartedAt.Before(since)) {
			e.StopRun(r.ID, "")
			stopping[r.ID] = true
		}
	}
	ctx, cancel := context.WithTimeout(ctx, stopPatience)
	defer cancel()
	for slices.ContainsFunc(e.activeRuns(), func(r *Run) bool { return stopping[r.ID] }) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func (e *Engine) chatsChanged(userID int64) {
	if e.deps.ChatsChanged != nil {
		e.deps.ChatsChanged(userID)
	}
}

// addAnswer puts an answer into the transcript of a chat, unless the chat was
// deleted meanwhile.
func (e *Engine) addAnswer(ctx context.Context, userID int64, agentID, runID, conversationID, content, metadata string) {
	e.execDB(ctx, `INSERT INTO conversation_history (user_id, agent_id, agent_run_id, conversation_id, role, content, metadata)
		SELECT ?1, ?2, ?3, ?4, 'assistant', ?5, ?6 WHERE EXISTS (SELECT 1 FROM conversations WHERE id = ?4)`,
		userID, nullString(agentID), nullString(runID), conversationID, content, metadata)
	e.chatsChanged(userID)
}

// openChat is the app's chat with this id, made anew when there is none: work
// that has no chat to report to gets one of its own, and work whose chat was
// deleted keeps to the one that takes its place.
func (e *Engine) openChat(ctx context.Context, userID int64, agentID, id, work string) string {
	if id == "" {
		id = uuid.NewString()
	}
	if agentID == "" {
		agentID, _ = e.deps.Agents.Resolve(ctx, userID, "")
	}
	if err := e.deps.OpenChat(ctx, userID, agentID, id, work); err != nil {
		e.log.Error("Could not open a chat for work", "chat", id, "error", err)
	}
	return id
}
