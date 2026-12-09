// Package schema owns NeoAgent's database layout.
//
// baseline.sql is the exact schema a fresh install of the last Node release
// produces (regenerate it with gen/dump_schema.js). A new database gets the
// baseline in one transaction; an existing database must already be at that
// level, which the Node server guarantees by migrating itself on every start.
// From there on, schema changes are Go steps appended to Steps().
package schema

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

//go:embed baseline.sql
var baseline string

//go:embed USER_VERSION
var userVersionText string

// BaselineVersion is PRAGMA user_version of a fresh Node-era database.
func BaselineVersion() int {
	n, err := strconv.Atoi(strings.TrimSpace(userVersionText))
	if err != nil {
		panic("schema: USER_VERSION is not a number: " + err.Error())
	}
	return n
}

// Steps are the ordered migrations. The first BaselineVersion() entries are
// the Node-era versioned migrations, already part of the baseline; real Go
// migrations are appended after them.
func Steps() []dbx.Step {
	steps := make([]dbx.Step, BaselineVersion())
	for i := range steps {
		steps[i] = func(context.Context, *sql.Tx) error { return nil }
	}
	return append(steps,
		// 5: the last authenticator time step an account used, so an accepted
		// code is refused when it comes again.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE user_two_factor ADD COLUMN last_totp_step INTEGER NOT NULL DEFAULT 0`)
			return err
		},
		// 6: the A2UI surfaces an agent asked with, until they are answered.
		// kept_default says whether the answer was the agent's own pick, which
		// the asking guard reads; signature finds the same question again.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE ui_surfaces (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				agent_id TEXT,
				run_id TEXT,
				conversation_id TEXT,
				channel TEXT NOT NULL,
				platform TEXT,
				chat_id TEXT,
				asked_of TEXT,
				surface_json TEXT NOT NULL,
				signature TEXT NOT NULL,
				message_ref TEXT,
				numbered INTEGER NOT NULL DEFAULT 0,
				status TEXT NOT NULL DEFAULT 'open' CHECK(status IN ('open', 'answered', 'superseded')),
				answer_text TEXT,
				kept_default INTEGER,
				created_at TEXT NOT NULL DEFAULT (datetime('now')),
				answered_at TEXT
			);
			CREATE INDEX idx_ui_surfaces_open ON ui_surfaces(user_id, agent_id, status, platform, chat_id);
			CREATE INDEX idx_ui_surfaces_answered ON ui_surfaces(user_id, agent_id, status, answered_at DESC)`)
			return err
		},
		// 7: admin user provisioning (must_change_password + single-use login tokens).
		func(ctx context.Context, tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, `ALTER TABLE users ADD COLUMN must_change_password INTEGER NOT NULL DEFAULT 0`); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, account.LoginTokensSchema)
			return err
		},
		// 8: the tools of an MCP server the user switched off; agents never
		// see them.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE mcp_servers ADD COLUMN disabled_tools TEXT NOT NULL DEFAULT '[]'`)
			return err
		},
		// 9: packages installed from the Skills & Plugins hub: where each came
		// from, what it installed, the scan it passed and a held update.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE hub_packages (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				agent_id TEXT,
				slug TEXT NOT NULL,
				kind TEXT NOT NULL CHECK(kind IN ('plugin', 'skills')),
				name TEXT NOT NULL,
				description TEXT NOT NULL DEFAULT '',
				source TEXT NOT NULL DEFAULT '',
				registry_id TEXT NOT NULL DEFAULT '',
				tier TEXT NOT NULL DEFAULT 'community',
				revision TEXT NOT NULL DEFAULT '',
				latest_revision TEXT NOT NULL DEFAULT '',
				skills_json TEXT NOT NULL DEFAULT '[]',
				mcp_json TEXT NOT NULL DEFAULT '[]',
				settings_surface TEXT NOT NULL DEFAULT '',
				settings_json TEXT NOT NULL DEFAULT '{}',
				scan_json TEXT NOT NULL DEFAULT '{}',
				held_json TEXT NOT NULL DEFAULT '',
				enabled INTEGER NOT NULL DEFAULT 1,
				auto_update INTEGER NOT NULL DEFAULT 0,
				checked_at TEXT,
				installed_at TEXT NOT NULL DEFAULT (datetime('now')),
				updated_at TEXT NOT NULL DEFAULT (datetime('now')),
				UNIQUE(user_id, slug)
			)`)
			return err
		},
		// 10: the run that started a run (a sub-agent's parent, or the run
		// that delegated to another agent), for the live run tree.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE agent_runs ADD COLUMN parent_run_id TEXT;
			CREATE INDEX idx_agent_runs_parent ON agent_runs(parent_run_id) WHERE parent_run_id IS NOT NULL`)
			return err
		},
		// 11: Agent2Agent: the key remote agents use to reach one of the
		// account's agents, and the remote agents the account connected.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE a2a_access (
				user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
				agent_id TEXT NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
				key_hash TEXT NOT NULL UNIQUE,
				key_hint TEXT NOT NULL,
				created_at TEXT DEFAULT (datetime('now')),
				last_used_at TEXT
			);
			CREATE TABLE a2a_agents (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				name TEXT NOT NULL,
				card_url TEXT NOT NULL,
				card_json TEXT NOT NULL,
				api_key TEXT,
				enabled INTEGER NOT NULL DEFAULT 1,
				created_at TEXT DEFAULT (datetime('now')),
				UNIQUE(user_id, card_url)
			)`)
			return err
		},
		// 12: group rooms: several of the account's agents in one chat,
		// taking turns by @mention.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE rooms (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				title TEXT NOT NULL,
				created_at TEXT DEFAULT (datetime('now')),
				updated_at TEXT DEFAULT (datetime('now'))
			);
			CREATE INDEX idx_rooms_user ON rooms(user_id, updated_at);
			CREATE TABLE room_members (
				room_id TEXT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
				agent_id TEXT NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
				position INTEGER NOT NULL DEFAULT 0,
				PRIMARY KEY (room_id, agent_id)
			);
			CREATE TABLE room_messages (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				room_id TEXT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
				agent_id TEXT,
				run_id TEXT,
				content TEXT NOT NULL,
				created_at TEXT DEFAULT (datetime('now'))
			);
			CREATE INDEX idx_room_messages_room ON room_messages(room_id, id)`)
			return err
		},
	)
}

