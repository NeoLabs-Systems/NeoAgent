package a2a

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
	"github.com/google/uuid"
)

// keyPrefix marks NeoAgent A2A keys, so a leaked one is recognisable.
const keyPrefix = "neoa2a_"

// callTimeout bounds one remote call, waiting for its answer included.
const callTimeout = 10 * time.Minute

// Store keeps the account's A2A key and its connected remote agents.
type Store struct {
	DB  *dbx.DB
	Box *secretbox.Box
	// HTTP reaches remote agents; it should refuse internal addresses.
	HTTP *http.Client
}

func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// Resolve gives the account and agent a key opens.
func (s *Store) Resolve(ctx context.Context, key string) (int64, string, bool) {
	if !strings.HasPrefix(key, keyPrefix) {
		return 0, "", false
	}
	hash := hashKey(key)
	var userID int64
	var agentID string
	if err := s.DB.R.QueryRowContext(ctx, `SELECT user_id, agent_id FROM a2a_access WHERE key_hash = ?`, hash).Scan(&userID, &agentID); err != nil {
		return 0, "", false
	}
	_, _ = s.DB.W.ExecContext(ctx, `UPDATE a2a_access SET last_used_at = datetime('now') WHERE key_hash = ?`, hash)
	return userID, agentID, true
}

// Enabled says whether any account accepts A2A calls.
func (s *Store) Enabled(ctx context.Context) bool {
	var n int
	_ = s.DB.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM a2a_access`).Scan(&n)
	return n > 0
}

// AccessState is how other agents reach the account.
type AccessState struct {
	Enabled    bool   `json:"enabled"`
	AgentID    string `json:"agentId,omitempty"`
	KeyHint    string `json:"keyHint,omitempty"`
	LastUsedAt string `json:"lastUsedAt,omitempty"`
	// Key is the new key, shown once when it is made.
	Key string `json:"key,omitempty"`
}

// AccessFor reads the account's access.
func (s *Store) AccessFor(ctx context.Context, userID int64) (AccessState, error) {
	var a AccessState
	var used sql.NullString
	err := s.DB.R.QueryRowContext(ctx, `SELECT agent_id, key_hint, last_used_at FROM a2a_access WHERE user_id = ?`, userID).Scan(&a.AgentID, &a.KeyHint, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return AccessState{}, nil
	}
	a.Enabled, a.LastUsedAt = err == nil, used.String
	return a, err
}

// SetAccess points the account's access at an agent. A new key is made when
// there is none yet or rotate asks for one; the old key stops working.
func (s *Store) SetAccess(ctx context.Context, userID int64, agentID string, rotate bool) (AccessState, error) {
	var owned int
	_ = s.DB.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM agents WHERE id = ? AND user_id = ?`, agentID, userID).Scan(&owned)
	if owned == 0 {
		return AccessState{}, apperr.New(http.StatusBadRequest, "Choose one of your agents.", "A2A_AGENT_REQUIRED")
	}
	current, err := s.AccessFor(ctx, userID)
	if err != nil {
		return AccessState{}, err
	}
	if current.Enabled && !rotate {
		_, err := s.DB.W.ExecContext(ctx, `UPDATE a2a_access SET agent_id = ? WHERE user_id = ?`, agentID, userID)
		current.AgentID = agentID
		return current, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return AccessState{}, err
	}
	key := keyPrefix + base64.RawURLEncoding.EncodeToString(raw)
	hint := key[len(key)-4:]
	if _, err := s.DB.W.ExecContext(ctx, `INSERT INTO a2a_access (user_id, agent_id, key_hash, key_hint) VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET agent_id = excluded.agent_id, key_hash = excluded.key_hash, key_hint = excluded.key_hint,
		created_at = datetime('now'), last_used_at = NULL`, userID, agentID, hashKey(key), hint); err != nil {
		return AccessState{}, err
	}
	return AccessState{Enabled: true, AgentID: agentID, KeyHint: hint, Key: key}, nil
}

// RevokeAccess turns access off; the key stops working.
func (s *Store) RevokeAccess(ctx context.Context, userID int64) error {
	_, err := s.DB.W.ExecContext(ctx, `DELETE FROM a2a_access WHERE user_id = ?`, userID)
	return err
}

// RemoteAgent is a connected remote agent as the app shows it.
type RemoteAgent struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	CardURL     string       `json:"cardUrl"`
	Skills      []AgentSkill `json:"skills"`
	HasKey      bool         `json:"hasKey"`
	Enabled     bool         `json:"enabled"`
	card        AgentCard
	sealedKey   string
}

