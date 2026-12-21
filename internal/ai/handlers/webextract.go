package handlers

import (
	"context"
	"fmt"
	"mime"
	"net/url"
	"strings"
	"sync"

	"codeberg.org/readeck/go-readability/v2"
	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"golang.org/x/net/html"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

// The web_extract tool: the readable part of a few web pages as Markdown,
// fetched with http_request's checks (public addresses only, every redirect
// hop checked) so the model reads an article instead of its raw HTML.

const (
	extractMaxURLs      = 5
	extractMaxPageBytes = 5 * 1024 * 1024
	// extractMaxChars bounds one page's Markdown; what the model is not shown
	// of it stays readable through the retained full result.
	extractMaxChars = 100_000
)

func webExtract(ctx context.Context, c *call) (any, error) {
	var urls []string
	for _, v := range dyn.List(c.args["urls"]) {
		if s := strings.TrimSpace(dyn.String(v)); s != "" {
			urls = append(urls, s)
		}
	}
	if len(urls) == 0 || len(urls) > extractMaxURLs {
		return errResult(fmt.Sprintf("urls must list 1 to %d page addresses.", extractMaxURLs)), nil
	}
	fetcher := &HTTPRequester{}
	if c.b.d.HTTP != nil {
		fetcher = c.b.d.HTTP
	}
	pages := make([]any, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pages[i] = fetcher.Extract(ctx, u)
		}()
	}
	wg.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return dyn.Map{"count": float64(len(pages)), "pages": pages}, nil
}

// Extract fetches one page and reduces it to its readable content: url,
// finalUrl when redirected, title and the other metadata found, content, and
// truncated; or error.
func (h *HTTPRequester) Extract(ctx context.Context, address string) dyn.Map {
	fetcher := *h
	fetcher.MaxResponseBytes = extractMaxPageBytes
	return extractPage(ctx, &fetcher, address)
}

// extractPage fetches one address and reduces it to its readable content.
func extractPage(ctx context.Context, fetcher *HTTPRequester, address string) dyn.Map {
	page := dyn.Map{"url": address}
	resp, err := fetcher.Do(ctx, dyn.Map{"url": address, "headers": dyn.Map{
		"accept": "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.5",
	}})
	if err != nil {
		page["error"] = err.Error()
		return page
	}
	final := dyn.Str(resp["finalUrl"])
	if final != address {
		page["finalUrl"] = final
	}
	if status, _ := dyn.Float(resp["status"]); status >= 400 {
		page["error"] = fmt.Sprintf("The page answered HTTP %d.", int(status))
		return page
	}
	body := dyn.Str(resp["body"])
	mediaType, _, _ := mime.ParseMediaType(dyn.Str(dyn.Get(resp, "headers", "content-type")))
	var doc pageDoc
	switch {
	case mediaType == "text/html" || mediaType == "application/xhtml+xml" || (mediaType == "" && looksLikeHTML(body)):
		doc, err = readable(body, final)
		if err != nil {
			page["error"] = err.Error()
			return page
		}
	case strings.HasPrefix(mediaType, "text/") || mediaType == "application/json" || strings.HasSuffix(mediaType, "+json") ||
		strings.HasSuffix(mediaType, "+xml") || mediaType == "application/xml":
		doc.content = strings.TrimSpace(body)
	default:
		page["error"] = fmt.Sprintf("This is not a text page (%s). Download it or open it in the browser instead.", mediaType)
		return page
	}
	truncated := resp["truncated"] == true
	if runes := []rune(doc.content); len(runes) > extractMaxChars {
		doc.content, truncated = string(runes[:extractMaxChars]), true
	}
	for key, value := range map[string]string{"title": doc.title, "byline": doc.byline, "site": doc.site,
		"published": doc.published, "language": doc.language} {
		if value != "" {
			page[key] = value
		}
	}
	page["content"] = doc.content
	if truncated {
		page["truncated"] = true
	}
	return page
}

type pageDoc struct {
	title, byline, site, published, language, content string
}

var errNoReadableContent = errRequest{"The page has no readable text; it may need JavaScript, so open it in the browser instead."}

// readable is an HTML page's main content as Markdown with absolute links.
// A page Readability finds no article in is converted whole.
func readable(body, pageURL string) (pageDoc, error) {
	root, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return pageDoc{}, err
	}
	base, _ := url.Parse(pageURL)
	var doc pageDoc
	node := root
	if article, err := readability.FromDocument(root, base); err == nil && article.Node != nil {
		node = article.Node
		doc.title, doc.byline, doc.site, doc.language = article.Title(), article.Byline(), article.SiteName(), article.Language()
		if t, err := article.PublishedTime(); err == nil {
			doc.published = t.UTC().Format("2006-01-02")
		}
	}
	markdown, err := htmltomarkdown.ConvertNode(node, converter.WithDomain(pageURL))
	if err != nil {
		return pageDoc{}, err
	}
	doc.content = strings.TrimSpace(string(markdown))
	if doc.content == "" {
		return pageDoc{}, errNoReadableContent
	}
	return doc, nil
}

func looksLikeHTML(body string) bool {
	head := strings.ToLower(strings.TrimSpace(body[:min(len(body), 512)]))
	return strings.HasPrefix(head, "<!doctype html") || strings.Contains(head, "<html")
}
