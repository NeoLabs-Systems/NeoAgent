package geom

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-3 }

func TestGap(t *testing.T) {
	t.Parallel()
	square := Shape{Core: Around(Point{}, 2, 2).Corners()}
	for _, c := range []struct {
		name string
		a, b Shape
		want float64
	}{
		{"discs", Disc(Point{}, 1), Disc(Point{3, 0}, 1), 2},
		{"disc and square", square, Disc(Point{3, 0}, 1), 1.5},
		{"corner", square, Disc(Point{4, 5}, 2), 4},
		{"line past a square", square, Line(Point{2, -5}, Point{2, 5}, 0.4), 0.8},
		{"line through a square", square, Line(Point{-5, 0}, Point{5, 0}, 0.4), -0.2},
		{"disc inside", square, Disc(Point{}, 0.5), -0.25},
	} {
		if got := c.a.Gap(c.b); !near(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
		if got := c.b.Gap(c.a); !near(got, c.want) {
			t.Errorf("%s the other way round: %v, want %v", c.name, got, c.want)
		}
	}
	if got := square.GapTo(Point{0.5, 0}); !near(got, -0.5) {
		t.Errorf("a point inside is at %v", got)
	}
}

func TestOutlineCoversTheShape(t *testing.T) {
	t.Parallel()
	s := Line(Point{}, Point{5, 0}, 1)
	ring := s.Outline(0.2)
	r := Region{ring}
	for i := range 100 {
		sin, cos := math.Sincos(float64(i) / 100 * 2 * math.Pi)
		if p := (Point{5 + 0.6999*cos, 0.6999 * sin}); !r.Has(p) {
			t.Errorf("%v is outside", p)
		}
	}
	if a := Area(ring); a < 5*1.4+math.Pi*0.49 || a > 5*1.4+math.Pi*0.49*1.03 {
		t.Errorf("the area is %v", a)
	}
}

func TestRegions(t *testing.T) {
	t.Parallel()
	board := []Region{{Around(Point{5, 5}, 10, 10).Corners()}}
	holed := Subtract(board, [][]Point{Around(Point{5, 5}, 2, 2).Corners()})
	if len(holed) != 1 || len(holed[0]) != 2 || !near(holed[0].Area(), 96) {
		t.Fatalf("got %v", holed)
	}
	if holed[0].Has(Point{5, 5}) || !holed[0].Has(Point{1, 1}) {
		t.Error("the hole is in the wrong place")
	}
	if got := holed[0].Gap(Disc(Point{5, 5}, 1), 2); !near(got, 0.5) {
		t.Errorf("the disc in the hole is at %v", got)
	}
	if got := holed[0].Gap(Disc(Point{2, 2}, 1), 2); got > 0 {
		t.Errorf("a disc in the area is at %v", got)
	}
	split := Subtract(board, [][]Point{Around(Point{5, 5}, 2, 20).Corners()})
	if len(split) != 2 {
		t.Errorf("a cut leaves %d pieces", len(split))
	}
	if small := Offset(board, -1); len(small) != 1 || !near(small[0].Area(), 64) {
		t.Errorf("shrunk to %v", small)
	}
	if one := Merge(split, [][]Point{Around(Point{5, 5}, 4, 1).Corners()}); len(one) != 1 {
		t.Errorf("joined to %d pieces", len(one))
	}
}

func TestHull(t *testing.T) {
	t.Parallel()
	ring := Hull([]Point{{0, 0}, {2, 0}, {1, 1}, {2, 2}, {0, 2}, {1, 0}})
	if len(ring) != 4 || !near(Area(ring), 4) {
		t.Errorf("got %v", ring)
	}
}
