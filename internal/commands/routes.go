package commands

import (
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

// API serves the command list (GET /api/commands) for the app's
// suggestions.
type API struct{}

// Routes registers the route.
func (API) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/commands", func(w http.ResponseWriter, r *http.Request) {
		if sess := sessionx.FromContext(r.Context()); sess == nil {
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"error": "Unauthorized"})
			return
		} else if uid, ok := sess.Int64("userId"); !ok || uid <= 0 {
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"error": "Unauthorized"})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"commands": Specs})
	})
}
