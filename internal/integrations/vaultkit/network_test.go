package vaultkit

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerURLKeepsTheLocalNetworkClosed(t *testing.T) {
	closed, open := &Network{}, &Network{AllowPrivate: true}
	for _, c := range []struct {
		raw          string
		closedOK, ok bool
	}{
		{"https://vault.example.com/", true, true},
		{"http://vault.example.com", false, true},
		{"https://10.0.0.5:8200", false, true},
		{"https://127.0.0.1", false, true},
		{"https://localhost:8200", false, true},
		{"https://[::1]", false, true},
		{"https://169.254.169.254", false, true}, // the dialer still refuses link-local
		{"https://user:pw@vault.example.com", false, false},
		{"https://vault.example.com/?x=1", false, false},
		{"ftp://vault.example.com", false, false},
	} {
		if _, err := closed.ServerURL(c.raw, "Server"); (err == nil) != c.closedOK {
			t.Errorf("closed %s: %v", c.raw, err)
		}
		if _, err := open.ServerURL(c.raw, "Server"); (err == nil) != c.ok {
			t.Errorf("open %s: %v", c.raw, err)
		}
	}
}

func TestClosedNetworkRefusesLocalServersAndRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	_, err := (&Network{}).HTTP().Get(srv.URL)
	if err == nil || !strings.Contains(Unreachable(err, "Server").Error(), AllowPrivateEnv) {
		t.Fatalf("a loopback server was reached: %v", err)
	}
	moved := httptest.NewServer(http.RedirectHandler("https://elsewhere.example/", http.StatusTemporaryRedirect))
	defer moved.Close()
	resp, err := (&Network{AllowPrivate: true}).HTTP().Get(moved.URL)
	if err != nil || resp.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("redirect followed: %v %v", resp, err)
	}
	resp.Body.Close()
}
