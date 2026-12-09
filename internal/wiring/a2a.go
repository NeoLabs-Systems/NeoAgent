package wiring

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
	"github.com/NeoLabs-Systems/neolabs-go/ssrf"

	"github.com/NeoLabs-Systems/neoagent/internal/a2a"
	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/publicurl"
	"github.com/NeoLabs-Systems/neoagent/internal/runwatch"
)

// newA2AStore keeps the account's A2A key and connected agents; remote agents
// are reached like any outside address, internal ones refused.
func newA2AStore(db *dbx.DB, box *secretbox.Box) *a2a.Store {
	return &a2a.Store{DB: db, Box: box, HTTP: ssrf.NewClient(ssrf.Options{
		AllowPrivate: os.Getenv("NEOAGENT_HTTP_ALLOW_PRIVATE") == "true",
		Timeout:      10 * time.Minute,
	})}
}

// a2aRuns runs what remote agents send as runs of the chosen agent, one
// conversation per A2A context. A remote agent's message is outside content:
// the "a2a" source starts the run tainted.
type a2aRuns struct {
	db     *dbx.DB
	memory *memory.Manager
	engine func() *agent.Engine
	watch  *runwatch.Hub
}

func (r a2aRuns) Run(ctx context.Context, job a2a.Job, update func(a2a.Update)) a2a.Update {
	engine := r.engine()
	if engine == nil {
		return a2a.Update{State: a2a.StateFailed, Error: "The agent is not ready yet."}
	}
	conversation, err := r.memory.EnsureConversation(ctx, job.UserID, memory.ConversationParams{
		Platform: "a2a", PlatformChatID: job.ContextID, Title: "Agent-to-agent", AgentID: job.AgentID,
	})
	if err != nil {
		return a2a.Update{State: a2a.StateFailed, Error: "The conversation could not be opened."}
	}
	res := runWatched(ctx, engine, r.watch, job.UserID, job.Text, agent.Options{RunID: job.TaskID, AgentID: job.AgentID,
		ConversationID: conversation, TriggerType: "user", TriggerSource: "a2a"}, func(ev runwatch.Event) {
		if ev.Name == "run:stream" {
			if text, _ := ev.Payload["content"].(string); strings.TrimSpace(text) != "" {
				update(a2a.Update{State: a2a.StateWorking, Answer: text})
			}
		}
	})
	out := a2a.Update{State: a2a.StateForRun(res.Status), Answer: res.Content}
	if res.Error != "" {
		out.Error = agent.NonAdminError(res.Error)
	}
	return out
}

func (r a2aRuns) Task(ctx context.Context, userID int64, taskID string) (a2a.Record, bool) {
	var status, answer, errText, contextID sql.NullString
	err := r.db.R.QueryRowContext(ctx, `SELECT r.status, r.final_response, r.error, c.platform_chat_id
		FROM agent_runs r LEFT JOIN conversations c ON c.id = r.conversation_id
		WHERE r.id = ? AND r.user_id = ? AND r.trigger_source = 'a2a'`, taskID, userID).Scan(&status, &answer, &errText, &contextID)
	if err != nil {
		return a2a.Record{}, false
	}
	rec := a2a.Record{ContextID: contextID.String, State: a2a.StateForRun(status.String), Answer: answer.String}
	if errText.String != "" {
		rec.Error = agent.NonAdminError(errText.String)
	}
	return rec, true
}

func (r a2aRuns) Cancel(userID int64, taskID string) bool {
	engine := r.engine()
	return engine != nil && engine.Abort(taskID, userID, "Canceled by the agent that sent the task.")
}

// toolRemoteAgents backs the a2a_* tools.
type toolRemoteAgents struct{ s *a2a.Store }

func (t toolRemoteAgents) List(ctx context.Context, userID int64) (any, error) {
	return t.s.Remotes(ctx, userID, true)
}

func (t toolRemoteAgents) Call(ctx context.Context, userID int64, agentName, message, contextID string) (any, error) {
	reply, err := t.s.Call(ctx, userID, agentName, message, contextID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"state": reply.State, "answer": reply.Text, "context_id": reply.ContextID, "task_id": reply.TaskID}, nil
}

// a2aBaseURL is how remote agents reach this server.
func a2aBaseURL(d Deps) func(*http.Request) string {
	return func(r *http.Request) string { return publicurl.For(r, d.Cfg.PublicURL, d.Cfg.TrustProxy) }
}
