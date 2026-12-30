package fileview

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTypeOf(t *testing.T) {
	for name, want := range map[string]string{
		"a.CSV": "text/csv; charset=utf-8", "b.md": "text/markdown; charset=utf-8", "c.PNG": "image/png", "d.unknownending": "application/octet-stream", "Makefile": "application/octet-stream",
		"e.ts": "text/plain; charset=utf-8", "f.js": "text/plain; charset=utf-8",
	} {
		if got := TypeOf(name); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}

// What an agent wrote must not run with the rights of the app that shows it.
func TestAFileCannotActAsTheApp(t *testing.T) {
	for name, guarded := range map[string]bool{
		"page.html": true, "drawing.svg": true, "feed.xml": true, "notes.md": true, "data.bin": true,
		"photo.png": false, "report.pdf": false, "voice.mp3": false, "notes.txt": false, "script.js": false,
	} {
		w := httptest.NewRecorder()
		Serve(w, httptest.NewRequest("GET", "/", nil), File{Name: name, Content: strings.NewReader("<script>1</script>")})
		if policy := w.Header().Get("Content-Security-Policy"); strings.Contains(policy, "sandbox") != guarded {
			t.Errorf("%s: policy %q", name, policy)
		}
	}
	w := httptest.NewRecorder()
	Serve(w, httptest.NewRequest("GET", "/?download=1", nil), File{Name: "Übersicht.csv", Content: strings.NewReader("a,b")})
	if got := w.Header().Get("Content-Disposition"); got != "attachment; filename*=utf-8''%C3%9Cbersicht.csv" {
		t.Error(got)
	}
}

func TestSmallPictures(t *testing.T) {
	picture := func(alpha uint8) []byte {
		img := image.NewNRGBA(image.Rect(0, 0, 200, 100))
		for i := range 200 * 100 {
			img.SetNRGBA(i%200, i/200, color.NRGBA{200, 40, 40, alpha})
		}
		var out bytes.Buffer
		if err := png.Encode(&out, img); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	for _, c := range []struct {
		name, query, contentType string
		content                  []byte
		width, height            int
	}{
		{"scaled", "?width=50", "image/jpeg", picture(255), 50, 25},
		{"with holes", "?width=50", "image/png", picture(100), 50, 25},
		{"already small", "?width=400", "image/png", picture(255), 200, 100},
		{"as it is", "", "image/png", picture(255), 200, 100},
	} {
		w := httptest.NewRecorder()
		Serve(w, httptest.NewRequest("GET", "/"+c.query, nil), File{Name: "a.png", Content: bytes.NewReader(c.content)})
		got, _, err := image.DecodeConfig(w.Body)
		if err != nil || got.Width != c.width || got.Height != c.height || w.Header().Get("Content-Type") != c.contentType {
			t.Errorf("%s: %v %+v %s", c.name, err, got, w.Header().Get("Content-Type"))
		}
	}
	// One that cannot be drawn is given as it is.
	w := httptest.NewRecorder()
	Serve(w, httptest.NewRequest("GET", "/?width=50", nil), File{Name: "a.png", Content: strings.NewReader("no picture")})
	if w.Body.String() != "no picture" {
		t.Error(w.Body.String())
	}
}
