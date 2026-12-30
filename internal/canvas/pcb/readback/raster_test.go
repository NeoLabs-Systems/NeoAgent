package readback

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// Every way to paint a shape is compared with asking the shape about each pixel.
func TestPaintedAsTheShapeIs(t *testing.T) {
	t.Parallel()
	const w, h = 3.0, 2.0
	triangle := []geom.Point{{0.3, 0.2}, {2.7, 0.9}, {1.1, 1.8}}
	for name, c := range map[string]struct {
		paint func(r *raster, do func(span))
		shape geom.Shape
	}{
		"disc":      {func(r *raster, do func(span)) { r.stadium(geom.Point{1, 1}, geom.Point{1, 1}, 0.4, do) }, geom.Disc(geom.Point{1, 1}, 0.8)},
		"line":      {func(r *raster, do func(span)) { r.stadium(geom.Point{2.5, 1.5}, geom.Point{0.6, 0.5}, 0.13, do) }, geom.Line(geom.Point{2.5, 1.5}, geom.Point{0.6, 0.5}, 0.26)},
		"flat line": {func(r *raster, do func(span)) { r.stadium(geom.Point{0.5, 1}, geom.Point{2.5, 1}, 0.13, do) }, geom.Line(geom.Point{0.5, 1}, geom.Point{2.5, 1}, 0.26)},
		"half out":  {func(r *raster, do func(span)) { r.stadium(geom.Point{-0.2, 1}, geom.Point{1, 2.1}, 0.3, do) }, geom.Line(geom.Point{-0.2, 1}, geom.Point{1, 2.1}, 0.6)},
		"box":       {func(r *raster, do func(span)) { r.box(geom.Around(geom.Point{1.5, 1}, 1.31, 0.77), do) }, geom.Shape{Core: geom.Around(geom.Point{1.5, 1}, 1.31, 0.77).Corners()}},
		"area":      {func(r *raster, do func(span)) { r.area(triangle, do) }, geom.Shape{Core: triangle}},
	} {
		r := newRaster(w, h)
		c.paint(r, func(s span) { r.paint(s, true) })
		wrong := 0
		for y := range r.h {
			for x := range r.w {
				p := geom.Point{float64(x) * pixel, float64(y) * pixel}
				if gap := c.shape.GapTo(p); math.Abs(gap) > 1e-6 && r.dark(p) != (gap < 0) {
					wrong++
				}
			}
		}
		if wrong > 0 {
			t.Errorf("%s: %d pixels are wrong", name, wrong)
		}
	}
}

// flood takes a layer apart in the slowest and simplest way.
func flood(r *raster) (area [][]int, count int) {
	area = make([][]int, r.h)
	for y := range area {
		area[y] = make([]int, r.w)
	}
	at := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < r.w && y < r.h && r.row(y)[x/64]>>uint(x%64)&1 == 1
	}
	for y := range r.h {
		for x := range r.w {
			if !at(x, y) || area[y][x] != 0 {
				continue
			}
			count++
			area[y][x] = count
			for todo := [][2]int{{x, y}}; len(todo) > 0; {
				p := todo[len(todo)-1]
				todo = todo[:len(todo)-1]
				for _, q := range [][2]int{{p[0] - 1, p[1]}, {p[0] + 1, p[1]}, {p[0], p[1] - 1}, {p[0], p[1] + 1}} {
					if at(q[0], q[1]) && area[q[1]][q[0]] == 0 {
						area[q[1]][q[0]] = count
						todo = append(todo, q)
					}
				}
			}
		}
	}
	return area, count
}

func TestAreasAreThoseOfAFloodFill(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(1, 2))
	for range 20 {
		r := newRaster(4, 1)
		for range 60 {
			a, b := geom.Point{random.Float64() * 4, random.Float64()}, geom.Point{random.Float64() * 4, random.Float64()}
			r.stadium(a, a.Add(b.Sub(a).Scale(0.2)), 0.03, func(s span) { r.paint(s, random.IntN(4) > 0) })
		}
		wanted, count := flood(r)
		got := r.find(0, false)
		if got.count != count {
			t.Fatalf("found %d areas, there are %d", got.count, count)
		}
		same := map[int32]int{}
		for y := range r.h {
			for x := range r.w {
				area := got.area(geom.Point{float64(x) * pixel, float64(y) * pixel})
				if (area == nowhere) != (wanted[y][x] == 0) {
					t.Fatalf("pixel %d, %d is in area %d, wanted %d", x, y, area, wanted[y][x])
				}
				if area == nowhere {
					continue
				}
				if before, ok := same[area]; ok && before != wanted[y][x] {
					t.Fatalf("area %d is two", area)
				}
				same[area] = wanted[y][x]
			}
		}
	}
}

func TestGap(t *testing.T) {
	t.Parallel()
	for _, wanted := range []float64{0.06, 0.1, 0.13} {
		for degrees := range 90 {
			sin, cos := math.Sincos(float64(degrees) * math.Pi / 180)
			out := geom.Point{cos, sin}
			r := newRaster(3, 3)
			middle := geom.Point{1.5, 1.5}
			for _, side := range []float64{-1, 1} {
				r.stadium(middle.Add(out.Scale(side*(0.3+wanted/2))), middle.Add(out.Scale(side)), 0.3, func(s span) { r.paint(s, true) })
			}
			got, at := r.find(0, false).gap(0.2, func(area int32) int32 { return area })
			if got < wanted-1e-9 || got > wanted+2*pixel || at.To(middle) > 0.3 {
				t.Fatalf("at %d degrees a gap of %v mm is measured as %v mm at %v", degrees, wanted, got, at)
			}
		}
	}
}

// A track of the thinnest allowed width is no neck, whichever way it runs; one of half
// of that is.
func TestNecks(t *testing.T) {
	t.Parallel()
	pieces := func(width float64, degrees int, shift float64) int {
		sin, cos := math.Sincos(float64(degrees) * math.Pi / 180)
		a := geom.Point{0.7 + shift, 0.7 + shift/2}
		b := a.Add(geom.Point{cos, sin}.Scale(1.5))
		r := newRaster(3, 3)
		paint := func(s span) { r.paint(s, true) }
		r.stadium(a, b, width/2, paint)
		r.stadium(a, a, 0.3, paint)
		r.stadium(b, b, 0.3, paint)
		thin := r.shrunk(3).find(0, true)
		if thin.area(a) == thin.area(b) {
			return 1
		}
		return 2
	}
	for degrees := range 91 {
		for _, shift := range []float64{0, 0.003, 0.007, 0.011, 0.017} {
			if pieces(0.15, degrees, shift) != 1 {
				t.Errorf("a track of 0.15 mm at %d degrees, moved by %v, counts as a neck", degrees, shift)
			}
			if pieces(0.075, degrees, shift) != 2 {
				t.Errorf("a track of 0.075 mm at %d degrees, moved by %v, does not count as a neck", degrees, shift)
			}
		}
	}
}
