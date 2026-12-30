// Package chats is an agent's chats in the app. Every agent has a main chat,
// made on first use and kept for good, and any number of further ones. A chat
// is a conversation of the "web" platform, so runs, questions, the task ledger
// and what the model reads hang on it like on any other conversation; this
// package adds the list, its live state and the transcript the app shows.
package chats

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// What a chat is doing.
const (
	StateApproval = "approval" // a tool call waits for the user's approval
	StateQuestion = "question" // the agent asked something and waits
	StateRunning  = "running"
	// StateBackground is work the user need not wait for.
	StateBackground = "background"
	StateIdle       = "idle"
)

// Chat is one entry of the list. Title is empty until the first message names
// it; the main chat has one only when the user gave it a name.
type Chat struct {
	ID        string `json:"id"`
	AgentID   string `json:"agentId"`
	Title     string `json:"title"`
	Main      bool   `json:"main"`
	State     string `json:"state"`
	Unread    bool   `json:"unread"`
	UpdatedAt string `json:"updatedAt"`
}

// Runs is the agent engine as chats need it.
type Runs interface {
	// Working are the user's conversations with a run going in them, each with
	// whether the user waits for it.
	Working(userID int64) map[string]bool
	// StopConversation stops every run of a conversation.
	StopConversation(userID int64, conversationID string)
}

// Service keeps the chats of all accounts.
type Service struct {
	DB *dbx.DB
	// MainChat is the id of an agent's main chat, which it makes when missing.
	MainChat func(ctx context.Context, userID int64, agentID string) (string, error)
	Runs     Runs
	// Emit sends an event to the user's connected apps.
	Emit func(userID int64, event string, payload any)
	Log  *slog.Logger

	mu     sync.Mutex
	queued map[int64]bool
	// publishing lets one list go out at a time, so the last one sent is the
	// current one; shown is what the apps were last told.
	publishing sync.Mutex
	shown      map[int64]map[string]Chat
}

var (
	errNotFound = apperr.New(http.StatusNotFound, "Chat not found.", "CHAT_NOT_FOUND")
	errMain     = apperr.New(http.StatusConflict, "The main chat cannot be deleted. Clear it instead.", "MAIN_CHAT")
	errNoTitle  = apperr.New(http.StatusBadRequest, "A chat needs a name.", "CHAT_TITLE_REQUIRED")
)

const maxTitle = 120

// Among all conversations c, the main chat of an agent carries a fixed name
// and a further chat its own id.
const (
	isMain  = `c.platform = 'web' AND c.platform_chat_id = 'primary'`
	isExtra = `c.platform = 'web' AND c.platform_chat_id = c.id`
)

// ofMain and ofExtra say that a row with this agent and conversation belongs to
// chat c. The main chat stands for everything that has no chat of its own.
func ofMain(agent, conversation string) string {
	return agent + ` = c.agent_id AND (` + conversation + ` IS NULL OR ` + conversation + ` NOT IN (` + extraChats("c.user_id", "c.agent_id") + `))`
}

func ofExtra(_, conversation string) string { return conversation + ` = c.id` }

// selectChats reads the chats of one kind; title is the name the app shows. A
// room shows its own approvals, and what was said on a call was heard.
func selectChats(kind, title string, main int, of func(agent, conversation string) string) string {
	return fmt.Sprintf(`SELECT c.id, c.agent_id, %[1]s, %[2]d,
		CASE
			WHEN EXISTS (SELECT 1 FROM pending_approvals p JOIN agent_runs r ON r.id = p.run_id LEFT JOIN agent_runs parent ON parent.id = r.parent_run_id
				LEFT JOIN conversations at ON at.id = COALESCE(r.conversation_id, parent.conversation_id)
				WHERE p.user_id = c.user_id AND p.status = 'pending' AND julianday(p.expires_at) > julianday('now')
					AND COALESCE(at.platform, '') != 'room' AND %[5]s) THEN '`+StateApproval+`'
			WHEN EXISTS (SELECT 1 FROM ui_surfaces q WHERE q.user_id = c.user_id AND q.status = 'open' AND q.channel = 'web' AND %[6]s
				AND EXISTS (SELECT 1 FROM conversation_history h WHERE h.agent_run_id = q.run_id)) THEN '`+StateQuestion+`'
			ELSE '`+StateIdle+`' END,
		COALESCE((SELECT h.id FROM conversation_history h WHERE %[3]s AND h.role = 'assistant'
			AND COALESCE(json_extract(h.metadata, '$.platform'), '') != 'voice_live' ORDER BY h.created_at DESC, h.id DESC LIMIT 1) > c.read_history_id, 0),
		COALESCE((SELECT h.created_at FROM conversation_history h WHERE %[3]s ORDER BY h.created_at DESC, h.id DESC LIMIT 1), c.created_at) AS updated
		FROM conversations c JOIN agents a ON a.id = c.agent_id AND a.status != 'archived'
		WHERE c.user_id = @userId AND (@chatId = '' OR c.id = @chatId) AND %[4]s`,
		title, main, `h.user_id = c.user_id AND `+of("h.agent_id", "h.conversation_id"), kind, of("r.agent_id", "at.id"), of("q.agent_id", "q.conversation_id"))
}

