package httpserver

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/telemetry"
	sdk "github.com/NeoLabs-Systems/neolabs-go/telemetry"
)

func telemetryServer(t *testing.T, enabled string) http.Handler {
	t.Helper()
	// NeoAnalytics stand-in, so nothing ever leaves the test.
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) }))
	t.Cleanup(sink.Close)
	tel, err := telemetry.New(telemetry.Config{
		DataDir:  t.TempDir(),
		Version:  "1.2.3",
		Endpoint: sink.URL,
		Getenv: func(k string) string {
			if k == "ANALYTICS_ENABLED" {
				return enabled
			}
			return ""
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	c := cfgFor(t, map[string]string{})
	c.WebDir = writeTree(t, map[string]string{"index.html": `<html><head><base href="/"></head><body></body></html>`})
	c.Landing = writeTree(t, map[string]string{"index.html": `<html><head><title>NeoAgent</title></head><body></body></html>`, "status.html": "<html><head></head></html>"})
	return New(Deps{Config: c, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Telemetry: tel})
}

func TestTelemetryScriptInjectedWhenEnabled(t *testing.T) {
	h := telemetryServer(t, "")
	for _, path := range []string{"/", "/app/", "/app/some/route"} {
		rec := get(h, "GET", path, nil)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), sdk.ScriptTag) {
			t.Fatalf("%s: %d %q", path, rec.Code, rec.Body.String())
		}
	}
	if rec := get(h, "GET", "/status", nil); strings.Contains(rec.Body.String(), sdk.ScriptPath) {
		t.Fatal("only the home page and the web app carry the script")
	}
	rec := get(h, "GET", sdk.ScriptPath, nil)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("script: %d %v", rec.Code, rec.Header())
	}
	// The CSP already allows the same-origin script and relay.
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self'") || !strings.Contains(csp, "connect-src 'self'") {
		t.Fatalf("CSP: %s", csp)
	}
	req := httptest.NewRequest("POST", sdk.RelayPath, strings.NewReader(`{"events":[{"name":"web_views","props":{"page":"app"}}]}`))
	req.Header.Set("Content-Type", "application/json")
	relay := httptest.NewRecorder()
	h.ServeHTTP(relay, req)
	if relay.Code != http.StatusNoContent {
		t.Fatalf("relay: %d %s", relay.Code, relay.Body.String())
	}
}

func TestTelemetryScriptAbsentWhenDisabled(t *testing.T) {
	h := telemetryServer(t, "false")
	for _, path := range []string{"/", "/app/"} {
		rec := get(h, "GET", path, nil)
		if rec.Code != 200 || strings.Contains(rec.Body.String(), sdk.ScriptPath) {
			t.Fatalf("%s: %d %q", path, rec.Code, rec.Body.String())
		}
	}
	if rec := get(h, "GET", sdk.ScriptPath, nil); rec.Code != 404 {
		t.Fatalf("script while disabled: %d", rec.Code)
	}
	if rec := get(h, "POST", sdk.RelayPath, nil); rec.Code != 404 {
		t.Fatalf("relay while disabled: %d", rec.Code)
	}
}

func TestNoTelemetryServesPlainPages(t *testing.T) {
	c := cfgFor(t, map[string]string{})
	c.Landing = writeTree(t, map[string]string{"index.html": "<html><head></head></html>"})
	rec := get(newServer(t, c), "GET", "/", nil)
	if rec.Code != 200 || strings.Contains(rec.Body.String(), sdk.ScriptPath) {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
}
