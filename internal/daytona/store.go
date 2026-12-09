package daytona

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
)

// settingKey holds a user's connection, sealed, in user_settings.
const settingKey = "daytona_connection"

// Connection is a user's Daytona account and the sandbox NeoAgent made in it.
type Connection struct {
	APIKey string `json:"apiKey"`
	// APIURL is empty for Daytona's hosted API.
	APIURL string `json:"apiUrl,omitempty"`
	// Target is the region ("us", "eu"); empty is the account default.
	Target string `json:"target,omitempty"`
	// Snapshot is the image new sandboxes start from; empty is Daytona's default.
	Snapshot  string `json:"snapshot,omitempty"`
	SandboxID string `json:"sandboxId,omitempty"`
}

// Client is the API client for this connection.
func (c Connection) Client(hc *http.Client) *Client {
	return &Client{APIURL: c.APIURL, APIKey: c.APIKey, HTTP: hc}
}

// Store keeps connections.
type Store struct {
	DB  *dbx.DB
	Box *secretbox.Box
}

// ErrNotConnected is a user without a Daytona connection.
var ErrNotConnected = &Error{Status: 404, Message: "Daytona is not connected."}

// Get reads the user's connection.
func (s *Store) Get(ctx context.Context, userID int64) (Connection, error) {
	var stored string
	err := s.DB.R.QueryRowContext(ctx, `SELECT value FROM user_settings WHERE user_id = ? AND key = ?`, userID, settingKey).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) || strings.TrimSpace(stored) == "" {
		return Connection{}, ErrNotConnected
	}
	if err != nil {
		return Connection{}, err
	}
	plain, err := s.Box.Open(stored)
	if err != nil {
		return Connection{}, err
	}
	var c Connection
	if err := json.Unmarshal([]byte(plain), &c); err != nil || c.APIKey == "" {
		return Connection{}, ErrNotConnected
	}
	return c, nil
}

// Put stores the user's connection.
func (s *Store) Put(ctx context.Context, userID int64, c Connection) error {
	plain, err := json.Marshal(c)
	if err != nil {
		return err
	}
	sealed, err := s.Box.Seal(string(plain))
	if err != nil {
		return err
	}
	_, err = s.DB.W.ExecContext(ctx, `INSERT INTO user_settings (user_id, key, value) VALUES (?, ?, ?)
       ON CONFLICT(user_id, key) DO UPDATE SET value = excluded.value`, userID, settingKey, sealed)
	return err
}

// Delete forgets the user's connection.
func (s *Store) Delete(ctx context.Context, userID int64) error {
	_, err := s.DB.W.ExecContext(ctx, `DELETE FROM user_settings WHERE user_id = ? AND key = ?`, userID, settingKey)
	return err
}
