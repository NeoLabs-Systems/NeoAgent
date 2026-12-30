// Package chats is an agent's chats in the app: any number, or none, all
// alike. A chat is a conversation of the "web" platform, so runs, questions,
// the task ledger and what the model reads hang on it like on any other
// conversation; this package adds the list, its live state and the transcript
// the app shows. The conversations an agent has on messengers are in the list
// too, to read: they are answered where they are.
package chats

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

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
// it, which is a stand-in for the name in labels.go. Platform is appPlatform for the app's own chats, else the messenger.
type Chat struct {
	ID        string `json:"id"`
	AgentID   string `json:"agentId"`
	Platform  string `json:"platform"`
	Title     string `json:"title"`
	State     string `json:"state"`
	Unread    bool   `json:"unread"`
	UpdatedAt string `json:"updatedAt"`

	// address is the chat's id on its platform.
	address string
}

// Runs is the agent engine as chats need it.
type Runs interface {
	// Working are the user's conversations with a run going in them, each with
	// whether the user waits for it.
	Working(userID int64) map[string]bool
	// StopConversation stops every run of a conversation.
	StopConversation(userID int64, conversationID string)
	// StopSince stops the run the user waits for in a conversation and those
	// started there since, and returns once they have ended.
	StopSince(ctx context.Context, userID int64, conversationID string, since time.Time)
}

// Context is what the model reads of a conversation.
type Context interface {
	// RewindConversation takes everything since a moment out of it.
	RewindConversation(ctx context.Context, conversationID string, since time.Time) error
}

// Service keeps the chats of all accounts.
type Service struct {
	DB   *dbx.DB
	Runs Runs
	// Context goes back with a chat that is rewound.
	Context Context
	// Addresses are all ids a messenger knows a chat by.
	Addresses func(ctx context.Context, userID int64, agentID, platform, chatID string) []string
	// Infer asks the small model for a JSON object, and Behind runs a task in the
	// background, once at a time for a key. Without them no chat is labelled.
	Infer  func(ctx context.Context, q Question) (map[string]any, error)
	Behind func(key string, task func(ctx context.Context) error) error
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
	errNotFound  = apperr.New(http.StatusNotFound, "Chat not found.", "CHAT_NOT_FOUND")
	errElsewhere = apperr.New(http.StatusConflict, "This chat belongs to a messenger and can only be changed there.", "CHAT_ELSEWHERE")
	errNoMessage = apperr.New(http.StatusNotFound, "This message is no longer in the chat.", "CHAT_MESSAGE_NOT_FOUND")
	errNoTitle   = apperr.New(http.StatusBadRequest, "A chat needs a name.", "CHAT_TITLE_REQUIRED")
)

const maxTitle = 120

const appPlatform = "web"

// inApp tells the app's chats among all conversations c: they carry their own
// id as the platform's.
const inApp = `c.platform = '` + appPlatform + `' AND c.platform_chat_id = c.id`

// chatsQuery reads the app's chats and the conversations on platforms the
// agent has messages on. The title of the latter names the platform first,
// which the app shows as an icon. What was said on a call was heard, and
// nothing on a messenger waits to be read here.
//
// The + keeps SQLite on the index by platform: rooms and the like have no
// messages at all, and by agent it would read every message to find that out.
const chatsQuery = `SELECT c.id, c.agent_id, c.platform, COALESCE(c.platform_chat_id, ''),
	CASE c.platform WHEN '` + appPlatform + `' THEN COALESCE(c.title, '') ELSE replace(COALESCE(c.title, ''), c.platform || ' — ', '') END,
	CASE
		WHEN EXISTS (SELECT 1 FROM pending_approvals p JOIN agent_runs r ON r.id = p.run_id LEFT JOIN agent_runs parent ON parent.id = r.parent_run_id
			WHERE p.user_id = c.user_id AND p.status = 'pending' AND julianday(p.expires_at) > julianday('now')
				AND COALESCE(r.conversation_id, parent.conversation_id) = c.id) THEN '` + StateApproval + `'
		WHEN EXISTS (SELECT 1 FROM ui_surfaces q WHERE q.user_id = c.user_id AND q.status = 'open' AND q.channel = 'web' AND q.conversation_id = c.id
			AND EXISTS (SELECT 1 FROM conversation_history h WHERE h.agent_run_id = q.run_id)) THEN '` + StateQuestion + `'
		ELSE '` + StateIdle + `' END,
	COALESCE((SELECT h.id FROM conversation_history h WHERE h.conversation_id = c.id AND h.role = 'assistant'
		AND COALESCE(json_extract(h.metadata, '$.platform'), '') != 'voice_live' ORDER BY h.created_at DESC, h.id DESC LIMIT 1) > c.read_history_id, 0),
	COALESCE(
		(SELECT datetime(m.created_at) FROM messages m WHERE m.platform = c.platform AND m.platform_chat_id = c.platform_chat_id
			AND m.user_id = c.user_id AND m.agent_id = c.agent_id ORDER BY m.id DESC LIMIT 1),
		(SELECT h.created_at FROM conversation_history h WHERE h.conversation_id = c.id ORDER BY h.created_at DESC, h.id DESC LIMIT 1),
		c.created_at) AS updated
	FROM conversations c JOIN agents a ON a.id = c.agent_id AND a.status != 'archived'
	WHERE c.user_id = @userId AND (@chatId = '' OR c.id = @chatId) AND (` + inApp + ` OR c.platform != '` + appPlatform + `' AND EXISTS (
		SELECT 1 FROM messages m WHERE m.platform = c.platform AND +m.user_id = c.user_id AND +m.agent_id = c.agent_id))
	ORDER BY updated DESC, c.id`

