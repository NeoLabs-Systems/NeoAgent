// Package releaselist serves the published releases to the download page.
package releaselist

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/cli/release"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

const (
	// keepFor is how long a loaded list is served.
	keepFor = 10 * time.Minute
	// retryAfter is the pause after a failed load, so visitors cannot make
	// this server hammer GitHub while it refuses.
	retryAfter = time.Minute
	// loadTimeout bounds one request to GitHub.
	loadTimeout = 20 * time.Second
	// maxBytes caps GitHub's answer (100 releases are about 6 MB).
	maxBytes = 32 << 20
)

// Release is one published release. The keys are GitHub's own: on GitHub Pages
// the page reads the same list from GitHub directly.
type Release struct {
	TagName     string  `json:"tag_name"`
	Name        string  `json:"name"`
	Draft       bool    `json:"draft"`
	Prerelease  bool    `json:"prerelease"`
	CreatedAt   string  `json:"created_at"`
	PublishedAt string  `json:"published_at"`
	HTMLURL     string  `json:"html_url"`
	Assets      []Asset `json:"assets"`
}

// Asset is one downloadable file of a release.
type Asset struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"browser_download_url"`
}

// Config names the repository and the client that asks GitHub for it.
type Config struct {
	Repository string
	Client     *release.Client
	Log        *slog.Logger
	Now        func() time.Time
}

// API serves /api/public/releases.
type API struct {
	cfg Config

	mu       sync.Mutex
	releases []Release
	next     time.Time     // when to ask GitHub again
	loading  chan struct{} // closed when the in-flight GitHub fetch finishes
}

// New creates a release list API.
func New(cfg Config) *API {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Client == nil {
		cfg.Client = &release.Client{}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &API{cfg: cfg}
}

// Routes registers the unauthenticated release list on mux.
func (a *API) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/public/releases", a.handleList)
}

func (a *API) handleList(w http.ResponseWriter, r *http.Request) {
	releases := a.list(r.Context())
	if releases == nil {
		httpx.Error(w, http.StatusBadGateway, "The release list could not be loaded from GitHub.")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, releases)
}

// list returns the newest releases, nil while none could be loaded. This server
// asks GitHub, so a visitor's address never reaches it. An old list outlives a
// failed load.
func (a *API) list(ctx context.Context) []Release {
	for {
		a.mu.Lock()
		if a.cfg.Now().Before(a.next) {
			out := a.releases
			a.mu.Unlock()
			return out
		}
		if a.loading != nil {
			if a.releases != nil {
				out := a.releases
				a.mu.Unlock()
				return out
			}
			wait := a.loading
			a.mu.Unlock()
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return nil
			}
		}
		done := make(chan struct{})
		a.loading = done
		a.mu.Unlock()

		// The answer is for every visitor, so the one who asked may leave.
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		releases, err := a.load(fetchCtx)
		cancel()

		a.mu.Lock()
		if err != nil {
			a.cfg.Log.Warn("The release list could not be loaded", "error", err)
			a.next = a.cfg.Now().Add(retryAfter)
			releases = a.releases
		} else {
			a.releases, a.next = releases, a.cfg.Now().Add(keepFor)
		}
		a.loading = nil
		close(done)
		a.mu.Unlock()
		return releases
	}
}

func (a *API) load(ctx context.Context) ([]Release, error) {
	base := a.cfg.Client.APIBase
	if base == "" {
		base = "https://api.github.com"
	}
	data, err := a.cfg.Client.Fetch(ctx, fmt.Sprintf("%s/repos/%s/releases?per_page=100", base, a.cfg.Repository), maxBytes)
	if err != nil {
		return nil, err
	}
	releases := []Release{}
	if err := json.Unmarshal(data, &releases); err != nil {
		return nil, fmt.Errorf("read the release list: %w", err)
	}
	return releases, nil
}
