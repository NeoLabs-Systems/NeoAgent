package browser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

const (
	renderBodyLimit = 64 << 20
	renderTimeout   = 40 * time.Second
	maxRenderSide   = 16_000
	// renderClock is how much time passes for the page before it is drawn. It
	// runs as fast as the page allows, so animations end and nothing is waited for.
	renderClock = 6 * time.Second
)

// ErrNoChromium means that there is nothing to draw pages with.
var ErrNoChromium = errors.New("Chromium is not installed on this computer.")

// Render draws a page off screen, in a Chromium of its own: an empty profile,
// no network, and gone when it is done. The user's browser is not involved.
func (c *Controller) Render(ctx context.Context, req guestproto.RenderRequest) (*guestproto.Rendering, error) {
	chromium := c.executable()
	if chromium == "" {
		return nil, ErrNoChromium
	}
	if req.Width < 1 || req.Height < 1 || req.Width > maxRenderSide || req.Height > maxRenderSide || req.Scale < 0 || req.Scale > 4 {
		return nil, fmt.Errorf("a page of %d x %d at scale %g cannot be drawn.", req.Width, req.Height, req.Scale)
	}
	dir, err := os.MkdirTemp("", "render-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	pages, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer pages.Close()
	if err := pages.Mkdir("page", 0o700); err != nil {
		return nil, err
	}
	for name, content := range req.Files {
		if filepath.Base(name) != name {
			return nil, fmt.Errorf("%q is not a file name", name)
		}
		if err := pages.WriteFile(filepath.Join("page", name), []byte(content), 0o600); err != nil {
			return nil, err
		}
	}

	ctx, cancel := context.WithTimeout(ctx, renderTimeout)
	defer cancel()
	target := url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(dir, "page", filepath.Base(req.Open)))}
	out := filepath.Join(dir, "out.png")
	if req.PDF {
		out = filepath.Join(dir, "out.pdf")
	}
	args := append(renderArgs(filepath.Join(dir, "profile"), req, out), target.String())
	cmd := exec.CommandContext(ctx, chromium, args...)
	cmd.WaitDelay = 2 * time.Second
	var page, said bytes.Buffer
	cmd.Stdout, cmd.Stderr = &page, &said
	runErr := cmd.Run()
	content, err := os.ReadFile(out)
	if err != nil || len(content) == 0 {
		if ctx.Err() != nil {
			return nil, errors.New("the page took too long to draw; look for an endless loop in its script")
		}
		return nil, fmt.Errorf("Chromium drew nothing: %w: %s", errors.Join(runErr, err), lastBytes(said.String(), 300))
	}
	if req.PDF {
		return &guestproto.Rendering{Content: content}, nil
	}
	return &guestproto.Rendering{Content: content, Page: page.String()}, nil
}

func renderArgs(profile string, req guestproto.RenderRequest, out string) []string {
	args := []string{
		"--headless=new", "--user-data-dir=" + profile, "--no-first-run", "--no-default-browser-check", "--disable-extensions",
		"--disable-gpu", "--disable-dev-shm-usage", "--hide-scrollbars", "--mute-audio", "--use-mock-keychain", "--password-store=basic",
		"--host-resolver-rules=MAP * ~NOTFOUND",
		// The clock below only drives frames that share the page's process.
		"--disable-features=IsolateSandboxedIframes", "--disable-site-isolation-trials",
		"--virtual-time-budget=" + strconv.FormatInt(renderClock.Milliseconds(), 10),
		fmt.Sprintf("--window-size=%d,%d", req.Width, req.Height),
	}
	if os.Geteuid() == 0 {
		args = append(args, "--no-sandbox")
	}
	if req.Scale > 0 {
		args = append(args, "--force-device-scale-factor="+strconv.FormatFloat(req.Scale, 'f', -1, 64))
	}
	if req.PDF {
		return append(args, "--no-pdf-header-footer", "--print-to-pdf="+out)
	}
	return append(args, "--dump-dom", "--screenshot="+out)
}

func lastBytes(s string, n int) string { return s[max(0, len(s)-n):] }

// serveRender answers guestproto.RenderPath. It works while a credential fill
// holds the browser, because it is not that browser.
func (c *Controller) serveRender(w http.ResponseWriter, r *http.Request) {
	fail := func(status int, err error) { httpx.WriteJSON(w, status, map[string]any{"error": err.Error()}) }
	if c == nil {
		fail(http.StatusInternalServerError, errors.New("browser runtime is unavailable in this guest profile."))
		return
	}
	var req guestproto.RenderRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, renderBodyLimit)).Decode(&req); err != nil {
		fail(http.StatusBadRequest, err)
		return
	}
	drawn, err := c.Render(r.Context(), req)
	if err != nil {
		fail(http.StatusInternalServerError, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, drawn)
}
