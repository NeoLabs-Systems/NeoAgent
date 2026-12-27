package custom

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

func (m *Manifest) validate() error {
	if m.ManifestVersion != manifestVersion {
		return fmt.Errorf("manifestVersion must be %d.", manifestVersion)
	}
	if !namePattern.MatchString(m.Name) {
		return errors.New("name must be 2 to 24 lowercase letters and digits, starting with a letter.")
	}
	if err := checkText("label", m.Label, maxLabel, true); err != nil {
		return err
	}
	if err := checkText("description", m.Description, maxDescription, true); err != nil {
		return err
	}
	if err := checkText("version", m.Version, 30, false); err != nil {
		return err
	}
	if err := m.validateHosts(); err != nil {
		return err
	}
	if err := m.validateFields(); err != nil {
		return err
	}
	if err := m.validateAuth(); err != nil {
		return err
	}
	if err := checkTemplate("account", m.Account, m.scope(nil).withoutSecrets(m)); err != nil {
		return err
	}
	authed := m.scope(nil)
	if m.Test != nil {
		if err := m.validateRequest("test", m.Test, authed); err != nil {
			return err
		}
	}
	if len(m.Tools)+len(m.Triggers) == 0 {
		return errors.New("add at least one tool or trigger.")
	}
	if err := m.validateTools(); err != nil {
		return err
	}
	return m.validateTriggers()
}

func checkText(at, text string, limit int, required bool) error {
	if required && strings.TrimSpace(text) == "" {
		return fmt.Errorf("%s is required.", at)
	}
	if len([]rune(text)) > limit {
		return fmt.Errorf("%s is longer than %d characters.", at, limit)
	}
	return nil
}

// origin is a URL's scheme and host, the unit requests are pinned to.
func origin(u *url.URL) string { return u.Scheme + "://" + strings.ToLower(u.Host) }

func (m *Manifest) validateHosts() error {
	base, err := url.Parse(m.BaseURL)
	if err != nil || base.Scheme != "https" || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" ||
		strings.Contains(m.BaseURL, "{{") {
		return errors.New("baseUrl must be a plain https address such as https://api.example.com/v1.")
	}
	m.base = base
	if len(m.AllowedHosts) > maxHosts {
		return fmt.Errorf("allowedHosts lists more than %d hosts.", maxHosts)
	}
	for i, host := range m.AllowedHosts {
		u, err := url.Parse("https://" + host)
		if err != nil || u.Host != host || u.Hostname() == "" || u.User != nil {
			return fmt.Errorf("allowedHosts[%d] must be a host name such as login.example.com.", i)
		}
	}
	return nil
}

func (m *Manifest) validateSecrets() error {
	if len(m.secrets) > maxSecrets {
		return fmt.Errorf("it holds more than %d secrets.", maxSecrets)
	}
	for id, value := range m.secrets {
		if !fieldPattern.MatchString(id) {
			return fmt.Errorf("%q is not a name; use letters, digits and underscores.", id)
		}
		if value == "" || len(value) > maxSecret {
			return fmt.Errorf("%s must have a value of up to %d characters.", id, maxSecret)
		}
	}
	return nil
}

