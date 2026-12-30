package browser

import (
	"context"
	"regexp"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/browserx"
)

// BotDetection says whether a page shows a bot challenge, and whose.
type BotDetection struct {
	Detected bool    `json:"detected"`
	Provider *string `json:"provider"`
}

// evidence is where on a page a challenge gives itself away.
type evidence int

const (
	inTitle evidence = iota
	inURL
	// inFrame is the address of an iframe the visitor can see. Vendors load
	// their frames on ordinary pages too and keep them hidden until needed.
	inFrame
	// inMarkup and inText only count on a sparse page. A challenge replaces the
	// page; an article that mentions one does not.
	inMarkup
	inText
)

// sparsePage is the most text, in UTF-16 units, a page that is only a challenge shows.
const sparsePage = 1500

// challenge is one way a vendor stops a visitor. The first match wins.
type challenge struct {
	provider string
	where    evidence
	match    *regexp.Regexp
	// clears is a check of the browser that ends by itself; anything else
	// waits for a person.
	clears bool
}

var challenges = []challenge{
	{"cloudflare", inTitle, regexp.MustCompile(`^Just a moment\.\.\.$`), true},
	{"cloudflare", inMarkup, regexp.MustCompile(`/cdn-cgi/challenge-platform/\S+orchestrate`), true},
	{"cloudflare", inTitle, regexp.MustCompile(`^Attention Required! \| Cloudflare$`), false},
	{"ddos-guard", inTitle, regexp.MustCompile(`(?i)^DDoS-Guard$`), true},
	{"recaptcha", inFrame, regexp.MustCompile(`^https://www\.(google\.com|recaptcha\.net)/recaptcha/(api2|enterprise)/bframe`), false},
	{"google", inURL, regexp.MustCompile(`^https://(www\.)?google\.[a-z.]+/sorry/`), false},
	{"hcaptcha", inFrame, regexp.MustCompile(`^https://newassets\.hcaptcha\.com/captcha/v1/.*frame=challenge`), false},
	{"arkose", inFrame, regexp.MustCompile(`^https://[^/]+\.arkoselabs\.com/`), false},
	{"datadome", inFrame, regexp.MustCompile(`^https://[^/]+\.captcha-delivery\.com/interstitial/`), true},
	{"datadome", inFrame, regexp.MustCompile(`^https://[^/]+\.captcha-delivery\.com/`), false},
	{"perimeterx", inMarkup, regexp.MustCompile(`id="px-captcha"|captcha\.px-cdn\.net`), false},
	{"aws-waf", inMarkup, regexp.MustCompile(`\.awswaf\.com/\S+/captcha\.js`), false},
	{"aws-waf", inMarkup, regexp.MustCompile(`\.awswaf\.com/\S+/challenge\.js`), true},
	{"imperva", inFrame, regexp.MustCompile(`/_Incapsula_Resource`), false},
	{"imperva", inText, regexp.MustCompile(`Incapsula incident ID`), false},
	{"akamai", inText, regexp.MustCompile(`Reference\s*#\s*\d+\.[0-9a-f]+\.\d+\.[0-9a-f]+`), false},
	{"generic", inText, regexp.MustCompile(`(?i)unusual traffic|are you a robot|verify (that )?you are (a )?human|complete the security check|press & hold to confirm|pardon our interruption`), false},
}

// pageView is what a page shows a visitor.
type pageView struct {
	Title  string   `json:"title"`
	URL    string   `json:"url"`
	Frames []string `json:"frames"`
	HTML   string   `json:"html"`
	Text   string   `json:"text"`
}

const readPageView = `(() => {
  const seen = (el) => {
    const box = el.getBoundingClientRect();
    return box.width > 50 && box.height > 50 && box.bottom > 0 && box.right > 0
      && el.checkVisibility({ opacityProperty: true, visibilityProperty: true });
  };
  return {
    title: document.title.trim(),
    url: location.href,
    frames: Array.from(document.querySelectorAll('iframe')).filter(seen).map((f) => f.src),
    html: document.documentElement.outerHTML.slice(0, 200000),
    text: (document.body ? document.body.innerText : '').slice(0, 5000),
  };
})()`

func (v pageView) shows(c challenge) bool {
	switch c.where {
	case inTitle:
		return c.match.MatchString(v.Title)
	case inURL:
		return c.match.MatchString(v.URL)
	case inFrame:
		for _, src := range v.Frames {
			if c.match.MatchString(src) {
				return true
			}
		}
		return false
	}
	if utf16Len(v.Text) > sparsePage {
		return false
	}
	if c.where == inMarkup {
		return c.match.MatchString(v.HTML)
	}
	return c.match.MatchString(v.Title + "\n" + v.Text)
}

// challenge is the bot challenge the page shows, nil on an ordinary page.
func (v pageView) challenge() *challenge {
	for i := range challenges {
		if v.shows(challenges[i]) {
			return &challenges[i]
		}
	}
	return nil
}

func (c *challenge) detection() BotDetection {
	if c == nil {
		return BotDetection{}
	}
	return BotDetection{Detected: true, Provider: &c.provider}
}

func findChallenge(ctx context.Context, p *browserx.Page) (*challenge, error) {
	var v pageView
	if err := p.EvalJSON(ctx, readPageView, &v); err != nil {
		return nil, err
	}
	return v.challenge(), nil
}

// botDetection reports the challenge the page shows right now.
func (c *Controller) botDetection(ctx context.Context, p *browserx.Page) BotDetection {
	found, err := findChallenge(ctx, p)
	if err != nil {
		c.cfg.Log.Debug("browser: page could not be checked for a bot challenge", "error", err)
	}
	return found.detection()
}

// raised is the challenge an action brought up; an ordinary result omits it.
type raised struct {
	BotDetection *BotDetection `json:"botDetection,omitempty"`
}

func (c *Controller) raisedChallenge(ctx context.Context, p *browserx.Page) raised {
	if d := c.botDetection(ctx, p); d.Detected {
		return raised{&d}
	}
	return raised{}
}

const (
	challengePoll  = 500 * time.Millisecond
	challengePolls = 30
)

// settleChallenge gives a check that ends by itself the time to do so: loading
// the page again would only start it over. cleared reports that one did end.
func (c *Controller) settleChallenge(ctx context.Context, p *browserx.Page) (found BotDetection, cleared bool, err error) {
	current, err := findChallenge(ctx, p)
	if err != nil {
		return BotDetection{}, false, err
	}
	for i := 0; i < challengePolls && current != nil && current.clears; i++ {
		if err := c.cfg.Sleep(ctx, challengePoll); err != nil {
			return BotDetection{}, false, err
		}
		// The page cannot be read while the check hands over to the real one.
		if next, err := findChallenge(ctx, p); err == nil {
			current, cleared = next, next == nil
		}
	}
	return current.detection(), cleared, nil
}
