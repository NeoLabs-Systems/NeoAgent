package look

import (
	"bytes"
	"encoding/json"
	"image/png"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
)

func drawing(t *testing.T, b Board, view string) []byte {
	t.Helper()
	data, err := Picture(t.Context(), b, json.RawMessage(view))
	if err != nil {
		t.Fatalf("%s: %v", view, err)
	}
	return data
}

func TestPicturesAreTheSameEveryTime(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	b := example(t, "climate-breakout")
	for _, view := range []string{`{}`, `{"show":"circuit"}`} {
		if !bytes.Equal(drawing(t, b, view), drawing(t, b, view)) {
			t.Errorf("%s looks different every time", view)
		}
	}
}

func TestPictures(t *testing.T) {
	t.Parallel()
	b := example(t, "climate-breakout")
	views := []string{
		`{}`, `{"show":"photo"}`, `{"show":"back"}`, `{"show":"copper"}`, `{"show":"copper-back"}`, `{"show":"circuit"}`,
		`{"show":"pads","part":"U2"}`, `{"part":"U2"}`, `{"net":"SDA"}`, `{"show":"copper","net":"SDA"}`,
	}
	for _, view := range views {
		t.Run(view, func(t *testing.T) {
			if view != "{}" { // which has the most in it
				canvastest.SkipUnderRace(t)
			}
			t.Parallel()
			img, err := png.Decode(bytes.NewReader(drawing(t, b, view)))
			if err != nil {
				t.Fatal(err)
			}
			colors := map[string]bool{}
			size := img.Bounds()
			for y := 0; y < size.Dy(); y += 7 {
				for x := 0; x < size.Dx(); x += 7 {
					r, g, b, _ := img.At(x, y).RGBA()
					colors[string([]byte{byte(r >> 12), byte(g >> 12), byte(b >> 12)})] = true
				}
			}
			if size.Dx() < 600 || size.Dy() < 400 || len(colors) < 5 {
				t.Errorf("a picture of %v with %d colors", size, len(colors))
			}
		})
	}
}

func TestWrongViewsSayWhatThereIs(t *testing.T) {
	b := example(t, "climate-breakout")
	for view, want := range map[string]string{
		`{"show":"top"}`:               "copper-back",
		`{"show":"pads"}`:              "part",
		`{"part":"U9"}`:                "U2",
		`{"net":"MISO"}`:               "SDA",
		`{"show":"photo","net":"SDA"}`: "copper",
		`{"zoom":3}`:                   "zoom",
	} {
		if _, err := Picture(t.Context(), b, json.RawMessage(view)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, without %q", view, err, want)
		}
	}
}
