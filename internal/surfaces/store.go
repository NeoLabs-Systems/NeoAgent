package surfaces

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

const sqliteTime = "2006-01-02 15:04:05"

// record is a stored surface.
type record struct {
	ID             string
	UserID         int64
	AgentID        string
	RunID          string
	ConversationID string
	Channel        string
	Platform       string
	ChatID         string
	AskedOf        string
	Surface        a2ui.Surface
	Ref            messaging.InteractionRef
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (s *Service) insert(ctx context.Context, a Ask, sig string) error {
	raw, err := json.Marshal(a.Surface)
	if err != nil {
		return err
	}
	_, err = s.DB.W.ExecContext(ctx, `INSERT INTO ui_surfaces (id, user_id, agent_id, run_id, conversation_id, channel, platform, chat_id, asked_of, surface_json, signature, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.Surface.ID, a.UserID, nullable(a.AgentID), nullable(a.RunID), nullable(a.ConversationID), a.Channel, nullable(a.Platform), nullable(a.ChatID),
		nullable(a.AskedOf), string(raw), sig, s.now().UTC().Format(sqliteTime))
	return err
}

const recordColumns = `id, user_id, COALESCE(agent_id, ''), COALESCE(run_id, ''), COALESCE(conversation_id, ''), channel, COALESCE(platform, ''),
	COALESCE(chat_id, ''), COALESCE(asked_of, ''), surface_json, COALESCE(message_ref, ''), numbered`

func scanRecord(row interface{ Scan(...any) error }) (*record, error) {
	var r record
	var raw string
	var numbered int
	if err := row.Scan(&r.ID, &r.UserID, &r.AgentID, &r.RunID, &r.ConversationID, &r.Channel, &r.Platform, &r.ChatID, &r.AskedOf, &raw,
		&r.Ref.MessageID, &numbered); err != nil {
		return nil, err
	}
	r.Ref.Numbered = numbered == 1
	if err := json.Unmarshal([]byte(raw), &r.Surface); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Service) one(ctx context.Context, where string, args ...any) *record {
	r, err := scanRecord(s.DB.R.QueryRowContext(ctx, `SELECT `+recordColumns+` FROM ui_surfaces WHERE status = 'open' AND `+where+
		` ORDER BY created_at DESC LIMIT 1`, args...))
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			s.log().Warn("Could not read a surface", "error", err)
		}
		return nil
	}
	return r
}

// openInChat is the question open in a chat.
func (s *Service) openInChat(ctx context.Context, userID int64, agentID, platform, chatID string) *record {
	return s.one(ctx, `user_id = ? AND COALESCE(agent_id, '') = ? AND platform = ? AND chat_id = ?`, userID, agentID, platform, chatID)
}

// openByRef is the question a chat message of the platform's is.
func (s *Service) openByRef(ctx context.Context, userID int64, agentID, platform, chatID, ref string) *record {
	if ref == "" {
		return nil
	}
	return s.one(ctx, `user_id = ? AND COALESCE(agent_id, '') = ? AND platform = ? AND chat_id = ? AND message_ref = ?`, userID, agentID, platform, chatID, ref)
}

// openByID is one of the user's open surfaces.
func (s *Service) openByID(ctx context.Context, userID int64, id string) *record {
	return s.one(ctx, `user_id = ? AND id = ?`, userID, id)
}

// close marks an open surface answered or passed over; false when it was
// not open any more (answered elsewhere first).
func (s *Service) close(ctx context.Context, id, status, answer string, kept *bool) bool {
	var keptValue any
	if kept != nil {
		keptValue = boolInt(*kept)
	}
	res, err := s.DB.W.ExecContext(ctx, `UPDATE ui_surfaces SET status = ?, answer_text = ?, kept_default = ?, answered_at = ? WHERE id = ? AND status = 'open'`,
		status, nullable(answer), keptValue, s.now().UTC().Format(sqliteTime), id)
	if err != nil {
		s.log().Warn("Could not close a surface", "surface", id, "error", err)
		return false
	}
	n, _ := res.RowsAffected()
	return n == 1
}

// signature identifies a question by what it shows and asks, so the same
// question is recognized when it comes again.
func signature(f *a2ui.Form) string {
	var b strings.Builder
	write := func(parts ...string) {
		for _, p := range parts {
			b.WriteString(strings.ToLower(strings.Join(strings.Fields(p), " ")))
			b.WriteByte(0)
		}
	}
	write(f.Text...)
	for _, field := range f.Fields {
		write(string(field.Kind), field.Label)
		for _, o := range field.Options {
			write(o.Label)
		}
	}
	for _, button := range f.Buttons {
		write(button.Label)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func sinceTime(t time.Time) string { return t.UTC().Format(sqliteTime) }

func joinNonEmpty(sep string, parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, sep)
}

func joinUnique(items []string) string {
	seen := map[string]bool{}
	var out []string
	for _, i := range items {
		if !seen[i] {
			seen[i] = true
			out = append(out, i)
		}
	}
	return strings.Join(out, ", ")
}

func marshal(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(raw)
}
