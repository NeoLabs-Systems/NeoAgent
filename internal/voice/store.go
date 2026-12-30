package voice

import (
	"context"
	"encoding/json"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/livevoice"
)

// turnStore keeps what is said on a call. A spoken turn is stored exactly like
// a typed one: in the chat the app shows, and in the conversation thread that
// later runs load as context.
type turnStore struct {
	db             *dbx.DB
	chats          Chats
	userID         int64
	agentID        string
	conversationID string
	chatID         string
	sessionID      string
}

type turnMetadata struct {
	Platform  string `json:"platform"`
	SessionID string `json:"sessionId,omitempty"`
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// RecordTurn stores one spoken turn.
func (s turnStore) RecordTurn(role, content string) error {
	text := livevoice.TrimJS(content)
	if text == "" {
		return nil
	}
	ctx := context.Background()
	metadata := turnMetadata{Platform: "voice_live", SessionID: s.sessionID}
	if err := s.chats.Add(ctx, ChatMessage{UserID: s.userID, AgentID: s.agentID, ChatID: s.chatID, Role: role, Content: text, Metadata: metadata}); err != nil {
		return err
	}
	meta, _ := json.Marshal(metadata)
	// The user may delete the chat during the call.
	_, err := s.db.W.ExecContext(ctx, `INSERT INTO conversation_messages (
		conversation_id, agent_id, role, content, metadata_json
	) SELECT ?1, ?2, ?3, ?4, ?5 WHERE EXISTS (SELECT 1 FROM conversations WHERE id = ?1)`, s.conversationID, nullable(s.agentID), role, text, string(meta))
	return err
}

// RecordTaskReply stores the reply of a hand-off that finishes after the call
// ended or was never heard. Like a typed request's, its reply joins the chat
// (the run itself already stored it in the conversation thread).
func (s turnStore) RecordTaskReply(runID, content string) error {
	return s.chats.Add(context.Background(), ChatMessage{UserID: s.userID, AgentID: s.agentID, ChatID: s.chatID, RunID: runID,
		Role: "assistant", Content: content, Metadata: turnMetadata{Platform: "voice_live"}})
}
