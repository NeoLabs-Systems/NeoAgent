package chats

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/jsonapi"
)

// Agents resolves the agent a request names among the user's own, their
// default one when it names none.
type Agents interface {
	Resolve(ctx context.Context, userID int64, candidate string) (string, error)
}

// API serves /api/chats and the history of a chat.
type API struct {
	Chats  *Service
	Agents Agents
	Log    *slog.Logger
}

// Routes registers the chat routes.
func (a *API) Routes(mux *http.ServeMux) {
	h := func(fn jsonapi.Func) http.Handler { return jsonapi.Handler(a.Log, fn) }
	mux.Handle("GET /api/chats", h(a.list))
	mux.Handle("POST /api/chats", jsonapi.WithStatus(a.Log, http.StatusCreated, a.create))
	mux.Handle("PATCH /api/chats/{id}", h(a.rename))
	mux.Handle("DELETE /api/chats/{id}", h(a.remove))
	mux.Handle("POST /api/chats/{id}/read", h(a.markRead))
	mux.Handle("POST /api/chats/{id}/rewind", h(a.rewind))
	mux.Handle("GET /api/agents/chat-history", h(a.history))
}

func (a *API) list(r *http.Request, userID int64, _ map[string]any) (any, error) {
	chats, err := a.Chats.List(r.Context(), userID)
	return map[string]any{"chats": chats}, err
}

func (a *API) create(r *http.Request, userID int64, body map[string]any) (any, error) {
	candidate, _ := body["agentId"].(string)
	if strings.TrimSpace(candidate) == "" {
		candidate = requestedAgent(r)
	}
	agentID, err := a.Agents.Resolve(r.Context(), userID, candidate)
	if err != nil {
		return nil, err
	}
	title, _ := body["title"].(string)
	return a.Chats.Create(r.Context(), userID, agentID, title)
}

func (a *API) rename(r *http.Request, userID int64, body map[string]any) (any, error) {
	title, _ := body["title"].(string)
	return a.Chats.Rename(r.Context(), userID, r.PathValue("id"), title)
}

func (a *API) remove(r *http.Request, userID int64, _ map[string]any) (any, error) {
	return map[string]any{"success": true}, a.Chats.Delete(r.Context(), userID, r.PathValue("id"))
}

func (a *API) markRead(r *http.Request, userID int64, _ map[string]any) (any, error) {
	return a.Chats.MarkRead(r.Context(), userID, r.PathValue("id"))
}

// rewind goes back to before a message: {historyId} as the history lists it, or
// {messageId} as the app that sent it knows it.
func (a *API) rewind(r *http.Request, userID int64, body map[string]any) (any, error) {
	historyID, _ := body["historyId"].(string)
	stored, _ := strconv.ParseInt(historyID, 10, 64)
	messageID, _ := body["messageId"].(string)
	return a.Chats.Rewind(r.Context(), userID, r.PathValue("id"), stored, messageID)
}
