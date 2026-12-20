package runtime

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// The backend makes a client for every request to a computer.
func TestGuestClientsShareTheirConnections(t *testing.T) {
	var opened atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			opened.Add(1)
		}
	}
	srv.Start()
	defer srv.Close()
	for range 10 {
		if _, err := NewGuestClient(srv.URL, "t", nil).Request(context.Background(), http.MethodGet, "/health", nil, RequestOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	// A connection may still be on its way back to the pool when the next
	// request starts, so allow a few.
	if n := opened.Load(); n > 4 {
		t.Fatalf("10 requests opened %d connections that stay open", n)
	}
}
