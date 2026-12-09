package registry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEmbeddedIndexIsValid(t *testing.T) {
	idx := Embedded()
	if len(idx.MCP) == 0 || len(idx.Packages) == 0 {
		t.Fatalf("embedded index is empty: %d mcp, %d packages", len(idx.MCP), len(idx.Packages))
	}
}

func TestParseRejectsBadEntries(t *testing.T) {
	for name, doc := range map[string]string{
		"version":   `{"version":2}`,
		"http":      `{"version":1,"mcp":[{"id":"a","name":"A","url":"http://x","transport":"sse","auth":"none"}]}`,
		"duplicate": `{"version":1,"packages":[{"id":"a","name":"A","kind":"skills","tier":"community","source":"https://x"},{"id":"a","name":"B","kind":"skills","tier":"community","source":"https://y"}]}`,
		"tier":      `{"version":1,"packages":[{"id":"a","name":"A","kind":"skills","tier":"gold","source":"https://x"}]}`,
	} {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("%s: parsed an invalid index", name)
		}
	}
}

func TestClientServesRemoteThenKeepsItWhenTheRemoteFails(t *testing.T) {
	healthy := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !healthy {
			http.Error(w, "down", 500)
			return
		}
		_, _ = w.Write([]byte(`{"version":1,"mcp":[{"id":"remote","name":"Remote","url":"https://r","transport":"sse","auth":"none"}]}`))
	}))
	defer srv.Close()
	now := time.Unix(0, 0)
	c := NewClient(Config{URL: srv.URL, HTTP: srv.Client(), TTL: time.Minute, Now: func() time.Time { return now }})

	if got := c.Index(context.Background()); len(got.MCP) != 1 || got.MCP[0].ID != "remote" {
		t.Fatalf("first fetch = %+v", got.MCP)
	}
	healthy = false
	now = now.Add(2 * time.Minute)
	if got := c.Index(context.Background()); len(got.MCP) != 1 || got.MCP[0].ID != "remote" {
		t.Fatalf("after a failed refresh = %+v, want the last good copy", got.MCP)
	}
}

func TestOfflineClientServesTheEmbeddedIndex(t *testing.T) {
	c := NewClient(Config{Offline: true})
	if got := c.Index(context.Background()); !strings.Contains(got.MCP[0].URL, "https://") {
		t.Fatalf("offline index = %+v", got.MCP[0])
	}
}
