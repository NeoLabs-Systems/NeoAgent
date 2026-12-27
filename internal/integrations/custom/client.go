package custom

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/oauthclient"
)

const (
	maxResponse    = 1 << 20
	requestTimeout = 20 * time.Second
	redacted       = "[redacted]"
	// A shorter secret would be blanked out of unrelated text.
	minRedacted = 4
)

// Members of a connection's sealed credentials.
const (
	credFields       = "fields"
	credToken        = "token"
	credRefreshToken = "refreshToken"
	credKept         = "kept"
	credExpiresAt    = "expiresAt" // unix seconds, 0 when unknown
)

// errSignInRefused is wrapped by the error of an account whose details the API
// turned down.
var errSignInRefused = errors.New("sign-in refused")

// refusedError tells the person to reconnect; its wording is what makes the
// Manager mark the connection expired. It unwraps to the API's answer.
type refusedError struct {
	label string
	cause error
}

func (e *refusedError) Error() string {
	return e.label + " did not accept the sign-in details. Reconnect this integration account."
}

func (e *refusedError) Unwrap() []error { return []error{errSignInRefused, e.cause} }

// client makes one account's requests and keeps its token fresh.
type client struct {
	m   *Manifest
	svc *integrations.Services

	fields       map[string]any
	token        string
	refreshToken string
	expiresAt    int64
	kept         map[string]any // what auth.keep names
	// changed is set once a sign-in or refresh produced a new token.
	changed bool
}

func newClient(svc *integrations.Services, m *Manifest, creds oauthclient.Credentials) *client {
	c := &client{m: m, svc: svc, fields: map[string]any{}, kept: map[string]any{}}
	if fields, ok := creds[credFields].(map[string]any); ok {
		c.fields = fields
	}
	if kept, ok := creds[credKept].(map[string]any); ok {
		c.kept = maps.Clone(kept)
	}
	c.token, c.refreshToken = creds.String(credToken), creds.String(credRefreshToken)
	if n, ok := number(creds[credExpiresAt]); ok {
		c.expiresAt = int64(n)
	}
	return c
}

// credentials are what the connection stores.
func (c *client) credentials() oauthclient.Credentials {
	return oauthclient.Credentials{
		credFields: c.fields, credToken: c.token, credRefreshToken: c.refreshToken, credExpiresAt: c.expiresAt,
		credKept: c.kept,
	}
}

func (c *client) values(args map[string]any) values {
	return values{fields: c.fields, secrets: c.m.secrets, kept: c.kept, args: args, token: c.token, refreshToken: c.refreshToken, now: c.svc.Now()}
}

func (c *client) signsIn() bool { return c.m.Auth != nil && c.m.Auth.Login != nil }

// call makes an authenticated request and returns the decoded answer with the
// account's secrets removed. A token the API refuses is replaced once.
func (c *client) call(ctx context.Context, r *Request, args map[string]any) (any, error) {
	for _, f := range c.m.Fields {
		if !f.Optional && c.fields[f.ID] == nil {
			return nil, fmt.Errorf("%s now needs %q. Reconnect this integration account.", c.m.Label, f.Label)
		}
	}
	fresh := false
	if c.signsIn() && (c.token == "" || c.expired() || c.incomplete()) {
		if err := c.renew(ctx); err != nil {
			return nil, err
		}
		fresh = true
	}
	resp, err := c.send(ctx, r, args, true)
	if err == nil && resp.Status == http.StatusUnauthorized && c.signsIn() && !fresh {
		if err := c.renew(ctx); err != nil {
			return nil, err
		}
		resp, err = c.send(ctx, r, args, true)
	}
	if err != nil {
		return nil, err
	}
	if resp.Status < 200 || resp.Status > 299 {
		return nil, c.statusError(resp)
	}
	return c.decode(resp)
}

// ---- the token ---------------------------------------------------------------

// incomplete reports a connection from before the manifest kept a value.
func (c *client) incomplete() bool {
	for id := range c.m.Auth.Keep {
		if c.kept[id] == nil {
			return true
		}
	}
	return false
}

func (c *client) expired() bool {
	return c.expiresAt > 0 && c.svc.Now().Unix() >= c.expiresAt
}