// query reads the user's chats, or only the one named, the most recently
// active first.
func (s *Service) query(ctx context.Context, userID int64, id string) ([]Chat, error) {
	rows, err := s.DB.R.QueryContext(ctx, chatsQuery, sql.Named("userId", userID), sql.Named("chatId", id))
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
		if err := rows.Scan(&c.ID, &c.AgentID, &c.Platform, &c.address, &c.Title, &c.State, &c.Unread, &c.UpdatedAt); err != nil {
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

// List is every chat of the user's agents.
func (s *Service) List(ctx context.Context, userID int64) ([]Chat, error) {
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

// own is one of the user's chats that the app keeps, so it can change it.
func (s *Service) own(ctx context.Context, userID int64, id string) (Chat, error) {
	chat, err := s.Chat(ctx, userID, id)
	if err == nil && chat.Platform != appPlatform {
		err = errElsewhere
	}
	return chat, err
}

// Create opens a chat with an agent. Without a title its first message names
// it.
func (s *Service) Create(ctx context.Context, userID int64, agentID, title string) (Chat, error) {
	id, title := uuid.NewString(), cleanTitle(title)
	if err := s.open(ctx, userID, agentID, id, title, title != ""); err != nil {
		return Chat{}, err
	}
	return s.Chat(ctx, userID, id)
}

// Current is the chat the user means when they name none: where they last
// said something, else the agent's newest, else a new one. Apps from before
// there were several chats, devices that call, and commands end up there.
func (s *Service) Current(ctx context.Context, userID int64, agentID string) (Chat, error) {
	var id string
	err := s.DB.R.QueryRowContext(ctx, `SELECT c.id FROM conversations c WHERE c.user_id = ? AND c.agent_id = ? AND `+inApp+`
		ORDER BY (SELECT MAX(h.id) FROM conversation_history h WHERE h.conversation_id = c.id AND h.role = 'user') DESC, c.created_at DESC, c.rowid DESC
		LIMIT 1`, userID, agentID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return s.Create(ctx, userID, agentID, "")
	}
	if err != nil {
		return Chat{}, err
	}
	return s.Chat(ctx, userID, id)
}

// OpenForWork makes sure there is a chat with this id, for work that has no
// other to report to. The chat is named after the work.
func (s *Service) OpenForWork(ctx context.Context, userID int64, agentID, id, work string) error {
	return s.open(ctx, userID, agentID, id, titleFrom(work), false)
}

// open makes a chat. chosen says that the user picked the title.
func (s *Service) open(ctx context.Context, userID int64, agentID, id, title string, chosen bool) error {
	made, err := s.DB.W.ExecContext(ctx, `INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title, title_set, read_history_id)
		VALUES (?, ?, ?, '`+appPlatform+`', ?, ?, ?, 0) ON CONFLICT (id) DO NOTHING`, id, userID, agentID, id, title, chosen)
	if err != nil {
		return err
	}
	if n, err := made.RowsAffected(); err != nil || n == 0 {
		return err
	}
	// At once, so every app knows the chat before its first run starts.
	s.publish(userID)
	return nil
}

// Rename names a chat for good: no message renames it after that.
func (s *Service) Rename(ctx context.Context, userID int64, id, title string) (Chat, error) {
	if title = cleanTitle(title); title == "" {
		return Chat{}, errNoTitle
	}
	if _, err := s.own(ctx, userID, id); err != nil {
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
	if _, err := s.own(ctx, userID, id); err != nil {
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
	if _, err := s.own(ctx, userID, id); err != nil {
		return err
	}
	s.stop(userID, id)
	err := s.inTx(ctx, func(tx *sql.Tx) error {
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
