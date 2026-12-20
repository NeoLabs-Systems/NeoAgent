package agent

import (
	"context"
	"testing"
)

func TestControlReceiptRequiresPersistedRequest(t *testing.T) {
	st := newStack(t)
	const id = "receipt"
	if _, err := st.db.W.Exec(`INSERT INTO agent_runs(id,user_id,status) VALUES('receipt',1,'running')`); err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.W.Exec(`CREATE TRIGGER refuse_test_control BEFORE INSERT ON agent_run_controls
        BEGIN SELECT RAISE(ABORT, 'fixture refused write'); END`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if st.engine.requestControl(ctx, id, 1, "pause", "take a break") {
		t.Fatal("pause acknowledged even though SQLite refused the request")
	}
	if c := st.engine.pendingControl(ctx, id); c != nil {
		t.Fatal("unsaved control appeared pending")
	}
	if _, err := st.db.W.Exec(`DROP TRIGGER refuse_test_control`); err != nil {
		t.Fatal(err)
	}
	if !st.engine.requestControl(ctx, id, 1, "pause", "take a break") {
		t.Fatal("retry was not accepted after storage recovered")
	}
	if c := st.engine.pendingControl(ctx, id); c == nil || c.action != "pause" {
		t.Fatal("accepted pause not present")
	}
}