// renew gets a new token: with the refresh request when there is one, else, or
// when the API no longer takes the refresh token, by signing in again.
func (c *client) renew(ctx context.Context) error {
	if c.m.Auth.Refresh != nil && c.token != "" && !c.incomplete() && (c.m.Auth.RefreshToken == "" || c.refreshToken != "") {
		refused, err := c.obtain(ctx, c.m.Auth.Refresh)
		if err == nil || !refused {
			return err
		}
	}
	return c.signIn(ctx)
}

func (c *client) signIn(ctx context.Context) error {
	c.refreshToken, c.kept = "", map[string]any{}
	refused, err := c.obtain(ctx, c.m.Auth.Login)
	if refused {
		return &refusedError{label: c.m.Label, cause: err}
	}
	return err
}

// obtain makes a sign-in or refresh request and keeps the token it returns.
// refused says the API turned the credentials down, rather than being
// unreachable or broken. The answer itself is never shown: it holds tokens.
func (c *client) obtain(ctx context.Context, r *Request) (refused bool, err error) {
	resp, err := c.send(ctx, r, nil, false)
	if err != nil {
		return false, err
	}
	switch {
	case resp.Status == http.StatusBadRequest, resp.Status == http.StatusUnauthorized, resp.Status == http.StatusForbidden,
		resp.Status == http.StatusUnprocessableEntity:
		return true, fmt.Errorf("%s refused the sign-in (HTTP %d).", c.m.Label, resp.Status)
	case resp.Status < 200 || resp.Status > 299:
		return false, c.httpError(resp, fmt.Sprintf("%s could not sign in: it answered HTTP %d.", c.m.Label, resp.Status))
	}
	answer, ok := parseJSON(resp.Body)
	if !ok {
		return false, fmt.Errorf("%s answered the sign-in with something other than JSON.", c.m.Label)
	}
	token := scalar(at(answer, c.m.Auth.Token))
	if token == "" {
		return false, fmt.Errorf("%s answered the sign-in without a token at %q. The answer has: %s.",
			c.m.Label, c.m.Auth.Token, memberPaths(answer, c.m.Auth.Token))
	}
	for id, path := range c.m.Auth.Keep {
		if value := at(answer, path); value != nil && scalar(value) != "" {
			c.kept[id] = value
		} else if c.kept[id] == nil {
			return false, fmt.Errorf("%s answered the sign-in without %q at %q. The answer has: %s.",
				c.m.Label, id, path, memberPaths(answer, path))
		}
	}
	c.token, c.changed = token, true
	if c.m.Auth.RefreshToken != "" {
		if next := scalar(at(answer, c.m.Auth.RefreshToken)); next != "" {
			c.refreshToken = next
		}
	}
	lifetime := c.m.Auth.LifetimeMinutes * 60
	if c.m.Auth.ExpiresIn != "" {
		if n, ok := number(at(answer, c.m.Auth.ExpiresIn)); ok && n > 0 {
			lifetime = n
		}
	}
	c.expiresAt = 0
	if lifetime > 0 {
		// Renewed a little early, so a request never starts with a token that
		// runs out on the way.
		lifetime = math.Min(lifetime, 10*365*24*3600)
		c.expiresAt = c.svc.Now().Unix() + int64(lifetime-math.Min(60, lifetime/10))
	}
	return false, nil
}

