package custom

import (
	"context"
	"database/sql"
	"errors"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// row is one installed integration, its manifest and secrets still sealed.
type row struct {
	ID        int64
	Name      string
	Sealed    string
	Secrets   string
	CreatedAt string
	UpdatedAt string
}

// store is the custom_integrations table. Manifests are sealed, because an
// author may write sign-in details into one.
type store struct{ db *dbx.DB }

func (s store) list(ctx context.Context, userID int64) ([]row, error) {
	rows, err := s.db.R.QueryContext(ctx, `SELECT id, name, manifest, secrets, created_at, updated_at
		FROM custom_integrations WHERE user_id = ? ORDER BY name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.ID, &r.Name, &r.Sealed, &r.Secrets, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s store) find(ctx context.Context, userID int64, name string) (*row, error) {
	var r row
	err := s.db.R.QueryRowContext(ctx, `SELECT id, name, manifest, secrets, created_at, updated_at
		FROM custom_integrations WHERE user_id = ? AND name = ?`, userID, name).Scan(&r.ID, &r.Name, &r.Sealed, &r.Secrets, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// save installs or replaces an integration. It reports false when the account
// already has limit others. reconnect marks the connected accounts expired, so
// their credentials are not used until the person signs in again.
func (s store) save(ctx context.Context, userID int64, name, sealed, secrets string, limit int, reconnect bool) (bool, error) {
	tx, err := s.db.W.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var others int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM custom_integrations WHERE user_id = ? AND name <> ?`, userID, name).Scan(&others); err != nil {
		return false, err
	}
	if others >= limit {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO custom_integrations (user_id, name, manifest, secrets) VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, name) DO UPDATE SET manifest = excluded.manifest, secrets = excluded.secrets, updated_at = datetime('now')`, userID, name, sealed, secrets); err != nil {
		return false, err
	}
	if reconnect {
		if _, err := tx.ExecContext(ctx, `UPDATE integration_connections SET status = 'expired', updated_at = datetime('now')
			WHERE user_id = ? AND provider_key = ?`, userID, KeyPrefix+name); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}

// remove deletes an integration with its connected accounts, for every agent.
func (s store) remove(ctx context.Context, userID int64, name string) (bool, error) {
	tx, err := s.db.W.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM custom_integrations WHERE user_id = ? AND name = ?`, userID, name)
	if err != nil {
		return false, err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM integration_connections WHERE user_id = ? AND provider_key = ?`, userID, KeyPrefix+name); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
