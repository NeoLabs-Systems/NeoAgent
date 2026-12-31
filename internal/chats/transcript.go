package chats

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/NeoLabs-Systems/neoagent/internal/attachments"
)

// ofChat is the condition for the rows h of conversation_history that are a
// chat's transcript.
const ofChat = `h.user_id = @userId AND h.conversation_id = @chatId`

// Entry is a message to add to a chat.
type Entry struct {
	UserID                 int64
	AgentID, RunID, ChatID string
	Content                string
	// Metadata is stored as JSON.
	Metadata any
}

// insert adds a message, unless its chat was deleted meanwhile.
const insert = `INSERT INTO conversation_history (user_id, agent_id, agent_run_id, conversation_id, role, content, metadata)
	SELECT @userId, @agentId, @runId, @chatId, @role, @content, @metadata
	WHERE EXISTS (SELECT 1 FROM conversations WHERE id = @chatId)`

func (s *Service) add(ctx context.Context, tx execer, role string, e Entry) (sql.Result, error) {
	metadata, err := json.Marshal(e.Metadata)
	if err != nil {
		return nil, err
	}
	return tx.ExecContext(ctx, insert, sql.Named("userId", e.UserID), sql.Named("agentId", nullable(e.AgentID)), sql.Named("runId", nullable(e.RunID)),
		sql.Named("chatId", e.ChatID), sql.Named("role", role), sql.Named("content", e.Content), sql.Named("metadata", string(metadata)))
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// AddUserMessage stores what the user wrote. It names a chat that has no name
// yet, and whoever writes in a chat has read it.
func (s *Service) AddUserMessage(ctx context.Context, e Entry) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		added, err := s.add(ctx, tx, "user", e)
		if err != nil {
			return err
		}
		id, err := added.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE conversations SET read_history_id = ? WHERE id = ?`, id, e.ChatID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE conversations AS c SET title = ? WHERE c.id = ? AND COALESCE(c.title, '') = '' AND `+inApp, titleFrom(e.Content), e.ChatID)
		return err
	})
	s.Refresh(e.UserID)
	s.label(e)
	return err
}

// HasUserMessage says whether the message an app gave this id was stored in the
// last days; an app sends one again as soon as it is back online.
func (s *Service) HasUserMessage(ctx context.Context, userID int64, chatID, messageID string) (bool, error) {
	var stored bool
	err := s.DB.R.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM conversation_history
		WHERE conversation_id = ? AND created_at > datetime('now', '-7 days') AND user_id = ? AND role = 'user'
		AND json_extract(metadata, '$.messageId') = ?)`, chatID, userID, messageID).Scan(&stored)
	return stored, err
}

// AddReply stores what the agent answered.
func (s *Service) AddReply(ctx context.Context, e Entry) error {
	_, err := s.add(ctx, s.DB.W, "assistant", e)
	s.Refresh(e.UserID)
	s.label(e)
	return err
}

// Recent is the end of a chat, oldest message first.
func (s *Service) Recent(ctx context.Context, userID int64, id string, limit int) (recent []map[string]any, err error) {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT h.role, COALESCE(h.content, ''), COALESCE(json_extract(h.metadata, '$.attachments'), '[]') FROM conversation_history h WHERE `+ofChat+`
		ORDER BY h.created_at DESC, h.id DESC LIMIT @limit`, sql.Named("userId", userID), sql.Named("chatId", id), sql.Named("limit", limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var role, content, attached string
		if err := rows.Scan(&role, &content, &attached); err != nil {
			return nil, err
		}
		var files []attachments.Attachment
		if err := json.Unmarshal([]byte(attached), &files); err != nil {
			return nil, err
		}
		recent = append([]map[string]any{{"role": role, "content": attachments.Prompt(content, files)}}, recent...)
	}
	return recent, rows.Err()
}

// unlabel takes back what a chat was called for its messages: the tags, and
// the name unless the user gave it.
const unlabel = `UPDATE conversations SET title = CASE title_set WHEN 1 THEN title ELSE '' END, tags_json = NULL WHERE id = ?`

// Clear empties a chat's transcript, and its labels go with it.
func (s *Service) Clear(ctx context.Context, userID int64, id string) error {
	if _, err := s.own(ctx, userID, id); err != nil {
		return err
	}
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM conversation_history AS h WHERE `+ofChat, sql.Named("userId", userID), sql.Named("chatId", id)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, unlabel, id)
		return err
	})
	s.Refresh(userID)
	return err
}
