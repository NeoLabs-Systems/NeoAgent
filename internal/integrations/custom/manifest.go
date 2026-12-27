package custom

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// KeyPrefix starts the provider key of every custom integration.
const KeyPrefix = "custom_"

// manifestVersion is the format this server reads.
const manifestVersion = 1

const (
	maxFields      = 12
	maxHosts       = 8
	maxTools       = 40
	maxTriggers    = 20
	maxParameters  = 24
	maxSecrets     = 20
	maxKept        = 10
	maxSecret      = 8192
	maxLabel       = 60
	maxDescription = 1000

	defaultIntervalMinutes = 60
	minIntervalMinutes     = 5
	maxIntervalMinutes     = 1440
)

// Manifest is integration.json.
type Manifest struct {
	ManifestVersion int      `json:"manifestVersion"`
	Name            string   `json:"name"`
	Label           string   `json:"label"`
	Description     string   `json:"description"`
	Version         string   `json:"version,omitempty"`
	BaseURL         string   `json:"baseUrl"`
	AllowedHosts    []string `json:"allowedHosts,omitempty"`
	// Fields are what the connect form asks for.
	Fields []Field `json:"fields,omitempty"`
	Auth   *Auth   `json:"auth,omitempty"`
	// Account names a connected account, from the fields.
	Account string `json:"account,omitempty"`
	// Test is a request that proves a connection works.
	Test     *Request  `json:"test,omitempty"`
	Tools    []Tool    `json:"tools,omitempty"`
	Triggers []Trigger `json:"triggers,omitempty"`

	base *url.URL
	// secrets is secrets.json: values the author ships with the integration.
	// They are kept apart from the manifest, so encoding one never shows them.
	secrets map[string]string
}

// Field is one input of the connect form.
type Field struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Type        string `json:"type"` // text or secret
	Help        string `json:"help,omitempty"`
	Placeholder string `json:"placeholder,omitempty"`
	Optional    bool   `json:"optional,omitempty"`
}

// Auth is how requests are authenticated: values sent with every request and,
// for APIs that hand out tokens, how to get and renew one.
type Auth struct {
	Login *Request `json:"login,omitempty"`
	// Token, RefreshToken and ExpiresIn (seconds) are paths into the answer of
	// the login and refresh requests.
	Token        string `json:"token,omitempty"`
	RefreshToken string `json:"refreshToken,omitempty"`
	ExpiresIn    string `json:"expiresIn,omitempty"`
	// Keep names further values of those answers, such as the account's id, for
	// use as {{auth.<name>}}.
	Keep map[string]string `json:"keep,omitempty"`
	// LifetimeMinutes is how long a token lives when the answer does not say.
	LifetimeMinutes float64  `json:"lifetimeMinutes,omitempty"`
	Refresh         *Request `json:"refresh,omitempty"`
	Apply           Apply    `json:"apply"`
}

// Apply is what authentication adds to every request.
type Apply struct {
	Headers map[string]string `json:"headers,omitempty"`
	Query   map[string]string `json:"query,omitempty"`
}

// Request is one HTTP request. Path is relative to baseUrl; URL names another
// allowed host. Every string may hold {{placeholders}}.
type Request struct {
	Method   string            `json:"method,omitempty"`
	Path     string            `json:"path,omitempty"`
	URL      string            `json:"url,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Query    map[string]string `json:"query,omitempty"`
	Body     any               `json:"body,omitempty"`
	BodyType string            `json:"bodyType,omitempty"` // json (default) or form
}

// Tool is one request the agent can make.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Access      string         `json:"access,omitempty"` // read or write
	Parameters  map[string]any `json:"parameters,omitempty"`
	Request     Request        `json:"request"`
	Result      string         `json:"result,omitempty"`
}

// Trigger is one request a task can poll for news.
type Trigger struct {
	ID          string         `json:"id"`
	Label       string         `json:"label"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
	Request     Request        `json:"request"`
	Items       string         `json:"items,omitempty"`
	// Single says the answer is about one thing, even when it comes as a list
	// with one entry.
	Single          bool   `json:"single,omitempty"`
	ItemID          string `json:"itemId,omitempty"`
	Timestamp       string `json:"timestamp,omitempty"`
	IntervalMinutes int    `json:"intervalMinutes,omitempty"`
}

// Key is the integration's provider key.
func (m *Manifest) Key() string { return KeyPrefix + m.Name }

// ToolName is a tool's name as the agent sees it.
func (m *Manifest) ToolName(tool string) string { return m.Key() + "_" + tool }

var (
	// Names have no separator, so custom_<name>_<tool> is unambiguous.
	namePattern   = regexp.MustCompile(`^[a-z][a-z0-9]{1,23}$`)
	idPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]{0,30}$`)
	fieldPattern  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,39}$`)
	headerPattern = regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+.^_|~-]{1,100}$`)
)

// blockedHeaders decide where a request goes or how it is framed, which stays
// the server's business.
var blockedHeaders = []string{"host", "content-length", "transfer-encoding", "connection", "upgrade", "te", "trailer",
	"accept-encoding", "expect", "proxy-authorization", "proxy-connection", "keep-alive"}

// reservedParameters pick the account and belong to NeoAgent.
var reservedParameters = []string{"connection_id", "account_email"}

// ParseManifest reads and checks integration.json and, when there is one,
// secrets.json. Errors name the place in
// the file, for the person who wrote it.
func ParseManifest(data, secrets []byte) (*Manifest, error) {
	var m Manifest
	if err := decodeFile(manifestFile, data, &m); err != nil {
		return nil, err
	}
	if len(secrets) > 0 {
		if err := decodeFile(secretsFile, secrets, &m.secrets); err != nil {
			return nil, err
		}
	}
	if err := m.validateSecrets(); err != nil {
		return nil, fmt.Errorf("%s: %w", secretsFile, err)
	}
	if err := m.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", manifestFile, err)
	}
	return &m, nil
}

func decodeFile(name string, data []byte, into any) error {
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("%s cannot be read: %s", name, strings.TrimPrefix(err.Error(), "json: "))
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s holds more than one JSON object.", name)
	}
	return nil
}

// Origins are every address the integration may contact, baseUrl's first.
func (m *Manifest) Origins() []string {
	out := []string{origin(m.base)}
	for _, host := range m.AllowedHosts {
		if o := "https://" + strings.ToLower(host); !slices.Contains(out, o) {
			out = append(out, o)
		}
	}
	return out
}

func (m *Manifest) tool(name string) *Tool {
	for i := range m.Tools {
		if m.Tools[i].Name == name {
			return &m.Tools[i]
		}
	}
	return nil
}

func (m *Manifest) trigger(id string) *Trigger {
	for i := range m.Triggers {
		if m.Triggers[i].ID == id {
			return &m.Triggers[i]
		}
	}
	return nil
}
