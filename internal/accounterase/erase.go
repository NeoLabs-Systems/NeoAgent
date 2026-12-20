// Package accounterase is NeoAgent's side of the shared account export and
// deletion (neolabs-go/account): which rows and files belong to an account.
// It works from the live schema: every table with a user_id column is
// exported or cleared, so a table added later is covered without a code
// change.
package accounterase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// RuntimeKiller stops a user's cloud computer and deletes its persisted state.
type RuntimeKiller interface {
	KillUserRuntime(userID string) error
}

// Data is where an account's data lives.
type Data struct {
	DB *dbx.DB
	// DataDir holds artifacts/ ; AgentDataDir holds workspaces/.
	DataDir      string
	AgentDataDir string
	// Sessions are ended once the account is gone (the sessionx store).
	Sessions account.Revoker
	// Runtime is optional; without it no cloud computer is stopped.
	Runtime RuntimeKiller
	Log     *slog.Logger
}

// exportSchema labels the export format.
const exportSchema = "neoagent.user-export.v1"

// redact hides credential columns; password_login_enabled only says whether
// password sign-in is on.
var redact = &account.Redactor{Keep: []string{"password_login_enabled"}}

func quote(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

func uid(a account.Account) (int64, error) { return a.ID.Int64() }

// buffer writes a BLOB the way JSON.stringify writes a Node Buffer.
func buffer(b []byte) any {
	data := make([]int, len(b))
	for i, c := range b {
		data[i] = int(c)
	}
	return map[string]any{"type": "Buffer", "data": data}
}

// Exporter builds the portability download: the account row, every
// user-scoped table and the conversation messages, credentials redacted.
// The tables are read from the schema once, at start-up.
func (d *Data) Exporter(ctx context.Context) (*account.Exporter, error) {
	tables, err := userTables(ctx, d.DB.R)
	if err != nil {
		return nil, err
	}
	rows := func(query string) func(context.Context, account.Account) (any, error) {
		return func(_ context.Context, a account.Account) (any, error) {
			id, err := uid(a)
			if err != nil {
				return nil, err
			}
			return account.Rows{DB: d.DB.R, Query: query, Args: []any{id}, Redact: redact, Blob: buffer}, nil
		}
	}
	sections := []account.Section{{Key: "account", Value: d.accountRow}}
	for _, t := range tables {
		sections = append(sections, account.Section{Key: t, Value: rows(`SELECT * FROM ` + quote(t) + ` WHERE user_id = ?`)})
	}
	// These child tables have no user_id; scope their rows through the
	// owning conversation or room just as we do when displaying the chat.
	sections = append(sections,
		account.Section{Key: "conversation_messages", Value: rows(
			`SELECT m.* FROM conversation_messages m JOIN conversations c ON m.conversation_id = c.id WHERE c.user_id = ?`)},
		account.Section{Key: "room_members", Value: rows(
			`SELECT m.* FROM room_members m JOIN rooms r ON r.id = m.room_id WHERE r.user_id = ? ORDER BY m.room_id, m.position`)},
		account.Section{Key: "room_messages", Value: rows(
			`SELECT m.* FROM room_messages m JOIN rooms r ON r.id = m.room_id WHERE r.user_id = ? ORDER BY m.room_id, m.id`)},
	)
	return &account.Exporter{
		Format: account.JSON,
		Filename: func(a account.Account, _ time.Time) string {
			return "neoagent-data-export-" + string(a.ID) + ".json"
		},
		Head: func(_ context.Context, a account.Account, now time.Time) ([]account.Field, error) {
			id, err := uid(a)
			return []account.Field{
				{Key: "exportedAt", Value: now.UTC().Format("2006-01-02T15:04:05.000Z")},
				{Key: "schema", Value: exportSchema},
				{Key: "userId", Value: id},
			}, err
		},
		Nest:     "data",
		Sections: sections,
	}, nil
}

// accountRow is the users row as one object.
func (d *Data) accountRow(ctx context.Context, a account.Account) (any, error) {
	id, err := uid(a)
	if err != nil {
		return nil, err
	}
	rows, err := d.DB.R.QueryContext(ctx, `SELECT * FROM users WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, account.ErrNotFound
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	out := make(map[string]any, len(cols))
	for i, c := range cols {
		v := vals[i]
		if b, ok := v.([]byte); ok {
			v = buffer(b)
		}
		out[c] = redact.Value(c, v)
	}
	return out, nil
}

// userTables lists the tables keyed by user_id.
func userTables(ctx context.Context, q account.RowsQuerier) ([]string, error) {
	tables, err := account.TablesWithColumn(ctx, q, "user_id")
	if err != nil {
		return nil, err
	}
	out := tables[:0]
	for _, t := range tables {
		if t != "users" {
			out = append(out, t)
		}
	}
	return out, nil
}

// Deleter erases an account: its rows in one transaction, then its artifact
// files, workspace, sessions and cloud computer. Admin accounts are never
// deleted; the operator revokes admin first.
func (d *Data) Deleter() *account.Deleter {
	return &account.Deleter{
		DB:       d.DB.W,
		Rule:     account.KeepAdmins,
		Steps:    []account.Step{d.erase},
		Sessions: d.Sessions,
		Log:      d.Log,
	}
}

// erase clears the account's rows and plans the removal of its files.
func (d *Data) erase(ctx context.Context, tx *sql.Tx, del *account.Deletion) error {
	id, err := uid(del.Account)
	if err != nil {
		return account.ErrNotFound
	}
	paths, err := artifactPaths(ctx, tx, id)
	if err != nil {
		return err
	}
	tables, err := userTables(ctx, tx)
	if err != nil {
		return err
	}
	if err := retireManager(ctx, tx, id); err != nil {
		return err
	}
	// Child tables keyed by a parent id.
	for _, stmt := range []string{
		`DELETE FROM conversation_messages WHERE conversation_id IN (SELECT id FROM conversations WHERE user_id = ?)`,
		`DELETE FROM agent_steps WHERE run_id IN (SELECT id FROM agent_runs WHERE user_id = ?)`,
		`DELETE FROM memory_source_links WHERE memory_id IN (SELECT id FROM memories WHERE user_id = ?)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt, id); err != nil {
			return err
		}
	}
	for _, table := range tables {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+quote(table)+` WHERE user_id = ?`, id); err != nil {
			return fmt.Errorf("clear %s: %w", table, err)
		}
	}
	// Confirmation throttling is keyed by the account (lockout.ConfirmKey).
	if _, err := tx.ExecContext(ctx, `DELETE FROM login_failures WHERE account_key = ?`, "confirm:user:"+strconv.FormatInt(id, 10)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id); err != nil {
		return err
	}
	del.Result["tablesCleared"] = len(tables)

	artifacts, err := filepath.Abs(filepath.Join(d.DataDir, "artifacts"))
	if err != nil {
		return err
	}
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			p = filepath.Join(d.DataDir, p)
		}
		if abs, err := filepath.Abs(p); err == nil && abs != artifacts {
			del.RemoveAfterCommit(artifacts, abs)
		}
	}
	del.RemoveAfterCommit(artifacts, strconv.FormatInt(id, 10))
	if workspaces, err := filepath.Abs(filepath.Join(d.AgentDataDir, "workspaces")); err == nil {
		del.RemoveAfterCommit(workspaces, workspaceKey(id))
	}
	if rt := d.Runtime; rt != nil {
		del.AfterCommit(func(context.Context) {
			go func() {
				if err := rt.KillUserRuntime(strconv.FormatInt(id, 10)); err != nil && d.Log != nil {
					d.Log.Warn("account erasure: runtime teardown failed", "error", err)
				}
			}()
		})
	}
	return nil
}

