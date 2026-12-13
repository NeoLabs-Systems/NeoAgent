package bitwarden

import (
	"errors"
	"net/http"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

// Routes mounts the vault session routes (/api/integrations/bitwarden/unlock
// and /lock). The vault's items and bindings are served with every other
// source's by credentialsapi.
func Routes(mux *http.ServeMux, api *integrations.API, p *Provider) {
	fail := func(w http.ResponseWriter, err error) { api.FailWithCode(w, http.StatusBadRequest, err) }
	h := func(pattern string, fn func(http.ResponseWriter, *http.Request, integrations.Scope, map[string]any)) {
		mux.Handle(pattern, api.Scoped(fn))
	}
	h("POST /api/integrations/bitwarden/unlock", func(w http.ResponseWriter, r *http.Request, s integrations.Scope, body map[string]any) {
		password, _ := body["masterPassword"].(string)
		out, err := p.Unlock(r.Context(), s, password, body["persistSession"] != false, body["twoStepMethod"], body["twoStepCode"])
		if err != nil {
			fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	})
	h("POST /api/integrations/bitwarden/lock", func(w http.ResponseWriter, r *http.Request, s integrations.Scope, _ map[string]any) {
		if p.cli == nil {
			fail(w, errors.New("Bitwarden credential service is unavailable."))
			return
		}
		p.cli.Lock(r.Context(), s.UserID, s.AgentID)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"locked": true})
	})
}
