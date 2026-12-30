package browser

import (
	"strings"
	"testing"
)

func TestChallengesAPageShows(t *testing.T) {
	article := strings.Repeat("How sites ask whether you are a robot. ", 60)
	for name, c := range map[string]struct {
		view   pageView
		want   string
		clears bool
	}{
		"cloudflare check":         {pageView{Title: "Just a moment..."}, "cloudflare", true},
		"cloudflare check, German": {pageView{Title: "Nur einen Moment…", HTML: `<script>a.src='/cdn-cgi/challenge-platform/h/b/orchestrate/chl_page/v1?ray=9'</script>`}, "cloudflare", true},
		"cloudflare block":         {pageView{Title: "Attention Required! | Cloudflare"}, "cloudflare", false},
		"recaptcha puzzle":         {pageView{Text: article, Frames: []string{"https://www.google.com/recaptcha/enterprise/bframe?k=1"}}, "recaptcha", false},
		"google sorry page":        {pageView{URL: "https://www.google.com/sorry/index?continue=x"}, "google", false},
		"hcaptcha puzzle":          {pageView{Frames: []string{"https://newassets.hcaptcha.com/captcha/v1/a/static/hcaptcha.html#frame=challenge&id=0"}}, "hcaptcha", false},
		"arkose puzzle":            {pageView{Frames: []string{"https://client-api.arkoselabs.com/v2/x/enforcement.html"}}, "arkose", false},
		"datadome captcha":         {pageView{Frames: []string{"https://geo.captcha-delivery.com/captcha/?cid=1"}}, "datadome", false},
		"datadome check":           {pageView{Frames: []string{"https://geo.captcha-delivery.com/interstitial/?cid=1"}}, "datadome", true},
		"press and hold":           {pageView{HTML: `<div id="px-captcha"></div>`}, "perimeterx", false},
		"aws captcha":              {pageView{HTML: `<script src="https://a.b.awswaf.com/a/b/captcha.js"></script>`}, "aws-waf", false},
		"aws check":                {pageView{HTML: `<script src="https://a.b.awswaf.com/a/b/challenge.js"></script>`}, "aws-waf", true},
		"imperva":                  {pageView{Text: "Request unsuccessful. Incapsula incident ID: 1-2"}, "imperva", false},
		"akamai":                   {pageView{Text: "Access Denied Reference #18.2d351ab8.1557333295.a4e16ab"}, "akamai", false},
		"unknown vendor":           {pageView{Title: "Are you a robot?"}, "generic", false},

		"ordinary page":                    {view: pageView{Title: "Welcome", URL: "https://example.com", HTML: "<p>hello</p>", Text: "hello"}},
		"cloudflare script on a page":      {view: pageView{HTML: `<script src="/cdn-cgi/challenge-platform/scripts/jsd/main.js"></script>`}},
		"turnstile on a login form":        {view: pageView{HTML: `<input name="cf-turnstile-response">`}},
		"datadome script on a page":        {view: pageView{HTML: `<script src="https://js.datadome.co/tags.js"></script>`}},
		"recaptcha checkbox on a form":     {view: pageView{Frames: []string{"https://www.google.com/recaptcha/api2/anchor?k=1"}}},
		"hcaptcha checkbox on a form":      {view: pageView{Frames: []string{"https://newassets.hcaptcha.com/captcha/v1/a/static/hcaptcha.html#frame=checkbox&id=0"}}},
		"article about bot detection":      {view: pageView{Title: "Bot checks", Text: article, HTML: `<code>/cdn-cgi/challenge-platform/h/b/orchestrate</code>` + article}},
		"generic words only in a script":   {view: pageView{Text: "Sign in", HTML: `<script>t={robot:"are you a robot"}</script>`}},
		"a search about the sorry page":    {view: pageView{URL: "https://example.com/?q=https://www.google.com/sorry/"}},
		"a title that starts like a check": {view: pageView{Title: "Just a moment... in time"}},
	} {
		found := c.view.challenge()
		if d := found.detection(); d.Detected != (c.want != "") || d.Detected && *d.Provider != c.want {
			t.Errorf("%s: got %+v, want %q", name, found, c.want)
		} else if d.Detected && found.clears != c.clears {
			t.Errorf("%s: clears %v", name, found.clears)
		}
	}
}
