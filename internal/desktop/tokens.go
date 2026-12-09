package desktop

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

const (
	// tokenPrefix marks companion device tokens in logs and config files.
	tokenPrefix = "nac_"
	// tokenLifetime is renewed on every connection, so a device in use never
	// runs out; removing the device in the app is what ends it.
	tokenLifetime = 365 * 24 * time.Hour
	tokenKind     = "companion"
)

// Tokens are the credentials of command-line companions on other machines.
// A token is a bearer session in the shared session store, scoped to the
// companion socket and to one device: it signs nothing else in. Signing out
// everywhere ends it with the account's other sessions.
type Tokens struct {
	Store *sessionx.Store
}

// TokenClaims is what a token proves.
type TokenClaims struct {
	sid      string
	UserID   int64
	DeviceID string
}

// Issue mints the token for the account's device.
func (t *Tokens) Issue(ctx context.Context, userID int64, deviceID string) (string, error) {
	token, _, err := t.Store.IssueBearer(ctx, tokenPrefix, t.data(userID, deviceID), tokenLifetime)
	return token, err
}

func (t *Tokens) data(userID int64, deviceID string) map[string]any {
	return map[string]any{"userId": userID, "kind": tokenKind, "deviceId": deviceID}
}

// Resolve reads a token; false means unknown, expired, revoked or not a
// companion token.
func (t *Tokens) Resolve(ctx context.Context, token string) (TokenClaims, bool) {
	if t == nil || t.Store == nil || !strings.HasPrefix(token, tokenPrefix) {
		return TokenClaims{}, false
	}
	sid, data, err := t.Store.Bearer(ctx, token)
	if err != nil || data == nil || data["kind"] != tokenKind {
		return TokenClaims{}, false
	}
	userID := int64Of(data["userId"])
	deviceID, _ := data["deviceId"].(string)
	if userID <= 0 || deviceID == "" {
		return TokenClaims{}, false
	}
	return TokenClaims{sid: sid, UserID: userID, DeviceID: deviceID}, true
}

// Renew restarts the token's lifetime.
func (t *Tokens) Renew(ctx context.Context, c TokenClaims) error {
	return t.Store.Set(ctx, c.sid, t.data(c.UserID, c.DeviceID), tokenLifetime)
}

// Revoke ends every token of the account's device.
func (t *Tokens) Revoke(ctx context.Context, userID int64, deviceID string) error {
	if t == nil || t.Store == nil {
		return nil
	}
	rows, err := t.Store.ForUser(ctx, strconv.FormatInt(userID, 10))
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.Data["kind"] == tokenKind && row.Data["deviceId"] == deviceID {
			if err := t.Store.Destroy(ctx, row.SID); err != nil {
				return err
			}
		}
	}
	return nil
}

// BearerToken is the request's "Authorization: Bearer" token, or "".
func BearerToken(r *http.Request) string {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

func int64Of(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case float64:
		return int64(n)
	case int:
		return int64(n)
	case json.Number:
		id, _ := n.Int64()
		return id
	case string:
		id, _ := strconv.ParseInt(n, 10, 64)
		return id
	}
	return 0
}
