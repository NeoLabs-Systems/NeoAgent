package schema

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/storekeep"
)

// The retention rules run against the real schema: every rule's SQL is valid,
// and the narrowing ones keep what they promise.
func TestRetentionKeepsWhatItPromises(t *testing.T) {
	d := open(t)
	ctx := context.Background()
	if err := Ensure(ctx, d.W); err != nil {
		t.Fatal(err)
	}
	exec := func(q string) {
		t.Helper()
		if _, err := d.W.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`INSERT INTO users (id, username, password) VALUES (1, 'u', 'x')`)
	exec(`INSERT INTO agent_runs (id, user_id) VALUES ('r', 1)`)
	old := `datetime('now', '-400 days')`
	exec(`INSERT INTO agent_steps (id, run_id, type, completed_at) VALUES ('gone', 'r', 'tool', ` + old + `),
		('shot', 'r', 'tool', ` + old + `), ('new', 'r', 'tool', datetime('now'))`)
	exec(`UPDATE agent_steps SET screenshot_path = 'a.png' WHERE id = 'shot'`)
	exec(`INSERT INTO memory_ingestion_jobs (id, user_id, source_type, provider_key, status, started_at, completed_at, updated_at) VALUES
		('mail-1', 1, 'mail', 'gmail', 'completed', datetime('now', '-401 days'), ` + old + `, ` + old + `),
		('mail-2', 1, 'mail', 'gmail', 'completed', ` + old + `, ` + old + `, ` + old + `),
		('notes-1', 1, 'notes', '', 'completed', ` + old + `, ` + old + `, ` + old + `),
		('mail-run', 1, 'mail', 'gmail', 'running', datetime('now', '-402 days'), NULL, ` + old + `)`)
	exec(`INSERT INTO agent_run_thinking (id, run_id, user_id, content, status, started_at, created_at) VALUES
		('old', 'r', 1, 'x', 'complete', '', datetime('now', '-31 days')), ('recent', 'r', 1, 'x', 'complete', '', datetime('now', '-29 days'))`)

	report := storekeep.Plan{DB: d.W, Path: d.Path, Tables: Retention()}.Run(ctx)
	if report.Deleted["agent_steps"] != 1 || report.Deleted["memory_ingestion_jobs"] != 1 {
		t.Fatalf("deleted %v", report.Deleted)
	}
	var left string
	d.W.QueryRowContext(ctx, `SELECT group_concat(id) FROM (SELECT id FROM memory_ingestion_jobs ORDER BY id)`).Scan(&left)
	if left != "mail-2,mail-run,notes-1" {
		t.Fatalf("jobs left %s: the newest of each source and unfinished ones stay", left)
	}
	d.W.QueryRowContext(ctx, `SELECT group_concat(id) FROM (SELECT id FROM agent_steps ORDER BY id)`).Scan(&left)
	if left != "new,shot" {
		t.Fatalf("steps left %s", left)
	}
	d.W.QueryRowContext(ctx, `SELECT group_concat(id) FROM agent_run_thinking`).Scan(&left)
	if left != "recent" {
		t.Fatalf("thinking left %s, want only what is younger than 30 days", left)
	}
}
