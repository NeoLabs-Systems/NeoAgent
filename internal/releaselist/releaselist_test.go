package releaselist

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/cli/release"
)

func TestReleaseList(t *testing.T) {
	calls, failing := 0, true
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/repos/o/r/releases" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if failing {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`[{"tag_name":"v3.11.0","name":"v3.11.0","body":"notes","prerelease":false,"created_at":"c","published_at":"p","html_url":"h",
			"assets":[{"name":"neoagent-cli-linux-x64-3.11.0","size":5,"browser_download_url":"https://example.com/x"}]}]`))
	}))
	defer github.Close()

	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	mux := http.NewServeMux()
	New(Config{
		Repository: "o/r", Client: &release.Client{APIBase: github.URL, AllowHTTP: true},
		Log: slog.New(slog.DiscardHandler), Now: func() time.Time { return now },
	}).Routes(mux)

	const list = `[{"tag_name":"v3.11.0","name":"v3.11.0","draft":false,"prerelease":false,"created_at":"c","published_at":"p","html_url":"h",` +
		`"assets":[{"name":"neoagent-cli-linux-x64-3.11.0","size":5,"browser_download_url":"https://example.com/x"}]}]`
	const refused = `{"error":"The release list could not be loaded from GitHub."}`
	expect := func(step string, status int, body string, wantCalls int) {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/public/releases", nil))
		if rec.Code != status || rec.Body.String() != body || calls != wantCalls {
			t.Fatalf("%s: %d after %d GitHub calls, want %d after %d: %s", step, rec.Code, calls, status, wantCalls, rec.Body)
		}
	}

	expect("GitHub refuses", http.StatusBadGateway, refused, 1)
	expect("the failure is remembered", http.StatusBadGateway, refused, 1)
	failing = false
	now = now.Add(retryAfter)
	expect("it recovers", http.StatusOK, list, 2)
	expect("the list is kept", http.StatusOK, list, 2)
	failing = true
	now = now.Add(keepFor)
	expect("an old list outlives a failed load", http.StatusOK, list, 3)
}
