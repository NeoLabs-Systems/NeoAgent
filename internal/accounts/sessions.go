package accounts

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
)

// SessionRecords keep a human-readable list of where an account is signed in
// (user_sessions), next to the session rows themselves. Only a keyed hash of a
// session id is stored here, never the id.
type SessionRecords struct {
	DB         *dbx.DB
	Store      *sessionx.Store
	Secret     string // session secret, keys the id hash
	TrustProxy bool
}

// Info describes one recorded sign-in.
type Info struct {
	Hash      string
	IsNew     bool
	Unusual   bool
	IPAddress string
	Location  string
	UserAgent string
}

type location struct {
	Label string
	Data  map[string]any
}

// locate classifies an address. Public addresses are not geolocated yet (no
// GeoIP database is bundled), so they read "Unknown".
func locate(ip string) location {
	parsed := net.ParseIP(ip)
	switch {
	case ip == "" || parsed == nil:
		return location{"Unknown", map[string]any{}}
	case parsed.IsLoopback():
		return location{"Local network", map[string]any{"kind": "loopback"}}
	case parsed.IsPrivate() || parsed.IsLinkLocalUnicast():
		return location{"Private network", map[string]any{"kind": "private"}}
	}
	return location{"Unknown", map[string]any{}}
}

func userAgent(r *http.Request) string {
	ua := r.Header.Get("User-Agent")
	if len(ua) > 500 {
		ua = ua[:500]
	}
	return ua
}

const activeWhere = `revoked_at IS NULL AND (expires_at IS NULL OR datetime(expires_at) > datetime('now'))`

