package authapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/accounts"
	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/passhash"
	"github.com/NeoLabs-Systems/neolabs-go/pwpolicy"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
)

type agentRevoker struct{ records *accounts.SessionRecords }

func (r agentRevoker) DestroyForUser(ctx context.Context, userID string) error {
	if r.records == nil {
		return nil
	}
	return r.records.RevokeAll(ctx, userid.ID(userID), "")
}

type agentDir struct{ users *accounts.Repo }

func (d agentDir) toAccount(u *accounts.User, err error) (account.Account, error) {
	if err != nil {
		return account.Account{}, err
	}
	if u == nil {
		return account.Account{}, account.ErrNotFound
	}
	return account.Account{
		ID:            userid.FromInt(u.ID),
		Username:      u.Username,
		Email:         u.Email.String,
		EmailVerified: u.EmailVerifiedAt.Valid,
		Admin:         u.IsAdmin,
	}, nil
}

func (d agentDir) Account(ctx context.Context, id userid.ID) (account.Account, error) {
	n, err := id.Int64()
	if err != nil {
		return account.Account{}, account.ErrNotFound
	}
	return d.toAccount(d.users.ByID(ctx, n))
}

func (d agentDir) Lookup(ctx context.Context, login string) (account.Account, error) {
	return d.toAccount(d.users.ForSignIn(ctx, login))
}

func (a *API) adminProvisioner() *account.AdminProvisioner {
	return &account.AdminProvisioner{
		DB:            a.Users.DB.W,
		Directory:     agentDir{a.Users},
		Revoker:       agentRevoker{a.Records},
		RequireEmail:  false,
		LoginLinkPath: "/app/",
		HashPassword: func(password string) (string, error) {
			return passhash.Hash(password, accounts.PasswordCost)
		},
		ValidatePassword: func(password string, in account.CreateUserInput) error {
			st := pwpolicy.Evaluate(password, pwpolicy.Context{Username: in.Username, Email: in.Email, AppName: "neoagent"})
			if !st.IsAcceptable {
				return &account.Error{Status: http.StatusBadRequest, Code: "WEAK_PASSWORD", Message: pwpolicy.Error(st)}
			}
			return nil
		},
		InsertUser: func(ctx context.Context, in account.CreateUserInput, hash string, mustChange bool) (account.Account, any, error) {
			tx, err := a.Users.DB.W.BeginTx(ctx, nil)
			if err != nil {
				return account.Account{}, nil, fmt.Errorf("authapi: begin admin create: %w", err)
			}
			defer tx.Rollback()
			var exists int
			if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE LOWER(username) = LOWER(?)`, in.Username).Scan(&exists); err == nil {
				return account.Account{}, nil, account.ErrUsernameTaken
			} else if err != sql.ErrNoRows {
				return account.Account{}, nil, err
			}
			if in.Email != "" {
				if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE LOWER(email) = LOWER(?)`, in.Email).Scan(&exists); err == nil {
					return account.Account{}, nil, account.ErrEmailTaken
				} else if err != sql.ErrNoRows {
					return account.Account{}, nil, err
				}
			}
			isAdminInt := 0
			if in.Admin {
				isAdminInt = 1
			}
			mustFlag := 0
			if mustChange {
				mustFlag = 1
			}
			var emailVal any
			if in.Email != "" {
				emailVal = in.Email
			}
			res, err := tx.ExecContext(ctx,
				`INSERT INTO users (username, display_name, email, password, password_login_enabled, is_admin, must_change_password)
				 VALUES (?, ?, ?, ?, 1, ?, ?)`,
				in.Username, in.DisplayName, emailVal, hash, isAdminInt, mustFlag)
			if err != nil {
				return account.Account{}, nil, fmt.Errorf("authapi: insert user: %w", err)
			}
			id, err := res.LastInsertId()
			if err != nil {
				return account.Account{}, nil, err
			}
			if err := tx.Commit(); err != nil {
				return account.Account{}, nil, err
			}
			acc := account.Account{ID: userid.FromInt(id), Username: in.Username, Email: in.Email, Admin: in.Admin}
			return acc, map[string]any{
				"id":                 id,
				"username":           in.Username,
				"displayName":        in.DisplayName,
				"email":              in.Email,
				"isAdmin":            in.Admin,
				"mustChangePassword": mustChange,
			}, nil
		},
		SetPassword: func(ctx context.Context, id userid.ID, hash string, mustChange bool) error {
			n, err := id.Int64()
			if err != nil {
				return account.ErrNotFound
			}
			mustFlag := 0
			if mustChange {
				mustFlag = 1
			}
			res, err := a.Users.DB.W.ExecContext(ctx,
				`UPDATE users SET password = ?, password_login_enabled = 1, must_change_password = ? WHERE id = ?`,
				hash, mustFlag, n)
			if err != nil {
				return err
			}
			changed, err := res.RowsAffected()
			if err != nil {
				return err
			}
			if changed == 0 {
				return account.ErrNotFound
			}
			return nil
		},
		OnAudit: func(_ context.Context, ev account.AdminEvent) {
			if a.Log != nil {
				a.Log.Info("admin account lifecycle event", "action", ev.Action, "admin", ev.ActorID, "subject", ev.SubjectID)
			}
		},
		Log: a.Log,
	}
}

func (a *API) adminProvisionHandlers() *account.AdminHandlers {
	return &account.AdminHandlers{
		Provisioner: a.adminProvisioner(),
		Identify: func(r *http.Request) (userid.ID, bool) {
			sess := sessionx.FromContext(r.Context())
			if sess == nil {
				return "", false
			}
			id, ok := sess.Int64("userId")
			if !ok {
				return "", false
			}
			return userid.FromInt(id), true
		},
		Origin: func(r *http.Request) string {
			scheme := "http"
			if r.TLS != nil || (a.Cfg.TrustProxy && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")) {
				scheme = "https"
			}
			return scheme + "://" + r.Host
		},
		Log: a.Log,
	}
}

// AdminCreateUser serves POST /api/admin/users.
func (a *API) AdminCreateUser() http.Handler { return a.adminProvisionHandlers().CreateUser() }

// AdminResetPassword serves POST /api/admin/users/{id}/password.
func (a *API) AdminResetPassword() http.Handler { return a.adminProvisionHandlers().ResetPassword() }

// AdminCreateLoginLink serves POST /api/admin/users/{id}/login-link.
func (a *API) AdminCreateLoginLink() http.Handler {
	return a.adminProvisionHandlers().CreateLoginLink()
}

// redeemLoginLink serves POST /api/auth/login-link, respecting 2FA when enabled.
func (a *API) redeemLoginLink(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		httpx.ErrorCode(w, http.StatusBadRequest, "Invalid request", "INVALID_REQUEST")
		return
	}
	acc, err := a.adminProvisioner().RedeemLoginLink(r.Context(), body.Token)
	if err != nil {
		account.WriteError(w, r, err)
		return
	}
	id, err := strconv.ParseInt(string(acc.ID), 10, 64)
	if err != nil {
		account.WriteError(w, r, account.ErrLoginLinkInvalid)
		return
	}
	user, err := a.Users.ByID(r.Context(), id)
	if err != nil || user == nil {
		account.WriteError(w, r, account.ErrLoginLinkInvalid)
		return
	}
	status, err := a.TwoFactor.Status(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Login failed")
		return
	}
	if status.Enabled {
		a.startTwoFactorChallenge(w, r, user)
		return
	}
	a.touchLastLogin(r, user.ID)
	a.establish(w, r, user, 0)
}
