package photo

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/studio"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/video"
)

// shelf has the files of a user.
type shelf map[string][]byte

func (s shelf) Read(_ context.Context, userID int64, reference string) ([]byte, error) {
	if content, ok := s[reference]; ok && userID == 1 {
		return content, nil
	}
	return nil, os.ErrNotExist
}

func plate(name string, middle render.Vec, paint string) render.Body {
	points := []render.Vec{{-5, -5, 0}, {5, -5, 0}, {5, 5, 0}, {-5, 5, 0}}
	for i := range points {
		points[i] = points[i].Add(middle)
	}
	return render.Body{Name: name, Points: points, Triangles: []uint32{0, 1, 2, 0, 2, 3}, Color: paint}
}

// signal is a red and a green plate. With a motion the red one goes up.
func signal(moves bool) Thing {
	out := Thing{Bodies: []render.Body{plate("stop", render.Vec{-8, 0, 0}, "#c02020"), plate("go", render.Vec{8, 0, 0}, "#20a030")},
		Groups: []string{"", "light"}, From: studio.Angle{Above: 70}}
	if moves {
		out.Motion = &Motion{Until: 2, Seconds: 0.5, Places: func(at float64) []render.Place {
			up := render.Still
			up.Shift = render.Vec{0, 0, 10 * at}
			return []render.Place{up, render.Still}
		}}
	}
	return out
}

func export(t *testing.T, thing Thing, format, words string) (*canvas.Output, error) {
	t.Helper()
	req := canvas.ExportRequest{Format: format, Progress: func(float64) {}}
	if words != "" {
		req.Render = json.RawMessage(words)
	}
	return Photographer{Files: shelf{"wall.jpg": wall(t, 1), "turned.jpg": wall(t, 6), "notes.txt": []byte("no picture")}}.Export(t.Context(), 1, thing, req)
}

// shown is the picture that words give.
func shown(t *testing.T, thing Thing, words string) *image.NRGBA {
	t.Helper()
	out, err := export(t, thing, "png", words)
	if err != nil {
		t.Fatalf("%s: %v", words, err)
	}
	if !bytes.Equal(out.Content, out.Picture) {
		t.Error("the agent sees something else than what it made")
	}
	return opened(t, out.Content)
}

func opened(t *testing.T, content []byte) *image.NRGBA {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if flat, ok := img.(*image.NRGBA); ok {
		return flat
	}
	out := image.NewNRGBA(img.Bounds())
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			out.Set(x, y, img.At(x, y))
		}
	}
	return out
}

// wall is a photo that is blue above and yellow below, held in some way.
func wall(t *testing.T, turn uint16) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			up := y < 16
			if turn == 6 { // the camera was turned to the left, so its upper side is at the left
				up = x < 16
			}
			c := color.NRGBA{230, 200, 40, 255}
			if up {
				c = color.NRGBA{30, 60, 200, 255}
			}
			img.Set(x, y, c)
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, nil); err != nil {
		t.Fatal(err)
	}
	notes := append([]byte("Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00"), byte(turn), 0, 0, 0, 0, 0, 0, 0)
	segment := append(binary.BigEndian.AppendUint16([]byte{0xff, 0xe1}, uint16(len(notes)+2)), notes...)
	return slices.Concat(out.Bytes()[:2], segment, out.Bytes()[2:])
}

func red(c color.NRGBA) bool    { return int(c.R) > max(int(c.G), int(c.B))+40 }
func green(c color.NRGBA) bool  { return int(c.G) > max(int(c.R), int(c.B))+40 }
func blue(c color.NRGBA) bool   { return int(c.B) > max(int(c.R), int(c.G))+40 }
func yellow(c color.NRGBA) bool { return min(int(c.R), int(c.G)) > int(c.B)+60 }

// count is how many pixels are like this, and share how much of the picture that is.
func count(img *image.NRGBA, like func(color.NRGBA) bool) (n int) {
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if like(img.NRGBAAt(x, y)) {
				n++
			}
		}
	}
	return n
}

func share(img *image.NRGBA, like func(color.NRGBA) bool) float64 {
	return float64(count(img, like)) / float64(img.Rect.Dx()*img.Rect.Dy())
}

