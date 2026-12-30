package schema

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/testkit"
)

func open(t *testing.T) *dbx.DB {
	t.Helper()
	d, err := dbx.Open(context.Background(), filepath.Join(t.TempDir(), "n.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestFreshDatabaseGetsBaselineAndVersion(t *testing.T) {
	d := open(t)
	ctx := context.Background()
	if err := Ensure(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	var tables, version int
	d.W.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'`).Scan(&tables)
	d.W.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version)
	if tables < 100 || version != len(Steps()) || BaselineVersion() != 4 {
		t.Fatalf("tables=%d version=%d", tables, version)
	}
	if _, err := d.W.ExecContext(ctx, `SELECT last_totp_step FROM user_two_factor`); err != nil {
		t.Fatalf("migration 5: %v", err)
	}
	// Idempotent on a second start.
	if err := Ensure(ctx, d.W); err != nil {
		t.Fatalf("second Ensure: %v", err)
	}
}

func TestFTSTablesAndFirstUserAdminTrigger(t *testing.T) {
	d := open(t)
	ctx := context.Background()
	if err := Ensure(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO users (username, password) VALUES ('first', 'x')`,
		`INSERT INTO users (username, password) VALUES ('second', 'x')`,
	} {
		if _, err := d.W.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	var first, second int
	d.W.QueryRowContext(ctx, `SELECT is_admin FROM users WHERE username='first'`).Scan(&first)
	d.W.QueryRowContext(ctx, `SELECT is_admin FROM users WHERE username='second'`).Scan(&second)
	if first != 1 || second != 0 {
		t.Fatalf("the first account on an install is admin, later ones are not: %d %d", first, second)
	}
	if _, err := d.W.ExecContext(ctx, `SELECT * FROM memories_fts WHERE memories_fts MATCH 'x' LIMIT 1`); err != nil {
		t.Fatalf("memories_fts: %v", err)
	}
}

func TestVerifyDetectsDriftAndOldVersions(t *testing.T) {
	d := open(t)
	ctx := context.Background()
	if err := Ensure(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	if _, err := d.W.ExecContext(ctx, `ALTER TABLE users DROP COLUMN allowed_models`); err != nil {
		t.Fatal(err)
	}
	err := Verify(ctx, d.W)
	if err == nil || !strings.Contains(err.Error(), "missing column users.allowed_models") || !strings.Contains(err.Error(), "3.x") {
		t.Fatalf("drift not reported clearly: %v", err)
	}

	old := open(t)
	if err := Ensure(ctx, old.W); err != nil {
		t.Fatal(err)
	}
	old.W.ExecContext(ctx, `PRAGMA user_version = 2`)
	if err := Verify(ctx, old.W); err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Fatalf("old version accepted: %v", err)
	}

	newer := open(t)
	Ensure(ctx, newer.W)
	newer.W.ExecContext(ctx, `PRAGMA user_version = 99`)
	if err := Ensure(ctx, newer.W); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatalf("newer database accepted: %v", err)
	}
}

// Set NEOAGENT_TEST_DB to a real neoagent.db to prove a production database is
// accepted. It is copied read-only first; the original is never opened for writing.
func TestRealDatabaseCopyIsAccepted(t *testing.T) {
	src := os.Getenv("NEOAGENT_TEST_DB")
	if src == "" {
		t.Skip("set NEOAGENT_TEST_DB to a neoagent.db to run this")
	}
	copyPath := testkit.CopySQLite(t, src)
	d, err := dbx.Open(context.Background(), copyPath, dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := Verify(context.Background(), d.W); err != nil {
		t.Fatalf("production database rejected: %v", err)
	}
}

// Migration 15 rebuilds credential_bindings without its usage CHECK and keeps
// the audit's links to the bindings.
func TestCredentialBindingsTakeAnyUsage(t *testing.T) {
	d := open(t)
	ctx := context.Background()
	if err := applyBaseline(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	steps := Steps()
	if err := dbx.Migrate(ctx, d.W, steps[:14]); err != nil {
		t.Fatal(err)
	}
	exec := func(q string) {
		t.Helper()
		if _, err := d.W.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO users (id, username, password) VALUES (1, 'u', 'x')`)
	exec(`INSERT INTO agents (id, user_id, slug, display_name, is_default) VALUES ('a', 1, 'main', 'Main', 1)`)
	exec(`INSERT INTO integration_connections (id, user_id, agent_id, provider_key, app_key, status) VALUES (7, 1, 'a', 'bitwarden', 'x', 'connected')`)
	exec(`INSERT INTO credential_bindings (id, user_id, agent_id, provider_key, connection_id, alias, usage_type, item_ref_encrypted, field_config_encrypted)
		VALUES ('b1', 1, 'a', 'bitwarden', 7, 'gh', 'browser', 'r', 'f')`)
	exec(`INSERT INTO credential_usage_audit (id, user_id, agent_id, binding_id, operation, outcome) VALUES ('u1', 1, 'a', 'b1', 'browser_fill', 'success')`)
	if _, err := d.W.ExecContext(ctx, `INSERT INTO credential_bindings (id, user_id, agent_id, provider_key, connection_id, alias, usage_type, item_ref_encrypted, field_config_encrypted)
		VALUES ('b2', 1, 'a', 'bitwarden', 7, 'cli', 'env', 'r', 'f')`); err == nil {
		t.Fatal("the old table took an env binding")
	}

	if err := dbx.Migrate(ctx, d.W, steps); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO credential_bindings (id, user_id, agent_id, provider_key, connection_id, alias, usage_type, item_ref_encrypted, field_config_encrypted)
		VALUES ('b2', 1, 'a', 'bitwarden', 7, 'cli', 'env', 'r', 'f')`)
	var link, alias string
	d.W.QueryRowContext(ctx, `SELECT binding_id FROM credential_usage_audit WHERE id = 'u1'`).Scan(&link)
	d.W.QueryRowContext(ctx, `SELECT alias FROM credential_bindings WHERE id = 'b1'`).Scan(&alias)
	if link != "b1" || alias != "gh" {
		t.Fatalf("after migration: audit link %q, binding %q", link, alias)
	}
	// The audit still follows the bindings.
	exec(`DELETE FROM credential_bindings WHERE id = 'b1'`)
	var n int
	d.W.QueryRowContext(ctx, `SELECT COUNT(*) FROM credential_usage_audit WHERE id = 'u1' AND binding_id IS NULL`).Scan(&n)
	if n != 1 {
		t.Fatal("deleting a binding no longer clears its audit link")
	}
	if err := Verify(ctx, d.W); err != nil {
		t.Fatal(err)
	}
}

// Migration 25 moves each routine's trigger to a table of its own.
func TestTriggersMoveOutOfTheTask(t *testing.T) {
	d := open(t)
	ctx := context.Background()
	if err := applyBaseline(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	steps := Steps()
	if err := dbx.Migrate(ctx, d.W, steps[:24]); err != nil {
		t.Fatal(err)
	}
	if err := Verify(ctx, d.W); err != nil {
		t.Fatalf("before: %v", err)
	}
	if _, err := d.W.ExecContext(ctx, `
		INSERT INTO users (id, username, password) VALUES (1, 'u', 'x');
		INSERT INTO scheduled_tasks (id, user_id, name, trigger_type, trigger_config, cron_expression, run_at, one_time, last_trigger_fingerprint, last_triggered_at) VALUES
			(3, 1, 'cron', 'schedule', '{"mode":"recurring","cronExpression":"0 7 * * *"}', '0 7 * * *', NULL, 0, NULL, NULL),
			(4, 1, 'old cron', NULL, NULL, '0 8 * * *', NULL, 0, NULL, NULL),
			(5, 1, 'old once', 'schedule', '{}', NULL, '2027-01-01T00:00:00.000Z', 1, NULL, NULL),
			(6, 1, 'manual', 'manual', '{}', NULL, NULL, 0, NULL, NULL),
			(7, 1, 'place', 'geofence_event', '{"label":"Home"}', NULL, NULL, 0, 'fp', '2026-12-01 00:00:00'),
			(9, 1, 'broken', 'webhook', 'not json', NULL, NULL, 0, NULL, NULL);
		INSERT INTO task_webhook_secrets (task_id, user_id, secret_encrypted, secret_fingerprint) VALUES (9, 1, 's', 'f')`); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := d.W.QueryRowContext(ctx, `SELECT group_concat(id || '=' || task_id || ' ' || type || ' ' || config || ' ' || COALESCE(fingerprint, '-'), char(10))
		FROM (SELECT * FROM task_triggers ORDER BY id)`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	want := `3=3 schedule {"mode":"recurring","cronExpression":"0 7 * * *"} -
4=4 schedule {"mode":"recurring","cronExpression":"0 8 * * *"} -
5=5 schedule {"mode":"one_time","runAt":"2027-01-01T00:00:00.000Z"} -
7=7 geofence_event {"label":"Home"} fp
9=9 webhook {} -`
	if got != want {
		t.Fatalf("triggers\n%s\nwant\n%s", got, want)
	}
	var secrets int
	if d.W.QueryRowContext(ctx, `SELECT COUNT(*) FROM task_webhook_secrets`).Scan(&secrets); secrets != 1 {
		t.Fatal("a webhook lost its secret")
	}
	if err := Ensure(ctx, d.W); err != nil {
		t.Fatalf("second start: %v", err)
	}
}

// Migration 28 makes the chat an agent always had one like any other.
func TestTheMainChatBecomesAnOrdinaryOne(t *testing.T) {
	d := open(t)
	ctx := context.Background()
	if err := applyBaseline(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	if err := dbx.Migrate(ctx, d.W, Steps()[:27]); err != nil {
		t.Fatal(err)
	}
	if _, err := d.W.ExecContext(ctx, `
		INSERT INTO users (id, username, password) VALUES (1, 'u', 'x'), (2, 'v', 'x');
		INSERT INTO agents (id, user_id, slug, display_name) VALUES ('old', 1, 'main', 'Main'), ('named', 1, 'named', 'Named'), ('loose', 1, 'loose', 'Loose'),
			('empty', 1, 'empty', 'Empty'), ('ran', 1, 'ran', 'Ran'), ('other', 2, 'main', 'Main');
		INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title, title_set, session_key) VALUES
			('c-old', 1, 'old', 'web', 'primary', 'Web chat', 0, 'web:primary'), ('c-named', 1, 'named', 'web', 'primary', 'Mine', 1, 'web:primary'),
			('c-empty', 1, 'empty', 'web', 'primary', 'Web chat', 0, 'web:primary'), ('c-ran', 1, 'ran', 'web', 'primary', 'Web chat', 0, 'web:primary'),
			('c-other', 2, 'other', 'web', 'primary', 'Web chat', 0, 'web:primary'),
			('c-further', 1, 'old', 'web', 'c-further', 'Trip', 0, NULL), ('c-routine', 1, 'old', 'tasks', 'task:1', 'News', 0, NULL), ('c-sam', 1, 'old', 'telegram', '77', 'telegram — Sam', 0, NULL);
		INSERT INTO conversation_history (id, user_id, agent_id, conversation_id, role, content) VALUES
			(1, 1, 'old', NULL, 'assistant', 'Welcome'), (2, 1, 'old', 'c-old', 'user', char(10) || 'Compare the three offers for the new office and tell me which'),
			(3, 1, 'old', 'c-routine', 'assistant', 'routine'), (4, 1, 'old', 'c-sam', 'user', 'spoken'), (5, 1, 'old', 'gone', 'assistant', 'deleted'),
			(6, 1, 'old', 'c-further', 'user', 'only there'), (7, 1, 'named', NULL, 'user', 'Hello'), (8, 1, 'loose', NULL, 'assistant', 'A result'), (9, 2, 'other', NULL, 'user', 'Private');
		INSERT INTO agent_runs (id, user_id, agent_id, conversation_id) VALUES ('r1', 1, 'ran', 'c-ran');
		INSERT INTO agent_settings (user_id, agent_id, key, value) VALUES (1, 'old', 'web_chat_summary', '"They plan \"a move\"."'), (1, 'old', 'web_chat_summary_count', '4'), (1, 'old', 'theme', '1')`); err != nil {
		t.Fatal(err)
	}
	rows := func(query string) string {
		t.Helper()
		var got string
		if err := d.W.QueryRowContext(ctx, `SELECT COALESCE(group_concat(line, char(10)), '') FROM (`+query+`)`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	chats := `SELECT agent_id || '=' || CASE agent_id WHEN 'loose' THEN 'new' ELSE id END || ' ' || title || ' [' || COALESCE(summary, '') || ']' AS line
		FROM conversations WHERE platform = 'web' AND platform_chat_id = id AND session_key IS NULL ORDER BY agent_id, id`
	wantChats := "loose=new A result []\nnamed=c-named Mine []\nold=c-further Trip []\n" +
		"old=c-old Compare the three offers for the new office and… [They plan \"a move\".]\nother=c-other Private []\nran=c-ran  []"
	messages := `SELECT c.agent_id || '=' || group_concat(h.id) AS line FROM conversations c JOIN conversation_history h ON h.conversation_id = c.id AND h.agent_id = c.agent_id
		GROUP BY c.id ORDER BY c.agent_id, c.id`
	const wantMessages = "loose=8\nnamed=7\nold=6\nold=1,2,3,4,5\nother=9"
	// Twice, as on every later start.
	for range 2 {
		if err := Ensure(ctx, d.W); err != nil {
			t.Fatal(err)
		}
		if got := rows(chats); got != wantChats {
			t.Fatalf("chats\n%s\nwant\n%s", got, wantChats)
		}
		if got := rows(messages); got != wantMessages {
			t.Fatalf("messages\n%s\nwant\n%s", got, wantMessages)
		}
	}
	if got := rows(`SELECT id AS line FROM conversations WHERE platform_chat_id = 'primary' OR id = 'c-empty'`); got != "" {
		t.Fatalf("left over: %s", got)
	}
	if got := rows(`SELECT key AS line FROM agent_settings`); got != "theme" {
		t.Fatalf("settings %s", got)
	}
	// Search still finds what moved.
	if got := rows(`SELECT rowid AS line FROM conversation_history_fts WHERE conversation_history_fts MATCH 'routine'`); got != "3" {
		t.Fatalf("search %s", got)
	}
}

// Migration 29 finds out which run older files came from.
func TestOldFilesFindTheirRun(t *testing.T) {
	d := open(t)
	ctx := context.Background()
	if err := applyBaseline(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	if err := dbx.Migrate(ctx, d.W, Steps()[:28]); err != nil {
		t.Fatal(err)
	}
	id := func(n int) string { return fmt.Sprintf("%08d-0000-4000-8000-000000000000", n) }
	address := func(n int) string { return "/api/artifacts/" + id(n) + "/content" }
	if _, err := d.W.ExecContext(ctx, `
		INSERT INTO users (id, username, password) VALUES (1, 'u', 'x'), (2, 'v', 'x');
		INSERT INTO agents (id, user_id, slug, display_name) VALUES ('main', 1, 'main', 'Main');
		INSERT INTO agent_runs (id, user_id, agent_id, device_target) VALUES ('first', 1, 'main', 'local:mac'), ('later', 1, 'main', NULL)`); err != nil {
		t.Fatal(err)
	}
	for n, kind := range []string{"browser-screenshot", "desktop-screenshot", "generated-image", "command-output", "workspace-file", "generated-image", "canvas"} {
		user, metadata := 1, "{}"
		if n == 5 {
			user = 2
		}
		if kind == "workspace-file" {
			metadata = `{"workspacePath":"/home/neo/workspace/out/costs.csv"}`
		}
		if _, err := d.W.ExecContext(ctx, `INSERT INTO artifacts (id, user_id, kind, backend, storage_path, metadata_json) VALUES (?, ?, ?, 'x', '', ?)`, id(n), user, kind, metadata); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.W.ExecContext(ctx, `INSERT INTO agent_steps (id, run_id, step_index, type, screenshot_path, result) VALUES
		('s1', 'first', 1, 'tool', ?, NULL), ('s2', 'first', 2, 'tool', NULL, ?), ('s3', 'later', 1, 'tool', NULL, ?), ('s4', 'later', 2, 'tool', NULL, ?)`,
		address(0), `{"path":"`+address(2)+`"}`, `{"path":"`+address(2)+`"}`, `{"path":"`+address(5)+`"}`); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := d.W.QueryRowContext(ctx, `SELECT group_concat(kind || ' ' || user_id || ' run=' || run_id || ' agent=' || agent_id || ' device=' || device || ' series=' || series || ' internal=' || internal, char(10))
		FROM (SELECT * FROM artifacts ORDER BY id)`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	want := `browser-screenshot 1 run=first agent=main device=local:mac series=screens:first internal=0
desktop-screenshot 1 run= agent= device= series= internal=1
generated-image 1 run=first agent=main device= series= internal=0
command-output 1 run= agent= device= series= internal=1
workspace-file 1 run= agent= device= series=file::out/costs.csv internal=0
generated-image 2 run= agent= device= series= internal=0
canvas 1 run= agent= device= series= internal=1`
	if got != want {
		t.Fatalf("files\n%s\nwant\n%s", got, want)
	}
}
