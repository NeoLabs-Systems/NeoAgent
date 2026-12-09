package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

const articlePage = `<!doctype html><html lang="en"><head><title>Tides explained</title>
<meta name="author" content="Ada Lovelace"></head><body>
<nav><a href="/">Home</a> <a href="/about">About</a></nav>
<article><h1>Tides explained</h1>
<p>The moon pulls on the oceans, and the water that bulges towards it is what we call high tide. This happens twice a day because the earth turns under two bulges.</p>
<p>Spring tides come at new and full moon, when sun and moon pull in the same line. Read the <a href="/charts">tide charts</a> for your coast.</p>
<p>Neap tides come in between, when the two pull at right angles and partly cancel each other out, so the range is small.</p>
</article><footer>Cookie settings</footer><script>track()</script></body></html>`

func extractBackend(t *testing.T, handler http.HandlerFunc) (*Backend, string) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(Deps{HTTP: &HTTPRequester{AllowPrivate: true, UserAgent: "test"}}), srv.URL
}

func runExtract(t *testing.T, b *Backend, urls ...any) []any {
	t.Helper()
	out, err := webExtract(context.Background(), &call{b: b, run: &Run{}, args: dyn.Map{"urls": urls}})
	if err != nil {
		t.Fatal(err)
	}
	return dyn.List(dyn.Get(out, "pages"))
}

func TestWebExtractReadsTheArticleAsMarkdown(t *testing.T) {
	b, base := extractBackend(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "/tides", http.StatusFound)
		case "/tides":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(articlePage))
		case "/notes.txt":
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte("  plain notes \n"))
		case "/file.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			w.Write([]byte("%PDF-1.7"))
		default:
			http.NotFound(w, r)
		}
	})
	pages := runExtract(t, b, base+"/old", base+"/notes.txt", base+"/file.pdf", base+"/gone")
	if len(pages) != 4 {
		t.Fatalf("%d pages", len(pages))
	}
	article := pages[0]
	content := dyn.Str(dyn.Get(article, "content"))
	if dyn.Str(dyn.Get(article, "title")) != "Tides explained" || dyn.Str(dyn.Get(article, "finalUrl")) != base+"/tides" {
		t.Fatalf("article %v", article)
	}
	for _, want := range []string{"high tide", "[tide charts](" + base + "/charts)"} {
		if !strings.Contains(content, want) {
			t.Errorf("content lacks %q:\n%s", want, content)
		}
	}
	for _, clutter := range []string{"Cookie settings", "track()", "About"} {
		if strings.Contains(content, clutter) {
			t.Errorf("content keeps %q:\n%s", clutter, content)
		}
	}
	if got := dyn.Str(dyn.Get(pages[1], "content")); got != "plain notes" {
		t.Errorf("text page %q", got)
	}
	if !strings.Contains(dyn.Str(dyn.Get(pages[2], "error")), "not a text page") {
		t.Errorf("pdf %v", pages[2])
	}
	if !strings.Contains(dyn.Str(dyn.Get(pages[3], "error")), "404") {
		t.Errorf("missing page %v", pages[3])
	}
}

func TestWebExtractRefusesPrivateAddressesAndBadInput(t *testing.T) {
	b := New(Deps{HTTP: &HTTPRequester{UserAgent: "test"}})
	pages := runExtract(t, b, "http://127.0.0.1:9/secret")
	if !strings.Contains(dyn.Str(dyn.Get(pages[0], "error")), "not permitted") {
		t.Fatalf("private address fetched: %v", pages[0])
	}
	out, _ := webExtract(context.Background(), &call{b: b, run: &Run{}, args: dyn.Map{"urls": []any{}}})
	if dyn.Str(dyn.Get(out, "error")) == "" {
		t.Fatal("empty urls accepted")
	}
}
