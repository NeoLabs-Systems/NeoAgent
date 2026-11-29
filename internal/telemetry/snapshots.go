package telemetry

import (
	"context"
	"database/sql"
	"strings"

	sdk "github.com/NeoLabs-Systems/neolabs-go/telemetry"
)

// RegisterSnapshots adds the hourly setup and messaging snapshots, read from
// the main database. Each round also records the onboarding steps the
// database shows an installation has reached, so steps reached before an
// update that added reporting are counted too.
func (t *Telemetry) RegisterSnapshots(db *sql.DB) {
	if !t.Enabled() || db == nil {
		return
	}
	t.c.Snapshot(EventSetup, func(ctx context.Context) (sdk.Props, bool) {
		return setupSnapshot(ctx, db)
	})
	t.c.Snapshot(EventMessaging, func(ctx context.Context) (sdk.Props, bool) {
		return messagingSnapshot(ctx, db)
	})
	t.c.Snapshot(EventOnboarding, func(ctx context.Context) (sdk.Props, bool) {
		for _, step := range reachedSteps(ctx, db) {
			t.c.Step(EventOnboarding, step)
		}
		// Steps are lifecycle events; there is no onboarding snapshot to send.
		return nil, false
	})
}

func count(ctx context.Context, db *sql.DB, query string) (int, bool) {
	var n int
	if err := db.QueryRowContext(ctx, query).Scan(&n); err != nil {
		return 0, false
	}
	return n, true
}

func setupSnapshot(ctx context.Context, db *sql.DB) (sdk.Props, bool) {
	queries := []struct{ prop, query string }{
		{"users", `SELECT COUNT(*) FROM users`},
		{"agents", `SELECT COUNT(*) FROM agents WHERE status = 'active'`},
		{"skills", `SELECT COUNT(*) FROM skills WHERE enabled = 1`},
		{"memories", `SELECT COUNT(*) FROM memories WHERE archived = 0`},
		{"scheduled_tasks", `SELECT COUNT(*) FROM scheduled_tasks WHERE enabled = 1`},
		{"mcp_servers", `SELECT COUNT(*) FROM mcp_servers WHERE enabled = 1`},
	}
	props := sdk.Props{}
	for _, q := range queries {
		n, ok := count(ctx, db, q.query)
		if !ok {
			props[q.prop] = "unknown"
			continue
		}
		props[q.prop] = sdk.CountBand(n)
	}
	return props, true
}

// connectedPlatforms lists the platforms with a live connection: an account's
// own or the server's shared one.
func connectedPlatforms(ctx context.Context, db *sql.DB) (map[string]bool, bool) {
	rows, err := db.QueryContext(ctx, `SELECT platform FROM platform_connections WHERE status = 'connected'
		UNION SELECT platform FROM messaging_shared_connections WHERE enabled = 1 AND status = 'connected'`)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var p string
		if rows.Scan(&p) == nil {
			out[strings.ToLower(strings.TrimSpace(p))] = true
		}
	}
	return out, rows.Err() == nil
}

func messagingSnapshot(ctx context.Context, db *sql.DB) (sdk.Props, bool) {
	connected, ok := connectedPlatforms(ctx, db)
	if !ok {
		return nil, false
	}
	props := sdk.Props{"platforms": sdk.CountBand(len(connected)), "other": "false"}
	for _, p := range []string{"telegram", "whatsapp", "discord", "slack"} {
		props[p] = boolText(connected[p])
	}
	for p := range connected {
		switch p {
		case "telegram", "whatsapp", "discord", "slack":
		default:
			props["other"] = "true"
		}
	}
	return props, true
}

func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func reachedSteps(ctx context.Context, db *sql.DB) []string {
	checks := []struct{ step, query string }{
		{StepAdminCreated, `SELECT EXISTS(SELECT 1 FROM users WHERE is_admin = 1)`},
		{StepModelWorking, `SELECT EXISTS(SELECT 1 FROM agent_model_usage)`},
		{StepFirstRun, `SELECT EXISTS(SELECT 1 FROM agent_runs WHERE status = 'completed')`},
		{StepFirstSchedule, `SELECT EXISTS(SELECT 1 FROM scheduled_tasks)`},
		{StepFirstMessaging, `SELECT EXISTS(SELECT 1 FROM platform_connections WHERE status = 'connected')
			OR EXISTS(SELECT 1 FROM messaging_shared_connections WHERE enabled = 1 AND status = 'connected')`},
	}
	var out []string
	for _, c := range checks {
		if n, ok := count(ctx, db, c.query); ok && n > 0 {
			out = append(out, c.step)
		}
	}
	return out
}
