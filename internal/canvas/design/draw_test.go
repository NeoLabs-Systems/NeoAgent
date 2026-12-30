package design

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guest/browser"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

// drawn is a module that draws with the browser of this machine.
func drawn(t *testing.T) *Module {
	t.Helper()
	c, err := browser.New(browser.Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Render(t.Context(), guestproto.RenderRequest{}); errors.Is(err, browser.ErrNoChromium) {
		t.Skip("no Chrome or Chromium installed")
	}
	return New(shelf{}, func(ctx context.Context, _ int64, req guestproto.RenderRequest) (*guestproto.Rendering, error) {
		return c.Render(ctx, req)
	})
}

type drawing struct {
	*Module
	src   canvas.Source
	built *canvas.Result
}

func (m *Module) open(t *testing.T, files canvas.Files) drawing {
	t.Helper()
	src := canvas.Source{Files: files}
	built, err := m.Build(t.Context(), src)
	if err != nil {
		t.Fatal(err)
	}
	return drawing{m, src, built}
}

func (d drawing) see(t *testing.T, view string) (image.Image, []canvas.Finding) {
	t.Helper()
	p, err := d.Picture(t.Context(), d.src, d.built, json.RawMessage(view))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(p.PNG))
	if err != nil {
		t.Fatal(err)
	}
	return img, p.Findings
}

func is(img image.Image, x, y int, want color.RGBA) bool {
	r, g, b, _ := img.At(x, y).RGBA()
	near := func(a uint32, b uint8) bool { return max(int(a>>8), int(b))-min(int(a>>8), int(b)) < 6 }
	return near(r, want.R) && near(g, want.G) && near(b, want.B)
}

var (
	red  = color.RGBA{R: 255}
	blue = color.RGBA{B: 255}
	lime = color.RGBA{G: 255}
)

func TestPicturesShowTheArtboards(t *testing.T) {
	t.Parallel()
	d := drawn(t).open(t, canvas.Files{
		"a.html": `<meta name="artboard" content="400x300"><style>body{margin:0;background:red}b{position:absolute;left:300px;top:200px;width:100px;height:100px;background:blue}:root.on b{background:lime}</style><b onclick="document.documentElement.classList.add('on')"></b>`,
		"b.html": `<meta name="artboard" content="600xauto"><style>body{margin:0}.top{height:100vh;background:red}.end{height:500px;background:blue}@media(max-width:400px){.top{background:lime}}</style><div class="top"></div><div class="end"></div>`,
	})
	all, found := d.see(t, "")
	if size := all.Bounds().Size(); size.X < 600 || size.X > pictureSide || size.Y > pictureSide {
		t.Errorf("the overview has %v", size)
	}
	if len(found) > 0 {
		t.Errorf("findings: %v", found)
	}
	one, _ := d.see(t, `{"artboard": "a.html"}`)
	if one.Bounds().Size() != image.Pt(400, 300) || !is(one, 10, 10, red) || !is(one, 350, 250, blue) {
		t.Errorf("one artboard comes as %v", one.Bounds())
	}
	if clicked, _ := d.see(t, `{"artboard": "a.html", "click": ["b"]}`); !is(clicked, 350, 250, lime) {
		t.Error("the click did nothing")
	}
	if piece, _ := d.see(t, `{"artboard": "a.html", "area": [300, 200, 100, 50]}`); piece.Bounds().Size() != image.Pt(300, 150) || !is(piece, 5, 5, blue) {
		t.Errorf("the piece comes as %v", piece.Bounds())
	}
	// 100vh is the height of a phone held to the page, not of the page itself.
	long, _ := d.see(t, `{"artboard": "b.html"}`)
	if size := long.Bounds().Size(); size.X != 533 || !is(long, 10, 1100, red) || !is(long, 10, 1200, blue) {
		t.Errorf("the long page comes as %v", size)
	}
	if narrow, _ := d.see(t, `{"artboard": "b.html", "width": 390}`); !is(narrow, 10, 10, lime) {
		t.Error("the page does not know that it is narrow")
	}
	if _, err := d.Picture(t.Context(), d.src, d.built, json.RawMessage(`{"artboard": "a.html", "click": [".nothing"]}`)); err == nil || !strings.Contains(err.Error(), ".nothing") {
		t.Errorf("a click on nothing: %v", err)
	}
}

