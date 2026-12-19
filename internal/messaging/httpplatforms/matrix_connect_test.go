package httpplatforms

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

func TestMatrixConnectChecksAccount(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    int
		body      string
		wantUser  string
		needsUser bool
	}{
		{name: "unrecognised account", status: http.StatusUnauthorized, body: `{"errcode":"M_UNKNOWN_TOKEN","error":"Unrecognised access token"}`, needsUser: true},
		{name: "proxy returned a page", status: http.StatusOK, body: "<html>Welcome</html>", needsUser: true},
		{name: "temporary rate limit", status: http.StatusTooManyRequests, body: `{"errcode":"M_LIMIT_EXCEEDED","error":"Try later"}`},
		{name: "account verified", status: http.StatusOK, body: `{"user_id":"@current:example.test"}`, wantUser: "@current:example.test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/_matrix/client/v3/account/whoami" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			p, rec := build(t, "matrix", map[string]any{"homeserver": srv.URL, "accessToken": "fixture", "userId": "@old:example.test", "pollEnabled": false})
			err := p.Connect(context.Background())
			if tc.wantUser == "" {
				if err == nil || p.Status() == messaging.StatusConnected || rec.conn != 0 {
					t.Fatalf("failed identity check was advertised as connected: status=%s, events=%d, err=%v", p.Status(), rec.conn, err)
				}
				var config *messaging.ConfigurationRequiredError
				if errors.As(err, &config) != tc.needsUser {
					t.Errorf("needs user intervention: error=%v, want %v", err, tc.needsUser)
				}
			} else if err != nil || p.Status() != messaging.StatusConnected || rec.conn != 1 || p.AuthInfo()["username"] != tc.wantUser {
				t.Fatalf("account not verified: status=%s, events=%d, info=%v, err=%v", p.Status(), rec.conn, p.AuthInfo(), err)
			}
		})
	}
}
