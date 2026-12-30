package browser

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/chromium"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

const renderBodyLimit = 64 << 20

// serveRender answers guestproto.RenderPath. It works while a credential fill
// holds the browser, because it is not that browser.
func (c *Controller) serveRender(w http.ResponseWriter, r *http.Request) {
	fail := func(status int, err error) { httpx.WriteJSON(w, status, map[string]any{"error": err.Error()}) }
	if c == nil {
		fail(http.StatusInternalServerError, errors.New("browser runtime is unavailable in this guest profile."))
		return
	}
	var req guestproto.RenderRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, renderBodyLimit)).Decode(&req); err != nil {
		fail(http.StatusBadRequest, err)
		return
	}
	drawn, err := chromium.Render(r.Context(), chromium.Find(c.cfg.Getenv), req)
	if err != nil {
		fail(http.StatusInternalServerError, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, drawn)
}
