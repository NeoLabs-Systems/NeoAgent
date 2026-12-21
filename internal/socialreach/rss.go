package socialreach

import (
	"context"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/feeds"
)

type rssChannel struct {
	base
	http fetcher
}

func newRSS(f fetcher) *rssChannel { return &rssChannel{base{platforms["rss"]}, f} }

var feedLike = regexp.MustCompile(`(?:/feed\b|/rss\b|\.xml\b|atom)`)

func (c *rssChannel) canHandleURL(raw string) bool { return feedLike.MatchString(strings.ToLower(raw)) }

func (c *rssChannel) check(context.Context, int64) (obj, error) {
	s := c.baseStatus()
	s.set("activeBackend", "node_xml")
	s.set("message", "Reads RSS and Atom feeds with the built-in Node parser.")
	return s, nil
}

func (c *rssChannel) read(ctx context.Context, a readArgs) (any, error) {
	u, err := assertHTTPURL(a.get("url"))
	if err != nil {
		return nil, err
	}
	if u.Path == "" {
		u.Path = "/"
	}
	body, err := c.http.text(ctx, u.String(), fetchOptions{strict: true})
	if err != nil {
		return nil, err
	}
	feed := feeds.Parse(body)
	var title any
	if feed.Title != "" {
		title = feed.Title
	}
	entries := feed.Items
	if limit := normalizeLimit(a.get("limit"), 20, 100); len(entries) > limit {
		entries = entries[:limit]
	}
	items := []any{}
	for _, e := range entries {
		items = append(items, obj{
			{"title", e.Title}, {"url", e.URL},
			{"summary", compactText(e.Summary, 1200)},
			{"author", e.Author},
			{"publishedAt", e.PublishedAt},
		})
	}
	return obj{{"platform", c.ID}, {"url", u.String()}, {"title", title}, {"items", items}, {"source", "rss"}}, nil
}
