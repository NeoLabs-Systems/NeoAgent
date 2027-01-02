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
		// 13: approvals per agent. The account-wide tool_security_mode becomes
		// each agent's approval_mode (default → manual, allow_all → off,
		// always_ask → manual with every allowed category asking again), allow
		// and deny rules narrow a tool to a command or path, and the approval
		// log says whether the owner or the fast model answered.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE approval_rules (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				agent_id TEXT REFERENCES agents(id) ON DELETE CASCADE,
				effect TEXT NOT NULL CHECK(effect IN ('allow', 'deny')),
				tool_name TEXT NOT NULL,
				pattern TEXT NOT NULL DEFAULT '',
				created_at TEXT DEFAULT (datetime('now'))
			);
			CREATE INDEX idx_approval_rules_tool ON approval_rules(user_id, tool_name);
			ALTER TABLE tool_approval_log ADD COLUMN decided_by TEXT NOT NULL DEFAULT 'owner';
			UPDATE tool_policies SET policy = 'require_approval', updated_at = datetime('now')
				WHERE policy IN ('allow', 'allow_always') AND user_id IN (SELECT user_id FROM user_settings WHERE key = 'tool_security_mode' AND value IN ('always_ask', '"always_ask"'));
			INSERT INTO agent_settings (user_id, agent_id, key, value)
				SELECT a.user_id, a.id, 'approval_mode', CASE WHEN s.value IN ('allow_all', '"allow_all"') THEN '"off"' ELSE '"manual"' END
				FROM agents a JOIN user_settings s ON s.user_id = a.user_id AND s.key = 'tool_security_mode'
				WHERE true
				ON CONFLICT(user_id, agent_id, key) DO NOTHING;
			DELETE FROM user_settings WHERE key = 'tool_security_mode'`)
			return err
		},
		// 14: website logins kept in NeoAgent itself, sealed, one HTTPS origin
		// each; the credential audit names which one a fill used.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE saved_logins (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				label TEXT NOT NULL,
				origin TEXT NOT NULL,
				username_encrypted TEXT NOT NULL,
				password_encrypted TEXT NOT NULL,
				created_at TEXT DEFAULT (datetime('now')),
				updated_at TEXT DEFAULT (datetime('now')),
				last_used_at TEXT
			);
			CREATE INDEX idx_saved_logins_user ON saved_logins(user_id, origin);
			ALTER TABLE credential_usage_audit ADD COLUMN saved_login_id TEXT REFERENCES saved_logins(id) ON DELETE SET NULL`)
			return err
		},
		// 15: credential bindings take any usage the broker knows (env,
		// android, ...), so usage_type loses its CHECK; the broker validates it.
		// Dropping the old table nulls the audit's binding links, so they are
		// kept aside and put back.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TEMP TABLE credential_audit_links AS
				SELECT id, binding_id FROM credential_usage_audit WHERE binding_id IS NOT NULL;
			CREATE TABLE credential_bindings_next (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL,
				agent_id TEXT NOT NULL,
				provider_key TEXT NOT NULL,
				connection_id INTEGER NOT NULL,
				alias TEXT NOT NULL,
				usage_type TEXT NOT NULL,
				item_ref_encrypted TEXT NOT NULL,
				field_config_encrypted TEXT NOT NULL,
				target_config_json TEXT NOT NULL DEFAULT '{}',
				created_at TEXT DEFAULT (datetime('now')),
				updated_at TEXT DEFAULT (datetime('now')),
				FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
				FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE,
				FOREIGN KEY (connection_id) REFERENCES integration_connections(id) ON DELETE CASCADE,
				UNIQUE(user_id, agent_id, alias)
			);
			INSERT INTO credential_bindings_next (id, user_id, agent_id, provider_key, connection_id, alias, usage_type,
				item_ref_encrypted, field_config_encrypted, target_config_json, created_at, updated_at)
				SELECT id, user_id, agent_id, provider_key, connection_id, alias, usage_type,
					item_ref_encrypted, field_config_encrypted, target_config_json, created_at, updated_at
				FROM credential_bindings;
			DROP TABLE credential_bindings;
			ALTER TABLE credential_bindings_next RENAME TO credential_bindings;
			UPDATE credential_usage_audit SET binding_id = (
				SELECT l.binding_id FROM credential_audit_links l WHERE l.id = credential_usage_audit.id)
				WHERE id IN (SELECT id FROM credential_audit_links);
			DROP TABLE credential_audit_links`)
			return err
		},
		// 16: the routines a hub package installed, so updating or removing
		// it reaches them too.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE hub_packages ADD COLUMN routines_json TEXT NOT NULL DEFAULT '[]'`)
			return err
		},
		// 17: the occurrence of a routine that no model could run, held to be
		// caught up once one can: when it was due, the catch-ups tried and when
		// the next may start.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE scheduled_tasks ADD COLUMN held_slot TEXT;
			ALTER TABLE scheduled_tasks ADD COLUMN held_attempts INTEGER NOT NULL DEFAULT 0;
			ALTER TABLE scheduled_tasks ADD COLUMN held_retry_at TEXT`)
			return err
		},
		// 18: the task ledger of a conversation's unfinished work, carried from
		// one run to the next (a routine's wake-ups share one conversation).
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE conversations ADD COLUMN task_ledger_json TEXT`)
			return err
		},
		// 19: commands a run left running in the background, watched so the run
		// (or, once it ended, a run on its route) hears when one finishes.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE background_jobs (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				agent_id TEXT,
				run_id TEXT NOT NULL,
				device_target TEXT NOT NULL DEFAULT '',
				process_id TEXT NOT NULL,
				command TEXT NOT NULL,
				route_json TEXT NOT NULL DEFAULT '{}',
				status TEXT NOT NULL DEFAULT 'running',
				exit_code INTEGER,
				started_at TEXT NOT NULL DEFAULT (datetime('now')),
				finished_at TEXT,
				reported_at TEXT
			);
			CREATE INDEX idx_background_jobs_running ON background_jobs(user_id, device_target) WHERE status = 'running'`)
			return err
		},
		// 20: the run that set a routine up and where it answers, for a routine
		// that wakes that work instead of running on its own.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE scheduled_tasks ADD COLUMN wakes_json TEXT`)
			return err
		},
		// 21: sandboxes come from NeoRouter now; the API keys of the Daytona
		// accounts people connected before are of no more use.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `DELETE FROM user_settings
				WHERE key = 'daytona_connection' OR (key = 'computer_provider' AND value = 'daytona')`)
			return err
		},
		// 22: integrations people added themselves, their manifest and the
		// secrets that came with it sealed.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE custom_integrations (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				name TEXT NOT NULL,
				manifest TEXT NOT NULL,
				secrets TEXT NOT NULL,
				created_at TEXT NOT NULL DEFAULT (datetime('now')),
				updated_at TEXT NOT NULL DEFAULT (datetime('now')),
				UNIQUE(user_id, name)
			)`)
			return err
		},
		// 23: admins can share such an integration with everybody, one of a
		// name at a time.
		func(ctx context.Context, tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, `ALTER TABLE custom_integrations ADD COLUMN shared INTEGER NOT NULL DEFAULT 0`); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, `CREATE UNIQUE INDEX idx_custom_integrations_shared ON custom_integrations(name) WHERE shared = 1`)
			return err
		},
		// 24: what the model thought during a run, one row per model call.
		// after_step is the agent_steps.step_index the call came after.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE agent_run_thinking (
				id TEXT PRIMARY KEY,
				run_id TEXT NOT NULL REFERENCES agent_runs(id) ON DELETE CASCADE,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				iteration INTEGER NOT NULL DEFAULT 0,
				after_step INTEGER NOT NULL DEFAULT 0,
				model TEXT,
				content TEXT NOT NULL,
				status TEXT NOT NULL CHECK(status IN ('complete', 'interrupted')),
				truncated INTEGER NOT NULL DEFAULT 0,
				duration_ms INTEGER NOT NULL DEFAULT 0,
				started_at TEXT NOT NULL,
				created_at TEXT NOT NULL DEFAULT (datetime('now'))
			);
			CREATE INDEX idx_agent_run_thinking_run ON agent_run_thinking(run_id);
			CREATE INDEX idx_agent_run_thinking_created ON agent_run_thinking(created_at)`)
			return err
		},
		// 25: a routine has any number of triggers, each with its own checkpoint,
		// and conditions that must hold for it to run. A moved trigger keeps the
		// routine's id: phones know their geofences by it. Schedules written
		// before trigger_config kept their time in columns of their own.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE task_triggers (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				task_id INTEGER NOT NULL REFERENCES scheduled_tasks(id) ON DELETE CASCADE,
				position INTEGER NOT NULL DEFAULT 0,
				type TEXT NOT NULL,
				config TEXT NOT NULL DEFAULT '{}',
				fingerprint TEXT,
				last_triggered_at TEXT
			);
			CREATE INDEX idx_task_triggers_task ON task_triggers(task_id, position);
			CREATE INDEX idx_task_triggers_type ON task_triggers(type);
			INSERT INTO task_triggers (id, task_id, type, config, fingerprint, last_triggered_at)
				SELECT id, id, type, CASE
						WHEN type != 'schedule' THEN config
						WHEN one_time = 1 OR json_extract(config, '$.mode') = 'one_time' THEN json_set(config, '$.mode', 'one_time',
							'$.runAt', COALESCE(NULLIF(json_extract(config, '$.runAt'), ''), run_at))
						ELSE json_set(config, '$.mode', 'recurring',
							'$.cronExpression', COALESCE(NULLIF(json_extract(config, '$.cronExpression'), ''), cron_expression))
					END, last_trigger_fingerprint, last_triggered_at
				FROM (SELECT id, COALESCE(NULLIF(TRIM(trigger_type), ''), 'schedule') AS type,
						CASE WHEN json_valid(trigger_config) AND json_type(trigger_config) = 'object' THEN trigger_config ELSE '{}' END AS config,
						cron_expression, run_at, one_time, last_trigger_fingerprint, last_triggered_at
					FROM scheduled_tasks)
				WHERE type != 'manual';
			ALTER TABLE scheduled_tasks DROP COLUMN trigger_type;
			ALTER TABLE scheduled_tasks DROP COLUMN trigger_config;
			ALTER TABLE scheduled_tasks DROP COLUMN cron_expression;
			ALTER TABLE scheduled_tasks DROP COLUMN run_at;
			ALTER TABLE scheduled_tasks DROP COLUMN one_time;
			ALTER TABLE scheduled_tasks DROP COLUMN last_triggered_at;
			ALTER TABLE scheduled_tasks DROP COLUMN last_trigger_fingerprint;
			ALTER TABLE scheduled_tasks ADD COLUMN conditions_json TEXT;
			ALTER TABLE scheduled_tasks ADD COLUMN last_skip_json TEXT`)
			return err
		},
		// 26: several chats with an agent in the app. title_set says the user
		// named the chat, and read_history_id is the last message they had seen;
		// without one nothing counts as new.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE conversations ADD COLUMN title_set INTEGER NOT NULL DEFAULT 0;
			ALTER TABLE conversations ADD COLUMN read_history_id INTEGER`)
			return err
		},
		// 27: what agents build beside the chat, and every version of it.
		// agent_version is the last version the agent has seen. canvas_runs says
		// in which runs an agent worked on it.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE canvases (
				id TEXT PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				agent_id TEXT NOT NULL DEFAULT '',
				conversation_id TEXT NOT NULL DEFAULT '',
				kind TEXT NOT NULL,
				title TEXT NOT NULL,
				agent_version INTEGER NOT NULL DEFAULT 0,
				created_at TEXT NOT NULL,
				updated_at TEXT NOT NULL
			);
			CREATE INDEX idx_canvases_user ON canvases(user_id, updated_at DESC);
			CREATE TABLE canvas_versions (
				canvas_id TEXT NOT NULL REFERENCES canvases(id) ON DELETE CASCADE,
				version INTEGER NOT NULL,
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				author TEXT NOT NULL CHECK(author IN ('agent', 'user')),
				note TEXT NOT NULL DEFAULT '',
				files_json TEXT NOT NULL,
				values_json TEXT NOT NULL,
				problem TEXT NOT NULL DEFAULT '',
				created_at TEXT NOT NULL,
				PRIMARY KEY (canvas_id, version)
			);
			CREATE TABLE canvas_runs (
				canvas_id TEXT NOT NULL REFERENCES canvases(id) ON DELETE CASCADE,
				run_id TEXT NOT NULL,
				PRIMARY KEY (canvas_id, run_id)
			) WITHOUT ROWID`)
			return err
		},
		// 28: all chats of the app are alike: platform 'web' and their own id as
		// platform_chat_id. The one marked 'primary' stood for everything of its
		// agent that had no chat of its own. It keeps its id, gets those messages
		// and the summary older versions kept in the settings, and is named after
		// its first message unless the user named it. One that holds nothing goes.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `
			INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title, read_history_id)
				SELECT lower(hex(randomblob(16))), h.user_id, h.agent_id, 'web', 'primary', '', MAX(h.id) FROM conversation_history h
				WHERE h.agent_id IS NOT NULL
					AND NOT EXISTS (SELECT 1 FROM conversations c WHERE c.id = h.conversation_id AND c.platform = 'web' AND c.platform_chat_id = c.id)
					AND NOT EXISTS (SELECT 1 FROM conversations c WHERE c.user_id = h.user_id AND c.agent_id = h.agent_id AND c.platform = 'web' AND c.platform_chat_id = 'primary')
				GROUP BY h.user_id, h.agent_id;
			UPDATE conversation_history AS h SET conversation_id = (SELECT c.id FROM conversations c
					WHERE c.user_id = h.user_id AND c.agent_id = h.agent_id AND c.platform = 'web' AND c.platform_chat_id = 'primary' ORDER BY c.rowid LIMIT 1)
				WHERE h.agent_id IS NOT NULL
					AND NOT EXISTS (SELECT 1 FROM conversations c WHERE c.id = h.conversation_id AND c.platform = 'web' AND c.platform_chat_id IN (c.id, 'primary'));
			UPDATE conversations AS c SET summary = (SELECT CASE WHEN json_valid(s.value) THEN json_extract(s.value, '$') ELSE s.value END
					FROM agent_settings s WHERE s.user_id = c.user_id AND s.agent_id = c.agent_id AND s.key = 'web_chat_summary')
				WHERE c.platform = 'web' AND c.platform_chat_id = 'primary' AND COALESCE(c.summary, '') = '';
			DELETE FROM agent_settings WHERE key IN ('web_chat_summary', 'web_chat_summary_count');
			DELETE FROM user_settings WHERE key IN ('web_chat_summary', 'web_chat_summary_count');
			DELETE FROM conversations AS c WHERE c.platform = 'web' AND c.platform_chat_id = 'primary' AND c.title_set = 0 AND COALESCE(c.summary, '') = ''
				AND NOT EXISTS (SELECT 1 FROM conversation_history h WHERE h.conversation_id = c.id)
				AND NOT EXISTS (SELECT 1 FROM conversation_messages m WHERE m.conversation_id = c.id)
				AND NOT EXISTS (SELECT 1 FROM agent_runs r WHERE r.conversation_id = c.id)
				AND NOT EXISTS (SELECT 1 FROM ui_surfaces u WHERE u.conversation_id = c.id)
				AND NOT EXISTS (SELECT 1 FROM canvases v WHERE v.conversation_id = c.id);
			UPDATE conversations AS c SET platform_chat_id = c.id, session_key = NULL, title = CASE c.title_set WHEN 1 THEN c.title ELSE COALESCE((
					SELECT CASE WHEN length(line) > 48 THEN rtrim(substr(line, 1, 47)) || '…' ELSE line END
					FROM (SELECT trim(replace(replace(h.content, char(13), ' '), char(10), ' ')) AS line, h.role, h.id FROM conversation_history h WHERE h.conversation_id = c.id)
					WHERE line != '' ORDER BY role != 'user', id LIMIT 1), '') END
				WHERE c.platform = 'web' AND c.platform_chat_id = 'primary'`)
			return err
		},
		// 29: a stored file knows which agent and run made it, and on which
		// computer. series joins those that are shown as one: the screenshots of a
		// run, or the copies of one workspace file. internal ones are for the server
		// and the model only. What older rows can say comes from the steps of the
		// runs: the first step that names a file is the one that made it. A
		// screenshot no step names was the live view of a computer. picture is the
		// last overall picture an agent took of a canvas.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `
			ALTER TABLE artifacts ADD COLUMN agent_id TEXT NOT NULL DEFAULT '';
			ALTER TABLE artifacts ADD COLUMN run_id TEXT NOT NULL DEFAULT '';
			ALTER TABLE artifacts ADD COLUMN device TEXT NOT NULL DEFAULT '';
			ALTER TABLE artifacts ADD COLUMN series TEXT NOT NULL DEFAULT '';
			ALTER TABLE artifacts ADD COLUMN internal INTEGER NOT NULL DEFAULT 0;
			CREATE INDEX idx_artifacts_series ON artifacts(user_id, series, created_at DESC) WHERE series != '';
			ALTER TABLE canvases ADD COLUMN picture TEXT NOT NULL DEFAULT '';
			CREATE TEMP TABLE made_by (id TEXT PRIMARY KEY, run_id TEXT NOT NULL) WITHOUT ROWID;
			INSERT OR IGNORE INTO made_by SELECT substr(screenshot_path, 16, 36), run_id FROM agent_steps
				WHERE screenshot_path LIKE '/api/artifacts/%' ORDER BY rowid;
			INSERT OR IGNORE INTO made_by SELECT substr(result, instr(result, '/api/artifacts/') + 15, 36), run_id FROM agent_steps
				WHERE instr(result, '/api/artifacts/') > 0 ORDER BY rowid;
			UPDATE artifacts SET run_id = r.id, agent_id = COALESCE(r.agent_id, ''),
				device = CASE WHEN kind IN ('browser-screenshot', 'desktop-screenshot') THEN COALESCE(r.device_target, '') ELSE '' END
				FROM made_by m JOIN agent_runs r ON r.id = m.run_id WHERE m.id = artifacts.id AND r.user_id = artifacts.user_id;
			DROP TABLE made_by;
			UPDATE artifacts SET internal = 1 WHERE kind IN ('command-output', 'tool-result', 'canvas') OR kind LIKE '%-screenshot' AND run_id = '';
			UPDATE artifacts SET series = 'screens:' || run_id WHERE kind LIKE '%-screenshot' AND run_id != '';
			UPDATE artifacts SET series = 'file::' || replace(json_extract(metadata_json, '$.workspacePath'), '/home/neo/workspace/', '')
				WHERE kind = 'workspace-file' AND json_valid(metadata_json) AND json_extract(metadata_json, '$.workspacePath') IS NOT NULL`)
			return err
		},
		// 30: which files of the workspaces agents worked on. The computer has the
		// file; this only says where it is, so files of a computer that is off are
		// listed too. A folder stands for everything in it when a run changed many.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE workspace_files (
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				device TEXT NOT NULL,
				path TEXT NOT NULL,
				folder INTEGER NOT NULL DEFAULT 0,
				content_type TEXT NOT NULL DEFAULT '',
				size INTEGER NOT NULL DEFAULT 0,
				changed_at TEXT NOT NULL,
				agent_id TEXT NOT NULL DEFAULT '',
				run_id TEXT NOT NULL DEFAULT '',
				PRIMARY KEY (user_id, device, path)
			) WITHOUT ROWID;
			CREATE INDEX idx_workspace_files_changed ON workspace_files(user_id, changed_at DESC)`)
			return err
		},
		// 31: the topics of a chat in the app, as a JSON list. Without one the chat
		// was not named by the model yet.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `ALTER TABLE conversations ADD COLUMN tags_json TEXT`)
			return err
		},
		// 32: the pictures and films rendered of a canvas, and of which version. file
		// is the address of the artifact.
		func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE canvas_renders (
				id TEXT PRIMARY KEY,
				canvas_id TEXT NOT NULL REFERENCES canvases(id) ON DELETE CASCADE,
				version INTEGER NOT NULL,
				format TEXT NOT NULL,
				file TEXT NOT NULL,
				created_at TEXT NOT NULL
			);
			CREATE INDEX idx_canvas_renders_canvas ON canvas_renders(canvas_id)`)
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

// Verify checks that an existing database was migrated to at least the baseline
// version and has every table and column that belong to the version it is at.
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
	if _, err := ref.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, BaselineVersion())); err != nil {
		return fmt.Errorf("schema: build reference: %w", err)
	}
	steps := Steps()
	if err := dbx.Migrate(ctx, ref, steps[:min(version, len(steps))]); err != nil {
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