// Ensure prepares db for use: a new database receives the baseline, an
// existing one is verified against it, then pending Go migrations run.
func Ensure(ctx context.Context, db *sql.DB) error {
	empty, err := isEmpty(ctx, db)
	if err != nil {
		return err
	}
	if empty {
		if err := applyBaseline(ctx, db); err != nil {
			return err
		}
	} else if err := Verify(ctx, db); err != nil {
		return err
	}
	return dbx.Migrate(ctx, db, Steps())
}

func isEmpty(ctx context.Context, db *sql.DB) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'`).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("schema: inspect database: %w", err)
	}
	return n == 0, nil
}

func applyBaseline(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("schema: begin: %w", err)
	}
	if _, err := tx.ExecContext(ctx, baseline); err != nil {
		tx.Rollback()
		return fmt.Errorf("schema: apply baseline: %w", err)
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, BaselineVersion())); err != nil {
		tx.Rollback()
		return fmt.Errorf("schema: record version: %w", err)
	}
	return tx.Commit()
}

// Verify checks that an existing database has every baseline table and every
// baseline column, and that it was migrated to at least the baseline version.
func Verify(ctx context.Context, db *sql.DB) error {
	var version int
	if err := db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return fmt.Errorf("schema: read user_version: %w", err)
	}
	if version < BaselineVersion() {
		return fmt.Errorf("schema: database is at version %d, this build needs %d; start the last NeoAgent 3.x release once to upgrade it, then switch", version, BaselineVersion())
	}

	ref, err := sql.Open("sqlite", "file::memory:")
	if err != nil {
		return err
	}
	defer ref.Close()
	ref.SetMaxOpenConns(1)
	if _, err := ref.ExecContext(ctx, baseline); err != nil {
		return fmt.Errorf("schema: build reference: %w", err)
	}
	want, err := columns(ctx, ref)
	if err != nil {
		return err
	}
	have, err := columns(ctx, db)
	if err != nil {
		return err
	}

	var problems []string
	for table, cols := range want {
		actual, ok := have[table]
		if !ok {
			problems = append(problems, "missing table "+table)
			continue
		}
		for col := range cols {
			if !actual[col] {
				problems = append(problems, "missing column "+table+"."+col)
			}
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		if len(problems) > 8 {
			problems = append(problems[:8], fmt.Sprintf("... and %d more", len(problems)-8))
		}
		return fmt.Errorf("schema: database does not match the expected layout (%s); start the last NeoAgent 3.x release once to upgrade it", strings.Join(problems, ", "))
	}
	return nil
}

func columns(ctx context.Context, db *sql.DB) (map[string]map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_schema WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return nil, fmt.Errorf("schema: list tables: %w", err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		tables = append(tables, name)
	}
	rows.Close()

	out := make(map[string]map[string]bool, len(tables))
	for _, table := range tables {
		infos, err := db.QueryContext(ctx, fmt.Sprintf(`PRAGMA table_info("%s")`, strings.ReplaceAll(table, `"`, `""`)))
		if err != nil {
			return nil, fmt.Errorf("schema: describe %s: %w", table, err)
		}
		cols := map[string]bool{}
		for infos.Next() {
			var cid int
			var name, typ string
			var notnull, pk int
			var dflt sql.NullString
			if err := infos.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
				infos.Close()
				return nil, err
			}
			cols[name] = true
		}
		infos.Close()
		out[table] = cols
	}
	return out, nil
}
