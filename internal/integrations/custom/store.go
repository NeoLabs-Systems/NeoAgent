package custom

import (
	"context"
	"database/sql"
	"errors"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// row is one installed integration, its manifest and secrets still sealed.
type row struct {
	ID int64
	// UserID is the account that installed it. Shared offers it to everyone.
	UserID  int64
	Shared  bool
	Name    string
	Sealed  string
	Secrets string
}

// store is the custom_integrations table. Manifests are sealed, because an
// author may write sign-in details into one.
type store struct{ db *dbx.DB }

// visible selects what an account is offered: its own integrations and the
// shared ones, of which its own of the same name takes the place.
const visible = `SELECT id, user_id, shared, name, manifest, secrets FROM custom_integrations AS c
	WHERE (user_id = ?1 OR shared = 1 AND NOT EXISTS (SELECT 1 FROM custom_integrations WHERE user_id = ?1 AND name = c.name))`

func (r *row) scan(from interface{ Scan(...any) error }) error {
	return from.Scan(&r.ID, &r.UserID, &r.Shared, &r.Name, &r.Sealed, &r.Secrets)
}

func (s store) list(ctx context.Context, userID int64) ([]row, error) {
	rows, err := s.db.R.QueryContext(ctx, visible+` ORDER BY name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []row
	for rows.Next() {
		var r row
		if err := r.scan(rows); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s store) find(ctx context.Context, userID int64, name string) (*row, error) {
	var r row
	err := r.scan(s.db.R.QueryRowContext(ctx, visible+` AND name = ?2`, userID, name))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// accounts limits a statement on integration_connections to the accounts
// connected to an integration: its owner's and, when shared, those of everyone
// without one of the same name.
const accounts = ` WHERE provider_key = ? AND (user_id = ? OR ? AND user_id NOT IN (SELECT user_id FROM custom_integrations WHERE name = ?))`

func (r *row) accounts() []any { return []any{KeyPrefix + r.Name, r.UserID, r.Shared, r.Name} }

func (s store) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.db.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// add installs an integration for r.UserID. It reports false when the account
// already has limit others. Accounts left over from an integration of the same
// name that is gone are forgotten, unless keep says one is still in use.
func (s store) add(ctx context.Context, r *row, limit int, keep bool) (added bool, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM custom_integrations WHERE user_id = ?`, r.UserID).Scan(&count); err != nil || count >= limit {
			return err
		}
		if !keep {
			if _, err := tx.ExecContext(ctx, `DELETE FROM integration_connections`+accounts, r.accounts()...); err != nil {
				return err
			}
		}
		added = true
		_, err := tx.ExecContext(ctx, `INSERT INTO custom_integrations (user_id, name, manifest, secrets) VALUES (?, ?, ?, ?)`, r.UserID, r.Name, r.Sealed, r.Secrets)
		return err
	})
	return added, err
}

// update replaces an integration's manifest and secrets.
func (s store) update(ctx context.Context, r *row) error {
	_, err := s.db.W.ExecContext(ctx, `UPDATE custom_integrations SET manifest = ?, secrets = ?, updated_at = datetime('now') WHERE id = ?`, r.Sealed, r.Secrets, r.ID)
	return err
}

// expire keeps the credentials of an integration's accounts from being used
// until each person signs in again.
func (s store) expire(ctx context.Context, r *row) error {
	_, err := s.db.W.ExecContext(ctx, `UPDATE integration_connections SET status = 'expired', updated_at = datetime('now')`+accounts, r.accounts()...)
	return err
}

// remove deletes an integration with its connected accounts, for every agent.
func (s store) remove(ctx context.Context, r *row) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM integration_connections`+accounts, r.accounts()...); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM custom_integrations WHERE id = ?`, r.ID)
		return err
	})
}

// share offers an integration to everyone or takes it back. Either way other
// people start without accounts: credentials given to an integration must
// never reach a later one that happens to have its name. It reports false when
// another integration of the name is shared already.
func (s store) share(ctx context.Context, r *row, shared bool) (ok bool, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		var taken bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM custom_integrations WHERE name = ? AND shared = 1 AND id <> ?)`, r.Name, r.ID).Scan(&taken); err != nil || shared && taken {
			return err
		}
		everyone := *r
		everyone.Shared = true
		if _, err := tx.ExecContext(ctx, `DELETE FROM integration_connections`+accounts+` AND user_id <> ?`, append(everyone.accounts(), r.UserID)...); err != nil {
			return err
		}
		ok = true
		_, err := tx.ExecContext(ctx, `UPDATE custom_integrations SET shared = ?, updated_at = datetime('now') WHERE id = ?`, shared, r.ID)
		return err
	})
	return ok, err
}
