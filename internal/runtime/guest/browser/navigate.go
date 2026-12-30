package browser

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/browserx"
	"github.com/NeoLabs-Systems/neolabs-go/webextract"
)

// NormalizeReferrerMode is direct or current.
func NormalizeReferrerMode(value string) string {
	if strings.ToLower(strings.TrimSpace(value)) == "current" {
		return "current"
	}
	return "direct"
}

// NormalizeWaitUntil maps Puppeteer and Playwright load states to Playwright's.
func NormalizeWaitUntil(value string) string {
	switch v := strings.ToLower(strings.TrimSpace(value)); v {
	case "networkidle0", "networkidle2":
		return "networkidle"
	case "load", "domcontentloaded", "networkidle", "commit":
		return v
	}
	return "domcontentloaded"
}

func (c *Controller) navigatePage(ctx context.Context, p *browserx.Page, target, referrerMode, waitUntil string) (int, error) {
	current, _ := p.URL(ctx)
	if referrerMode == "current" && current != "" && current != "about:blank" {
		if _, err := p.Eval(ctx, "window.location.href = "+jsonString(target)+", undefined"); err != nil {
			return 0, err
		}
		deadline := time.Now().Add(30 * time.Second)
		for {
			now, _ := p.URL(ctx)
			if now != current {
				break
			}
			if time.Now().After(deadline) {
				return 0, errors.New("page.waitForURL: Timeout 30000ms exceeded.")
			}
			if err := sleepCtx(ctx, 50*time.Millisecond); err != nil {
				return 0, err
			}
		}
		return 0, p.WaitForLoadState(ctx, waitUntil, 30*time.Second)
	}
	return p.Goto(ctx, target, browserx.GotoOptions{WaitUntil: waitUntil, Timeout: 30 * time.Second})
}

// NavigateOptions tune Navigate.
type NavigateOptions struct {
	WaitFor      string
	WaitUntil    string
	ReferrerMode string
	Screenshot   bool
	FullPage     bool
}

// NavigateResult is an opened page.
type NavigateResult struct {
	Title        string       `json:"title"`
	URL          string       `json:"url"`
	Status       int          `json:"status"`
	PageContent  string       `json:"pageContent"`
	BotDetection BotDetection `json:"botDetection"`
	ReferrerMode string       `json:"referrerMode"`
	shot
}

// NavigateError is a navigation that failed.
type NavigateError struct {
	Error        string       `json:"error"`
	URL          string       `json:"url"`
	BotDetection BotDetection `json:"botDetection"`
	shot
}

// landedStatus is the HTTP status of the page a finished check let through.
func landedStatus(ctx context.Context, p *browserx.Page) (int, error) {
	if err := p.WaitForLoadState(ctx, "domcontentloaded", 30*time.Second); err != nil {
		return 0, err
	}
	var status int
	err := p.EvalJSON(ctx, `performance.getEntriesByType('navigation')[0]?.responseStatus ?? 0`, &status)
	return status, err
}

// Navigate opens a URL, reads it like a person would and returns its content
// as Markdown. A challenge that waits for a person is reported, not worked around.
func (c *Controller) Navigate(ctx context.Context, target string, o NavigateOptions) (any, error) {
	var p *browserx.Page
	result, err := func() (any, error) {
		if err := c.assertNavigationAllowed(ctx, target); err != nil {
			return nil, err
		}
		var err error
		if p, err = c.ensurePage(ctx); err != nil {
			return nil, err
		}
		mode := NormalizeReferrerMode(o.ReferrerMode)
		status, err := c.navigatePage(ctx, p, target, mode, NormalizeWaitUntil(o.WaitUntil))
		if err != nil {
			return nil, err
		}
		if err := c.pause(ctx, 700, 1800); err != nil {
			return nil, err
		}
		detection, cleared, err := c.settleChallenge(ctx, p)
		if err != nil {
			return nil, err
		}
		if cleared {
			if status, err = landedStatus(ctx, p); err != nil {
				return nil, err
			}
			detection = c.botDetection(ctx, p)
		}
		if o.WaitFor != "" && !detection.Detected {
			if err := p.WaitForSelector(ctx, o.WaitFor, 10*time.Second); err != nil {
				return nil, err
			}
		}
		html, err := p.Content(ctx)
		if err != nil {
			return nil, err
		}
		current, _ := p.URL(ctx)
		title, err := p.Title(ctx)
		if err != nil {
			return nil, err
		}
		var s *ScreenshotResult
		if o.Screenshot {
			if s, err = c.takeScreenshot(ctx, o.FullPage, ""); err != nil {
				return nil, err
			}
		}
		return NavigateResult{Title: title, URL: current, Status: status, PageContent: webextract.Extract(html, current).Markdown,
			BotDetection: detection, ReferrerMode: mode, shot: shotOf(s)}, nil
	}()
	if err == nil {
		return result, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var s *ScreenshotResult
	if p != nil && !p.Closed() {
		s, _ = c.takeScreenshot(ctx, false, "")
	}
	return NavigateError{Error: err.Error(), URL: target, shot: shotOf(s)}, nil
}