func TestMistakesThatOnlyShowWhenDrawn(t *testing.T) {
	t.Parallel()
	d := drawn(t).open(t, canvas.Files{"index.html": `<meta name="artboard" content="800x600">
<style>body { margin: 0; font: 20px Inter } p, div { position: absolute; margin: 0; left: 40px }</style>
<p style="top: 20px; left: 700px; white-space: nowrap">Runs over the edge of it all</p>
<p style="top: 60px; color: #ccc">Pale words</p>
<p style="top: 100px; width: 60px; height: 24px; overflow: hidden; white-space: nowrap">Much too long</p>
<p style="top: 200px">One on</p><p style="top: 204px">the other</p>
<p style="top: 260px">Below</p><div style="top: 250px; width: 200px; height: 60px; background: #333"></div>
<p style="top: 340px; font-size: 7px">Tiny</p>
<p style="top: 380px; font-family: Poppins">Another font</p>
<script src="app.js"></script><script>
nothing()</script>
<p style="top: 440px; font-size: 40px; line-height: .8">Tight lines<br>are fine</p>
<p style="top: 520px; left: -9999px">For screen readers</p>`, "app.js": "let a = 1;\n\nmissing(a);"})
	_, found := d.see(t, "")
	var got []string
	for _, f := range found {
		got = append(got, f.Where+" "+f.Kind)
	}
	slices.Sort(got)
	want := []string{"app.js:3 script", "index.html:11 script", "index.html:3 outside", "index.html:4 contrast", "index.html:5 cut", "index.html:6 overlap", "index.html:7 covered", "index.html:8 small", "index.html:9 font"}
	if !slices.Equal(got, want) {
		t.Errorf("found %q\nwanted %q\n%v", got, want, found)
	}
}

func TestFilesComeInFullSize(t *testing.T) {
	t.Parallel()
	d := drawn(t).open(t, canvas.Files{
		"card.html":  `<meta name="artboard" content="85x55mm"><p>x`,
		"phone.html": `<meta name="artboard" content="390x844"><p>x`,
		"post.html":  `<meta name="artboard" content="1080x1350"><p>x`,
		"site.html":  `<meta name="artboard" content="1200xauto"><style>body{margin:0}</style><div style="height:2000px">x</div>`,
	})
	save := func(format, part string) []byte {
		out, err := d.Export(t.Context(), d.src, d.built, canvas.ExportRequest{Format: format, Part: part})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for part, want := range map[string]image.Point{
		"card.html": {1006, 650}, "phone.html": {1170, 2532}, "post.html": {1080, 1350}, "site.html": {1200, 2000},
	} {
		img, err := png.DecodeConfig(bytes.NewReader(save("png", part)))
		if err != nil {
			t.Fatal(err)
		}
		if got := image.Pt(img.Width, img.Height); max(got.X-want.X, want.X-got.X, got.Y-want.Y, want.Y-got.Y) > 4 {
			t.Errorf("%s is saved with %v, wanted %v", part, got, want)
		}
	}
	pdf := save("pdf", "")
	if pages := bytes.Count(pdf, []byte("/Type /Page\n")); pages != 4 {
		t.Errorf("the PDF has %d pages", pages)
	}
	if !bytes.Contains(pdf, []byte("/MediaBox [0 0 810 1013")) && !bytes.Contains(pdf, []byte("/MediaBox [0 0 810 1012")) {
		t.Error("the PDF has no page of the size of the post")
	}
}

func TestWithoutABrowserTheDesignStillWorks(t *testing.T) {
	t.Parallel()
	m := New(shelf{}, func(context.Context, int64, guestproto.RenderRequest) (*guestproto.Rendering, error) {
		return nil, errors.New("there is no cloud computer to draw it on")
	})
	d := m.open(t, canvas.Files{"index.html": "<p>x"})
	_, err := m.Picture(t.Context(), d.src, d.built, nil)
	var mistake *canvas.SourceError
	if !errors.As(err, &mistake) || !strings.Contains(err.Error(), "no cloud computer") {
		t.Errorf("the reason is lost: %v", err)
	}
	if _, err := m.Export(t.Context(), d.src, d.built, canvas.ExportRequest{Format: "html"}); err != nil {
		t.Errorf("a web page needs no browser: %v", err)
	}
}
