// Package rooms is group chat with several of an account's agents. The user
// writes into a room; the agents a message mentions answer in turn, and an
// agent can hand the turn on by mentioning another member, up to a limit.
package rooms

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Member is an agent in a room; Handle is its slug, what mentions use.
type Member struct {
	AgentID string `json:"agentId"`
	Handle  string `json:"handle"`
	Name    string `json:"name"`
}

// Room is a group chat and the agents in it, in the order they were added.
type Room struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Members   []Member `json:"members"`
	UpdatedAt string   `json:"updatedAt"`
}

func (r Room) member(agentID string) (Member, bool) {
	for _, m := range r.Members {
		if m.AgentID == agentID {
			return m, true
		}
	}
	return Member{}, false
}

// Message is one entry of a room; AgentID is empty for the user's own.
type Message struct {
	ID        int64  `json:"id"`
	RoomID    string `json:"roomId"`
	AgentID   string `json:"agentId,omitempty"`
	RunID     string `json:"runId,omitempty"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

// Store keeps rooms, their members and their messages.
type Store struct{ DB *dbx.DB }

var errNotFound = apperr.New(http.StatusNotFound, "Room not found.", "ROOM_NOT_FOUND")

// List is the account's rooms, most recently active first.
func (s *Store) List(ctx context.Context, userID int64) ([]Room, error) {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT id, title, updated_at FROM rooms WHERE user_id = ? ORDER BY updated_at DESC, id`, userID)
	if err != nil {
		return nil, err
	}
	var out []Room
	for rows.Next() {
		var r Room
		if err := rows.Scan(&r.ID, &r.Title, &r.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Members, err = s.members(ctx, out[i].ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Room is one of the account's rooms.
func (s *Store) Room(ctx context.Context, userID int64, id string) (Room, error) {
	r := Room{ID: id}
	err := s.DB.R.QueryRowContext(ctx, `SELECT title, updated_at FROM rooms WHERE id = ? AND user_id = ?`, id, userID).Scan(&r.Title, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Room{}, errNotFound
	}
	if err != nil {
		return Room{}, err
	}
	r.Members, err = s.members(ctx, id)
	return r, err
}

func (s *Store) members(ctx context.Context, roomID string) ([]Member, error) {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT a.id, a.slug, a.display_name FROM room_members m JOIN agents a ON a.id = m.agent_id
		WHERE m.room_id = ? ORDER BY m.position`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.AgentID, &m.Handle, &m.Name); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

// Create makes a room with one or more of the account's agents. Without a
// title it is named after its members.
func (s *Store) Create(ctx context.Context, userID int64, title string, agentIDs []string) (Room, error) {
	members, err := s.ownAgents(ctx, userID, agentIDs)
	if err != nil {
		return Room{}, err
	}
	id := uuid.NewString()
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO rooms (id, user_id, title) VALUES (?, ?, ?)`, id, userID, titleFor(title, members)); err != nil {
			return err
		}
		return setMembers(ctx, tx, id, members)
	})
	if err != nil {
		return Room{}, err
	}
	return s.Room(ctx, userID, id)
}

// Update renames a room and, when agentIDs is not nil, sets its members.
func (s *Store) Update(ctx context.Context, userID int64, id string, title *string, agentIDs []string) (Room, error) {
	room, err := s.Room(ctx, userID, id)
	if err != nil {
		return Room{}, err
	}
	members := room.Members
	if agentIDs != nil {
		if members, err = s.ownAgents(ctx, userID, agentIDs); err != nil {
			return Room{}, err
		}
	}
	name := room.Title
	if title != nil {
		name = titleFor(*title, members)
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE rooms SET title = ?, updated_at = datetime('now') WHERE id = ?`, name, id); err != nil {
			return err
		}
		if agentIDs == nil {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM room_members WHERE room_id = ?`, id); err != nil {
			return err
		}
		return setMembers(ctx, tx, id, members)
	})
	if err != nil {
		return Room{}, err
	}
	return s.Room(ctx, userID, id)
}

