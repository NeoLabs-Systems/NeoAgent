package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// fakeNeoRouter answers the mailbox list for the key "app-key": one mailbox
// the key may send from and one it may only read.
func fakeNeoRouter(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/mail/mailboxes" {
			http.NotFound(w, r)
			return
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer app-key" && auth != "Bearer mail-off-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"Invalid key"}}`))
			return
		}
		if r.Header.Get("Authorization") == "Bearer mail-off-key" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":"EXTENSION_OFF","message":"Email is turned off for this account.","details":{"extension":"mail"}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"mailboxes":[` +
			`{"id":"mb_send","name":"Team","emailAddress":"team@example.com","displayName":"Team","permissions":["read","send"]},` +
			`{"id":"mb_read","name":"Inbox","emailAddress":"inbox@example.com","displayName":"","permissions":["read"]}]}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (s *stack) connectNeoRouter(baseURL, key string) {
	s.api.neorouter = func(context.Context) (string, string) { return baseURL, key }
}

const goodEmailForm = `"from":"neo@example.com","smtpHost":"","smtpUser":"","replyTo":"","brandName":"","supportUrl":"","publicUrl":"","smtpPort":587,"tokenTtlHours":24,` +
	`"smtpSecure":false,"smtpRequireTls":true,"smtpRejectUnauthorized":true,"requireSignupConfirmation":true,"requireEmailChangeConfirmation":true,` +
	`"notifyUnusualLogin":true,"notifyAccountChanges":true`

func TestEmailWithoutNeoRouter(t *testing.T) {
	s := newStack(t, accountSeed...)
	clearSettingsEnv(t)
	admin := s.login(adminID)

	status, body := admin.do("GET", "/api/admin/config/email/neorouter-mailboxes", nil)
	if status != 200 || string(body) != `{"connected":false,"mailboxes":[]}` {
		t.Errorf("mailboxes: %d %s", status, body)
	}
	status, body = admin.do("GET", "/api/admin/config/email", nil)
	if status != 200 || strings.Contains(string(body), "neorouter") {
		t.Errorf("email view: %d %s", status, body)
	}
	status, body = admin.do("PUT", "/api/admin/config/email", json.RawMessage(`{`+goodEmailForm+`,"neorouterMailbox":"mb_send"}`))
	if status != 400 || !strings.Contains(string(body), "NEOROUTER_NOT_CONNECTED") {
		t.Errorf("mailbox without NeoRouter: %d %s", status, body)
	}
}

func TestEmailFromNeoRouterMailbox(t *testing.T) {
	s := newStack(t, accountSeed...)
	clearSettingsEnv(t)
	router := fakeNeoRouter(t)
	s.connectNeoRouter(router.URL+"/v1", "app-key")
	admin := s.login(adminID)

	status, body := admin.do("GET", "/api/admin/config/email/neorouter-mailboxes", nil)
	want := `{"connected":true,"mailboxes":[{"id":"mb_send","name":"Team","emailAddress":"team@example.com","displayName":"Team"}]}`
	if status != 200 || string(body) != want {
		t.Errorf("mailboxes: %d %s", status, body)
	}
	if strings.Contains(string(body), "app-key") {
		t.Error("the mailbox list shows the NeoRouter key")
	}

	status, body = admin.do("GET", "/api/admin/config/email", nil)
	if status != 200 || !strings.Contains(string(body), `"configured":false`) || !strings.HasSuffix(string(body), `"neorouterConnected":true}`) {
		t.Errorf("email view: %d %s", status, body)
	}

	status, body = admin.do("PUT", "/api/admin/config/email", json.RawMessage(`{`+goodEmailForm+`,"neorouterMailbox":"mb_read"}`))
	if status != 400 || !strings.Contains(string(body), "MAILBOX_NOT_ALLOWED") {
		t.Errorf("read-only mailbox: %d %s", status, body)
	}
	if os.Getenv(envEmailMailbox) != "" {
		t.Error("a refused mailbox was stored")
	}

	status, body = admin.do("PUT", "/api/admin/config/email", json.RawMessage(`{`+goodEmailForm+`,"neorouterMailbox":"mb_send"}`))
	if status != 200 || !strings.HasPrefix(string(body), `{"ok":true,"configured":true,"missing":[],`) ||
		!strings.Contains(string(body), `"neorouterMailbox":"mb_send"`) || !strings.Contains(string(body), `"neorouterConnected":true`) {
		t.Errorf("choose mailbox: %d %s", status, body)
	}
	file, _ := os.ReadFile(s.envFile)
	if !strings.Contains(string(file), `NEOAGENT_EMAIL_NEOROUTER_MAILBOX="mb_send"`+"\n") {
		t.Errorf(".env lacks the mailbox:\n%s", file)
	}

	// The saved mailbox is kept while NeoRouter cannot be reached, so the
	// other settings can still be changed.
	s.connectNeoRouter(router.URL+"/v1", "revoked-key")
	status, body = admin.do("PUT", "/api/admin/config/email", json.RawMessage(`{`+goodEmailForm+`,"neorouterMailbox":"mb_send"}`))
	if status != 200 {
		t.Errorf("keep mailbox: %d %s", status, body)
	}
	status, body = admin.do("GET", "/api/admin/config/email/neorouter-mailboxes", nil)
	if status != 502 || !strings.Contains(string(body), "NeoRouter mailboxes could not be loaded.") {
		t.Errorf("unreachable list: %d %s", status, body)
	}

	// With NeoRouter's email extension off the admin learns what to do, and the
	// saved mailbox is kept for when it is on again.
	s.connectNeoRouter(router.URL+"/v1", "mail-off-key")
	status, body = admin.do("GET", "/api/admin/config/email/neorouter-mailboxes", nil)
	if status != 409 || !strings.Contains(string(body), codeMailOff) || !strings.Contains(string(body), "Extensions") {
		t.Errorf("email off: %d %s", status, body)
	}
	status, body = admin.do("PUT", "/api/admin/config/email", json.RawMessage(`{`+goodEmailForm+`,"neorouterMailbox":"mb_send"}`))
	if status != 200 {
		t.Errorf("keep mailbox while email is off: %d %s", status, body)
	}

	// Back to SMTP: the mailbox is cleared and SMTP's missing fields show.
	status, body = admin.do("PUT", "/api/admin/config/email", json.RawMessage(`{`+goodEmailForm+`,"neorouterMailbox":""}`))
	if status != 200 || !strings.Contains(string(body), `"missing":["SMTP host"]`) || strings.Contains(string(body), `"neorouterMailbox"`) {
		t.Errorf("back to SMTP: %d %s", status, body)
	}
}
