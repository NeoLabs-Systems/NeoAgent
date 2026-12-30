package agent

import "context"

// What the app's chats need from the engine: which conversations are being
// worked in, stopping one of them, and answers in their transcript.

// chat is the conversation whose chat shows the run.
func (r *Run) chat() string { return orText(r.ConversationID, r.Options.ShownIn) }

// Working are a user's conversations with a run going in them, each with
// whether the user waits for it: background work leaves a chat free. Sub-agents
// and tasks from other agents do not count.
func (e *Engine) Working(userID int64) map[string]bool {
	working := map[string]bool{}
	for _, r := range e.activeRuns() {
		if r.UserID != userID || r.chat() == "" || r.SubagentDepth > 0 || r.TriggerType == "agent_delegation" {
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

func (e *Engine) chatsChanged(userID int64) {
	if e.deps.ChatsChanged != nil {
		e.deps.ChatsChanged(userID)
	}
}

// addAnswer puts an answer into the transcript of a chat, unless the chat was
// deleted meanwhile. Without a conversation it shows in the agent's main chat.
func (e *Engine) addAnswer(ctx context.Context, userID int64, agentID, runID, conversationID, content, metadata string) {
	e.execDB(ctx, `INSERT INTO conversation_history (user_id, agent_id, agent_run_id, conversation_id, role, content, metadata)
		SELECT ?1, ?2, ?3, ?4, 'assistant', ?5, ?6 WHERE ?4 IS NULL OR EXISTS (SELECT 1 FROM conversations WHERE id = ?4)`,
		userID, nullString(agentID), nullString(runID), nullString(conversationID), content, metadata)
	e.chatsChanged(userID)
}

// conversationExists tells whether work may still report to a conversation.
func (e *Engine) conversationExists(ctx context.Context, id string) bool {
	var found bool
	_ = e.deps.DB.R.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM conversations WHERE id = ?)`, id).Scan(&found)
	return found
}