func TestWordsOfAPicture(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	thing := signal(false)
	plain := shown(t, thing, `{"size": [120, 90]}`)
	if plain.Rect.Size() != image.Pt(120, 90) || share(plain, red) < 0.05 || share(plain, green) < 0.05 {
		t.Errorf("a plain one has %v pixels, %.2f red and %.2f green", plain.Rect.Size(), share(plain, red), share(plain, green))
	}
	if img := shown(t, thing, `{"size": [120, 90], "only": "stop"}`); share(img, red) < 0.2 || share(img, green) > 0 {
		t.Errorf("only one plate: %.2f red and %.2f green", share(img, red), share(img, green))
	}
	if img := shown(t, thing, `{"size": [120, 90], "focus": ["light"]}`); share(img, green) < 2*share(plain, green) {
		t.Errorf("close to the green plate there is %.2f green", share(img, green))
	}
	// The point is on the left edge of the green plate.
	if img := shown(t, thing, `{"size": [120, 90], "focus": [3, 0, 0], "zoom": 8, "from": [0, 50]}`); share(img, red) > 0 ||
		share(img.SubImage(image.Rect(0, 0, 58, 90)).(*image.NRGBA), green) > 0 || share(img.SubImage(image.Rect(62, 0, 120, 90)).(*image.NRGBA), green) < 0.99 {
		t.Errorf("close to a point there is %.2f green", share(img, green))
	}
	if img := shown(t, thing, `{"size": [120, 90], "only": null, "focus": null, "background": null}`); !bytes.Equal(img.Pix, plain.Pix) {
		t.Error("nothing is not the same as leaving it out")
	}
	if img := shown(t, thing, `{"size": [120, 90], "zoom": 0.5, "from": "top", "place": [0.5, 0.8]}`); share(img, red) > share(plain, red)/2 || !(share(img.SubImage(image.Rect(0, 0, 120, 45)).(*image.NRGBA), red) == 0) {
		t.Errorf("small and low: %.2f red", share(img, red))
	}
	if img := shown(t, thing, `{"size": [120, 90], "background": "transparent"}`); img.NRGBAAt(1, 1).A > 8 {
		t.Errorf("the corner is %v", img.NRGBAAt(1, 1))
	}
	if img := shown(t, thing, `{"size": [120, 90], "background": ["#3060d0", "#e0c030"], "from": [0, 8]}`); !blue(img.NRGBAAt(3, 3)) || !yellow(img.NRGBAAt(3, 86)) {
		t.Errorf("from blue to yellow: %v, %v", img.NRGBAAt(3, 3), img.NRGBAAt(3, 86))
	}
	for _, name := range []string{"wall.jpg", "turned.jpg"} {
		if img := shown(t, thing, `{"size": [90, 90], "background": "`+name+`"}`); !blue(img.NRGBAAt(4, 4)) || !blue(img.NRGBAAt(85, 4)) || !yellow(img.NRGBAAt(4, 85)) {
			t.Errorf("%s: %v, %v, %v", name, img.NRGBAAt(4, 4), img.NRGBAAt(85, 4), img.NRGBAAt(4, 85))
		}
	}
	for name := range moods {
		shown(t, thing, `{"size": [64, 64], "light": "`+name+`"}`)
	}
}

func TestMistakesAreExplained(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ format, words, says string }{
		{"png", `{"colour": "red"}`, "background and light"},
		{"png", `{"from": "moon"}`, "iso-back"},
		{"png", `{"from": [1, 2, 3]}`, "degrees around"},
		{"png", `{"from": [0, 120]}`, "-90 to 90"},
		{"png", `{"zoom": 50}`, "0.1 to 20"},
		{"png", `{"place": [3, 0]}`, "from 0 to 1"},
		{"png", `{"size": [9000, 9000]}`, "3840"},
		{"mp4", `{"size": [3840, 2160]}`, "1920"},
		{"mp4", `{"seconds": 600}`, "60"},
		{"png", `{"light": "neon"}`, "soft"},
		{"png", `{"only": ["lid"]}`, "stop, go"},
		{"png", `{"focus": "lid"}`, "stop, go"},
		{"png", `{"focus": [1, 2]}`, "[x, y, z]"},
		{"png", `{"at": 0.5}`, "nothing moves"},
		{"png", `{"seconds": 3}`, "mp4"},
		{"png", `{"background": "gone.jpg"}`, "gone.jpg"},
		{"png", `{"background": "notes.txt"}`, "path of a picture"},
		{"png", `{"background": ["#fff", "wall.jpg"]}`, "two colors"},
		{"mp4", `{"background": "transparent"}`, "color"},
	} {
		var mistake *canvas.SourceError
		if _, err := export(t, signal(false), c.format, c.words); !errors.As(err, &mistake) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s gave %v, want something about %q", c.words, err, c.says)
		}
	}
	if _, err := export(t, signal(true), "png", `{"at": 3}`); err == nil || !strings.Contains(err.Error(), "0 to 2") {
		t.Errorf("a moment after the end: %v", err)
	}
}

