package authapi_test

import (
	"net/http"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/landing"
)

// TestLandingSendsSignedInVisitorsToTheApp: / redirects only while the
// session belongs to an account, and /?home=1 keeps the landing page.
func TestLandingSendsSignedInVisitorsToTheApp(t *testing.T) {
	s := newStack(t, nil)
	c := s.client(t)
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	root := func(path string) (int, string) {
		t.Helper()
		status, _, header := c.do("GET", path, nil)
		return status, header.Get("Location")
	}
	if status, location := root("/"); status == http.StatusFound {
		t.Fatalf("signed out: redirected to %q", location)
	}

	register(t, c, "neo")
	if status, location := root("/"); status != http.StatusFound || location != landing.AppURL {
		t.Fatalf("signed in: %d %q", status, location)
	}
	if status, location := root("/?home=1"); status == http.StatusFound {
		t.Fatalf("the way back redirected to %q", location)
	}
	// The way back is remembered for a while.
	if status, _ := root("/"); status == http.StatusFound {
		t.Fatal("redirected again right after the way back")
	}

	other := s.client(t)
	other.http.CheckRedirect = c.http.CheckRedirect
	other.mustOK("POST", "/api/auth/login", map[string]any{"username": "neo", "password": goodPassword})
	if status, _, header := other.do("GET", "/", nil); status != http.StatusFound {
		t.Fatalf("second browser: %d %v", status, header)
	}
	if status, _, _ := other.do("POST", "/api/auth/logout", nil); status != http.StatusOK {
		t.Fatalf("logout: %d", status)
	}
	if status, _, header := other.do("GET", "/", nil); status == http.StatusFound {
		t.Fatalf("signed out: redirected to %q", header.Get("Location"))
	}
}