// memberPaths lists where an answer holds values, as a manifest would write
// them, starting with those most like the wanted one: a sign-in answer can
// carry a whole profile around its token. It names members only: the values of
// a sign-in answer are secret.
func memberPaths(answer any, wanted string) string {
	const limit, collected, depth = 30, 2000, 6
	paths := []string{}
	var walk func(v any, prefix string, level int)
	walk = func(v any, prefix string, level int) {
		if len(paths) >= collected {
			return
		}
		switch v := v.(type) {
		case map[string]any:
			if level < depth {
				for _, name := range slices.Sorted(maps.Keys(v)) {
					if fieldPattern.MatchString(name) {
						walk(v[name], prefix+"."+name, level+1)
					}
				}
			}
		case []any:
			if len(v) > 0 && level < depth {
				walk(v[0], prefix+".0", level+1)
			}
		default:
			if prefix != "" {
				paths = append(paths, strings.TrimPrefix(prefix, "."))
			}
		}
	}
	walk(answer, "", 0)
	if len(paths) == 0 {
		return "no named values"
	}
	wanted = strings.ToLower(wanted[strings.LastIndex(wanted, ".")+1:])
	rank := func(path string) int {
		path = strings.ToLower(path)
		if strings.Contains(path, wanted) || strings.Contains(path, "token") {
			return 0
		}
		return 1 + strings.Count(path, ".")
	}
	slices.SortStableFunc(paths, func(a, b string) int { return rank(a) - rank(b) })
	if more := len(paths) - limit; more > 0 {
		return fmt.Sprintf("%s and %d more", strings.Join(paths[:limit], ", "), more)
	}
	return strings.Join(paths, ", ")
}

func number(v any) (float64, bool) {
	switch v := v.(type) {
	case float64:
		return v, true
	case int64:
		return float64(v), true
	case json.Number:
		n, err := v.Float64()
		return n, err == nil
	case string:
		n, err := json.Number(strings.TrimSpace(v)).Float64()
		return n, err == nil
	}
	return 0, false
}

// ---- requests ----------------------------------------------------------------

// send builds and makes one request. authenticate adds what auth.apply says.
func (c *client) send(ctx context.Context, r *Request, args map[string]any, authenticate bool) (*oauthclient.Response, error) {
	v := c.values(args)
	target, err := c.target(r, v)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{}
	query := target.Query()
	add := func(h, q map[string]string) error {
		for name, template := range h {
			value, ok := v.text(template)
			if !ok {
				continue
			}
			if strings.ContainsAny(value, "\r\n\x00") {
				return fmt.Errorf("The value for the %s header must be a single line.", name)
			}
			headers[http.CanonicalHeaderKey(name)] = value
		}
		for name, template := range q {
			if value, ok := v.text(template); ok {
				query.Set(name, value)
			}
		}
		return nil
	}
	if err := add(r.Headers, r.Query); err != nil {
		return nil, err
	}
	// Last, so a request cannot replace the account's authentication.
	if authenticate && c.m.Auth != nil {
		if err := add(c.m.Auth.Apply.Headers, c.m.Auth.Apply.Query); err != nil {
			return nil, err
		}
	}
	target.RawQuery = query.Encode()

	req := oauthclient.Request{Method: r.Method, URL: target.String(), Header: headers, MaxBytes: maxResponse, Timeout: requestTimeout}
	if r.Body != nil {
		body := v.body(r.Body)
		if _, none := body.(absent); none {
			body = map[string]any{}
		}
		if r.BodyType == "form" {
			for name, value := range body.(map[string]any) {
				req.Form = append(req.Form, [2]string{name, scalar(value)})
			}
		} else {
			req.JSON = body
		}
	}

	api := c.svc.Client(c.m.Label)
	// A redirect could carry the token to a host the manifest does not name.
	h := *api.HTTP
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	api.HTTP = &h
	resp, err := api.Do(ctx, req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		var coded interface{ Code() string }
		if errors.As(err, &coded) {
			switch coded.Code() {
			case api.TooLargeCode:
				return nil, fmt.Errorf("%s returned more than 1 MB. Request less data at once.", c.m.Label)
			case api.TimeoutCode:
				return nil, fmt.Errorf("%s did not respond in time. Try again later.", c.m.Label)
			}
		}
		// The cause names resolved addresses and the full URL; keep both here.
		return nil, fmt.Errorf("Could not reach %s at %s. It must be a public https address.", c.m.Label, target.Hostname())
	}
	return resp, nil
}

// target is the request's address, on one of the manifest's hosts whatever
// the values filled into it are.
func (c *client) target(r *Request, v values) (*url.URL, error) {
	host, path := origin(c.m.base), strings.TrimSuffix(c.m.base.EscapedPath(), "/")
	template := r.Path
	if r.URL != "" {
		fixed, _, _ := strings.Cut(r.URL, "{{")
		u, err := url.Parse(fixed)
		if err != nil {
			return nil, errors.New("The address is not valid.")
		}
		host, path = origin(u), ""
		template = strings.TrimPrefix(r.URL, u.Scheme+"://"+u.Host)
	}
	filled, err := v.address(template)
	if err != nil {
		return nil, err
	}
	target, err := url.Parse(host + path + filled)
	if err != nil || origin(target) != host || target.User != nil {
		return nil, errors.New("The address is not valid.")
	}
	return target, nil
}