func TestFilm(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	out, err := export(t, signal(true), "mp4", `{"size": [97, 65]}`)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out.Content[:32], []byte("ftyp")) {
		t.Errorf("the film begins with %q", out.Content[:32])
	}
	sheet := opened(t, out.Picture)
	if size := sheet.Rect.Size(); size != image.Pt(3*96, 2*64) {
		t.Errorf("its moments are on %v", size)
	}
	// The red plate comes nearer to the camera from the first moment to the last.
	first, last := sheet.SubImage(image.Rect(0, 0, 96, 64)).(*image.NRGBA), sheet.SubImage(image.Rect(192, 64, 288, 128)).(*image.NRGBA)
	if count(last, red) <= count(first, red) {
		t.Errorf("the plate has %d pixels at first and %d at last", count(first, red), count(last, red))
	}
}

func TestDraft(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	draft := func(words string) image.Point {
		raw, err := Photographer{}.Draft(t.Context(), 1, signal(false), json.RawMessage(words))
		if err != nil {
			t.Fatal(err)
		}
		return opened(t, raw).Rect.Size()
	}
	if size := draft(`{}`); size != image.Pt(960, 720) {
		t.Errorf("a draft has %v", size)
	}
	if size := draft(`{"seconds": 4, "size": [1080, 1920]}`); size != image.Pt(1440, 2*853) {
		t.Errorf("the moments of a high film are on %v", size)
	}
}

// Without words something happens in a film: a thing turns around once, or goes through
// its motion before a camera that stands still.
func TestSeries(t *testing.T) {
	t.Parallel()
	series := func(thing Thing, words string, count int) []take {
		w, err := read(json.RawMessage(words))
		if err != nil {
			t.Fatal(err)
		}
		s, err := Photographer{}.scene(t.Context(), 1, thing, w, true)
		if err != nil {
			t.Fatal(err)
		}
		return s.series(count)
	}
	// The last picture is one before the first, so that it can run in a circle.
	if got := series(signal(false), ``, 4); got[0].angle.Around != 0 || got[1].angle.Around != 90 || got[3].angle.Around != 270 {
		t.Errorf("the usual film goes along %+v", got)
	}
	got := series(signal(true), ``, 3)
	if got[0].angle != got[2].angle || got[1].places[0].Shift[2] != 10 || got[2].places[0].Shift[2] != 20 {
		t.Errorf("the motion goes along %+v", got)
	}
	got = series(signal(false), `{"from": "front", "to": [60, 40]}`, 5)
	if got[4].angle != (studio.Angle{Around: 60, Above: 40}) || got[1].angle.Around >= 15 || got[2].angle.Around != 30 {
		t.Errorf("from side to side goes along %+v", got)
	}
}

func TestFilmThatTakesTooLong(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
	defer cancel()
	if err := inTime(ctx, time.Minute); err != nil {
		t.Errorf("a minute of an hour: %v", err)
	}
	if err := inTime(ctx, 3*time.Hour); err == nil || !strings.Contains(err.Error(), "180 minutes") {
		t.Errorf("three hours in one: %v", err)
	}
	if err := inTime(t.Context(), 3*time.Hour); err != nil {
		t.Errorf("without an end: %v", err)
	}
}

// TestGuideTeachesTheWords checks that the guide and the words are the same.
func TestGuideTeachesTheWords(t *testing.T) {
	t.Parallel()
	var have, taught []string
	for field := range reflect.TypeFor[Words]().Fields() {
		have = append(have, field.Tag.Get("json"))
	}
	for _, m := range regexp.MustCompile("(?:- |\\. )`([a-z]+)` —").FindAllStringSubmatch(Guide, -1) {
		taught = append(taught, m[1])
	}
	slices.Sort(have)
	slices.Sort(taught)
	if !slices.Equal(have, taught) {
		t.Errorf("there is %v, the guide has %v", have, taught)
	}
	for _, names := range [][]string{slices.Collect(maps.Keys(render.Sides)), slices.Collect(maps.Keys(moods))} {
		for _, name := range names {
			if !regexp.MustCompile(`\b` + name + `\b`).MatchString(Guide) {
				t.Errorf("the guide does not mention %s", name)
			}
		}
	}
}

func TestExports(t *testing.T) {
	t.Parallel()
	if !Takes("png") || !Takes("mp4") || Takes("glb") {
		t.Error("it does not know what it makes")
	}
	if e := Exports[1]; e.ContentType != video.Type || !e.Rendered {
		t.Errorf("a film is %+v", e)
	}
}
