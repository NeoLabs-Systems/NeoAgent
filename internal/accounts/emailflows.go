package accounts

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/passhash"
	"github.com/NeoLabs-Systems/neolabs-go/pwpolicy"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
)

func toAccount(u *User) account.Account {
	return account.Account{
		ID: userid.FromInt(u.ID), Username: u.Username,
		Email: u.Email.String, EmailVerified: u.EmailVerifiedAt.Valid && u.EmailVerifiedAt.String != "",
		Admin: u.IsAdmin,
	}
}

func found(u *User, err error) (account.Account, error) {
	if err != nil {
		return account.Account{}, err
	}
	if u == nil {
		return account.Account{}, account.ErrNotFound
	}
	return toAccount(u), nil
}

// Account implements account.Directory.
func (r *Repo) Account(ctx context.Context, id userid.ID) (account.Account, error) {
	n, err := id.Int64()
	if err != nil {
		return account.Account{}, account.ErrNotFound
	}
	return found(r.ByID(ctx, n))
}

// Lookup implements account.Directory: a username or email, as sign-in reads it.
func (r *Repo) Lookup(ctx context.Context, login string) (account.Account, error) {
	return found(r.ForSignIn(ctx, login))
}

// SetPasswordTx stores a password set with a reset link, inside the
// transaction that spends the link. It is checked against the account's own
// username and email, like at sign-up.
func SetPasswordTx(ctx context.Context, tx *sql.Tx, id userid.ID, password string) error {
	n, err := id.Int64()
	if err != nil {
		return account.ErrResetLink
	}
	var username string
	var email sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT username, email FROM users WHERE id = ?`, n).Scan(&username, &email)
	if errors.Is(err, sql.ErrNoRows) {
		return account.ErrResetLink
	}
	if err != nil {
		return err
	}
	if err := ValidateNewPassword(password, pwpolicy.Context{Username: username, Email: email.String}); err != nil {
		var e *Error
		if errors.As(err, &e) {
			return &account.Error{Status: e.Status, Code: e.Code, Message: e.Message}
		}
		return err
	}
	hash, err := passhash.Hash(password, PasswordCost)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE users SET password = ?, password_login_enabled = 1 WHERE id = ?`, hash, n)
	return err
}

// SetEmailTx stores an account's address. NeoAgent treats an address the
// account owner set as confirmed, with or without a confirmation round trip
// (the server decides whether one is required), as it always has.
func SetEmailTx(ctx context.Context, tx *sql.Tx, id userid.ID, email string, _ bool) error {
	n, err := id.Int64()
	if err != nil {
		return account.ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `UPDATE users SET email = ?, email_verified_at = datetime('now') WHERE id = ?`,
		strings.ToLower(email), n)
	return err
}

// Discard removes an account that never became usable (its confirmation email
// could not be sent) and gives its sign-up key back.
func (r *Repo) Discard(ctx context.Context, userID int64) error {
	tx, err := r.DB.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`UPDATE signup_keys SET used_at = NULL, used_by_user_id = NULL WHERE used_by_user_id = ?`,
		`DELETE FROM user_email_tokens WHERE user_id = ?`,
		`DELETE FROM users WHERE id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, q, userID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
