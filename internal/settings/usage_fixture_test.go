package settings_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// The recorded Node response compares calendar buckets, not rolling ages.
// Replay the same seed SQL at fixed UTC boundaries without changing the app clock.
func TestTokenUsageScenarioUsesUTCDayBuckets(t *testing.T) {
	var seed string
	var expected any
	for _, step := range loadScenario(t).Steps {
		switch step.Name {
		case "seed runs":
			seed = step.SQL
		case "usage main":
			if step.Expect != nil {
				expected = step.Expect.Body
			}
		}
	}
	type bucket struct {
		Runs   int64 `json:"runs"`
		Tokens int64 `json:"tokens"`
	}
	var want struct {
		Last7Days []bucket `json:"last7Days"`
	}
	body, err := json.Marshal(expected)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(body, &want); err != nil {
		t.Fatal(err)
	}
	if seed == "" || len(want.Last7Days) != 7 {
		t.Fatal("expected usage seed SQL and seven recorded day buckets")
	}

	for _, anchor := range []string{
		"2026-01-02 00:00:00",
		"2026-01-02 00:01:00",
		"2026-01-02 00:07:14",
		"2026-01-02 12:07:14",
		"2026-01-02 23:59:59",
	} {
		t.Run(anchor, func(t *testing.T) {
			db, err := sql.Open("sqlite", ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			if _, err := db.Exec(`CREATE TABLE agent_runs (
				id TEXT, user_id INTEGER, agent_id TEXT, total_tokens INTEGER,
				prompt_metrics TEXT, created_at TEXT
			)`); err != nil {
				t.Fatal(err)
			}
			pinnedSeed := strings.NewReplacer(
				"'now'", "'"+anchor+"'",
				"$main1", "fixture-main", "$main2", "fixture-other", "$helper", "fixture-helper",
			).Replace(seed)
			if _, err := db.Exec(pinnedSeed); err != nil {
				t.Fatal(err)
			}
			for i, expected := range want.Last7Days {
				var got bucket
				offset := fmt.Sprintf("-%d days", len(want.Last7Days)-1-i)
				err := db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(total_tokens), 0)
					FROM agent_runs WHERE user_id = 1 AND agent_id = 'fixture-main'
					AND date(created_at) = date(?, ?)`, anchor, offset).Scan(&got.Runs, &got.Tokens)
				if err != nil {
					t.Fatal(err)
				}
				if got != expected {
					t.Errorf("bucket %s: got %+v, want %+v", offset, got, expected)
				}
			}
		})
	}
}
