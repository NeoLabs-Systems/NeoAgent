// Package httpserver assembles NeoAgent's HTTP surface: the hardening
// middleware stack, the session layer, health, and the static clients.
package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/authapi"
	"github.com/NeoLabs-Systems/neoagent/internal/buildinfo"
	"github.com/NeoLabs-Systems/neoagent/internal/config"
	"github.com/NeoLabs-Systems/neoagent/internal/telemetry"
	"github.com/NeoLabs-Systems/neolabs-go/health"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	sitelanding "github.com/NeoLabs-Systems/neolabs-go/landing"
	"github.com/NeoLabs-Systems/neolabs-go/publicerr"
	"github.com/NeoLabs-Systems/neolabs-go/secheaders"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
	sdk "github.com/NeoLabs-Systems/neolabs-go/telemetry"
)

const jsonBodyLimit = 10 << 20 // 10 MiB, same as the Node server

// Deps are the collaborators the server needs.
type Deps struct {
	Config   config.Config
	Sessions *sessionx.Manager
	Auth     *authapi.API // nil serves only health and the static clients
	// Routes are the other API domains (settings, admin, ...) mounted next to auth.
	Routes []interface{ Routes(*http.ServeMux) }
	Log    *slog.Logger
	Now    func() time.Time
	// RuntimeValidation reports the computer runtime for /api/health; nil
	// reports the validation as unavailable.
	RuntimeValidation func() (ready bool, issues []string)
	// Front wraps the whole stack: shared web pages go first, since they
	// stream their own bodies and set their own headers.
	Front func(http.Handler) http.Handler
	// Telemetry serves the NeoAnalytics browser script and relay, adds the script to
	// the landing page and the web app, and counts API requests by feature;
	// nil reports nothing.
	Telemetry *telemetry.Telemetry
}

// New returns the root handler.
func New(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", healthHandler(d))
	health.Register(mux, health.Options{
		Version: buildinfo.Version,
		Checks: map[string]health.Check{
			"runtime": func(context.Context) error {
				if d.RuntimeValidation == nil {
					return nil
				}
				if ready, _ := d.RuntimeValidation(); !ready {
					return errors.New("runtime degraded")
				}
				return nil
			},
		},
	})
	mux.HandleFunc("GET /app-build.json", buildIDHandler(d.Config.WebDir))
	mux.Handle(sdk.ScriptPath, d.Telemetry.Handler())
	mux.Handle(sdk.RelayPath, d.Telemetry.Handler())
	mux.Handle("/app/", flutterApp(d.Config.WebDir, d.Telemetry.InjectScript))
	mux.Handle("/app", http.RedirectHandler("/app/", http.StatusMovedPermanently))
	if d.Auth != nil {
		d.Auth.Routes(mux)
	}
	for _, r := range d.Routes {
		r.Routes(mux)
	}
	var isAdmin func(*http.Request) bool
	if d.Auth != nil {
		isAdmin = d.Auth.IsAdmin
	}
	mux.HandleFunc("/api/", apiNotFound(isAdmin))
	var landingPage http.Handler = landing(d.Config.Landing, d.Telemetry.InjectScript)
	if d.Auth != nil {
		// Signed-in visitors of / go straight to the web app.
		landingPage = sitelanding.RedirectSignedIn(d.Auth.SignedIn, landingPage)
	}
	mux.Handle("/", landingPage)

	var app http.Handler = d.Telemetry.APIUsage("/api/")(mux)
	if d.Auth != nil {
		// Non-admins never read technical failure detail, whatever a route returns.
		app = publicerr.Middleware(d.Auth.IsAdmin)(app)
	}
	if d.Sessions != nil {
		app = d.Sessions.Middleware(app)
	}
	h := httpx.Chain(app,
		httpx.RequestID(),
		httpx.Recover(d.Log),
		secheaders.Middleware(SecurityHeaders(d.Config)),
		httpx.APICaseGuard(),
		httpx.CORS(d.Config.Origins),
		httpx.NoStoreAPI(),
		httpx.Compress(),
		httpx.OriginGuard(d.Config.Origins),
		httpx.MaxBody(jsonBodyLimit),
	)
	if d.Front != nil {
		return d.Front(h)
	}
	return h
}

func healthHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ready, issueCount, summary := false, 1, "Runtime validation is unavailable."
		if d.RuntimeValidation != nil {
			var issues []string
			ready, issues = d.RuntimeValidation()
			issueCount = len(issues)
			switch {
			case ready:
				summary = "Runtime validation passed."
			case issueCount > 0:
				summary = strconv.Itoa(issueCount) + " runtime validation issue(s) detected."
			}
		}
		status := "degraded"
		if ready {
			status = "ok"
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"status":    status,
			"timestamp": d.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
			"runtime": map[string]any{
				"ready":      ready,
				"issueCount": issueCount,
				"summary":    summary,
			},
		})
	}
}

func buildIDHandler(webDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setNoStore(w.Header())
		var id any
		if raw, err := readSmall(webDir, ".last_build_id"); err == nil && raw != "" {
			id = raw
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"buildId": id})
	}
}

func readSmall(dir, rel string) (string, error) {
	f, _, err := openRooted(dir, rel)
	if err != nil {
		return "", err
	}
	defer f.Close()
	buf := make([]byte, 256)
	n, _ := f.Read(buf)
	out := string(buf[:n])
	for len(out) > 0 && (out[len(out)-1] == '\n' || out[len(out)-1] == '\r' || out[len(out)-1] == ' ') {
		out = out[:len(out)-1]
	}
	return out, nil
}

// NewHTTPServer wraps the handler with timeouts that defend against slow
// clients. There is deliberately no write timeout: agent runs stream for
// minutes (SSE, WebSockets).
func NewHTTPServer(addr string, h http.Handler, log *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
}
