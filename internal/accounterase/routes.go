package accounterase

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/ratelimit"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
)

const sessionCookie = "neoagent.sid"

// API serves the account export and deletion routes and the admin delete.
type API struct {
	h            account.Handlers
	limiter      *ratelimit.Limiter
	secureCookie bool
}

// Config wires the routes.
type Config struct {
	Data *Data
	// Account carries the shared handlers' identity, re-authentication and
	// error envelope; the export and deletion are added here.
	Account account.Handlers
	// SecureCookie marks the cleared session cookie Secure, like the session
	// cookie itself.
	SecureCookie bool
	TrustProxy   bool
}

// New builds the API. It reads the schema for the export's tables.
func New(ctx context.Context, cfg Config) (*API, error) {
	exporter, err := cfg.Data.Exporter(ctx)
	if err != nil {
		return nil, err
	}
	h := cfg.Account
	h.Exporter = exporter
	h.Deleter = cfg.Data.Deleter()
	return &API{
		h:            h,
		secureCookie: cfg.SecureCookie,
		limiter: ratelimit.New(ratelimit.Config{
			Window:  15 * time.Minute,
			Max:     30,
			Message: map[string]string{"error": "Too many account security attempts, try again later"},
			Key:     func(r *http.Request) string { return httpx.ClientIP(r, cfg.TrustProxy) },
		}),
	}, nil
}

// Routes registers POST /api/account/export and POST /api/account/delete.
// Both re-authenticate with the password and, when it is on, the 2FA code.
func (a *API) Routes(mux *http.ServeMux) {
	mux.Handle("POST /api/account/export", a.auth(a.limiter.Middleware(a.h.Export(true))))
	mux.Handle("POST /api/account/delete", a.auth(a.limiter.Middleware(a.h.DeleteAccount(account.DeleteOptions{
		ConfirmUsername: true, Reauth: true, Done: a.deleted,
	}))))
}

// AdminDelete erases the account /api/admin/users/{id} names; the admin
// routes check the caller is an admin first.
func (a *API) AdminDelete() http.Handler {
	return a.h.AdminDeleteAccount(func(r *http.Request) (userid.ID, error) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			return "", account.ErrNotFound
		}
		return userid.FromInt(id), nil
	}, func(w http.ResponseWriter, _ *http.Request, _ *account.Deletion) {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
	})
}

func (a *API) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := a.h.Identify(r); !ok {
			httpx.Error(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// deleted ends the request's session with the account and reports how many
// tables were cleared.
func (a *API) deleted(w http.ResponseWriter, r *http.Request, d *account.Deletion) {
	if sess := sessionx.FromContext(r.Context()); sess != nil {
		sess.Destroy()
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: a.secureCookie,
		Expires: time.Unix(0, 0), MaxAge: -1,
	})
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "tablesCleared": d.Result["tablesCleared"]})
}
