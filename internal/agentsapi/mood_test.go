package agentsapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMood(t *testing.T) {
	const agent = `INSERT INTO agents (id, user_id, slug, display_name, status, is_default) VALUES ('a', 1, 'main', 'Main', 'active', 1), ('b', 1, 'other', 'Other', 'active', 0);`
	const working, calm = `"refreshSeconds":60}`, `"refreshSeconds":900}`
	for _, c := range []struct{ name, rows, want string }{
		{"no runs", ``, `{"mood":"idle",` + calm},
		{"running", `INSERT INTO agent_runs (id, user_id, agent_id, status, created_at) VALUES ('1', 1, 'a', 'running', datetime('now', '-1 hour')), ('2', 1, 'a', 'completed', datetime('now'))`,
			`{"mood":"working",` + working},
		{"another agent's run", `INSERT INTO agent_runs (id, user_id, agent_id, status) VALUES ('1', 1, 'b', 'running')`, `{"mood":"idle",` + calm},
		{"just done", `INSERT INTO agent_runs (id, user_id, agent_id, status, completed_at) VALUES ('1', 1, 'a', 'completed', datetime('now', '-9 minutes'))`, `{"mood":"done",` + calm},
		{"done a while ago", `INSERT INTO agent_runs (id, user_id, agent_id, status, completed_at) VALUES ('1', 1, 'a', 'completed', datetime('now', '-11 minutes'))`, `{"mood":"idle",` + calm},
		{"just failed", `INSERT INTO agent_runs (id, user_id, agent_id, status, completed_at) VALUES ('1', 1, 'a', 'failed', datetime('now'))`, `{"mood":"blocked",` + calm},
		{"stopped", `INSERT INTO agent_runs (id, user_id, agent_id, status, completed_at) VALUES ('1', 1, 'a', 'stopped', datetime('now'))`, `{"mood":"idle",` + calm},
		{"a sub-agent needs approval", `INSERT INTO agent_runs (id, user_id, agent_id, status, parent_run_id) VALUES ('1', 1, 'a', 'running', NULL), ('2', 1, 'b', 'running', '1');
			INSERT INTO pending_approvals (id, user_id, run_id, tool_name, status, expires_at) VALUES ('p', 1, '2', 'shell', 'pending', datetime('now', '+1 minute'))`,
			`{"mood":"waiting",` + working},
		{"an expired approval", `INSERT INTO agent_runs (id, user_id, agent_id, status) VALUES ('1', 1, 'a', 'running');
			INSERT INTO pending_approvals (id, user_id, run_id, tool_name, status, expires_at) VALUES ('p', 1, '1', 'shell', 'pending', datetime('now', '-1 minute'))`,
			`{"mood":"working",` + working},
	} {
		t.Run(c.name, func(t *testing.T) {
			db, mux := newProfileTestMux(t)
			if _, err := db.W.Exec(agent + c.rows); err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/agents/mood?agentId=a", nil))
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != c.want {
				t.Errorf("got %d %s, want %s", rec.Code, got, c.want)
			}
		})
	}
}
