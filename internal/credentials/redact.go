package credentials

import (
	"encoding/base64"
	"encoding/hex"
	"sort"
	"strings"
	"sync"
	"time"
)

// encodeURIComponent is the JavaScript function.
func encodeURIComponent(s string) string {
	const unreserved = "-_.!~*'()"
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(unreserved, c) >= 0 {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(hex.EncodeToString([]byte{c})))
		}
	}
	return b.String()
}

// secretVariants are the spellings a secret might come back in, longest first.
func secretVariants(value string) []string {
	if value == "" {
		return nil
	}
	raw := []byte(value)
	candidates := []string{
		value,
		encodeURIComponent(value),
		base64.StdEncoding.EncodeToString(raw),
		base64.RawURLEncoding.EncodeToString(raw),
		hex.EncodeToString(raw),
	}
	seen := map[string]bool{}
	var out []string
	for _, c := range candidates {
		if c != "" && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return utf16Len(out[i]) > utf16Len(out[j]) })
	return out
}

// redactResolvedValues replaces every spelling of the resolved secrets.
func redactResolvedValues(value string, resolved []string) string {
	for _, r := range resolved {
		for _, variant := range secretVariants(r) {
			value = strings.ReplaceAll(value, variant, "[redacted]")
		}
	}
	return value
}

var blockedResponseHeaders = map[string]bool{
	"authorization": true, "cookie": true, "set-cookie": true,
	"proxy-authenticate": true, "proxy-authorization": true, "www-authenticate": true,
}

func safeResponseHeaders(headers map[string]string, resolved []string) map[string]string {
	out := map[string]string{}
	for name, value := range headers {
		if !blockedResponseHeaders[strings.ToLower(name)] {
			out[name] = redactResolvedValues(value, resolved)
		}
	}
	return out
}

func sortStrings(l []string) { sort.Strings(l) }

// minRedactedLength keeps short values (a one-letter username) from turning
// every result into noise; they are not worth hiding.
const minRedactedLength = 4

// releaseTTL is how long a run keeps redacting a value it was given.
const releaseTTL = 6 * time.Hour

// released are the secret values a run handed to a computer (a command's
// environment, an Android field), so whatever the run's tools return later is
// scrubbed of them: the command's output, a file it wrote, a screenshot's
// text. Only memory: a restart forgets them along with the runs.
type released struct {
	mu   sync.Mutex
	runs map[string]*releasedRun
}

type releasedRun struct {
	values    []string
	expiresAt time.Time
}

func (r *released) add(runID string, now time.Time, values ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.runs == nil {
		r.runs = map[string]*releasedRun{}
	}
	for id, e := range r.runs {
		if !e.expiresAt.After(now) {
			delete(r.runs, id)
		}
	}
	e := r.runs[runID]
	if e == nil {
		e = &releasedRun{}
		r.runs[runID] = e
	}
	e.expiresAt = now.Add(releaseTTL)
	for _, v := range values {
		if utf16Len(v) >= minRedactedLength && !contains(e.values, v) {
			e.values = append(e.values, v)
		}
	}
}

func (r *released) values(runID string, now time.Time) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.runs[runID]
	if e == nil || !e.expiresAt.After(now) {
		return nil
	}
	return append([]string(nil), e.values...)
}

// Redact scrubs every secret the run released from a tool result: every
// string in a JSON-shaped value (maps, lists, strings) and every map key.
// Values the run never released pass through untouched.
func (b *Broker) Redact(runID string, v any) any {
	values := b.released.values(runID, b.now())
	if len(values) == 0 {
		return v
	}
	return redactValue(v, values)
}

// RedactText is Redact for one string, such as an error message.
func (b *Broker) RedactText(runID, text string) string {
	values := b.released.values(runID, b.now())
	if len(values) == 0 {
		return text
	}
	return redactResolvedValues(text, values)
}

func redactValue(v any, values []string) any {
	switch t := v.(type) {
	case string:
		return redactResolvedValues(t, values)
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			out[redactResolvedValues(k, values)] = redactValue(e, values)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = redactValue(e, values)
		}
		return out
	}
	return v
}