var chatsQuery = `SELECT * FROM (` +
	selectChats(isMain, `CASE c.title_set WHEN 1 THEN c.title ELSE '' END`, 1, ofMain) + ` UNION ALL ` +
	selectChats(isExtra, `COALESCE(c.title, '')`, 0, ofExtra) + `)`

// query reads the user's chats, or only the one named: main chats first, then
// the most recently active.
func (s *Service) query(ctx context.Context, userID int64, id string) ([]Chat, error) {
	rows, err := s.DB.R.QueryContext(ctx, chatsQuery+` ORDER BY 4 DESC, updated DESC, 1`, sql.Named("userId", userID), sql.Named("chatId", id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	working := map[string]bool{}
	if s.Runs != nil {
		working = s.Runs.Working(userID)
	}
	chats := []Chat{}
	for rows.Next() {
		var c Chat
		if err := rows.Scan(&c.ID, &c.AgentID, &c.Title, &c.Main, &c.State, &c.Unread, &c.UpdatedAt); err != nil {
			return nil, err
		}
		if waited, works := working[c.ID]; works && c.State == StateIdle {
			c.State = StateBackground
			if waited {
				c.State = StateRunning
			}
		}
		chats = append(chats, c)
	}
	return chats, rows.Err()
}

// List is every chat of the user's agents. Each agent has at least its main
// chat.
func (s *Service) List(ctx context.Context, userID int64) ([]Chat, error) {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT a.id FROM agents a WHERE a.user_id = ? AND a.status != 'archived'
		AND NOT EXISTS (SELECT 1 FROM conversations c WHERE c.user_id = a.user_id AND c.agent_id = a.id AND `+isMain+`)`, userID)
	if err != nil {
		return nil, err
	}
	var without []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		without = append(without, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, agentID := range without {
		if _, err := s.MainChat(ctx, userID, agentID); err != nil {
			return nil, err
		}
	}
	return s.query(ctx, userID, "")
}

// Chat is one of the user's chats.
func (s *Service) Chat(ctx context.Context, userID int64, id string) (Chat, error) {
	if id == "" {
		return Chat{}, errNotFound
	}
	found, err := s.query(ctx, userID, id)
	if err != nil {
		return Chat{}, err
	}
	if len(found) == 0 {
		return Chat{}, errNotFound
	}
	return found[0], nil
}

// Create opens a further chat with an agent. Without a title its first message
// names it.
func (s *Service) Create(ctx context.Context, userID int64, agentID, title string) (Chat, error) {
	title = cleanTitle(title)
	id := uuid.NewString()
	if _, err := s.DB.W.ExecContext(ctx, `INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title, title_set, read_history_id)
		VALUES (?, ?, ?, 'web', ?, ?, ?, 0)`, id, userID, agentID, id, title, title != ""); err != nil {
		return Chat{}, err
	}
	// At once, so every app knows the chat before its first run starts.
	s.publish(userID)
	return s.Chat(ctx, userID, id)
}

// Rename names a chat for good: no message renames it after that.
func (s *Service) Rename(ctx context.Context, userID int64, id, title string) (Chat, error) {
	if title = cleanTitle(title); title == "" {
		return Chat{}, errNoTitle
	}
	if _, err := s.Chat(ctx, userID, id); err != nil {
		return Chat{}, err
	}
	if _, err := s.DB.W.ExecContext(ctx, `UPDATE conversations SET title = ?, title_set = 1 WHERE id = ? AND user_id = ?`, title, id, userID); err != nil {
		return Chat{}, err
	}
	s.Refresh(userID)
	return s.Chat(ctx, userID, id)
}

// MarkRead says the user has seen everything in a chat so far.
func (s *Service) MarkRead(ctx context.Context, userID int64, id string) (Chat, error) {
	if _, err := s.Chat(ctx, userID, id); err != nil {
		return Chat{}, err
	}
	if _, err := s.DB.W.ExecContext(ctx, `UPDATE conversations SET read_history_id = (SELECT COALESCE(MAX(id), 0) FROM conversation_history)
		WHERE id = ? AND user_id = ?`, id, userID); err != nil {
		return Chat{}, err
	}
	s.Refresh(userID)
	return s.Chat(ctx, userID, id)
}

// Delete removes a chat with its transcript and stops what it was doing. What
// a stopped run still writes finds no conversation and is dropped. The run log
// and what the agent remembers stay.
func (s *Service) Delete(ctx context.Context, userID int64, id string) error {
	chat, err := s.Chat(ctx, userID, id)
	if err != nil {
		return err
	}
	if chat.Main {
		return errMain
	}
	s.stop(userID, id)
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		for _, statement := range []string{
			`DELETE FROM conversation_history WHERE conversation_id = ? AND user_id = ?`,
			`DELETE FROM ui_surfaces WHERE conversation_id = ? AND user_id = ?`,
			`DELETE FROM conversations WHERE id = ? AND user_id = ?`,
		} {
			if _, err := tx.ExecContext(ctx, statement, id, userID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	// A run that started while the chat went away.
	s.stop(userID, id)
	s.gone(userID, id)
	return nil
}

func (s *Service) stop(userID int64, id string) {
	if s.Runs != nil {
		s.Runs.StopConversation(userID, id)
	}
}

func (s *Service) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.DB.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// cleanTitle is a name on one line, cut to a length a list can hold.
func cleanTitle(title string) string {
	return cut(strings.Join(strings.Fields(title), " "), maxTitle)
}
