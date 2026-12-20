// Package registry is the catalog of MCP apps and skill packages the app
// offers. index.json in this folder is the one source: it ships inside the
// binary, and a running server also reads the copy on the main branch so the
// catalog can grow between releases.
package registry

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed index.json
var embedded []byte

// RemoteURL is where a running server reads the current catalog.
const RemoteURL = "https://raw.githubusercontent.com/NeoLabs-Systems/NeoAgent/main/registry/index.json"

const (
	schemaVersion = 1
	maxIndexBytes = 4 << 20
	defaultTTL    = 6 * time.Hour
	fetchTimeout  = 15 * time.Second
)

// MCP is a remote MCP server the catalog offers.
type MCP struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	URL         string `json:"url"`
	Transport   string `json:"transport"`
	Auth        string `json:"auth"`
	AuthHint    string `json:"authHint,omitempty"`
	Docs        string `json:"docs,omitempty"`
	// Integration names the official integration that already covers this
	// service; the app offers that instead.
	Integration string `json:"integration,omitempty"`
}

// Package is a plugin or skill collection the hub offers.
type Package struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Tier        string `json:"tier"`
	// Source is a git repository URL, or builtin:<id> for a library shipped
	// in the binary.
	Source    string `json:"source"`
	Homepage  string `json:"homepage,omitempty"`
	Author    string `json:"author,omitempty"`
	Stars     int    `json:"stars,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// Index is the whole catalog.
type Index struct {
	Version  int       `json:"version"`
	MCP      []MCP     `json:"mcp"`
	Packages []Package `json:"packages"`
}

var (
	transports = map[string]bool{"sse": true, "streamable-http": true}
	auths      = map[string]bool{"none": true, "bearer": true, "oauth": true}
	kinds      = map[string]bool{"plugin": true, "skills": true}
	tiers      = map[string]bool{"official": true, "verified": true, "community": true}
)

// Parse reads and checks an index. Entries that break the schema fail the
// whole index, so a bad edit on main never half-replaces a good catalog.
func Parse(data []byte) (Index, error) {
	var idx Index
	if err := json.Unmarshal(data, &idx); err != nil {
		return Index{}, err
	}
	if idx.Version != schemaVersion {
		return Index{}, fmt.Errorf("registry version %d, want %d", idx.Version, schemaVersion)
	}
	seen := map[string]bool{}
	for _, m := range idx.MCP {
		key := "mcp:" + m.ID
		switch {
		case m.ID == "" || m.Name == "" || seen[key]:
			return Index{}, fmt.Errorf("mcp entry %q: missing or duplicate id/name", m.ID)
		case !strings.HasPrefix(m.URL, "https://"):
			return Index{}, fmt.Errorf("mcp entry %q: url must be https", m.ID)
		case !transports[m.Transport] || !auths[m.Auth]:
			return Index{}, fmt.Errorf("mcp entry %q: unknown transport or auth", m.ID)
		}
		seen[key] = true
	}
	for _, p := range idx.Packages {
		key := "pkg:" + p.ID
		switch {
		case p.ID == "" || p.Name == "" || seen[key]:
			return Index{}, fmt.Errorf("package %q: missing or duplicate id/name", p.ID)
		case !kinds[p.Kind] || !tiers[p.Tier]:
			return Index{}, fmt.Errorf("package %q: unknown kind or tier", p.ID)
		case !strings.HasPrefix(p.Source, "https://") && !strings.HasPrefix(p.Source, "builtin:"):
			return Index{}, fmt.Errorf("package %q: source must be an https git URL or builtin:<id>", p.ID)
		}
		seen[key] = true
	}
	return idx, nil
}

// Embedded is the catalog this binary shipped with.
func Embedded() Index {
	idx, err := Parse(embedded)
	if err != nil {
		panic("registry: embedded index.json is invalid: " + err.Error())
	}
	return idx
}

// Client serves the catalog: the remote copy while it is fresh, the last good
// one when the remote fails, and the embedded one before any fetch worked.
type Client struct {
	url  string
	http *http.Client
	ttl  time.Duration
	now  func() time.Time
	log  *slog.Logger

	mu      sync.Mutex
	current Index
	fetched time.Time
}

// Config wires a Client. Zero values take the defaults; an empty URL with
// Offline set never fetches.
type Config struct {
	URL     string
	HTTP    *http.Client // must only reach public hosts (neolabs-go/ssrf)
	TTL     time.Duration
	Offline bool
	Log     *slog.Logger
	Now     func() time.Time
}

// NewClient builds a Client.
func NewClient(cfg Config) *Client {
	c := &Client{url: cfg.URL, http: cfg.HTTP, ttl: cfg.TTL, now: cfg.Now, log: cfg.Log, current: Embedded()}
	if c.url == "" && !cfg.Offline {
		c.url = RemoteURL
	}
	if c.http == nil {
		c.http = http.DefaultClient
	}
	if c.ttl == 0 {
		c.ttl = defaultTTL
	}
	if c.now == nil {
		c.now = time.Now
	}
	if c.log == nil {
		c.log = slog.Default()
	}
	return c
}

// Index answers the catalog. It never fails: a fetch error keeps the copy it
// already has and retries after the next TTL.
func (c *Client) Index(ctx context.Context) Index {
	c.mu.Lock()
	defer c.mu.Unlock()
	started := c.now()
	if c.url == "" || ctx.Err() != nil || (!c.fetched.IsZero() && started.Sub(c.fetched) < c.ttl) {
		return c.current
	}
	idx, err := c.fetch(ctx)
	// Leaving the page is not a remote service failure. Keep the cached
	// result for this request but let the next request try immediately.
	if err != nil && ctx.Err() != nil {
		return c.current
	}
	c.fetched = started
	if err != nil {
		c.log.Warn("registry fetch failed; serving the cached catalog", "error", err)
		return c.current
	}
	c.current = idx
	return idx
}

func (c *Client) fetch(ctx context.Context) (Index, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return Index{}, err
	}
	req.Header.Set("User-Agent", "NeoAgent")
	resp, err := c.http.Do(req)
	if err != nil {
		return Index{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Index{}, errors.New("registry answered " + resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxIndexBytes))
	if err != nil {
		return Index{}, err
	}
	return Parse(data)
}

// Package finds a package by id.
func (idx Index) Package(id string) (Package, bool) {
	for _, p := range idx.Packages {
		if p.ID == id {
			return p, true
		}
	}
	return Package{}, false
}
