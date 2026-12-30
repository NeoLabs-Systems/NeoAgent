package chats

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// The transcript of a chat is its rows of conversation_history h. A further
// chat owns the rows that name it. The main chat has all the agent's others:
// what was written before there were several chats, calls, and results of
// routines and tasks that belong to no chat.

// extraChats selects the further chats of the agent that the two SQL
// expressions name.
func extraChats(userID, agentID string) string {
	return `SELECT id FROM conversations WHERE user_id = ` + userID + ` AND agent_id = ` + agentID + ` AND platform = 'web' AND platform_chat_id = id`
}

// transcriptOf is the condition for a chat, with the arguments it takes.
func transcriptOf(userID int64, c Chat) (string, []any) {
	if c.Main {
		return `h.user_id = @userId AND h.agent_id = @agentId AND (h.conversation_id IS NULL OR h.conversation_id NOT IN (` +
			extraChats("@userId", "@agentId") + `))`, []any{sql.Named("userId", userID), sql.Named("agentId", c.AgentID)}
	}
	return `h.user_id = @userId AND h.conversation_id = @chatId`, []any{sql.Named("userId", userID), sql.Named("chatId", c.ID)}
}

// Entry is a message to add to a chat.
type Entry struct {
	UserID         int64
	AgentID, RunID string
	// ChatID may be empty: the entry then shows in the agent's main chat.
	ChatID  string
	Content string
	// Metadata is stored as JSON.
	Metadata any
}

// insert adds a message, unless its chat was deleted meanwhile.
const insert = `INSERT INTO conversation_history (user_id, agent_id, agent_run_id, conversation_id, role, content, metadata)
	SELECT @userId, @agentId, @runId, @chatId, @role, @content, @metadata
	WHERE @chatId IS NULL OR EXISTS (SELECT 1 FROM conversations WHERE id = @chatId)`

func (s *Service) add(ctx context.Context, tx execer, role string, e Entry) (sql.Result, error) {
	metadata, err := json.Marshal(e.Metadata)
	if err != nil {
		return nil, err
	}
	return tx.ExecContext(ctx, insert, sql.Named("userId", e.UserID), sql.Named("agentId", nullable(e.AgentID)), sql.Named("runId", nullable(e.RunID)),
		sql.Named("chatId", nullable(e.ChatID)), sql.Named("role", role), sql.Named("content", e.Content), sql.Named("metadata", string(metadata)))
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
		_, err = tx.ExecContext(ctx, `UPDATE conversations AS c SET title = ? WHERE c.id = ? AND COALESCE(c.title, '') = '' AND `+isExtra, titleFrom(e.Content), e.ChatID)
		return err
	})
	s.Refresh(e.UserID)
	return err
}

// AddReply stores what the agent answered.
func (s *Service) AddReply(ctx context.Context, e Entry) error {
	_, err := s.add(ctx, s.DB.W, "assistant", e)
	s.Refresh(e.UserID)
	return err
}

// Recent is the end of a chat, oldest message first, and whether it is a main
// chat. A conversation that is no chat has none.
func (s *Service) Recent(ctx context.Context, userID int64, id string, limit int) (recent []map[string]any, main bool, err error) {
	chat, err := s.Chat(ctx, userID, id)
	if errors.Is(err, errNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	where, args := transcriptOf(userID, chat)
	rows, err := s.DB.R.QueryContext(ctx, `SELECT h.role, COALESCE(h.content, '') FROM conversation_history h WHERE `+where+`
		ORDER BY h.created_at DESC, h.id DESC LIMIT @limit`, append(args, sql.Named("limit", limit))...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var role, content string
		if err := rows.Scan(&role, &content); err != nil {
			return nil, false, err
		}
		recent = append([]map[string]any{{"role": role, "content": content}}, recent...)
	}
	return recent, chat.Main, rows.Err()
}

// Clear empties a chat's transcript. A name taken from a message goes with it;
// one the user gave stays.
func (s *Service) Clear(ctx context.Context, userID int64, id string) error {
	chat, err := s.Chat(ctx, userID, id)
	if err != nil {
		return err
	}
	where, args := transcriptOf(userID, chat)
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM conversation_history AS h WHERE `+where, args...); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE conversations AS c SET title = '' WHERE c.id = ? AND c.title_set = 0 AND `+isExtra, id)
		return err
	})
	s.Refresh(userID)
	return err
}
