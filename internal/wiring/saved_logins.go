package wiring

import (
	"net/http"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

// savedLoginRoutes mounts /api/credentials/logins: the owner's website logins
// kept in NeoAgent, which any of their agents can fill on the login's site.
func savedLoginRoutes(mux *http.ServeMux, api *integrations.API, broker *credentials.Broker) {
	fail := func(w http.ResponseWriter, err error) { api.FailWithCode(w, http.StatusBadRequest, err) }
	h := func(pattern string, fn func(http.ResponseWriter, *http.Request, integrations.Scope, map[string]any)) {
		mux.Handle(pattern, api.Scoped(fn))
	}
	save := func(status int) func(http.ResponseWriter, *http.Request, integrations.Scope, map[string]any) {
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
	h("POST /api/credentials/logins", save(http.StatusCreated))
	h("PUT /api/credentials/logins/{loginId}", save(http.StatusOK))
	h("DELETE /api/credentials/logins/{loginId}", func(w http.ResponseWriter, r *http.Request, s integrations.Scope, _ map[string]any) {
		deleted, err := broker.DeleteLogin(r.Context(), s.UserID, r.PathValue("loginId"))
		if err != nil {
			fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"deleted": deleted})
	})
}
