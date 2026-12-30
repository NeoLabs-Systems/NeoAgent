package browser

import (
	"bytes"
	"context"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

func renderer(t *testing.T) *Controller {
	t.Helper()
	c := &Controller{cfg: Config{Getenv: os.Getenv}}
	if c.executable() == "" {
		t.Skip("no Chrome or Chromium installed")
	}
	return c
}

func TestRenderDrawsAPageWithoutTheUsersBrowserOrTheNetwork(t *testing.T) {
	t.Parallel()
	c := renderer(t)
	asked := make(chan string, 1)
	outside := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { asked <- r.URL.Path }))
	defer outside.Close()
	page := `<!doctype html><title>one</title><style>body{margin:0;background:#fc0}</style>
<img src="` + strings.Replace(outside.URL, "127.0.0.1", "localhost", 1) + `/pixel">
<script>setTimeout(() => { document.title = 'later' }, 3000)</script>`

	drawn, err := c.Render(context.Background(), guestproto.RenderRequest{Files: map[string]string{"a.html": page}, Open: "a.html", Width: 320, Height: 200, Scale: 2})
	if err != nil {
		t.Fatal(err)
	}
	picture, err := png.Decode(bytes.NewReader(drawn.Content))
	if err != nil {
		t.Fatal(err)
	}
	if size := picture.Bounds().Size(); size.X != 640 || size.Y != 400 {
		t.Errorf("the picture is %v", size)
	}
	if !strings.Contains(drawn.Page, "<title>later</title>") {
		t.Errorf("the page's timers did not run: %s", drawn.Page)
	}
	select {
	case path := <-asked:
		t.Errorf("the page reached the network: %s", path)
	default:
	}

	pdf, err := c.Render(context.Background(), guestproto.RenderRequest{Files: map[string]string{"a.html": page}, Open: "a.html", Width: 320, Height: 200, PDF: true})
	if err != nil || !bytes.HasPrefix(pdf.Content, []byte("%PDF")) {
		t.Errorf("PDF: %v", err)
	}
}

func TestRenderRefusesWhatIsNotAPage(t *testing.T) {
	t.Parallel()
	c := renderer(t)
	for name, req := range map[string]guestproto.RenderRequest{
		"a path":  {Files: map[string]string{"../a.html": "x"}, Open: "a.html", Width: 10, Height: 10},
		"no size": {Files: map[string]string{"a.html": "x"}, Open: "a.html"},
		"a wall":  {Files: map[string]string{"a.html": "x"}, Open: "a.html", Width: maxRenderSide + 1, Height: 10},
	} {
		if _, err := c.Render(context.Background(), req); err == nil {
			t.Errorf("%s was drawn", name)
		}
	}
}
