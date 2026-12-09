// Package securityapi serves /api/security: each agent's approval mode, the
// category policies, allow/deny rules, approval decisions and the approval log.
package securityapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/NeoLabs-Systems/neoagent/internal/security"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

// Agents resolves the agent a request names (its default when none).
type Agents interface {
	Resolve(ctx context.Context, userID int64, candidate string) (string, error)
}

// Config configures the /api/security routes.
type Config struct {
	DB       *dbx.DB
	Policies *security.Policies
	Gate     *security.Gate
	Agents   Agents
	// SmartReady says the agent has a fast model to run smart mode with.
	SmartReady func(ctx context.Context, userID int64, agentID string) bool
}

// API serves /api/security/*.
type API struct{ cfg Config }

// New creates the routes.
func New(cfg Config) *API { return &API{cfg: cfg} }

// Routes registers /api/security endpoints on mux.
func (a *API) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/security/mode", a.auth(a.handleGetMode))
	mux.HandleFunc("PUT /api/security/mode", a.auth(a.handlePutMode))
	mux.HandleFunc("GET /api/security/policies", a.auth(a.handleGetPolicies))
	mux.HandleFunc("PUT /api/security/policies", a.auth(a.handlePutPolicy))
	mux.HandleFunc("GET /api/security/rules", a.auth(a.handleGetRules))
	mux.HandleFunc("POST /api/security/rules", a.auth(a.handleAddRule))
	mux.HandleFunc("DELETE /api/security/rules/{ruleId}", a.auth(a.handleDeleteRule))
	mux.HandleFunc("POST /api/security/approvals/{approvalId}", a.auth(a.handleApproval))
	mux.HandleFunc("GET /api/security/approval-log", a.auth(a.handleApprovalLog))
}

func (a *API) auth(next func(http.ResponseWriter, *http.Request, int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var uid int64
		ok := false
		if sess := sessionx.FromContext(r.Context()); sess != nil {
			uid, ok = sess.Int64("userId")
		}
		if !ok || uid <= 0 {
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"error": "Unauthorized"})
			return
		}
		next(w, r, uid)
	}
}

func body(r *http.Request) map[string]any {
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]any{}
	}
	return out
}

func text(v any) string {
	s, _ := v.(string)
	return s
}

// agent is the agent a request names in its body or query, else the default.
func (a *API) agent(r *http.Request, userID int64, b map[string]any) (string, error) {
	candidate := text(b["agentId"])
	if candidate == "" {
		candidate = r.URL.Query().Get("agentId")
	}
	return a.cfg.Agents.Resolve(r.Context(), userID, candidate)
}

func (a *API) modeBody(r *http.Request, userID int64, agentID string) map[string]any {
	ctx := r.Context()
	smart := a.cfg.SmartReady != nil && a.cfg.SmartReady(ctx, userID, agentID)
	return map[string]any{"agentId": agentID, "mode": a.cfg.Policies.Mode(ctx, userID, agentID), "smartAvailable": smart}
}

func (a *API) handleGetMode(w http.ResponseWriter, r *http.Request, userID int64) {
	agentID, err := a.agent(r, userID, nil)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, a.modeBody(r, userID, agentID))
}

func (a *API) handlePutMode(w http.ResponseWriter, r *http.Request, userID int64) {
	b := body(r)
	agentID, err := a.agent(r, userID, b)
	if err == nil {
		err = a.cfg.Policies.SetMode(r.Context(), userID, agentID, text(b["mode"]))
	}
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, a.modeBody(r, userID, agentID))
}

func (a *API) handleGetRules(w http.ResponseWriter, r *http.Request, userID int64) {
	rules, err := a.cfg.Policies.Rules().List(r.Context(), userID)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"error": "Something went wrong. Please try again."})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"rules": rules})
}

// handleAddRule stores a rule; agentId "" makes it hold for every agent.
func (a *API) handleAddRule(w http.ResponseWriter, r *http.Request, userID int64) {
	b := body(r)
	rule := security.Rule{AgentID: text(b["agentId"]), Effect: text(b["effect"]), Tool: text(b["tool"]), Pattern: text(b["pattern"])}
	if rule.AgentID != "" {
		if id, err := a.cfg.Agents.Resolve(r.Context(), userID, rule.AgentID); err != nil || id != rule.AgentID {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": "Unknown agent"})
			return
		}
	}
	saved, err := a.cfg.Policies.Rules().Add(r.Context(), userID, rule)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"rule": saved})
}

