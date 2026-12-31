package agentsapi

import (
	"database/sql"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

// How soon a mood is worth asking for again, in seconds: work under way ends
// on its own, everything else can wait.
const (
	moodRefreshActive = 60
	moodRefreshCalm   = 15 * 60
)

// moodQuery reads the mood the mascot shows for an agent: someone waiting for
// an approval first, then work in progress, then a run that ended in the last
// minutes. A sub-agent asks on behalf of the agent that started it.
const moodQuery = `SELECT CASE
	WHEN EXISTS (SELECT 1 FROM pending_approvals p JOIN agent_runs r ON r.id = p.run_id LEFT JOIN agent_runs parent ON parent.id = r.parent_run_id
		WHERE p.user_id = @userId AND p.status = 'pending' AND julianday(p.expires_at) > julianday('now')
			AND COALESCE(parent.agent_id, r.agent_id) = @agentId) THEN 'waiting'
	WHEN EXISTS (SELECT 1 FROM agent_runs WHERE user_id = @userId AND agent_id = @agentId AND status = 'running') THEN 'working'
	ELSE COALESCE((SELECT CASE WHEN julianday(completed_at) > julianday('now', '-10 minutes')
			THEN CASE status WHEN 'completed' THEN 'done' WHEN 'failed' THEN 'blocked' END END
		FROM agent_runs WHERE user_id = @userId AND agent_id = @agentId ORDER BY created_at DESC, rowid DESC LIMIT 1), 'idle')
	END`

// handleMood answers for whoever does not follow the agent live, such as the
// home screen widgets, with the mascot's mood and when to ask again.
func (a *API) handleMood(w http.ResponseWriter, r *http.Request, userID int64) {
	var mood string
	if err := a.cfg.DB.R.QueryRowContext(r.Context(), moodQuery,
		sql.Named("userId", userID), sql.Named("agentId", a.agentFromRequest(r, userID))).Scan(&mood); err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"error": "Internal server error"})
		return
	}
	refresh := moodRefreshCalm
	if mood == "waiting" || mood == "working" {
		refresh = moodRefreshActive
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"mood": mood, "refreshSeconds": refresh})
}
