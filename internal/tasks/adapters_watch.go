package tasks

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/cloudsec"
	"github.com/NeoLabs-Systems/neoagent/internal/feeds"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// The web watch reads a public address on its own interval, without an
// account: a page's readable text, one value of a JSON answer, or the items
// of an RSS or Atom feed.

const (
	watchModePage = "page"
	watchModeJSON = "json"
	watchModeFeed = "feed"

	// watchExcerptChars bounds the page text a run is handed.
	watchExcerptChars = 6000
	// watchFeedItems bounds the new feed items one run is handed.
	watchFeedItems = 20
)

var watchModes = []string{watchModePage, watchModeJSON, watchModeFeed}

// watchConditions are the tests each mode offers: a page or feed is text, a
// JSON value may also be compared or read as a number.
var watchConditions = map[string]conditionTests{
	watchModePage: condContains,
	watchModeFeed: condContains,
	watchModeJSON: condEquals | condContains | condRange,
}

var webWatchAdapter = Adapter{
	Type: "web_watch", Label: "Web Page, Feed or API Changed",
	ConfigHint: `{ url: public http(s) address, mode?: "page" (default; the page's readable text) | "json" (one value of a JSON answer) | "feed" (new RSS or Atom items), ` +
		`path?: for json, "data.items.0.price" or "/data/items/0/price" (empty: the whole answer), ` +
		`contains?: text (page: fires when the page starts containing it; feed: only items containing it; json: the value contains it), ` +
		`equals?: json value, above?: number, below?: number, checkIntervalMinutes?: 5-1440 (default 15) }; ` +
		`without a condition every change fires; feed items need a publish date`,
	Validate: func(_ *validation, config *jsv.Object) (*jsv.Object, error) {
		address, err := requiredText(pick(config, "url", "address"), 2000, "The address to watch is required.")
		if err != nil {
			return nil, err
		}
		if check := cloudsec.DefaultChecker().Check(address); !check.Allowed {
			return nil, errors.New(check.Reason)
		}
		mode := strings.ToLower(trimText(config.Val("mode"), 10))
		if mode == "" {
			mode = watchModePage
		}
		if !slices.Contains(watchModes, mode) {
			return nil, fmt.Errorf("Watch mode must be one of: %s.", strings.Join(watchModes, ", "))
		}
		path := trimText(config.Val("path"), 300)
		if path != "" && mode != watchModeJSON {
			return nil, errors.New("A path applies only to the json mode.")
		}
		cond, err := readCondition(config, "equals", watchConditions[mode])
		if err != nil {
			return nil, err
		}
		out := jsv.NewObject().Set("url", address).Set("mode", mode).Set("path", path).
			Set("checkIntervalMinutes", float64(boundedInteger(pick(config, "checkIntervalMinutes", "check_interval_minutes"), 15, 5, 1440)))
		cond.writeTo(out, "equals", condEquals|condContains|condRange)
		return out, nil
	},
	Summarize: func(config *jsv.Object) string {
		host := jsv.Text(config.Val("url"))
		if u, err := url.Parse(host); err == nil && u.Host != "" {
			host = u.Host
		}
		var what string
		switch config.Val("mode") {
		case watchModeJSON:
			what = "JSON " + cmpText(jsv.Text(config.Val("path")), "answer")
		case watchModeFeed:
			what = "feed"
		default:
			what = "page"
		}
		return summaryParts("Watch", append([]any{host, what}, conditionOf(config, "equals").summary()...)...)
	},
	Poll: &Poll{
		IntervalMinutes: func(config *jsv.Object) float64 {
			if n := jsv.Number(config.Val("checkIntervalMinutes")); !math.IsNaN(n) && n > 0 {
				return n
			}
			return 15
		},
		Cursor: "list",
		FetchWeb: func(ctx context.Context, web Web, config *jsv.Object, checkpoint string, now time.Time) ([]Row, error) {
			switch config.Val("mode") {
			case watchModeJSON:
				return watchJSON(ctx, web, config, checkpoint, now)
			case watchModeFeed:
				return watchFeed(ctx, web, config, checkpoint)
			default:
				return watchPage(ctx, web, config, checkpoint, now)
			}
		},
		State: &StateSpec{EqualsKey: "equals", Read: watchedNow},
	},
}

