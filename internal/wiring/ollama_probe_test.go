package wiring

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOllamaHealthRequiresAModelList(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		healthy    bool
		reason     string
	}{
		{"models", `{"models":[{"name":"tiny"}]}`, true, "1 local model"},
		{"empty models", `{"models":[]}`, true, "no local models"},
		{"over size limit", strings.Repeat(" ", 2<<20) + `{"models":[]}`, false, "model list"},
		{"non-API page", "<html>Welcome</html>", false, "model list"},
		{"wrong product", `{"version":"1"}`, false, "model list"},
		{"unknown list", `{"models":null}`, false, "model list"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/tags" {
					http.NotFound(w, r)
					return
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			got := fetchOllamaTags(context.Background(), server.URL)
			if got.healthy != tc.healthy || !strings.Contains(got.reason, tc.reason) {
				t.Fatalf("got healthy=%v reason=%q, want healthy=%v reason containing %q", got.healthy, got.reason, tc.healthy, tc.reason)
			}
		})
	}
}
