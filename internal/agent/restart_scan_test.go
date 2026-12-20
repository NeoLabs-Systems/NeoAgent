package agent

import (
	"context"
	"testing"
)

func TestRestartScanDoesNotLetPausedRunsHideAnOrphan(t *testing.T) {
	st := newStack(t)
	// More paused rows than the recovery batch. They are not interrupted work
	// and must neither change state nor take up any of the recovery slots.
	_, err := st.db.W.Exec(`WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i < 201)
 INSERT INTO agent_runs(id,user_id,agent_id,status,runtime_state,updated_at)
 SELECT 'paused-'||i,1,'main-agent','paused','paused','2001-01-01 00:00:00' FROM n;`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.db.W.Exec(`INSERT INTO agent_runs(id,user_id,agent_id,status,runtime_state,lease_owner,lease_expires_at,heartbeat_at)
 VALUES ('abandoned',1,'main-agent','running','executing',NULL,NULL,NULL),
 ('live',1,'main-agent','running','executing','worker',strftime('%Y-%m-%dT%H:%M:%fZ','now','+5 minutes'),datetime('now'))`)
	if err != nil {
		t.Fatal(err)
	}
	_, updated := st.engine.RecoverOrphanedRuns(context.Background())
	if len(updated) != 1 || updated[0] != "abandoned" {
		t.Fatalf("expected only abandoned run, got %v", updated)
	}
	if got := st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE runtime_state='paused'`); got != "201" {
		t.Errorf("preserved paused rows: %s", got)
	}
	if got := st.scalar(t, `SELECT runtime_state FROM agent_runs WHERE id='live'`); got != "executing" {
		t.Errorf("live run state: %s", got)
	}
	if got := st.scalar(t, `SELECT runtime_state FROM agent_runs WHERE id='abandoned'`); got != "failed" {
		t.Errorf("abandoned state: %s", got)
	}
}