func isoMillis(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// Record upserts the record for the current session. A sign-in from a device
// and place unlike any recent one is reported as unusual.
func (s *SessionRecords) Record(ctx context.Context, sid string, r *http.Request, userID int64, expires time.Time, login bool) (*Info, error) {
	ip := httpx.ClientIP(r, s.TrustProxy)
	geo := locate(ip)
	hash := sessionx.HashID(s.Secret, sid)
	ua := userAgent(r)

	var existing int64
	err := s.DB.R.QueryRowContext(ctx, `SELECT id FROM user_sessions WHERE session_hash = ?`, hash).Scan(&existing)
	isNew := err == sql.ErrNoRows
	if err != nil && !isNew {
		return nil, err
	}
	unusual := false
	if login && isNew {
		unusual, err = s.looksUnusual(ctx, userID, hash, ip, geo.Label, ua)
		if err != nil {
			return nil, err
		}
	}
	dataJSON, _ := json.Marshal(geo.Data)
	_, err = s.DB.W.ExecContext(ctx, `
		INSERT INTO user_sessions (user_id, session_hash, ip_address, user_agent, location_label, location_json,
		                           created_at, last_seen_at, expires_at, revoked_at)
		VALUES (?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'), ?, NULL)
		ON CONFLICT(session_hash) DO UPDATE SET
		  user_id = excluded.user_id, ip_address = excluded.ip_address, user_agent = excluded.user_agent,
		  location_label = excluded.location_label, location_json = excluded.location_json,
		  last_seen_at = datetime('now'), expires_at = excluded.expires_at, revoked_at = NULL`,
		userID, hash, nullable(ip), ua, geo.Label, string(dataJSON), isoMillis(expires))
	if err != nil {
		return nil, err
	}
	return &Info{Hash: hash, IsNew: isNew, Unusual: unusual, IPAddress: ip, Location: geo.Label, UserAgent: ua}, nil
}

func (s *SessionRecords) looksUnusual(ctx context.Context, userID int64, hash, ip, label, ua string) (bool, error) {
	rows, err := s.DB.R.QueryContext(ctx, `
		SELECT ip_address, user_agent, location_label FROM user_sessions
		WHERE user_id = ? AND session_hash != ? AND `+activeWhere+`
		ORDER BY datetime(last_seen_at) DESC LIMIT 20`, userID, hash)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	any := false
	for rows.Next() {
		any = true
		var pip, pua, ploc sql.NullString
		if err := rows.Scan(&pip, &pua, &ploc); err != nil {
			return false, err
		}
		sameDevice := pip.String == ip && pua.String == ua
		sameLocation := label != "" && label != "Unknown" && ploc.String == label
		if sameDevice || sameLocation {
			return false, nil
		}
	}
	return any, rows.Err()
}

func (s *SessionRecords) prune(ctx context.Context) {
	// Session metadata must never block the account page.
	_, _ = s.DB.W.ExecContext(ctx, `
		UPDATE user_sessions SET revoked_at = COALESCE(revoked_at, datetime('now'))
		WHERE expires_at IS NOT NULL AND datetime(expires_at) <= datetime('now') AND revoked_at IS NULL`)
}

// numericUser is the user_sessions.user_id of an account id.
func numericUser(user userid.ID) (int64, error) {
	n, err := user.Int64()
	if err != nil {
		return 0, account.ErrNotFound
	}
	return n, nil
}

// List implements account.Sessions: the account's live sessions, newest
// first, with "location" and "locationData" beside the shared fields.
// currentSID is the request's session id.
func (s *SessionRecords) List(ctx context.Context, user userid.ID, currentSID string) ([]account.Session, error) {
	userID, err := numericUser(user)
	if err != nil {
		return nil, err
	}
	s.prune(ctx)
	current := ""
	if currentSID != "" {
		current = sessionx.HashID(s.Secret, currentSID)
	}
	rows, err := s.DB.R.QueryContext(ctx, `
		SELECT id, session_hash, ip_address, user_agent, location_label, location_json, created_at, last_seen_at, expires_at
		FROM user_sessions WHERE user_id = ? AND `+activeWhere+`
		ORDER BY datetime(last_seen_at) DESC, id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []account.Session{}
	for rows.Next() {
		var id int64
		var hash string
		var ip, ua, label, dataJSON, created, seen, expires sql.NullString
		if err := rows.Scan(&id, &hash, &ip, &ua, &label, &dataJSON, &created, &seen, &expires); err != nil {
			return nil, err
		}
		location := label.String
		if location == "" {
			location = "Unknown"
		}
		data := map[string]any{}
		_ = json.Unmarshal([]byte(dataJSON.String), &data)
		if data == nil {
			data = map[string]any{}
		}
		out = append(out, account.Session{
			ID: strconv.FormatInt(id, 10), Current: current != "" && current == hash,
			IPAddress: ip.String, UserAgent: ua.String,
			CreatedAt: created.String, LastSeenAt: seen.String, ExpiresAt: expires.String,
			Extra: map[string]any{"location": location, "locationData": data},
		})
	}
	return out, rows.Err()
}

// Revoke implements account.Sessions: it ends one of the account's other
// sessions, named by its record id.
func (s *SessionRecords) Revoke(ctx context.Context, user userid.ID, id, currentSID string) error {
	userID, err := numericUser(user)
	if err != nil {
		return err
	}
	recordID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || recordID <= 0 {
		return account.ErrSessionNotFound
	}
	var hash string
	err = s.DB.R.QueryRowContext(ctx, `SELECT session_hash FROM user_sessions WHERE id = ? AND user_id = ? AND revoked_at IS NULL`, recordID, userID).Scan(&hash)
	if err == sql.ErrNoRows {
		return account.ErrSessionNotFound
	}
	if err != nil {
		return err
	}
	if currentSID != "" && hash == sessionx.HashID(s.Secret, currentSID) {
		return account.ErrCurrentSession
	}
	sids, err := s.Store.IDsForUser(ctx, strconv.FormatInt(userID, 10))
	if err != nil {
		return err
	}
	for _, sid := range sids {
		if sessionx.HashID(s.Secret, sid) == hash {
			if err := s.Store.Destroy(ctx, sid); err != nil {
				return err
			}
		}
	}
	_, err = s.DB.W.ExecContext(ctx, `UPDATE user_sessions SET revoked_at = datetime('now') WHERE id = ? AND user_id = ?`, recordID, userID)
	return err
}

// RevokeAll implements account.Sessions: it ends every session of the
// account except keepSID ("" ends all), recorded or not.
func (s *SessionRecords) RevokeAll(ctx context.Context, user userid.ID, keepSID string) error {
	userID, err := numericUser(user)
	if err != nil {
		return err
	}
	sids, err := s.Store.IDsForUser(ctx, strconv.FormatInt(userID, 10))
	if err != nil {
		return err
	}
	for _, sid := range sids {
		if sid != keepSID {
			if err := s.Store.Destroy(ctx, sid); err != nil {
				return err
			}
		}
	}
	keep := ""
	if keepSID != "" {
		keep = sessionx.HashID(s.Secret, keepSID)
	}
	_, err = s.DB.W.ExecContext(ctx, `UPDATE user_sessions SET revoked_at = datetime('now')
		WHERE user_id = ? AND revoked_at IS NULL AND session_hash <> ?`, userID, keep)
	return err
}

// DestroyForUser ends every session of the account (account.Revoker).
func (s *SessionRecords) DestroyForUser(ctx context.Context, userID string) error {
	return s.RevokeAll(ctx, userid.ID(userID), "")
}

// Locate describes where an address is: a label and a JSON object of details.
// Public addresses are not geolocated (no GeoIP database is bundled).
func Locate(ip string) (label, dataJSON string) {
	l := locate(ip)
	raw, _ := json.Marshal(l.Data)
	return l.Label, string(raw)
}