func cmpText(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

var spaceRun = regexp.MustCompile(`\s+`)

// digest identifies a watched value; whitespace runs count as one space so
// reflowed text is no change.
func digest(text string) string {
	sum := sha256.Sum256([]byte(jsv.Trim(spaceRun.ReplaceAllString(text, " "))))
	return hex.EncodeToString(sum[:])[:24]
}

func watchPage(ctx context.Context, web Web, config *jsv.Object, checkpoint string, now time.Time) ([]Row, error) {
	page, err := web.Read(ctx, jsv.Text(config.Val("url")))
	if err != nil {
		return nil, err
	}
	cond := conditionOf(config, "equals")
	excerpt, truncated := page.Content, false
	if runes := []rune(excerpt); len(runes) > watchExcerptChars {
		excerpt, truncated = string(runes[:watchExcerptChars]), true
	}
	return edgeRows(cond.set(), cond.matches(page.Content), "page:"+digest(page.Content), checkpoint, jsv.ISO(now),
		event("web", "event", cmpText(when(cond.set(), "page_matched"), "page_changed"), "url", page.URL,
			"title", orNil(page.Title), "contains", orNil(cond.contains), "content", excerpt, "truncated", truncated)), nil
}

func watchJSON(ctx context.Context, web Web, config *jsv.Object, checkpoint string, now time.Time) ([]Row, error) {
	path := jsv.Text(config.Val("path"))
	resp, value, err := readJSONValue(ctx, web, config)
	if err != nil {
		return nil, err
	}
	text := valueText(value)
	cond := conditionOf(config, "equals")
	return edgeRows(cond.set(), cond.matches(text), "json:"+digest(text), checkpoint, jsv.ISO(now),
		event("web", "event", cmpText(when(cond.set(), "value_matched"), "value_changed"), "url", resp.URL,
			"path", orNil(path), "value", value)), nil
}

// readJSONValue fetches the watched value of a JSON answer.
func readJSONValue(ctx context.Context, web Web, config *jsv.Object) (WebResponse, any, error) {
	resp, err := fetchOK(ctx, web, jsv.Text(config.Val("url")))
	if err != nil {
		return resp, nil, err
	}
	doc, err := jsv.Decode([]byte(resp.Body))
	if err != nil {
		return resp, nil, errors.New("The address did not answer with JSON.")
	}
	path := jsv.Text(config.Val("path"))
	value, ok := jsonAt(doc, path)
	if !ok {
		return resp, nil, fmt.Errorf("The JSON answer has nothing at %q.", path)
	}
	return resp, value, nil
}

// watchedNow tells whether a page or JSON value passes the condition now.
func watchedNow(ctx context.Context, src stateSource, config *jsv.Object) (stateReading, error) {
	cond := conditionOf(config, "equals")
	if config.Val("mode") == watchModeJSON {
		_, value, err := readJSONValue(ctx, src.web, config)
		text := valueText(value)
		return stateReading{cond.matches(text), text}, err
	}
	page, err := src.web.Read(ctx, jsv.Text(config.Val("url")))
	return stateReading{cond.matches(page.Content), page.Title}, err
}

// watchFeed hands every item published after the checkpoint to one run, so a
// burst of posts is one run, not one each.
func watchFeed(ctx context.Context, web Web, config *jsv.Object, checkpoint string) ([]Row, error) {
	resp, err := fetchOK(ctx, web, jsv.Text(config.Val("url")))
	if err != nil {
		return nil, err
	}
	feed := feeds.Parse(resp.Body)
	if feed.Title == "" && len(feed.Items) == 0 {
		return nil, errors.New("The address did not answer with an RSS or Atom feed.")
	}
	contains := strings.ToLower(jsv.Text(config.Val("contains")))
	type entry struct {
		cursor string
		item   feeds.Item
	}
	var fresh []entry
	for _, item := range feed.Items {
		cursor := timeCursor(item.PublishedAt, item.ID)
		if cursor == "" || (checkpoint != "" && cursor <= checkpoint) {
			continue
		}
		if contains != "" && !strings.Contains(strings.ToLower(item.Title+"\n"+item.Summary), contains) {
			continue
		}
		fresh = append(fresh, entry{cursor, item})
	}
	if len(fresh) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(fresh, func(a, b entry) int { return localeCompare(a.cursor, b.cursor) })
	latest := fresh[len(fresh)-1]
	shown := fresh[max(0, len(fresh)-watchFeedItems):]
	items := make([]any, len(shown))
	for i, e := range shown {
		items[i] = jsv.NewObject().Set("title", e.item.Title).Set("url", e.item.URL).Set("author", orNil(e.item.Author)).
			Set("publishedAt", e.item.PublishedAt).Set("summary", jsv.Slice(jsv.Trim(spaceRun.ReplaceAllString(e.item.Summary, " ")), 600))
	}
	return []Row{{
		Fingerprint: latest.cursor, Timestamp: latest.item.PublishedAt,
		Context: event("web", "event", "feed_items", "url", resp.URL, "feed", orNil(feed.Title),
			"count", float64(len(fresh)), "items", items),
	}}, nil
}

// fetchOK fetches an address and refuses an answer that is not a success.
func fetchOK(ctx context.Context, web Web, address string) (WebResponse, error) {
	resp, err := web.Fetch(ctx, address)
	if err != nil {
		return resp, err
	}
	if resp.Status < 200 || resp.Status > 299 {
		return resp, fmt.Errorf("The address answered HTTP %d.", resp.Status)
	}
	return resp, nil
}

// jsonAt follows a path through decoded JSON: "a.b.0.c" or the JSON pointer
// "/a/b/0/c"; an empty path is the whole document.
func jsonAt(doc any, path string) (any, bool) {
	var keys []string
	switch {
	case path == "":
	case strings.HasPrefix(path, "/"):
		for _, k := range strings.Split(path[1:], "/") {
			keys = append(keys, strings.NewReplacer("~1", "/", "~0", "~").Replace(k))
		}
	default:
		keys = strings.Split(path, ".")
	}
	cur := doc
	for _, k := range keys {
		switch v := cur.(type) {
		case *jsv.Object:
			next, ok := v.Get(k)
			if !ok {
				return nil, false
			}
			cur = next
		case []any:
			i, err := strconv.Atoi(k)
			if err != nil || i < 0 || i >= len(v) {
				return nil, false
			}
			cur = v[i]
		default:
			return nil, false
		}
	}
	return cur, true
}
