package render

import (
	"image/color"
	"testing"
)

// tile is a square of a color that lies at a height and looks up.
func tile(middle Vec, half float64, paint string) Body {
	points := []Vec{{-half, -half, 0}, {half, -half, 0}, {half, half, 0}, {-half, half, 0}}
	for i := range points {
		points[i] = points[i].Add(middle)
	}
	return Body{Points: points, Triangles: []uint32{0, 1, 2, 0, 2, 3}, Color: paint}
}

func red(c color.NRGBA) bool   { return c.R > c.G+40 && c.R > c.B+40 }
func green(c color.NRGBA) bool { return c.G > c.R+40 && c.G > c.B+40 }

func TestPhotoShowsPaintAndHoles(t *testing.T) {
	below, above := tile(Vec{0, 0, 0}, 10, "#c02020"), tile(Vec{0, 0, 1}, 10, "#ffffff")
	above.Paint = func(p Vec) Look {
		return Look{Color: ParseColor("#20a030"), Gone: p[0] > -3 && p[0] < 3 && p[1] > -3 && p[1] < 3}
	}
	img := Shot{Bodies: []Body{below, above}, Camera: LookFrom(0, 90)}.Photo(120, 120)
	if c := img.NRGBAAt(60, 60); !red(c) {
		t.Errorf("through the hole one sees %v", c)
	}
	if c := img.NRGBAAt(25, 60); !green(c) {
		t.Errorf("beside the hole is %v", c)
	}
}

func TestCloseCameraShowsNearThingsLarger(t *testing.T) {
	near, far := tile(Vec{-6, 0, 10}, 4, "#c02020"), tile(Vec{6, 0, -10}, 4, "#20a030")
	bodies := []Body{near, far}
	img := Shot{Bodies: bodies, Camera: LookFrom(0, 90).Close(Vec{}, 60)}.Photo(200, 120)
	reds, greens := 0, 0
	for y := range 120 {
		for x := range 200 {
			switch c := img.NRGBAAt(x, y); {
			case red(c):
				reds++
			case green(c):
				greens++
			}
		}
	}
	if greens == 0 || float64(reds) < 1.4*float64(greens) {
		t.Errorf("the near tile has %d pixels, the far one %d", reds, greens)
	}
}