func artifactPaths(ctx context.Context, tx *sql.Tx, id int64) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT storage_path FROM artifacts WHERE user_id = ? AND COALESCE(storage_path, '') <> ''`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var paths []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		paths = append(paths, p)
	}
	return paths, rows.Err()
}

// retireManager stops the account acting as a manager before it is deleted:
// its open invite links are revoked and the accounts it manages move up to its
// own manager (or become unmanaged when it has none). Every step is audited.
func retireManager(ctx context.Context, tx *sql.Tx, uid int64) error {
	const reason = "account_deleted"
	var upstream sql.NullInt64
	err := tx.QueryRowContext(ctx, `SELECT manager_user_id FROM user_delegations WHERE managed_user_id = ?`, uid).Scan(&upstream)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE delegation_invites SET revoked_at = datetime('now') WHERE issuer_user_id = ? AND revoked_at IS NULL`, uid)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		if err := audit(ctx, tx, "invite.revoke", uid, `{"reason":"`+reason+`","count":`+strconv.FormatInt(n, 10)+`}`); err != nil {
			return err
		}
	}

	rows, err := tx.QueryContext(ctx, `SELECT managed_user_id FROM user_delegations WHERE manager_user_id = ? ORDER BY created_at`, uid)
	if err != nil {
		return err
	}
	var managed []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		managed = append(managed, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range managed {
		if !upstream.Valid {
			if _, err := tx.ExecContext(ctx, `DELETE FROM user_delegations WHERE managed_user_id = ?`, id); err != nil {
				return err
			}
			detail := fmt.Sprintf(`{"managerUserId":%d,"reason":"%s"}`, uid, reason)
			if err := audit(ctx, tx, "delegation.release", id, detail); err != nil {
				return err
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE user_delegations SET manager_user_id = ? WHERE managed_user_id = ?`, upstream.Int64, id); err != nil {
			return err
		}
		detail := fmt.Sprintf(`{"fromManagerUserId":%d,"toManagerUserId":%d,"reason":"%s"}`, uid, upstream.Int64, reason)
		if err := audit(ctx, tx, "delegation.reattach", id, detail); err != nil {
			return err
		}
	}
	return nil
}

func audit(ctx context.Context, tx *sql.Tx, action string, subject int64, detail string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO access_audit_log (action, actor_user_id, subject_user_id, detail_json) VALUES (?, NULL, ?, ?)`, action, subject, detail)
	return err
}

var workspaceJunk = regexp.MustCompile(`[^a-z0-9_-]+`)

// workspaceKey is the directory name a user's workspace lives under (Node's
// sanitizeWorkspaceKey).
func workspaceKey(userID int64) string {
	key := strings.Trim(workspaceJunk.ReplaceAllString(strings.ToLower(strconv.FormatInt(userID, 10)), "-"), "-")
	if len(key) > 64 {
		key = key[:64]
	}
	if key == "" {
		return "default"
	}
	return key
}
