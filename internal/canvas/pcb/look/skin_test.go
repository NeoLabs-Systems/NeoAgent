package look

import (
	"image/color"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

func TestFacesShowWhatIsThere(t *testing.T) {
	onBoth(t, func(t *testing.T, b Board) {
		mask := maskOf(b.Design)
		tinned, gilded := color.NRGBA{0xc9, 0xcb, 0xcf, 255}, color.NRGBA{0xd8, 0xae, 0x5c, 255}
		printed := color.NRGBA{mask[2][0], mask[2][1], mask[2][2], 255}
		for _, layer := range board.Layers {
			s := newSkin(b, layer, skinScale)
			at := func(p geom.Point) color.NRGBA {
				return s.color.NRGBAAt(int(p[0]*s.scale), int((b.Layout.Outline.H-p[1])*s.scale))
			}
			holes := b.Design.Drills(b.Layout.Places)
			inHole := func(p geom.Point, room float64) bool {
				for _, h := range holes {
					if h.Shape.GapTo(p) < room {
						return true
					}
				}
				return false
			}
			for _, h := range holes {
				if c := at(h.Shape.Box().Middle()); c.A != 0 {
					t.Errorf("the hole at %v is filled with %v", h.Shape.Box().Middle(), c)
				}
			}
			for _, v := range b.Layout.Vias {
				if c := at(v.At); c.A != 255 {
					t.Errorf("the mask does not cover the via at %v", v.At)
				}
			}
			pads := b.Design.Pads(b.Layout.Places)
			for _, pad := range pads {
				of := b.Design.Comps[pad.Comp].Footprint.Pads[pad.Pad]
				middle := pad.Shape.Box().Middle()
				want := tinned
				if of.Drilled() || of.Paste == 0 {
					want = gilded
				}
				if of.Drilled() { // look at the ring
					middle[0] = pad.Shape.Box().Lo[0] + 0.1
				}
				if !pad.On[layer] || inHole(middle, 0.08) {
					continue
				}
				if c := at(middle); !near(c, want) {
					t.Errorf("%s pad %s is %v at %v, not %v", b.Design.Comps[pad.Comp].Ref, of.Number, c, middle, want)
				}
			}
			for _, stroke := range b.Ink.Strokes[layer] {
				if c := at(stroke.Points[0]); !near(c, printed) {
					t.Errorf("the print at %v is %v, not %v", stroke.Points[0], c, printed)
				}
			}
		}
	})
}

// near says whether two colors look the same.
func near(a, b color.NRGBA) bool {
	far := func(p, q uint8) bool { return max(p, q)-min(p, q) > 12 }
	return !far(a.R, b.R) && !far(a.G, b.G) && !far(a.B, b.B) && !far(a.A, b.A)
}
