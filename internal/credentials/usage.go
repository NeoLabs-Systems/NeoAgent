package credentials

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// A usage is one way a binding delivers its secret without the model seeing
// it: into a browser form, into an HTTPS request, into a command's
// environment on a computer, or into an Android app's field. Each usage owns
// the policy it is bound by (origins, request target, variables and
// computers, app packages): what it validates when the binding is saved, what
// the owner sees of it, and how the model sees it listed.
type usage interface {
	// configure checks the input against the item and returns the sealed
	// field config and the public target config to store.
	configure(item Item, input map[string]any) (fields, target any, err error)
	public(t targetConfig) any
	describe(t targetConfig) string
}

var usages = map[string]usage{
	"browser": browserUsage{},
	"http":    httpUsage{},
	"env":     envUsage{},
	"android": androidUsage{},
}

const usageList = "browser, http, env, or android"

// fieldConfig is the sealed field_config_encrypted column: which item fields
// each usage reads. Field names stay sealed; only the target is public.
type fieldConfig struct {
	SecretField   string            `json:"secretField,omitempty"`
	UsernameField *string           `json:"usernameField,omitempty"`
	PasswordField string            `json:"passwordField,omitempty"`
	Variables     map[string]string `json:"variables,omitempty"`
}

// targetConfig is the target_config_json column, the union of every usage's
// target.
type targetConfig struct {
	Origins    []string `json:"origins,omitempty"`
	Origin     string   `json:"origin,omitempty"`
	PathPrefix string   `json:"pathPrefix,omitempty"`
	Methods    []string `json:"methods,omitempty"`
	AuthType   string   `json:"authType,omitempty"`
	HeaderName string   `json:"headerName,omitempty"`
	Variables  []string `json:"variables,omitempty"`
	Computers  []string `json:"computers,omitempty"`
	Packages   []string `json:"packages,omitempty"`
}

// loginFieldConfig is what browser and Android bindings store; it keeps the
// key order the Node broker wrote.
type loginFieldConfig struct {
	UsernameField string `json:"usernameField"`
	PasswordField string `json:"passwordField"`
}

// ---- browser ------------------------------------------------------------------

type browserUsage struct{}

type browserTarget struct {
	Origins []string `json:"origins"`
}

func (browserUsage) configure(item Item, input map[string]any) (any, any, error) {
	available := item.origins()
	var requested []string
	if l, ok := input["origins"].([]any); ok {
		for _, o := range l {
			n, err := normalizeHTTPSOrigin(o)
			if err != nil {
				return nil, nil, err
			}
			requested = append(requested, n)
		}
	}
	origins := requested
	if len(origins) == 0 {
		origins = available
	}
	ok := len(origins) > 0
	for _, o := range origins {
		if !contains(available, o) {
			ok = false
		}
	}
	if !ok {
		return nil, nil, errors.New("Browser credential origins must be selected from HTTPS URIs saved on the vault item.")
	}
	if item.Password == "" {
		return nil, nil, errors.New("The selected vault item does not contain a login password.")
	}
	return loginFieldConfig{UsernameField: UsernameRef, PasswordField: PasswordRef}, browserTarget{Origins: sortedUnique(origins)}, nil
}

func (browserUsage) public(t targetConfig) any { return browserTarget{Origins: orEmpty(t.Origins)} }

func (browserUsage) describe(t targetConfig) string { return strings.Join(t.Origins, ", ") }

// ---- http ---------------------------------------------------------------------

type httpUsage struct{}

type httpFieldConfig struct {
	SecretField   string  `json:"secretField"`
	UsernameField *string `json:"usernameField"`
}

type httpTarget struct {
	Origin     string   `json:"origin"`
	PathPrefix string   `json:"pathPrefix"`
	Methods    []string `json:"methods"`
	AuthType   string   `json:"authType"`
	HeaderName *string  `json:"headerName"`
}

type publicHTTPTarget struct {
	Origin     *string  `json:"origin,omitempty"`
	PathPrefix *string  `json:"pathPrefix,omitempty"`
	Methods    []string `json:"methods"`
	AuthType   *string  `json:"authType,omitempty"`
	HeaderName *string  `json:"headerName,omitempty"`
}

