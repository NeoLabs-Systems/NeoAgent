package studio

import (
	"context"
	"errors"
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// sheetOf is a square of a color that lies at a height and looks up.
func sheetOf(middle render.Vec, half float64, paint string) render.Body {
	points := []render.Vec{{-half, -half, 0}, {half, -half, 0}, {half, half, 0}, {-half, half, 0}}
	for i := range points {
		points[i] = points[i].Add(middle)
	}
	return render.Body{Points: points, Triangles: []uint32{0, 1, 2, 0, 2, 3}, Color: paint}
}

// take is a quick picture from an angle.
func take(t *testing.T, bodies []render.Body, from render.Angle, change func(*Shot)) *image.NRGBA {
	t.Helper()
	var points []render.Vec
	for _, b := range bodies {
		points = append(points, b.Points...)
	}
	size := image.Pt(120, 90)
	shot := Shot{Set: NewSet(bodies), Light: Soft, Backdrop: Plain("#e8e8e8"), Size: size, Quality: Quick,
		Camera: Framed(points, []render.Angle{from}, Lens{Length: 70, Zoom: 1, Place: [2]float64{0.5, 0.5}}, size)[0]}
	if change != nil {
		change(&shot)
	}
	img, err := Crew{Workers: 2}.Take(t.Context(), shot)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func red(c color.NRGBA) bool   { return int(c.R) > max(int(c.G), int(c.B))+40 }
func green(c color.NRGBA) bool { return int(c.G) > max(int(c.R), int(c.B))+40 }

// count is how many pixels are like this, and where their middle lies.
func count(img *image.NRGBA, like func(color.NRGBA) bool) (n, x, y int) {
	for v := range img.Rect.Dy() {
		for u := range img.Rect.Dx() {
			if like(img.NRGBAAt(u, v)) {
				n, x, y = n+1, x+u, y+v
			}
		}
	}
	return n, x / max(1, n), y / max(1, n)
}

func TestPaintAndHoles(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	below, above := sheetOf(render.Vec{}, 10, "#c02020"), sheetOf(render.Vec{0, 0, 1}, 10, "#ffffff")
	above.Paint = func(p render.Vec) render.Look {
		return render.Look{Color: render.ParseColor("#20a030"), Gone: p[0] > -4 && p[0] < 4 && p[1] > -4 && p[1] < 4}
	}
	img := take(t, []render.Body{below, above}, render.Angle{Above: 90}, nil)
	if c := img.NRGBAAt(60, 45); !red(c) {
		t.Errorf("through the hole one sees %v", c)
	}
	if c := img.NRGBAAt(36, 45); !green(c) {
		t.Errorf("beside the hole is %v", c)
	}
}

func TestNearThingsLookLarger(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	bodies := []render.Body{sheetOf(render.Vec{-6, 0, 20}, 4, "#c02020"), sheetOf(render.Vec{6, 0, -20}, 4, "#20a030")}
	img := take(t, bodies, render.Angle{Above: 90}, nil)
	near, _, _ := count(img, red)
	far, _, _ := count(img, green)
	if far == 0 || near < far*5/4 {
		t.Errorf("the near square has %d pixels, the far one %d", near, far)
	}
}

func TestPlacesMoveBodies(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	bodies := []render.Body{sheetOf(render.Vec{}, 10, "#d0d0d0"), sheetOf(render.Vec{-6, 0, 1}, 2, "#c02020")}
	_, before, _ := count(take(t, bodies, render.Angle{Above: 90}, nil), red)
	_, after, _ := count(take(t, bodies, render.Angle{Above: 90}, func(s *Shot) { s.Places = []render.Place{render.Still, moved(render.Vec{12, 0, 0})} }), red)
	if before >= 60 || after <= 60 {
		t.Errorf("the square goes from %d to %d of 120", before, after)
	}
}

// moved is a place beside where a body was made.
func moved(by render.Vec) render.Place {
	out := render.Still
	out.Shift = by
	return out
}

func TestPlaceInThePicture(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	bodies := []render.Body{sheetOf(render.Vec{}, 10, "#c02020")}
	img := take(t, bodies, render.Angle{Above: 90}, func(s *Shot) {
		s.Camera = Framed(bodies[0].Points, []render.Angle{{Above: 90}}, Lens{Length: 70, Zoom: 0.5, Place: [2]float64{0.25, 0.7}}, s.Size)[0]
	})
	if _, x, y := count(img, red); max(x-30, 30-x, y-63, 63-y) > 2 {
		t.Errorf("the middle lies at %d, %d, not at 30, 63", x, y)
	}
}

// A thing with a clear background can be laid on anything: it is solid itself, throws
// its shadow, and far from it there is nothing.
func TestClearBackdrop(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	img := take(t, []render.Body{sheetOf(render.Vec{0, 0, 3}, 10, "#c02020"), sheetOf(render.Vec{}, 1, "#c02020")}, render.Angle{Above: 60}, func(s *Shot) { s.Backdrop = Backdrop{Clear: true} })
	if c := img.NRGBAAt(60, 42); c.A != 255 || !red(c) {
		t.Errorf("the thing is %v", c)
	}
	if c := img.NRGBAAt(1, 1); c.A > 8 {
		t.Errorf("the corner is %v", c)
	}
	if n, _, _ := count(img, func(c color.NRGBA) bool { return c.A > 30 && c.A < 200 }); n < 50 {
		t.Errorf("only %d pixels of shadow", n)
	}
}

func TestPictureAsBackdrop(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	picture := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for y := range 30 {
		for x := range 40 {
			picture.Set(x, y, color.NRGBA{30, uint8(140 - 3*y), 40, 255})
		}
	}
	img := take(t, []render.Body{sheetOf(render.Vec{}, 10, "#c02020")}, render.Angle{Above: 60}, func(s *Shot) { s.Backdrop = Backdrop{Picture: picture} })
	if c := img.NRGBAAt(4, 4); !green(c) || c.G < 120 {
		t.Errorf("at the top there is %v, not the picture", c)
	}
	if c := img.NRGBAAt(60, 45); !red(c) {
		t.Errorf("the thing is %v", c)
	}
}

// A glowing body lights what is around it.
func TestGlow(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	shining := func(glow float64) uint8 {
		lamp := sheetOf(render.Vec{0, 0, 6}, 3, "#ffffff")
		slices.Reverse(lamp.Triangles) // it looks down
		lamp.Finish.Glow = glow
		img := take(t, []render.Body{sheetOf(render.Vec{}, 10, "#909090"), lamp}, render.Angle{Above: 35}, func(s *Shot) { s.Light = Dark })
		return img.NRGBAAt(60, 56).G
	}
	if off, on := shining(0), shining(1); on < off+20 {
		t.Errorf("under the lamp it is %d, without its light %d", on, off)
	}
}

func TestTheSameShotIsTheSamePicture(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	bodies := []render.Body{sheetOf(render.Vec{}, 10, "#c02020"), sheetOf(render.Vec{0, 0, 4}, 3, "#20a030")}
	one, two := take(t, bodies, render.Angle{Around: 30, Above: 30}, nil), take(t, bodies, render.Angle{Around: 30, Above: 30}, nil)
	if !slices.Equal(one.Pix, two.Pix) { // or films flicker
		t.Error("two pictures of the same differ")
	}
}

func TestTakeCanBeStopped(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	crew := Crew{Workers: 2, Progress: func(float64) { cancel() }}
	body := sheetOf(render.Vec{}, 10, "#c02020")
	size := image.Pt(160, 120)
	_, err := crew.Take(ctx, Shot{Set: NewSet([]render.Body{body}), Light: Soft, Size: size, Quality: Quick,
		Camera: Framed(body.Points, []render.Angle{{Around: 30, Above: 30}}, Lens{Length: 70, Zoom: 1}, size)[0]})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("a stopped picture gives %v", err)
	}
}
