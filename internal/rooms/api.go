package rooms

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/jsonapi"
)

// API serves /api/rooms.
type API struct {
	Router *Router
	Log    *slog.Logger
}

// Routes registers /api/rooms.
func (a *API) Routes(mux *http.ServeMux) {
	h := func(fn jsonapi.Func) http.Handler { return jsonapi.Handler(a.Log, fn) }
	mux.Handle("GET /api/rooms", h(a.list))
	mux.Handle("POST /api/rooms", h(a.create))
	mux.Handle("PATCH /api/rooms/{id}", h(a.update))
	mux.Handle("DELETE /api/rooms/{id}", h(a.remove))
	mux.Handle("GET /api/rooms/{id}/messages", h(a.messages))
	mux.Handle("POST /api/rooms/{id}/messages", h(a.post))
	mux.Handle("POST /api/rooms/{id}/stop", h(a.stop))
}

func (a *API) list(r *http.Request, userID int64, _ map[string]any) (any, error) {
	rooms, err := a.Router.Store.List(r.Context(), userID)
	if rooms == nil {
		rooms = []Room{}
	}
	return map[string]any{"rooms": rooms}, err
}

func (a *API) create(r *http.Request, userID int64, body map[string]any) (any, error) {
	title, _ := body["title"].(string)
	return a.Router.Store.Create(r.Context(), userID, title, agentIDs(body))
}

func (a *API) update(r *http.Request, userID int64, body map[string]any) (any, error) {
	var title *string
	if t, ok := body["title"].(string); ok {
		title = &t
	}
	return a.Router.Store.Update(r.Context(), userID, r.PathValue("id"), title, agentIDs(body))
}

func (a *API) remove(r *http.Request, userID int64, _ map[string]any) (any, error) {
	a.Router.Stop(userID, r.PathValue("id"))
	return map[string]any{"success": true}, a.Router.Store.Delete(r.Context(), userID, r.PathValue("id"))
}

func (a *API) messages(r *http.Request, userID int64, _ map[string]any) (any, error) {
	before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	id := r.PathValue("id")
	messages, err := a.Router.Store.Messages(r.Context(), userID, id, before, limit)
	if err != nil {
		return nil, err
	}
	return map[string]any{"messages": messages, "activity": a.Router.Activity(id)}, nil
}

func (a *API) post(r *http.Request, userID int64, body map[string]any) (any, error) {
	content, _ := body["content"].(string)
	return a.Router.Post(r.Context(), userID, r.PathValue("id"), content)
}

func (a *API) stop(r *http.Request, userID int64, _ map[string]any) (any, error) {
	if _, err := a.Router.Store.Room(r.Context(), userID, r.PathValue("id")); err != nil {
		return nil, err
	}
	a.Router.Stop(userID, r.PathValue("id"))
	return map[string]any{"success": true}, nil
}

// agentIDs is the body's agentIds; nil when it has none.
func agentIDs(body map[string]any) []string {
	raw, ok := body["agentIds"].([]any)
	if !ok {
		return nil
	}
	ids := []string{}
	for _, v := range raw {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			ids = append(ids, s)
		}
	}
	return ids
}
