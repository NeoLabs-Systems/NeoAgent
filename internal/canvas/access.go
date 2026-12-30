package canvas

import (
	"crypto/rand"
	"net/http"
	"sync"
	"time"
)

const (
	ticketFor     = 2 * time.Minute
	accessFor     = 12 * time.Hour
	accessCookie  = "canvas_access"
	maxOpenGrants = 10_000
)

// access lets a browser that is not signed in, such as the web view of an app,
// show one canvas: the app asks for a ticket, the page trades it once for a
// cookie, and the cookie opens this canvas and nothing else.
type access struct {
	mu     sync.Mutex
	grants map[string]grant
}

type grant struct {
	userID   int64
	canvasID string
	ticket   bool
	until    time.Time
}

func (a *access) issue(userID int64, canvasID string, ticket bool) string {
	token, lasts := rand.Text(), accessFor
	if ticket {
		lasts = ticketFor
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants == nil || len(a.grants) >= maxOpenGrants {
		a.grants = map[string]grant{}
	}
	for t, g := range a.grants {
		if time.Now().After(g.until) {
			delete(a.grants, t)
		}
	}
	a.grants[token] = grant{userID: userID, canvasID: canvasID, ticket: ticket, until: time.Now().Add(lasts)}
	return token
}

// redeem trades a ticket for a cookie; a ticket works once.
func (a *access) redeem(w http.ResponseWriter, token, canvasID string, secure bool) bool {
	a.mu.Lock()
	g, ok := a.grants[token]
	if ok && g.ticket {
		delete(a.grants, token)
	}
	a.mu.Unlock()
	if !ok || !g.ticket || g.canvasID != canvasID || time.Now().After(g.until) {
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name: accessCookie, Value: a.issue(g.userID, canvasID, false), Path: pagePath(canvasID),
		MaxAge: int(accessFor.Seconds()), HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
	return true
}

// user says who a request with the cookie acts for.
func (a *access) user(r *http.Request, canvasID string) (int64, bool) {
	cookie, err := r.Cookie(accessCookie)
	if err != nil {
		return 0, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	g, ok := a.grants[cookie.Value]
	if !ok || g.ticket || g.canvasID != canvasID || time.Now().After(g.until) {
		return 0, false
	}
	return g.userID, true
}

func pagePath(canvasID string) string { return "/canvas/" + canvasID + "/" }