func (a *API) handleDeleteRule(w http.ResponseWriter, r *http.Request, userID int64) {
	ok, err := a.cfg.Policies.Rules().Delete(r.Context(), userID, r.PathValue("ruleId"))
	switch {
	case err != nil:
		httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"error": "Something went wrong. Please try again."})
	case !ok:
		httpx.WriteJSON(w, http.StatusNotFound, map[string]any{"error": "Rule not found"})
	default:
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

// orderedPolicies keeps the category order of the Node server's object.
type orderedPolicies map[string]string

func (p orderedPolicies) MarshalJSON() ([]byte, error) {
	out := []byte{'{'}
	for i, c := range security.Categories {
		if i > 0 {
			out = append(out, ',')
		}
		k, _ := json.Marshal(c)
		v, _ := json.Marshal(p[c])
		out = append(append(append(out, k...), ':'), v...)
	}
	return append(out, '}'), nil
}

func (a *API) handleGetPolicies(w http.ResponseWriter, r *http.Request, userID int64) {
	ctx := r.Context()
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"policies":        orderedPolicies(a.cfg.Policies.All(ctx, userID)),
		"categories":      security.Categories,
		"lockedByManager": security.ManagerLocks(ctx, a.cfg.DB, userID),
	})
}

func (a *API) handlePutPolicy(w http.ResponseWriter, r *http.Request, userID int64) {
	b := body(r)
	category := text(b["category"])
	policy := text(b["policy"])
	// App versions from before "Always" merged into "Allow" still send allow_always.
	if policy == "allow_always" {
		policy = "allow"
	}
	if category == "" || policy == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": "category and policy are required"})
		return
	}
	if err := a.cfg.Policies.SetPolicy(r.Context(), userID, category, policy); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "category": category, "policy": policy})
}

func (a *API) handleApproval(w http.ResponseWriter, r *http.Request, userID int64) {
	id := r.PathValue("approvalId")
	b := body(r)
	decision := text(b["decision"])
	if decision != "approved" && decision != "denied" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": "decision must be approved or denied"})
		return
	}
	scope := text(b["scope"])
	if scope != "session" && scope != "always" {
		scope = "once"
	}
	ctx := r.Context()
	d := security.Decision{ID: id, UserID: userID, Decision: decision, Scope: scope, AllAgents: b["allAgents"] == true}
	if pattern, ok := b["pattern"].(string); ok {
		d.Pattern = &pattern
	}
	if a.cfg.Gate.Decide(ctx, d) == nil {
		expired := map[string]any{"error": "Approval expired because the run was interrupted or the server restarted."}
		if status := a.cfg.Gate.StoredStatus(ctx, id, userID); status == "expired" || status == "timeout" {
			httpx.WriteJSON(w, http.StatusGone, expired)
			return
		}
		if runID := text(b["runId"]); runID != "" {
			var status string
			if a.cfg.DB.R.QueryRowContext(ctx, `SELECT status FROM agent_runs WHERE id = ? AND user_id = ?`, runID, userID).Scan(&status) == nil && status == "interrupted" {
				httpx.WriteJSON(w, http.StatusGone, expired)
				return
			}
		}
		httpx.WriteJSON(w, http.StatusNotFound, map[string]any{"error": "Approval not found or already resolved"})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "approvalId": id, "decision": decision, "scope": scope})
}

func number(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil || f != f || int(f) == 0 {
		return fallback
	}
	return int(f)
}

func (a *API) handleApprovalLog(w http.ResponseWriter, r *http.Request, userID int64) {
	q := r.URL.Query()
	limit := min(number(q.Get("limit"), 50), 200)
	offset := number(q.Get("offset"), 0)
	ctx := r.Context()
	rows, err := a.cfg.DB.R.QueryContext(ctx, `SELECT id, run_id, tool_name, tool_args_json, decision, scope, decided_by, decided_at FROM tool_approval_log
		WHERE user_id = ? ORDER BY decided_at DESC LIMIT ? OFFSET ?`, userID, limit, offset)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"error": "Something went wrong. Please try again."})
		return
	}
	defer rows.Close()
	log := []map[string]any{}
	for rows.Next() {
		var id, run, tool, decision, scope, by string
		var args, decided *string
		if rows.Scan(&id, &run, &tool, &args, &decision, &scope, &by, &decided) != nil {
			continue
		}
		log = append(log, map[string]any{"id": id, "run_id": run, "tool_name": tool, "tool_args_json": args, "decision": decision, "scope": scope,
			"decided_by": by, "decided_at": decided})
	}
	var total int
	_ = a.cfg.DB.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM tool_approval_log WHERE user_id = ?`, userID).Scan(&total)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"log": log, "total": total, "limit": limit, "offset": offset})
}
