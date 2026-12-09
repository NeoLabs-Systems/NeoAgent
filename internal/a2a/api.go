package a2a

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"

	"github.com/NeoLabs-Systems/neoagent/internal/jsonapi"
)

// API serves /api/a2a: the account's inbound access and connected agents.
type API struct {
	Store *Store
	// BaseURL is how callers reach this server.
	BaseURL func(r *http.Request) string
	Log     *slog.Logger
}

// Routes registers /api/a2a.
func (a *API) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/a2a", a.handle(a.overview))
	mux.Handle("PUT /api/a2a/access", a.handle(a.setAccess))
	mux.Handle("DELETE /api/a2a/access", a.handle(a.revokeAccess))
	mux.Handle("POST /api/a2a/agents", a.handle(a.connect))
	mux.Handle("PATCH /api/a2a/agents/{id}", a.handle(a.setEnabled))
	mux.Handle("DELETE /api/a2a/agents/{id}", a.handle(a.disconnect))
}

func (a *API) overview(r *http.Request, userID int64, _ map[string]any) (any, error) {
	access, err := a.Store.AccessFor(r.Context(), userID)
	if err != nil {
		return nil, err
	}
	remotes, err := a.Store.Remotes(r.Context(), userID, false)
	if err != nil {
		return nil, err
	}
	return map[string]any{"access": access, "cardUrl": strings.TrimRight(a.BaseURL(r), "/") + CardPath, "agents": remotes}, nil
}

func (a *API) setAccess(r *http.Request, userID int64, body map[string]any) (any, error) {
	agentID, _ := body["agentId"].(string)
	rotate, _ := body["rotate"].(bool)
	return a.Store.SetAccess(r.Context(), userID, strings.TrimSpace(agentID), rotate)
}

func (a *API) revokeAccess(r *http.Request, userID int64, _ map[string]any) (any, error) {
	return map[string]any{"success": true}, a.Store.RevokeAccess(r.Context(), userID)
}

func (a *API) connect(r *http.Request, userID int64, body map[string]any) (any, error) {
	url, _ := body["url"].(string)
	key, _ := body["apiKey"].(string)
	if strings.TrimSpace(url) == "" {
		return nil, apperr.New(http.StatusBadRequest, "Enter the agent's address or card URL.", "A2A_URL_REQUIRED")
	}
	return a.Store.Connect(r.Context(), userID, url, key)
}

func (a *API) setEnabled(r *http.Request, userID int64, body map[string]any) (any, error) {
	enabled, ok := body["enabled"].(bool)
	if !ok {
		return nil, apperr.New(http.StatusBadRequest, "enabled must be true or false.", "A2A_ENABLED_REQUIRED")
	}
	return map[string]any{"success": true}, a.Store.SetRemoteEnabled(r.Context(), userID, r.PathValue("id"), enabled)
}

func (a *API) disconnect(r *http.Request, userID int64, _ map[string]any) (any, error) {
	return map[string]any{"success": true}, a.Store.Disconnect(r.Context(), userID, r.PathValue("id"))
}

func (a *API) handle(fn jsonapi.Func) http.Handler { return jsonapi.Handler(a.Log, fn) }
