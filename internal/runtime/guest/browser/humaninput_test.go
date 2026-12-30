package browser

import "testing"

func TestHumanMousePathEndsOnTarget(t *testing.T) {
	vp := Viewport{1280, 720}
	for i := 0; i < 50; i++ {
		path := HumanMousePath(Point{10, 10}, Point{900, 500}, vp)
		if len(path) < 12 || len(path) > 90 || path[0] != (Point{10, 10}) || path[len(path)-1] != (Point{900, 500}) {
			t.Fatalf("path %d points from %v to %v", len(path), path[0], path[len(path)-1])
		}
		for _, p := range path {
			if p != vp.clamp(p) {
				t.Fatalf("point outside viewport %v", p)
			}
		}
	}
	if got := HumanMousePath(Point{5, 5}, Point{6, 5}, vp); len(got) != 2 {
		t.Fatalf("short move %v", got)
	}
}

func TestPointerStaysOnThePage(t *testing.T) {
	c := &Controller{}
	if got := c.pointer(Viewport{1000, 600}); got != (Point{500, 300}) {
		t.Fatalf("before the first move %v", got)
	}
	c.mouse = Point{900, 500}
	if got := c.pointer(Viewport{800, 400}); got != (Point{799, 399}) {
		t.Fatalf("after the window shrank %v", got)
	}
}
