package authapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/accounts"
	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
)

// mailBrand names the product on the pages account emails link to.
const mailBrand = "NeoAgent"

const (
	resetPath   = "/api/auth/password/reset"
	confirmPath = "/api/auth/email/confirm"
)

// initAccount builds the shared account flows on NeoAgent's tables: emailed
// links (reset, sign-up confirmation, email change), re-authentication and
// the session list.
func (a *API) initAccount() {
	a.Recovery = &account.Recovery{
		DB:                        a.Users.DB.W,
		Directory:                 a.Users,
		PublicURL:                 a.Cfg.Mail.PublicURL,
		ResetPath:                 resetPath,
		ConfirmPath:               confirmPath,
		TTL:                       time.Duration(a.Cfg.Mail.TokenTTLHours * float64(time.Hour)),
		RequireChangeConfirmation: a.Cfg.Mail.RequireChangeConfirmation,
		Messages:                  a.messages(),
		CanReset:                  func(acc account.Account) bool { return acc.EmailVerified },
		SetPassword:               accounts.SetPasswordTx,
		SetEmail:                  accounts.SetEmailTx,
		Sessions:                  a.Records,
		Changed:                   a.accountChanged,
		Attempts:                  a.ResetLimiter,
		Log:                       a.Log,
	}
	if a.Cfg.Mail.Enabled && a.Mail != nil {
		a.Recovery.Mailer = a.Mail
	}
	a.Account = &account.Handlers{
		Directory:      a.Users,
		Identify:       Identify,
		CurrentSession: CurrentSession,
		WriteError:     WriteAccountError,
		Log:            a.Log,
		Reauth:         &account.Reauth{Lockout: a.Lockout, Verifier: a.TwoFactor},
		Recovery:       a.Recovery,
		Pages: account.AuthPages{
			Brand: mailBrand, ResetPath: resetPath, ConfirmPath: confirmPath,
			ConfirmedMessage: "Your NeoAgent email is confirmed. You can return to the app and sign in.",
			FailedTitle:      "Could not confirm email",
		},
		MinLatency: forgotMinimumLatency,
		AnonymousMessage: func(_ *http.Request, kind string) string {
			if kind == account.TokenPasswordReset {
				return "If that account has a confirmed email, NeoAgent will send a password reset link."
			}
			return "If that account is waiting for email confirmation, NeoAgent will send a new link."
		},
		Sessions: a.Records,
	}
}

const forgotMinimumLatency = 350 * time.Millisecond

// Identify is the signed-in account of a request's cookie session.
func Identify(r *http.Request) (userid.ID, bool) {
	id, ok := sessionx.FromContext(r.Context()).Int64("userId")
	if !ok {
		return "", false
	}
	return userid.FromInt(id), true
}

// CurrentSession is the id of the request's cookie session.
func CurrentSession(r *http.Request) string {
	if sess := sessionx.FromContext(r.Context()); sess != nil {
		return sess.ID()
	}
	return ""
}

// WriteAccountError answers the account flows' refusals in NeoAgent's
// {"error","code"} envelope.
func WriteAccountError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, account.ErrAdminSelfDelete) {
		err = &account.Error{Status: http.StatusForbidden, Code: account.ErrAdminSelfDelete.Code,
			Message: "Admin accounts can’t delete themselves. Ask the operator to run `neoagent admin revoke <username>` first."}
	}
	account.WriteError(w, r, err)
}

// accountChanged sends the notices for a committed reset or email change.
func (a *API) accountChanged(_ context.Context, ev account.Event) {
	switch ev.Kind {
	case account.PasswordReset:
		a.async("password changed notice", func(ctx context.Context) error {
			return a.sendPasswordChangedNotice(ctx, ev.Account.Username, ev.Email)
		})
	case account.EmailChanged:
		a.async("email changed notice", func(ctx context.Context) error {
			return a.sendEmailChangedNotice(ctx, ev.Account.Username, ev.Account.Email, ev.Email)
		})
	}
}

// accountEmailDone answers an email change or resend with the account page
// payload, plus the address waiting for confirmation.
func (a *API) accountEmailDone(w http.ResponseWriter, r *http.Request, _ account.Account, pending string) {
	if pending == "" {
		a.accountPayload(w, r)
		return
	}
	a.accountPayloadWith(w, r, map[string]any{"emailChangePending": true, "pendingEmail": pending})
}

// recordingSession refreshes the record of the request's session before the
// session list is read, so the device asking always appears in it.
func (a *API) recordingSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := a.Records.Record(r.Context(), a.session(r).ID(), r, a.sessionUserID(r), timeNowPlus(a, r), false); err != nil {
			a.Log.Warn("recording session failed", "error", err)
		}
		next(w, r)
	}
}
