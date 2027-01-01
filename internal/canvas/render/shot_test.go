package render

import "testing"

func block(x, y, z float64) Body {
	b := Body{Color: "#888888", Triangles: []uint32{
		0, 2, 1, 1, 2, 3, 4, 5, 6, 5, 7, 6, 0, 1, 4, 1, 5, 4, 2, 6, 3, 3, 6, 7, 0, 4, 2, 2, 4, 6, 1, 3, 5, 3, 7, 5,
	}}
	for i := range 8 {
		b.Points = append(b.Points, Vec{x * float64(i&1), y * float64(i>>1&1), z * float64(i>>2)})
	}
	return b
}

// TestFacesInTheSamePlace looks at a body that ends level with the one around it:
// nothing of it is to be seen, whatever the depths are rounded to.
func TestFacesInTheSamePlace(t *testing.T) {
	t.Parallel()
	around, within := block(40, 40, 10), block(20.1, 20.3, 10)
	for i := range within.Points {
		within.Points[i] = within.Points[i].Add(Vec{7.7, 9.3, 0})
	}
	for name, side := range Sides {
		cam := side.Camera()
		v := aim([]Body{around}, cam, 300, 200)
		v.see([]Body{around, within}, cam, nil)
		for _, p := range v.pixels {
			if p.body == 2 {
				t.Errorf("from %s the hidden body shows", name)
				break
			}
		}
	}
}

// TestSheetsFollowTheShape checks that views stand side by side the way that lets
// the model be largest.
func TestSheetsFollowTheShape(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		body  Body
		views []string
		want  int
	}{
		"compact":       {block(40, 40, 40), []string{"iso", "iso-back", "iso-below", "front", "top", "right"}, 3},
		"tall":          {block(40, 40, 600), []string{"iso", "iso-back", "iso-below", "front", "left", "right"}, 6},
		"long":          {block(600, 40, 40), []string{"front", "back", "top", "bottom", "iso", "iso-back"}, 2},
		"one":           {block(40, 40, 40), []string{"iso"}, 1},
		"one and a gap": {block(40, 40, 40), []string{"front", "back", "left", "right"}, 2},
	} {
		shots := make([]Shot, len(c.views))
		for i, v := range c.views {
			shots[i] = Shot{Bodies: []Body{c.body}, Camera: Sides[v].Camera()}
		}
		width, height := min(Columns, len(shots))*tileWidth, (len(shots)+Columns-1)/Columns*tileHeight
		if got := columns(shots, width, height); got != c.want {
			t.Errorf("%s: %d side by side, want %d", name, got, c.want)
		}
		if size := Tiles(shots).Bounds().Size(); size.X != width || size.Y != height {
			t.Errorf("%s: a sheet of %v, want %d x %d", name, size, width, height)
		}
	}
}
