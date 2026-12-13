// Package credentialsapi serves the credential broker over HTTP: the owner's
// bindings, each source's vault items (without secrets) and the saved logins.
package credentialsapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

// Broker is the part of the credential broker the routes use.
type Broker interface {
	SourceKeys() []string
	ListVaultItems(ctx context.Context, userID int64, agentID, sourceKey string) ([]credentials.SafeItem, error)
	VaultItem(ctx context.Context, userID int64, agentID, sourceKey, ref string) (credentials.SafeItem, error)
	ListSourceBindings(ctx context.Context, userID int64, agentID, sourceKey string) ([]credentials.Binding, error)
	CreateBinding(ctx context.Context, userID int64, agentID string, input map[string]any) (*credentials.Binding, error)
	UpdateBinding(ctx context.Context, userID int64, agentID, bindingID string, input map[string]any) (*credentials.Binding, error)
	DeleteBinding(ctx context.Context, userID int64, agentID, bindingID string) (bool, error)
	ListLogins(ctx context.Context, userID int64) ([]credentials.SavedLogin, error)
	SaveLogin(ctx context.Context, userID int64, id string, input map[string]any) (*credentials.SavedLogin, error)
	DeleteLogin(ctx context.Context, userID int64, id string) (bool, error)
}

type handler func(http.ResponseWriter, *http.Request, integrations.Scope, map[string]any)

// Routes mounts
//
//	/api/credentials/sources                       the registered password managers
//	/api/credentials/sources/{source}/items         a vault's items, no secrets
//	/api/credentials/sources/{source}/items/{ref}   one item with its fields
//	/api/credentials/bindings[/{bindingId}]        bindings (?source= filters)
//	/api/credentials/logins[/{loginId}]            saved logins
//
// and, for every source, the integration-scoped paths the apps call from the
// source's setup page: /api/integrations/<source>/items and
// /api/integrations/<source>/bindings[/{bindingId}].
func Routes(mux *http.ServeMux, api *integrations.API, broker Broker) {
	fail := func(w http.ResponseWriter, err error) { api.FailWithCode(w, http.StatusBadRequest, err) }
	h := func(pattern string, fn handler) { mux.Handle(pattern, api.Scoped(fn)) }

	items := func(source func(*http.Request) string) handler {
		return func(w http.ResponseWriter, r *http.Request, s integrations.Scope, _ map[string]any) {
			list, err := broker.ListVaultItems(r.Context(), s.UserID, s.AgentID, source(r))
			if err != nil {
				fail(w, err)
				return
			}
			if list == nil {
				list = []credentials.SafeItem{}
			}
			httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": list})
		}
	}
	listBindings := func(source func(*http.Request) string) handler {
		return func(w http.ResponseWriter, r *http.Request, s integrations.Scope, _ map[string]any) {
			list, err := broker.ListSourceBindings(r.Context(), s.UserID, s.AgentID, source(r))
			if err != nil {
				fail(w, err)
				return
			}
			if list == nil {
				list = []credentials.Binding{}
			}
			httpx.WriteJSON(w, http.StatusOK, map[string]any{"bindings": list})
		}
	}
	create := func(w http.ResponseWriter, r *http.Request, s integrations.Scope, body map[string]any) {
		b, err := broker.CreateBinding(r.Context(), s.UserID, s.AgentID, body)
		if err != nil {
			fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"binding": b})
	}
	update := func(w http.ResponseWriter, r *http.Request, s integrations.Scope, body map[string]any) {
		b, err := broker.UpdateBinding(r.Context(), s.UserID, s.AgentID, r.PathValue("bindingId"), body)
		if err != nil {
			fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"binding": b})
	}
	remove := func(w http.ResponseWriter, r *http.Request, s integrations.Scope, _ map[string]any) {
		deleted, err := broker.DeleteBinding(r.Context(), s.UserID, s.AgentID, r.PathValue("bindingId"))
		if err != nil {
			fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"deleted": deleted})
	}

	h("GET /api/credentials/sources", func(w http.ResponseWriter, _ *http.Request, _ integrations.Scope, _ map[string]any) {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"sources": broker.SourceKeys()})
	})
	h("GET /api/credentials/sources/{source}/items", items(func(r *http.Request) string { return r.PathValue("source") }))
	h("GET /api/credentials/sources/{source}/items/{ref...}", func(w http.ResponseWriter, r *http.Request, s integrations.Scope, _ map[string]any) {
		item, err := broker.VaultItem(r.Context(), s.UserID, s.AgentID, r.PathValue("source"), r.PathValue("ref"))
		if err != nil {
			fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"item": item})
	})
	h("GET /api/credentials/bindings", listBindings(func(r *http.Request) string { return strings.TrimSpace(r.URL.Query().Get("source")) }))
	h("POST /api/credentials/bindings", create)
	h("PUT /api/credentials/bindings/{bindingId}", update)
	h("DELETE /api/credentials/bindings/{bindingId}", remove)

	for _, key := range broker.SourceKeys() {
		source := func(*http.Request) string { return key }
		base := "/api/integrations/" + key
		h("GET "+base+"/items", items(source))
		h("GET "+base+"/bindings", listBindings(source))
		h("POST "+base+"/bindings", create)
		h("PUT "+base+"/bindings/{bindingId}", update)
		h("DELETE "+base+"/bindings/{bindingId}", remove)
	}

	saveLogin := func(status int) handler {
		return func(w http.ResponseWriter, r *http.Request, s integrations.Scope, body map[string]any) {
			login, err := broker.SaveLogin(r.Context(), s.UserID, r.PathValue("loginId"), body)
			if err != nil {
				fail(w, err)
				return
			}
			httpx.WriteJSON(w, status, map[string]any{"login": login})
		}
	}
	h("GET /api/credentials/logins", func(w http.ResponseWriter, r *http.Request, s integrations.Scope, _ map[string]any) {
		logins, err := broker.ListLogins(r.Context(), s.UserID)
		if err != nil {
			fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"logins": logins})
	})
	h("POST /api/credentials/logins", saveLogin(http.StatusCreated))
	h("PUT /api/credentials/logins/{loginId}", saveLogin(http.StatusOK))
	h("DELETE /api/credentials/logins/{loginId}", func(w http.ResponseWriter, r *http.Request, s integrations.Scope, _ map[string]any) {
		deleted, err := broker.DeleteLogin(r.Context(), s.UserID, r.PathValue("loginId"))
		if err != nil {
			fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"deleted": deleted})
	})
}
