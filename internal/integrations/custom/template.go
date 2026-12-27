package custom

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Templates are strings with {{placeholders}}. There is no expression
// language: a placeholder names one value out of a closed list, so a manifest
// cannot reach anything else the server knows.
//
//	{{fields.x}}      an input of the connect form
//	{{secrets.x}}     a value of secrets.json
//	{{args.x}}        a parameter of the tool or trigger
//	{{auth.x}}        a value auth.keep took from the sign-in answer
//	{{token}}         the current token
//	{{refreshToken}}  the refresh token, in auth.refresh only
//	{{now}} {{today}} the current time and date (UTC)

var placeholder = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)

// scope is which placeholders a template may use.
type scope struct {
	fields, args        []string
	secrets, kept       []string
	token, refreshToken bool
}

func (m *Manifest) scope(args []string) scope {
	s := scope{args: args, secrets: slices.Collect(maps.Keys(m.secrets)), token: m.Auth != nil && m.Auth.Login != nil}
	for _, f := range m.Fields {
		s.fields = append(s.fields, f.ID)
	}
	if m.Auth != nil {
		s.kept = slices.Collect(maps.Keys(m.Auth.Keep))
	}
	return s
}

// withoutSecrets leaves what may be shown: text fields only.
func (s scope) withoutSecrets(m *Manifest) scope {
	s.token, s.fields, s.secrets, s.kept = false, nil, nil, nil
	for _, f := range m.Fields {
		if f.Type != "secret" {
			s.fields = append(s.fields, f.ID)
		}
	}
	return s
}

func (s scope) allows(name string) bool {
	if id, ok := strings.CutPrefix(name, "fields."); ok {
		return slices.Contains(s.fields, id)
	}
	if id, ok := strings.CutPrefix(name, "secrets."); ok {
		return slices.Contains(s.secrets, id)
	}
	if id, ok := strings.CutPrefix(name, "auth."); ok {
		return slices.Contains(s.kept, id)
	}
	if id, ok := strings.CutPrefix(name, "args."); ok {
		return slices.Contains(s.args, id)
	}
	switch name {
	case "now", "today":
		return true
	case "token":
		return s.token
	case "refreshToken":
		return s.refreshToken
	}
	return false
}

func checkTemplate(at, text string, s scope) error {
	for _, match := range placeholder.FindAllStringSubmatch(text, -1) {
		if !s.allows(match[1]) {
			if id, ok := strings.CutPrefix(match[1], "secrets."); ok {
				return fmt.Errorf("%s: {{%s}} is not available here, or secrets.json has no %q.", at, match[1], id)
			}
			return fmt.Errorf("%s: {{%s}} is not available here.", at, match[1])
		}
	}
	if strings.Contains(placeholder.ReplaceAllString(text, ""), "{{") {
		return fmt.Errorf("%s: a {{placeholder}} is not closed.", at)
	}
	return nil
}

// values fill a template.
type values struct {
	fields       map[string]any
	secrets      map[string]string
	kept         map[string]any
	args         map[string]any
	token        string
	refreshToken string
	now          time.Time
}

func (v values) lookup(name string) any {
	if id, ok := strings.CutPrefix(name, "fields."); ok {
		return emptyAsNil(v.fields[id])
	}
	if id, ok := strings.CutPrefix(name, "secrets."); ok {
		return emptyAsNil(v.secrets[id])
	}
	if id, ok := strings.CutPrefix(name, "auth."); ok {
		return emptyAsNil(v.kept[id])
	}
	if id, ok := strings.CutPrefix(name, "args."); ok {
		return v.args[id]
	}
	switch name {
	case "now":
		return v.now.UTC().Format(time.RFC3339)
	case "today":
		return v.now.UTC().Format(time.DateOnly)
	case "token":
		return emptyAsNil(v.token)
	case "refreshToken":
		return emptyAsNil(v.refreshToken)
	}
	return nil
}

func emptyAsNil(v any) any {
	if v == "" {
		return nil
	}
	return v
}

// scalar is a value as text in a header, a query or an address.
func scalar(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case json.Number:
		return v.String()
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = scalar(item)
		}
		return strings.Join(parts, ",")
	}
	raw, _ := json.Marshal(v)
	return string(raw)
}

// text fills a template. ok is false when it is nothing but placeholders that
// have no value, so an optional parameter leaves its entry out.
func (v values) text(template string) (out string, ok bool) {
	filled := false
	out = placeholder.ReplaceAllStringFunc(template, func(match string) string {
		value := v.lookup(placeholder.FindStringSubmatch(match)[1])
		filled = filled || value != nil
		return scalar(value)
	})
	literal := strings.TrimSpace(placeholder.ReplaceAllString(template, "")) != "" || !strings.Contains(template, "{{")
	return out, filled || literal
}

// address fills a path. Every value is escaped as part of one segment, and a
// segment that would climb out of the path is refused.
func (v values) address(template string) (string, error) {
	var missing string
	out := placeholder.ReplaceAllStringFunc(template, func(match string) string {
		name := placeholder.FindStringSubmatch(match)[1]
		value := scalar(v.lookup(name))
		if value == "" {
			missing = name
		}
		return url.PathEscape(value)
	})
	if missing != "" {
		return "", fmt.Errorf("%s is required.", strings.TrimPrefix(strings.TrimPrefix(missing, "args."), "fields."))
	}
	for _, segment := range strings.Split(out, "/") {
		if plain, err := url.PathUnescape(segment); err != nil || plain == "." || plain == ".." {
			return "", errors.New("A value is not allowed in the address.")
		}
	}
	return out, nil
}

// absent marks a body entry whose optional value was not given.
type absent struct{}

// body fills a JSON body. A string that is one placeholder keeps the value's
// type, and an entry without a value is left out.
func (v values) body(template any) any {
	switch t := template.(type) {
	case string:
		if loc := placeholder.FindStringSubmatchIndex(t); loc != nil && loc[0] == 0 && loc[1] == len(t) {
			if value := v.lookup(t[loc[2]:loc[3]]); value != nil {
				return value
			}
			return absent{}
		}
		out, _ := v.text(t)
		return out
	case []any:
		out := []any{}
		for _, item := range t {
			filled := v.body(item)
			if _, skip := filled.(absent); !skip {
				out = append(out, filled)
			}
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(t))
		for key, item := range t {
			filled := v.body(item)
			if _, skip := filled.(absent); !skip {
				out[key] = filled
			}
		}
		return out
	}
	return template
}

// ---- paths into an answer ----------------------------------------------------

func checkPath(at, path string) error {
	if path == "" {
		return nil
	}
	if len(path) > 200 || slices.Contains(strings.Split(path, "."), "") {
		return fmt.Errorf("%s must be a path such as data.items.", at)
	}
	return nil
}

// at follows a dotted path; a number picks an entry of a list. The empty path
// is the whole answer.
func at(v any, path string) any {
	v, _ = find(v, path)
	return v
}

// find is at, telling a missing place from an empty one.
func find(v any, path string) (any, bool) {
	if path == "" {
		return v, true
	}
	for _, key := range strings.Split(path, ".") {
		switch node := v.(type) {
		case map[string]any:
			next, ok := node[key]
			if !ok {
				return nil, false
			}
			v = next
		case []any:
			i, err := strconv.Atoi(key)
			if err != nil || i < 0 || i >= len(node) {
				return nil, false
			}
			v = node[i]
		default:
			return nil, false
		}
	}
	return v, true
}
