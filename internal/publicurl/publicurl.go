// Package publicurl is the address clients reach this server on.
package publicurl

import (
	"net/http"
	"strings"
)

// For is PUBLIC_URL when it is set, else the origin r came in on; behind a
// trusted proxy its X-Forwarded-Proto says whether that was https.
func For(r *http.Request, publicURL string, trustProxy bool) string {
	if publicURL != "" {
		return strings.TrimRight(publicURL, "/")
	}
	proto := "http"
	if r.TLS != nil || (trustProxy && strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")) {
		proto = "https"
	}
	return proto + "://" + r.Host
}