func (httpUsage) configure(item Item, input map[string]any) (any, any, error) {
	authType := strings.ToLower(trimText(input["authType"]))
	if !allowedAuthTypes[authType] {
		return nil, nil, errors.New("HTTP authType must be bearer, basic, or header.")
	}
	secretField, err := requireText(input["secretField"], "Secret field")
	if err != nil {
		return nil, nil, err
	}
	if item.Read(secretField) == "" {
		return nil, nil, errors.New("The selected secret field is empty.")
	}
	origin, err := normalizeHTTPSOrigin(input["origin"])
	if err != nil {
		return nil, nil, err
	}
	pathPrefix, err := normalizePathPrefix(input["pathPrefix"])
	if err != nil {
		return nil, nil, err
	}
	rawMethods := []any{"GET"}
	if l, ok := input["methods"].([]any); ok {
		rawMethods = l
	}
	var methods []string
	for _, m := range rawMethods {
		method := strings.ToUpper(jsTrimNone(m))
		if allowedMethods[method] && !contains(methods, method) {
			methods = append(methods, method)
		}
	}
	if len(methods) == 0 {
		return nil, nil, errors.New("At least one supported HTTP method is required.")
	}
	var headerName *string
	if authType == "header" {
		name, err := requireText(input["headerName"], "Header name")
		if err != nil {
			return nil, nil, err
		}
		headerName = &name
	}
	if headerName != nil && !headerNamePart.MatchString(*headerName) {
		return nil, nil, errors.New("Credential header names may contain only letters, numbers, and hyphens.")
	}
	if headerName != nil {
		switch strings.ToLower(*headerName) {
		case "authorization", "cookie", "set-cookie":
			return nil, nil, errors.New("Use bearer or basic authentication for reserved authentication headers.")
		}
	}
	var usernameField *string
	if authType == "basic" {
		name, err := requireText(input["usernameField"], "Username field")
		if err != nil {
			return nil, nil, err
		}
		usernameField = &name
	}
	return httpFieldConfig{SecretField: secretField, UsernameField: usernameField},
		httpTarget{Origin: origin, PathPrefix: pathPrefix, Methods: methods, AuthType: authType, HeaderName: headerName}, nil
}

func (httpUsage) public(t targetConfig) any {
	target := publicHTTPTarget{Origin: optional(t.Origin), PathPrefix: optional(t.PathPrefix), Methods: orEmpty(t.Methods), AuthType: optional(t.AuthType)}
	if t.AuthType == "header" {
		target.HeaderName = optional(t.HeaderName)
	}
	return target
}

func (httpUsage) describe(t targetConfig) string {
	return fmt.Sprintf("%s %s%s", strings.Join(t.Methods, "/"), orUndefined(t.Origin), orUndefined(t.PathPrefix))
}

func orUndefined(s string) string {
	if s == "" {
		return "undefined"
	}
	return s
}

// ---- env ----------------------------------------------------------------------

// envUsage puts item fields into the environment of the commands the agent
// runs on a computer (the cloud VM, the Daytona sandbox, a paired device), for
// CLIs and scripts that read a token from a variable. The variable names are
// public; which fields feed them stays sealed.
type envUsage struct{}

const maxEnvVariables = 8

var (
	envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)
	// computerTarget is a device target a binding may name: cloud, daytona,
	// local (any paired device) or local:<deviceId>.
	computerTarget = regexp.MustCompile(`^(cloud|daytona|local(:\S+)?)$`)
	// reservedEnv are variables the computer or NeoAgent's own proxies set.
	reservedEnv         = map[string]bool{"PATH": true, "HOME": true, "SHELL": true, "USER": true, "PWD": true, "TERM": true, "LD_PRELOAD": true, "LD_LIBRARY_PATH": true, "DYLD_INSERT_LIBRARIES": true}
	reservedEnvPrefixes = []string{"NEOAGENT_", "GIT_", "BW_"}
)

type envFieldConfig struct {
	Variables map[string]string `json:"variables"`
}

type envTarget struct {
	Variables []string `json:"variables"`
	Computers []string `json:"computers"`
}

