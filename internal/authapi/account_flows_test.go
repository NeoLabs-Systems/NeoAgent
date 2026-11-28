package authapi_test

import (
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/totp"
)

// enableTwoFactor turns 2FA on for the signed-in client and returns its
// recovery codes.
func enableTwoFactor(t *testing.T, c *client) []any {
	t.Helper()
	setup := c.mustOK("POST", "/api/account/2fa/setup", map[string]any{"currentPassword": goodPassword})
	code, _ := totp.Code(setup["manualKey"].(string), time.Now())
	return c.mustOK("POST", "/api/account/2fa/enable", map[string]any{"code": code})["recoveryCodes"].([]any)
}

func TestEmailChangeNeedsTheTwoFactorCode(t *testing.T) {
	mail := &fakeMailer{}
	s := newStack(t, copyEnv(map[string]string{"NEOAGENT_EMAIL_REQUIRE_SIGNUP_CONFIRMATION": "false"}), withMailer(mail))
	c := s.client(t)
	register(t, c, "neo")
	recovery := enableTwoFactor(t, c)

	if status, out, _ := c.do("PUT", "/api/account/email", map[string]any{"email": "new@example.com", "currentPassword": goodPassword}); status != 401 || out["code"] != "TWO_FACTOR_REQUIRED" {
		t.Fatalf("without a code: %d %v", status, out)
	}
	if status, out, _ := c.do("PUT", "/api/account/email", map[string]any{"email": "new@example.com", "currentPassword": goodPassword, "code": "000000"}); status != 401 || out["code"] != "INVALID_CODE" {
		t.Fatalf("wrong code: %d %v", status, out)
	}
	out := c.mustOK("PUT", "/api/account/email", map[string]any{"email": "new@example.com", "currentPassword": goodPassword, "code": recovery[0]})
	if out["pendingEmail"] != "new@example.com" {
		t.Fatalf("%v", out)
	}
}

func TestAnonymousConfirmationResend(t *testing.T) {
	mail := &fakeMailer{}
	s := newStack(t, copyEnv(nil), withMailer(mail))
	c := s.client(t)
	if status, _, _ := c.do("POST", "/api/auth/register", map[string]any{"username": "neo", "email": "neo@example.com", "password": goodPassword}); status != 202 {
		t.Fatal(status)
	}
	first := len(mail.all())

	anon := s.client(t)
	_, unknown, _ := anon.do("POST", "/api/auth/email/resend", map[string]any{"account": "nobody"})
	known := anon.mustOK("POST", "/api/auth/email/resend", map[string]any{"account": "neo"})
	if unknown["success"] != true || unknown["message"] != known["message"] {
		t.Fatalf("answers must not tell accounts apart: %v %v", unknown, known)
	}
	sent := mail.waitFor(t, func(all []sentMail) bool { return len(all) > first })
	if m := sent[len(sent)-1]; m.to != "neo@example.com" || m.msg.Subject != "Confirm your NeoAgent email" {
		t.Fatalf("%+v", m)
	}
}

func TestForgotPasswordSkipsUnconfirmedAddresses(t *testing.T) {
	mail := &fakeMailer{}
	s := newStack(t, copyEnv(nil), withMailer(mail))
	c := s.client(t)
	if status, _, _ := c.do("POST", "/api/auth/register", map[string]any{"username": "neo", "email": "neo@example.com", "password": goodPassword}); status != 202 {
		t.Fatal(status)
	}
	sent := len(mail.all())
	s.client(t).mustOK("POST", "/api/auth/password/forgot", map[string]any{"account": "neo"})
	s.auth.Recovery.Wait()
	if len(mail.all()) != sent {
		t.Fatalf("an unconfirmed address must not get a reset link: %+v", mail.all())
	}
}

func TestSignOutEverywhereKeepsTheCaller(t *testing.T) {
	s := newStack(t, nil)
	a, b, other := s.client(t), s.client(t), s.client(t)
	register(t, a, "neo")
	b.mustOK("POST", "/api/auth/login", map[string]any{"username": "neo", "password": goodPassword})
	register(t, other, "trin")

	// Another account's session ids are not this account's to end.
	theirs := other.mustOK("GET", "/api/account/sessions", nil)["sessions"].([]any)[0].(map[string]any)["id"].(float64)
	if status, _, _ := a.do("DELETE", "/api/account/sessions/"+itoa(theirs), nil); status != 404 {
		t.Fatalf("revoking another account's session: %d", status)
	}

	out := a.mustOK("POST", "/api/account/sessions/revoke-all", nil)
	list := out["sessions"].([]any)
	if out["success"] != true || len(list) != 1 || list[0].(map[string]any)["current"] != true {
		t.Fatalf("%v", out)
	}
	a.mustOK("GET", "/api/auth/me", nil)
	if status, _, _ := b.do("GET", "/api/auth/me", nil); status != 401 {
		t.Fatal("the other device must be signed out")
	}
	other.mustOK("GET", "/api/auth/me", nil)
	if status, out, _ := s.client(t).do("POST", "/api/account/sessions/revoke-all", nil); status != 401 || !strings.Contains(out["error"].(string), "Unauthorized") {
		t.Fatalf("anonymous: %d %v", status, out)
	}
}

func TestAnAuthenticatorCodeWorksOnce(t *testing.T) {
	mail := &fakeMailer{}
	s := newStack(t, copyEnv(map[string]string{"NEOAGENT_EMAIL_REQUIRE_SIGNUP_CONFIRMATION": "false"}), withMailer(mail))
	c := s.client(t)
	register(t, c, "neo")
	setup := c.mustOK("POST", "/api/account/2fa/setup", map[string]any{"currentPassword": goodPassword})
	secret := setup["manualKey"].(string)
	now := time.Now()
	enrol, _ := totp.Code(secret, now)
	c.mustOK("POST", "/api/account/2fa/enable", map[string]any{"code": enrol})

	// The enrolment code is spent; so is the step before it.
	signIn := func(code string) int {
		c.mustOK("POST", "/api/auth/logout", nil)
		c.mustOK("POST", "/api/auth/login", map[string]any{"username": "neo", "password": goodPassword})
		status, _, _ := c.do("POST", "/api/auth/login/2fa", map[string]any{"code": code})
		return status
	}
	earlier, _ := totp.Code(secret, now.Add(-30*time.Second))
	for _, code := range []string{enrol, earlier} {
		if status := signIn(code); status != 401 {
			t.Fatalf("an already used step signed in: %d", status)
		}
	}
	next, _ := totp.Code(secret, now.Add(30*time.Second))
	if status := signIn(next); status != 200 {
		t.Fatalf("a fresh code: %d", status)
	}

	// Re-authentication spends codes the same way.
	if status, out, _ := c.do("PUT", "/api/account/email", map[string]any{"email": "new@example.com", "currentPassword": goodPassword, "code": next}); status != 401 || out["code"] != "INVALID_CODE" {
		t.Fatalf("a code used to sign in confirmed a change: %d %v", status, out)
	}
}
