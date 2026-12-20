package registry

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type registryTransportFunc func(*http.Request) (*http.Response, error)

func (f registryTransportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestCancelledRegistryRefreshDoesNotStartCacheTTL(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	attempts := 0
	client := NewClient(Config{
		URL: "https://registry.example/index.json",
		HTTP: &http.Client{Transport: registryTransportFunc(func(r *http.Request) (*http.Response, error) {
			attempts++
			if attempts == 1 {
				cancel()
				return nil, r.Context().Err()
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"version":1,"mcp":[{"id":"remote","name":"Remote","url":"https://remote.example","transport":"sse","auth":"none"}]}`,
			))}, nil
		})},
	})
	if got := client.Index(ctx); len(got.MCP) == 0 {
		t.Fatal("cancelled refresh discarded the embedded fallback")
	}
	got := client.Index(context.Background())
	if attempts != 2 || len(got.MCP) != 1 || got.MCP[0].ID != "remote" {
		t.Fatalf("next visit used the stale fallback after cancellation (attempts=%d)", attempts)
	}
}

func TestRegistryServiceErrorStillUsesCacheTTL(t *testing.T) {
	now := time.Unix(100, 0)
	attempts := 0
	client := NewClient(Config{
		URL: "https://registry.example/index.json",
		TTL: time.Minute,
		Now: func() time.Time { return now },
		HTTP: &http.Client{Transport: registryTransportFunc(func(*http.Request) (*http.Response, error) {
			attempts++
			return &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Status:     "503 Unavailable",
				Body:       io.NopCloser(strings.NewReader("unavailable")),
			}, nil
		})},
	})
	ctx := context.Background()
	if got := client.Index(ctx); len(got.MCP) == 0 {
		t.Fatal("upstream error discarded the embedded fallback")
	}
	client.Index(ctx)
	if attempts != 1 {
		t.Fatalf("upstream error was not held for the cache TTL (attempts=%d)", attempts)
	}
	now = now.Add(time.Minute)
	client.Index(ctx)
	if attempts != 2 {
		t.Fatalf("expired upstream error did not allow refresh (attempts=%d)", attempts)
	}
}