func (envUsage) configure(item Item, input map[string]any) (any, any, error) {
	raw := object(input["variables"])
	if len(raw) == 0 {
		return nil, nil, errors.New("An environment binding needs at least one variable.")
	}
	if len(raw) > maxEnvVariables {
		return nil, nil, fmt.Errorf("An environment binding may set at most %d variables.", maxEnvVariables)
	}
	vars := map[string]string{}
	names := []string{}
	for name, field := range raw {
		name = strings.TrimSpace(name)
		if !envName.MatchString(name) {
			return nil, nil, fmt.Errorf("%q is not a valid environment variable name.", name)
		}
		upper := strings.ToUpper(name)
		if reservedEnv[upper] || hasAnyPrefix(upper, reservedEnvPrefixes) {
			return nil, nil, fmt.Errorf("%s is reserved by the computer and cannot carry a credential.", name)
		}
		ref := trimText(field)
		if ref == "" {
			return nil, nil, fmt.Errorf("Choose the item field for %s.", name)
		}
		if item.Read(ref) == "" {
			return nil, nil, fmt.Errorf("The item field for %s is empty.", name)
		}
		vars[name] = ref
		names = append(names, name)
	}
	computers, err := computerList(input["computers"])
	if err != nil {
		return nil, nil, err
	}
	sortStrings(names)
	return envFieldConfig{Variables: vars}, envTarget{Variables: names, Computers: computers}, nil
}

func computerList(v any) ([]string, error) {
	out := []string{}
	for _, c := range list(v) {
		target := strings.ToLower(trimText(c))
		if strings.HasPrefix(target, "local:") {
			target = "local:" + strings.TrimSpace(trimText(c)[len("local:"):])
		}
		if !computerTarget.MatchString(target) {
			return nil, fmt.Errorf("%q is not a computer: use cloud, daytona, local or local:<deviceId>.", trimText(c))
		}
		if !contains(out, target) {
			out = append(out, target)
		}
	}
	sortStrings(out)
	return out, nil
}

func (envUsage) public(t targetConfig) any {
	return envTarget{Variables: orEmpty(t.Variables), Computers: orEmpty(t.Computers)}
}

func (envUsage) describe(t targetConfig) string {
	where := "any computer"
	if len(t.Computers) > 0 {
		where = strings.Join(t.Computers, ", ")
	}
	return strings.Join(t.Variables, ", ") + " on " + where
}

// allowsComputer reports whether a resolved device target ("cloud",
// "daytona", "local:<id>") is one the binding may reach.
func allowsComputer(computers []string, target string) bool {
	if len(computers) == 0 {
		return true
	}
	target = strings.ToLower(strings.TrimSpace(target))
	for _, c := range computers {
		if c == target || (c == "local" && strings.HasPrefix(target, "local")) {
			return true
		}
	}
	return false
}

// ---- android ------------------------------------------------------------------

// androidUsage types a login into an app on the agent's Android device, only
// while one of the bound app packages is in the foreground.
type androidUsage struct{}

var androidPackage = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)

type androidTarget struct {
	Packages []string `json:"packages"`
}

func (androidUsage) configure(item Item, input map[string]any) (any, any, error) {
	packages := []string{}
	for _, p := range list(input["packages"]) {
		name := trimText(p)
		if !androidPackage.MatchString(name) {
			return nil, nil, fmt.Errorf("%q is not an Android package name.", name)
		}
		if !contains(packages, name) {
			packages = append(packages, name)
		}
	}
	if len(packages) == 0 {
		return nil, nil, errors.New("An Android binding needs at least one app package.")
	}
	if item.Username == "" && item.Password == "" {
		return nil, nil, errors.New("The selected vault item has no username or password.")
	}
	sortStrings(packages)
	return loginFieldConfig{UsernameField: UsernameRef, PasswordField: PasswordRef}, androidTarget{Packages: packages}, nil
}

func (androidUsage) public(t targetConfig) any { return androidTarget{Packages: orEmpty(t.Packages)} }

func (androidUsage) describe(t targetConfig) string { return strings.Join(t.Packages, ", ") }

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