func (m *Manifest) validateFields() error {
	if len(m.Fields) > maxFields {
		return fmt.Errorf("fields lists more than %d inputs.", maxFields)
	}
	seen := map[string]bool{}
	for i := range m.Fields {
		f := &m.Fields[i]
		at := fmt.Sprintf("fields[%d]", i)
		if !fieldPattern.MatchString(f.ID) || seen[f.ID] {
			return fmt.Errorf("%s.id must be a unique name of letters, digits and underscores.", at)
		}
		seen[f.ID] = true
		if f.Type == "" {
			f.Type = "text"
		}
		if f.Type != "text" && f.Type != "secret" {
			return fmt.Errorf(`%s.type must be "text" or "secret".`, at)
		}
		if err := checkText(at+".label", f.Label, maxLabel, true); err != nil {
			return err
		}
		if err := checkText(at+".help", f.Help, 300, false); err != nil {
			return err
		}
		if err := checkText(at+".placeholder", f.Placeholder, 100, false); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manifest) validateAuth() error {
	a := m.Auth
	if a == nil {
		return nil
	}
	fields := m.scope(nil)
	fields.token, fields.refreshToken, fields.kept = false, false, nil
	if a.Login == nil {
		if a.Token != "" || a.RefreshToken != "" || a.ExpiresIn != "" || a.LifetimeMinutes != 0 || a.Refresh != nil || len(a.Keep) > 0 {
			return errors.New("auth.token, refreshToken, expiresIn, lifetimeMinutes, keep and refresh need auth.login.")
		}
	} else {
		if err := m.validateRequest("auth.login", a.Login, fields); err != nil {
			return err
		}
		if a.Token == "" {
			return errors.New("auth.token must say where the login answer holds the token, such as data.accessToken.")
		}
		if a.LifetimeMinutes < 0 || a.LifetimeMinutes > 525600 {
			return errors.New("auth.lifetimeMinutes must be between 0 and 525600.")
		}
		if a.Refresh != nil {
			renew := m.scope(nil)
			renew.refreshToken = a.RefreshToken != ""
			if err := m.validateRequest("auth.refresh", a.Refresh, renew); err != nil {
				return err
			}
		}
	}
	for _, p := range [][2]string{{"auth.token", a.Token}, {"auth.refreshToken", a.RefreshToken}, {"auth.expiresIn", a.ExpiresIn}} {
		if err := checkPath(p[0], p[1]); err != nil {
			return err
		}
	}
	if len(a.Keep) > maxKept {
		return fmt.Errorf("auth.keep lists more than %d values.", maxKept)
	}
	for id, path := range a.Keep {
		if !fieldPattern.MatchString(id) {
			return fmt.Errorf("auth.keep: %q is not a name; use letters, digits and underscores.", id)
		}
		if path == "" {
			return fmt.Errorf("auth.keep.%s must say where the login answer holds the value.", id)
		}
		if err := checkPath("auth.keep."+id, path); err != nil {
			return err
		}
	}
	if len(a.Apply.Headers)+len(a.Apply.Query) == 0 {
		return errors.New("auth.apply must say how requests are authenticated, such as an Authorization header.")
	}
	return validateValues("auth.apply", a.Apply.Headers, a.Apply.Query, m.scope(nil))
}

func validateValues(at string, headers, query map[string]string, s scope) error {
	for name, value := range headers {
		if !headerPattern.MatchString(name) {
			return fmt.Errorf("%s.headers: %q is not a header name.", at, name)
		}
		if slices.Contains(blockedHeaders, strings.ToLower(name)) {
			return fmt.Errorf("%s.headers: %s is set by NeoAgent and cannot be changed.", at, name)
		}
		if err := checkTemplate(at+".headers."+name, value, s); err != nil {
			return err
		}
	}
	for name, value := range query {
		if err := checkTemplate(at+".query."+name, value, s); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manifest) validateRequest(at string, r *Request, s scope) error {
	r.Method = strings.ToUpper(strings.TrimSpace(r.Method))
	if r.Method == "" {
		r.Method = http.MethodGet
	}
	if !slices.Contains([]string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE"}, r.Method) {
		return fmt.Errorf("%s.method must be GET, HEAD, POST, PUT, PATCH or DELETE.", at)
	}
	if (r.Path == "") == (r.URL == "") {
		return fmt.Errorf("%s needs either path or url.", at)
	}
	address := r.Path
	if r.URL != "" {
		// The host is fixed text: nothing filled in later can change it.
		fixed, _, _ := strings.Cut(r.URL, "{{")
		u, err := url.Parse(fixed)
		if err != nil || u.User != nil || !strings.HasPrefix(u.Path, "/") {
			return fmt.Errorf("%s.url must start with a fixed host, such as https://login.example.com/token.", at)
		}
		if !slices.Contains(m.Origins(), origin(u)) {
			return fmt.Errorf("%s.url: add %s to allowedHosts to contact it.", at, u.Host)
		}
		address = strings.TrimPrefix(r.URL, u.Scheme+"://"+u.Host)
	}
	if !strings.HasPrefix(address, "/") {
		return fmt.Errorf("%s.path must start with /.", at)
	}
	if strings.ContainsAny(address, "?#\\") {
		return fmt.Errorf("%s: put parameters in query, not in the address.", at)
	}
	if err := checkTemplate(at+" address", address, s); err != nil {
		return err
	}
	if err := validateValues(at, r.Headers, r.Query, s); err != nil {
		return err
	}
	switch r.BodyType {
	case "", "json":
	case "form":
		if body, ok := r.Body.(map[string]any); !ok || slices.ContainsFunc(mapValues(body), isNested) {
			return fmt.Errorf("%s.body must be an object of plain values for bodyType form.", at)
		}
	default:
		return fmt.Errorf(`%s.bodyType must be "json" or "form".`, at)
	}
	if r.Body != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		return fmt.Errorf("%s: a %s request has no body.", at, r.Method)
	}
	return eachString(r.Body, func(text string) error { return checkTemplate(at+".body", text, s) })
}

func mapValues(m map[string]any) []any {
	out := make([]any, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func isNested(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return true
	}
	return false
}

// eachString visits every string value inside v.
func eachString(v any, visit func(string) error) error {
	switch v := v.(type) {
	case string:
		return visit(v)
	case []any:
		for _, item := range v {
			if err := eachString(item, visit); err != nil {
				return err
			}
		}
	case map[string]any:
		for _, item := range v {
			if err := eachString(item, visit); err != nil {
				return err
			}
		}
	}
	return nil
}

var parameterTypes = []string{"string", "number", "integer", "boolean", "array", "object"}

// validateParameters checks a JSON Schema object and returns its property
// names.
func validateParameters(at string, schema map[string]any) ([]string, error) {
	if schema == nil {
		return nil, nil
	}
	if schema["type"] != "object" {
		return nil, fmt.Errorf(`%s.type must be "object".`, at)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok && schema["properties"] != nil {
		return nil, fmt.Errorf("%s.properties must be an object.", at)
	}
	if len(props) > maxParameters {
		return nil, fmt.Errorf("%s has more than %d properties.", at, maxParameters)
	}
	names := make([]string, 0, len(props))
	for name, raw := range props {
		if !fieldPattern.MatchString(name) {
			return nil, fmt.Errorf("%s: %q is not a parameter name; use letters, digits and underscores.", at, name)
		}
		if slices.Contains(reservedParameters, name) {
			return nil, fmt.Errorf("%s: %s is reserved by NeoAgent.", at, name)
		}
		prop, _ := raw.(map[string]any)
		if kind, _ := prop["type"].(string); !slices.Contains(parameterTypes, kind) {
			return nil, fmt.Errorf("%s.%s.type must be one of %s.", at, name, strings.Join(parameterTypes, ", "))
		}
		names = append(names, name)
	}
	slices.Sort(names)
	if schema["required"] != nil {
		list, ok := schema["required"].([]any)
		if !ok {
			return nil, fmt.Errorf("%s.required must be a list.", at)
		}
		for _, item := range list {
			if name, _ := item.(string); !slices.Contains(names, name) {
				return nil, fmt.Errorf("%s.required names an unknown property.", at)
			}
		}
	}
	return names, nil
}

func (m *Manifest) validateTools() error {
	if len(m.Tools) > maxTools {
		return fmt.Errorf("tools lists more than %d tools.", maxTools)
	}
	seen := map[string]bool{}
	for i := range m.Tools {
		t := &m.Tools[i]
		at := fmt.Sprintf("tools[%d]", i)
		if !idPattern.MatchString(t.Name) || seen[t.Name] {
			return fmt.Errorf("%s.name must be a unique name of up to 31 lowercase letters, digits and underscores.", at)
		}
		seen[t.Name] = true
		at = "tools." + t.Name
		if err := checkText(at+".description", t.Description, maxDescription, true); err != nil {
			return err
		}
		names, err := validateParameters(at+".parameters", t.Parameters)
		if err != nil {
			return err
		}
		if err := m.validateRequest(at+".request", &t.Request, m.scope(names)); err != nil {
			return err
		}
		switch t.Access {
		case "":
			t.Access = "write"
			if safeMethod(t.Request.Method) {
				t.Access = "read"
			}
		case "read", "write":
		default:
			return fmt.Errorf(`%s.access must be "read" or "write".`, at)
		}
		if err := checkPath(at+".result", t.Result); err != nil {
			return err
		}
	}
	return nil
}

func safeMethod(method string) bool { return method == http.MethodGet || method == http.MethodHead }

func (m *Manifest) validateTriggers() error {
	if len(m.Triggers) > maxTriggers {
		return fmt.Errorf("triggers lists more than %d triggers.", maxTriggers)
	}
	seen := map[string]bool{}
	for i := range m.Triggers {
		t := &m.Triggers[i]
		at := fmt.Sprintf("triggers[%d]", i)
		if !idPattern.MatchString(t.ID) || seen[t.ID] {
			return fmt.Errorf("%s.id must be a unique name of up to 31 lowercase letters, digits and underscores.", at)
		}
		seen[t.ID] = true
		at = "triggers." + t.ID
		if err := checkText(at+".label", t.Label, maxLabel, true); err != nil {
			return err
		}
		if err := checkText(at+".description", t.Description, maxDescription, false); err != nil {
			return err
		}
		names, err := validateParameters(at+".parameters", t.Parameters)
		if err != nil {
			return err
		}
		props, _ := t.Parameters["properties"].(map[string]any)
		for _, name := range names {
			if props[name].(map[string]any)["type"] == "object" {
				return fmt.Errorf(`%s.parameters.%s cannot be an "object": the task editor has no field for it.`, at, name)
			}
		}
		if err := m.validateRequest(at+".request", &t.Request, m.scope(names)); err != nil {
			return err
		}
		for _, p := range [][2]string{{".items", t.Items}, {".itemId", t.ItemID}, {".timestamp", t.Timestamp}} {
			if err := checkPath(at+p[0], p[1]); err != nil {
				return err
			}
		}
		if t.IntervalMinutes == 0 {
			t.IntervalMinutes = defaultIntervalMinutes
		}
		if t.IntervalMinutes < minIntervalMinutes || t.IntervalMinutes > maxIntervalMinutes {
			return fmt.Errorf("%s.intervalMinutes must be between %d and %d.", at, minIntervalMinutes, maxIntervalMinutes)
		}
	}
	return nil
}
