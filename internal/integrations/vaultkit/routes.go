package vaultkit

import (
	"net/http"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

// settingsBodyLimit fits a 32 MB database file, base64-encoded, in JSON.
const settingsBodyLimit = 48 << 20

// Routes mounts PUT /api/integrations/<key>/settings for each provider: the
// same save as the shared config route, with room for uploaded files.
func Routes(mux *http.ServeMux, api *integrations.API, providers ...*Provider) {
	for _, p := range providers {
		mux.Handle("PUT /api/integrations/"+p.key()+"/settings", api.ScopedLimit(settingsBodyLimit,
			func(w http.ResponseWriter, r *http.Request, s integrations.Scope, body map[string]any) {
				config := body
				if inner, ok := body["config"].(map[string]any); ok {
					config = inner
				}
				saved, err := p.SaveSetup(r.Context(), s, config)
				if err != nil {
					api.FailWithCode(w, http.StatusBadRequest, err)
					return
				}
				httpx.WriteJSON(w, http.StatusOK, map[string]any{"provider": p.key(), "config": saved, "saved": true})
			}))
	}
}
