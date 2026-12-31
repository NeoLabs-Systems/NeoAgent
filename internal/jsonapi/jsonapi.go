// Package jsonapi is the signed-in JSON route shape the newer /api routes
// share: the account from the session, a JSON object body, and the result or
// an apperr as JSON.
package jsonapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

// Func handles a request for userID with its JSON body (empty when none). A
// form is left for it to read.
type Func func(r *http.Request, userID int64, body map[string]any) (any, error)

// Handler answers 401 without a signed-in account, else runs fn and answers
// 200 with its result. An apperr below 500 is shown as is; anything else is
// logged and kept from the caller.
func Handler(log *slog.Logger, fn Func) http.Handler { return WithStatus(log, http.StatusOK, fn) }

// WithStatus is Handler answering a result with status, such as 201.
func WithStatus(log *slog.Logger, status int, fn Func) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var userID int64
		if sess := sessionx.FromContext(r.Context()); sess != nil {
			userID, _ = sess.Int64("userId")
		}
		if userID <= 0 {
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"error": "Unauthorized"})
			return
		}
		body := map[string]any{}
		if r.Body != nil && !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			_ = json.Unmarshal(raw, &body)
		}
		out, err := fn(r, userID, body)
		if err == nil {
			httpx.WriteJSON(w, status, out)
			return
		}
		if e, ok := apperr.As(err); ok && e.Status < 500 {
			payload := map[string]any{"error": e.Message}
			if e.Code != "" {
				payload["code"] = e.Code
			}
			httpx.WriteJSON(w, e.Status, payload)
			return
		}
		if log != nil {
			log.Error("request failed", "path", r.URL.Path, "err", err)
		}
		httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"error": "Internal server error"})
	})
}