// ---- answers -----------------------------------------------------------------

func parseJSON(body []byte) (any, bool) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil || dec.More() {
		return nil, false
	}
	return v, true
}

func (c *client) decode(resp *oauthclient.Response) (any, error) {
	if len(bytes.TrimSpace(resp.Body)) == 0 {
		return map[string]any{"ok": true, "status": resp.Status}, nil
	}
	if v, ok := parseJSON(resp.Body); ok {
		return c.redact(v), nil
	}
	if !utf8.Valid(resp.Body) {
		return nil, fmt.Errorf("%s returned a file, not text or JSON.", c.m.Label)
	}
	return c.redactText(string(resp.Body)), nil
}

// secrets are the values that must not leave the server in a result.
func (c *client) secrets() []string {
	list := []string{c.token, c.refreshToken}
	for _, f := range c.m.Fields {
		if f.Type == "secret" {
			list = append(list, scalar(c.fields[f.ID]))
		}
	}
	for _, value := range c.m.secrets {
		list = append(list, value)
	}
	// Longest first, so one secret inside another leaves no rest behind.
	slices.SortFunc(list, func(a, b string) int { return len(b) - len(a) })
	return list
}

func (c *client) redactText(text string) string {
	for _, secret := range c.secrets() {
		if len(secret) >= minRedacted {
			text = strings.ReplaceAll(text, secret, redacted)
		}
	}
	return text
}

func (c *client) redact(v any) any {
	switch v := v.(type) {
	case string:
		return c.redactText(v)
	case json.Number:
		if c.redactText(v.String()) != v.String() {
			return redacted
		}
	case []any:
		for i := range v {
			v[i] = c.redact(v[i])
		}
	case map[string]any:
		for key, item := range v {
			if clean := c.redactText(key); clean != key {
				delete(v, key)
				key = clean
			}
			v[key] = c.redact(item)
		}
	}
	return v
}

// httpError keeps the status and the wait the API asked for, for the loop.
func (c *client) httpError(resp *oauthclient.Response, message string) error {
	headers := http.Header{}
	if wait := resp.Header.Get("Retry-After"); wait != "" {
		headers.Set("Retry-After", wait)
	}
	return &oauthclient.Error{Status: resp.Status, Message: message, Header: headers}
}

// statusError says what a refused request means. A rejected request quotes the
// start of the API's own explanation, which tells the agent what to correct.
func (c *client) statusError(resp *oauthclient.Response) error {
	message := fmt.Sprintf("%s answered HTTP %d.", c.m.Label, resp.Status)
	switch {
	case resp.Status >= 300 && resp.Status < 400:
		message = fmt.Sprintf("%s answered with a redirect (HTTP %d), which is not followed.", c.m.Label, resp.Status)
	case resp.Status == http.StatusUnauthorized && !c.signsIn():
		return &refusedError{label: c.m.Label, cause: c.httpError(resp, message)}
	case resp.Status == http.StatusUnauthorized, resp.Status == http.StatusForbidden:
		message = fmt.Sprintf("%s refused this request (HTTP %d).", c.m.Label, resp.Status)
	case resp.Status < 500 && utf8.Valid(resp.Body):
		text := c.redactText(string(resp.Body))
		if v, ok := parseJSON(resp.Body); ok {
			// Decoded first: escaping would hide a secret with quotes in it.
			raw, _ := oauthclient.MarshalJS(c.redact(v))
			text = string(raw)
		}
		detail := strings.Join(strings.Fields(text), " ")
		if runes := []rune(detail); len(runes) > 300 {
			detail = string(runes[:300]) + "…"
		}
		if detail != "" && !integrations.ImpliesExpiredConnection(detail) {
			message += " " + detail
		}
	}
	return c.httpError(resp, message)
}