// Remotes lists the account's connected agents.
func (s *Store) Remotes(ctx context.Context, userID int64, enabledOnly bool) ([]RemoteAgent, error) {
	query := `SELECT id, name, card_url, card_json, COALESCE(api_key, ''), enabled FROM a2a_agents WHERE user_id = ?`
	if enabledOnly {
		query += ` AND enabled = 1`
	}
	rows, err := s.DB.R.QueryContext(ctx, query+` ORDER BY created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RemoteAgent{}
	for rows.Next() {
		var r RemoteAgent
		var cardJSON string
		if err := rows.Scan(&r.ID, &r.Name, &r.CardURL, &cardJSON, &r.sealedKey, &r.Enabled); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(cardJSON), &r.card)
		r.Description, r.Skills, r.HasKey = r.card.Description, r.card.Skills, r.sealedKey != ""
		if r.Skills == nil {
			r.Skills = []AgentSkill{}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// HasRemotes says whether the account has an enabled remote agent.
func (s *Store) HasRemotes(ctx context.Context, userID int64) bool {
	var n int
	_ = s.DB.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM a2a_agents WHERE user_id = ? AND enabled = 1`, userID).Scan(&n)
	return n > 0
}

// Connect reads a remote agent's card and keeps it with its key.
func (s *Store) Connect(ctx context.Context, userID int64, cardURL, apiKey string) (RemoteAgent, error) {
	card, resolved, err := FetchCard(ctx, s.HTTP, cardURL)
	if err != nil {
		return RemoteAgent{}, apperr.New(http.StatusBadRequest, err.Error(), "A2A_CARD_UNREADABLE")
	}
	sealed := ""
	if apiKey = strings.TrimSpace(apiKey); apiKey != "" {
		if sealed, err = s.Box.Seal(apiKey); err != nil {
			return RemoteAgent{}, err
		}
	}
	encoded, _ := json.Marshal(card)
	id := uuid.NewString()
	if _, err := s.DB.W.ExecContext(ctx, `INSERT INTO a2a_agents (id, user_id, name, card_url, card_json, api_key) VALUES (?, ?, ?, ?, ?, ?)`,
		id, userID, card.Name, resolved, string(encoded), nullable(sealed)); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return RemoteAgent{}, apperr.New(http.StatusConflict, "This agent is already connected.", "A2A_AGENT_EXISTS")
		}
		return RemoteAgent{}, err
	}
	skills := card.Skills
	if skills == nil {
		skills = []AgentSkill{}
	}
	return RemoteAgent{ID: id, Name: card.Name, Description: card.Description, CardURL: resolved, Skills: skills, HasKey: sealed != "", Enabled: true}, nil
}

// SetRemoteEnabled turns a connected agent on or off.
func (s *Store) SetRemoteEnabled(ctx context.Context, userID int64, id string, enabled bool) error {
	return s.changed(s.DB.W.ExecContext(ctx, `UPDATE a2a_agents SET enabled = ? WHERE id = ? AND user_id = ?`, enabled, id, userID))
}

// Disconnect forgets a connected agent and its key.
func (s *Store) Disconnect(ctx context.Context, userID int64, id string) error {
	return s.changed(s.DB.W.ExecContext(ctx, `DELETE FROM a2a_agents WHERE id = ? AND user_id = ?`, id, userID))
}

func (s *Store) changed(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.New(http.StatusNotFound, "Remote agent not found.", "A2A_AGENT_NOT_FOUND")
	}
	return nil
}

// Call gives an enabled remote agent, named by id or name, a message.
func (s *Store) Call(ctx context.Context, userID int64, agent, message, contextID string) (Reply, error) {
	remotes, err := s.Remotes(ctx, userID, true)
	if err != nil {
		return Reply{}, err
	}
	agent = strings.TrimSpace(agent)
	for _, r := range remotes {
		if r.ID != agent && !strings.EqualFold(r.Name, agent) {
			continue
		}
		key := ""
		if r.sealedKey != "" {
			if key, err = s.Box.Open(r.sealedKey); err != nil {
				return Reply{}, errors.New("The stored key of this agent cannot be read; connect it again.")
			}
		}
		ctx, cancel := context.WithTimeout(ctx, callTimeout)
		defer cancel()
		return Send(ctx, s.HTTP, Remote{Card: r.card, APIKey: key}, message, strings.TrimSpace(contextID))
	}
	return Reply{}, errors.New("No connected agent has that name; a2a_list shows them.")
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