// Delete removes a room; its members and messages go with it.
func (s *Store) Delete(ctx context.Context, userID int64, id string) error {
	res, err := s.DB.W.ExecContext(ctx, `DELETE FROM rooms WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errNotFound
	}
	return nil
}

// Messages is a page of a room's messages, oldest first, before the message
// with id before (0 for the newest).
func (s *Store) Messages(ctx context.Context, userID int64, roomID string, before int64, limit int) ([]Message, error) {
	if _, err := s.Room(ctx, userID, roomID); err != nil {
		return nil, err
	}
	if before <= 0 {
		before = 1<<62 - 1
	}
	return s.query(ctx, `SELECT id, room_id, COALESCE(agent_id, ''), COALESCE(run_id, ''), content, created_at FROM room_messages
		WHERE room_id = ? AND id < ? ORDER BY id DESC LIMIT ?`, roomID, before, limit)
}

// since is what a member has not seen: the messages after its last one, at
// most limit, oldest first.
func (s *Store) since(ctx context.Context, roomID, agentID string, limit int) ([]Message, error) {
	return s.query(ctx, `SELECT id, room_id, COALESCE(agent_id, ''), COALESCE(run_id, ''), content, created_at FROM room_messages
		WHERE room_id = ? AND id > COALESCE((SELECT MAX(id) FROM room_messages WHERE room_id = ? AND agent_id = ?), 0)
		ORDER BY id DESC LIMIT ?`, roomID, roomID, agentID, limit)
}

// lastSpeaker is the member that spoke last, if any.
func (s *Store) lastSpeaker(ctx context.Context, roomID string) string {
	var agentID string
	_ = s.DB.R.QueryRowContext(ctx, `SELECT agent_id FROM room_messages WHERE room_id = ? AND agent_id IS NOT NULL ORDER BY id DESC LIMIT 1`, roomID).Scan(&agentID)
	return agentID
}

func (s *Store) add(ctx context.Context, roomID, agentID, runID, content string) (Message, error) {
	m := Message{RoomID: roomID, AgentID: agentID, RunID: runID, Content: content}
	err := s.DB.W.QueryRowContext(ctx, `INSERT INTO room_messages (room_id, agent_id, run_id, content) VALUES (?, ?, ?, ?) RETURNING id, created_at`,
		roomID, nullable(agentID), nullable(runID), content).Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		return Message{}, err
	}
	_, err = s.DB.W.ExecContext(ctx, `UPDATE rooms SET updated_at = datetime('now') WHERE id = ?`, roomID)
	return m, err
}

// query reads messages selected newest first and returns them oldest first.
func (s *Store) query(ctx context.Context, q string, args ...any) ([]Message, error) {
	rows, err := s.DB.R.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.RoomID, &m.AgentID, &m.RunID, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, rows.Err()
}

// ownAgents is agentIDs as the account's members, in the order given.
func (s *Store) ownAgents(ctx context.Context, userID int64, agentIDs []string) ([]Member, error) {
	var members []Member
	seen := map[string]bool{}
	for _, id := range agentIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		m := Member{AgentID: id}
		err := s.DB.R.QueryRowContext(ctx, `SELECT slug, display_name FROM agents WHERE id = ? AND user_id = ?`, id, userID).Scan(&m.Handle, &m.Name)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(http.StatusBadRequest, "One of the agents was not found.", "ROOM_AGENT_NOT_FOUND")
		}
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	if len(members) == 0 {
		return nil, apperr.New(http.StatusBadRequest, "Choose at least one agent for the room.", "ROOM_NEEDS_AGENTS")
	}
	return members, nil
}

func setMembers(ctx context.Context, tx *sql.Tx, roomID string, members []Member) error {
	for i, m := range members {
		if _, err := tx.ExecContext(ctx, `INSERT INTO room_members (room_id, agent_id, position) VALUES (?, ?, ?)`, roomID, m.AgentID, i); err != nil {
			return err
		}
	}
	return nil
}

func titleFor(title string, members []Member) string {
	if title = strings.TrimSpace(title); title != "" {
		return title
	}
	names := make([]string, len(members))
	for i, m := range members {
		names[i] = m.Name
	}
	return strings.Join(names, ", ")
}

func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.DB.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
