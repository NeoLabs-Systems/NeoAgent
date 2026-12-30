package look

import (
	"math"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

func TestPartsStandOnTheirPads(t *testing.T) {
	onBoth(t, func(t *testing.T, b Board) {
		shown := map[int]bool{}
		for _, part := range Bodies(b) {
			shown[part.Comp] = true
			c, place := b.Design.Comps[part.Comp], b.Layout.Places[part.Comp]
			lo, hi := render.Extent(part.Bodies)
			drilled := false
			for _, p := range c.Footprint.Pads {
				drilled = drilled || p.Drilled()
				if !p.Bare && !touched(part, place.Shape(p.Shape())) {
					t.Errorf("nothing of %s stands on its pad %s", c.Ref, p.Number)
				}
			}
			if lo[2] < -1e-6 && !drilled || lo[2] > 0.05 {
				t.Errorf("%s begins at a height of %.2f mm", c.Ref, lo[2])
			}
			if hi[2] < 0.2 || hi[2] > 12 {
				t.Errorf("%s is %.2f mm high", c.Ref, hi[2])
			}
			court := place.Box(c.Footprint.Court).Grow(0.01)
			if !court.Has(flat(lo)) || !court.Has(flat(hi)) {
				t.Errorf("%s reaches from %v to %v, out of its court %v", c.Ref, flat(lo), flat(hi), court)
			}
		}
		for i, c := range b.Design.Comps {
			if c.Bodied() && !shown[i] {
				t.Errorf("%s is not shown", c.Ref)
			}
		}
	})
}

// touched says whether a body lies over a pad, close to the board.
func touched(part Part, pad geom.Shape) bool {
	for _, body := range part.Bodies {
		for i := 0; i < len(body.Triangles); i += 3 {
			p, q, r := body.Corner(i), body.Corner(i+1), body.Corner(i+2)
			if min(p[2], q[2], r[2]) < 0.15 && pad.Gap(geom.Shape{Core: geom.Hull([]geom.Point{flat(p), flat(q), flat(r)})}) <= 0 {
				return true
			}
		}
	}
	return false
}

func TestEverySurfaceLooksSomewhere(t *testing.T) {
	onBoth(t, func(t *testing.T, b Board) {
		for _, part := range Bodies(b) {
			for _, body := range part.Bodies {
				for i, n := range body.Normals() {
					if math.Abs(n.Length()-1) > 1e-6 {
						t.Fatalf("corner %d of %s has the normal %v", i, b.Design.Comps[part.Comp].Ref, n)
					}
				}
			}
		}
	})
}

func TestResistorCodes(t *testing.T) {
	for ohms, want := range map[float64]string{0: "0", 4.7: "4R7", 10: "100", 330: "331", 5100: "512", 10e3: "103", 1e6: "105"} {
		if got := code(ohms); got != want {
			t.Errorf("%v ohms has the code %q, not %q", ohms, got, want)
		}
	}
}

func TestBoardHasTwoFaces(t *testing.T) {
	b := example(t, "climate-breakout")
	faces, walls := plate(b)
	for layer, height := range map[board.Layer]float64{board.Top: 0, board.Back: -board.Thickness} {
		up := faces[layer].Normals()[0][2]
		if lo, hi := faces[layer].Bounds(); lo[2] != height || hi[2] != height || up > 0 != (layer == board.Top) {
			t.Errorf("face %d lies between %v and %v and looks to %v", layer, lo[2], hi[2], up)
		}
	}
	if lo, hi := render.Extent(walls); lo[2] != -board.Thickness || hi[2] != 0 {
		t.Errorf("the walls reach from %v to %v", lo[2], hi[2])
	}
}
