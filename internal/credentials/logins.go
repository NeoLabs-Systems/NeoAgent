package credentials

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// SavedLogin is a website login the owner keeps in NeoAgent itself, for any
// of their agents to fill on its one HTTPS origin. Username and password are
// sealed at rest; the password never leaves the server except into a
// protected browser fill.
type SavedLogin struct {
	ID          string  `json:"id"`
	Label       string  `json:"label"`
	Origin      string  `json:"origin"`
	Username    string  `json:"username"`
	HasPassword bool    `json:"hasPassword"`
	CreatedAt   *string `json:"createdAt"`
	UpdatedAt   *string `json:"updatedAt"`
	LastUsedAt  *string `json:"lastUsedAt"`
}

type loginRow struct {
	id, label, origin          string
	username, password         string
	created, updated, lastUsed sql.NullString
}

const loginColumns = `id, label, origin, username_encrypted, password_encrypted, created_at, updated_at, last_used_at`

func scanLogin(s interface{ Scan(...any) error }) (loginRow, error) {
	var r loginRow
	err := s.Scan(&r.id, &r.label, &r.origin, &r.username, &r.password, &r.created, &r.updated, &r.lastUsed)
	return r, err
}

func (b *Broker) publicLogin(r loginRow) (SavedLogin, error) {
	username, err := b.box.Open(r.username)
	if err != nil {
		return SavedLogin{}, err
	}
	return SavedLogin{ID: r.id, Label: r.label, Origin: r.origin, Username: username, HasPassword: r.password != "",
		CreatedAt: nullable(r.created), UpdatedAt: nullable(r.updated), LastUsedAt: nullable(r.lastUsed)}, nil
}

// ListLogins is every saved login of a user, by site.
func (b *Broker) ListLogins(ctx context.Context, userID int64) ([]SavedLogin, error) {
	rows, err := b.db.R.QueryContext(ctx, `SELECT `+loginColumns+` FROM saved_logins WHERE user_id = ? ORDER BY origin, label`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SavedLogin{}
	for rows.Next() {
		r, err := scanLogin(rows)
		if err != nil {
			return nil, err
		}
		l, err := b.publicLogin(r)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (b *Broker) loginRow(ctx context.Context, userID int64, id string) (*loginRow, error) {
	r, err := scanLogin(b.db.R.QueryRowContext(ctx, `SELECT `+loginColumns+` FROM saved_logins WHERE id = ? AND user_id = ?`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// SaveLogin creates a login (id "") or changes one. input carries url,
// username, password and an optional label; a change that leaves the
// password out keeps the stored one.
func (b *Broker) SaveLogin(ctx context.Context, userID int64, id string, input map[string]any) (*SavedLogin, error) {
	if userID <= 0 {
		return nil, errors.New("A valid user is required.")
	}
	var current *loginRow
	if id != "" {
		var err error
		if current, err = b.loginRow(ctx, userID, id); err != nil {
			return nil, err
		}
		if current == nil {
			return nil, errors.New("Saved login not found.")
		}
	}
	site, err := normalizeHTTPSOrigin(input["url"])
	if err != nil {
		return nil, err
	}
	username := strings.TrimSpace(trimText(input["username"]))
	password := jsTrimNone(input["password"])
	if password == "" && current == nil {
		return nil, errors.New("A password is required.")
	}
	label := truncate(trimText(input["label"]), 120)
	if label == "" {
		label = strings.TrimPrefix(site, "https://")
	}
	sealedUser, err := b.box.Seal(username)
	if err != nil {
		return nil, err
	}
	sealedPassword := ""
	if current != nil {
		sealedPassword = current.password
	}
	if password != "" {
		if sealedPassword, err = b.box.Seal(password); err != nil {
			return nil, err
		}
	}
	if current == nil {
		id = newUUID()
		_, err = b.db.W.ExecContext(ctx, `INSERT INTO saved_logins (id, user_id, label, origin, username_encrypted, password_encrypted)
			VALUES (?, ?, ?, ?, ?, ?)`, id, userID, label, site, sealedUser, sealedPassword)
	} else {
		_, err = b.db.W.ExecContext(ctx, `UPDATE saved_logins SET label = ?, origin = ?, username_encrypted = ?, password_encrypted = ?,
			updated_at = datetime('now') WHERE id = ? AND user_id = ?`, label, site, sealedUser, sealedPassword, id, userID)
	}
	if err != nil {
		return nil, err
	}
	r, err := b.loginRow(ctx, userID, id)
	if err != nil || r == nil {
		return nil, err
	}
	l, err := b.publicLogin(*r)
	return &l, err
}

// DeleteLogin removes a saved login and reports whether there was one.
func (b *Broker) DeleteLogin(ctx context.Context, userID int64, id string) (bool, error) {
	res, err := b.db.W.ExecContext(ctx, `DELETE FROM saved_logins WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// savedBrowserLogin is a saved login as a browser credential.
func (b *Broker) savedBrowserLogin(ctx context.Context, userID int64, id string) (*browserLogin, error) {
	r, err := b.loginRow(ctx, userID, id)
	if err != nil || r == nil {
		return nil, err
	}
	return &browserLogin{
		ref: credentialRef{login: r.id}, alias: r.label, origins: []string{r.origin},
		secrets: func(context.Context) (string, string, error) {
			username, err := b.box.Open(r.username)
			if err != nil {
				return "", "", err
			}
			password, err := b.box.Open(r.password)
			return username, password, err
		},
	}, nil
}

func (b *Broker) touchLogin(ctx context.Context, id string) {
	_, _ = b.db.W.ExecContext(context.WithoutCancel(ctx), `UPDATE saved_logins SET last_used_at = datetime('now') WHERE id = ?`, id)
}
