package layout

import (
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// The router works on a grid of both layers. For every width a track can have, and
// for a via, the grid knows where its middle may be.

const (
	pitch = 0.1
	// slack is how much closer the way between two points of the grid comes to
	// something round than the points themselves.
	slack = 0.008
)

// cell is a point of the grid on one of the layers.
type cell = int32

// field is the grid and what stands on it from the start.
type field struct {
	d       *board.Design
	outline board.Outline
	pads    []board.Copper
	nx, ny  int
	layer   int // cells of a layer

	widths []float64 // of the tracks, the narrowest first, and last the via
	// owner says by width who may be in a cell: 0 anybody, n+1 only net n, -1 nobody.
	owner [][]int16
}

func (f *field) via() int { return len(f.widths) - 1 }

func (f *field) xy(c cell) (x, y, z int) {
	i := int(c)
	return i % f.layer % f.nx, i % f.layer / f.nx, i / f.layer
}

func (f *field) cell(x, y, z int) cell { return cell(z*f.layer + y*f.nx + x) }

func (f *field) point(c cell) geom.Point {
	x, y, _ := f.xy(c)
	return geom.Point{snap(float64(x) * pitch), snap(float64(y) * pitch)}
}

// snap rounds to a tenth of a micrometre.
func snap(v float64) float64 { return math.Round(v*1e4) / 1e4 }

// newField lays the grid over a board. widths are those of the nets.
func newField(d *board.Design, outline board.Outline, places []board.Place, widths []float64) *field {
	f := &field{d: d, outline: outline, pads: d.Pads(places), nx: int(math.Round(outline.W/pitch)) + 1, ny: int(math.Round(outline.H/pitch)) + 1}
	f.layer = f.nx * f.ny
	f.widths = append(slices.Clone(widths), board.TrackWidth)
	slices.Sort(f.widths)
	f.widths = append(slices.Compact(f.widths), board.ViaDiameter)
	drills, keepouts := d.Drills(places), d.Keepouts(places)
	for k := range f.widths {
		f.owner = append(f.owner, f.owners(k, drills, keepouts))
	}
	return f
}

// owners works out who may be where with one width.
func (f *field) owners(k int, drills []board.Drill, keepouts []geom.Box) []int16 {
	half, via := f.widths[k]/2, k == f.via()
	out := make([]int16, 2*f.layer)
	block := func(x, y, z int) { out[f.cell(x, y, z)] = -1 }
	for y := range f.ny {
		for x := range f.nx {
			p := geom.Point{float64(x) * pitch, float64(y) * pitch}
			bad := f.outline.Gap(p) < half+board.EdgeSpace
			for _, k := range keepouts {
				bad = bad || p[0] > k.Lo[0]-half && p[0] < k.Hi[0]+half && p[1] > k.Lo[1]-half && p[1] < k.Hi[1]+half
			}
			if bad {
				block(x, y, 0)
				block(x, y, 1)
			}
		}
	}
	for _, pad := range f.pads {
		owner := int16(pad.Net + 1)
		if pad.Net == board.NoNet {
			owner = -1
		}
		for z, on := range pad.On {
			if !on {
				continue
			}
			f.around(pad.Shape, half+board.Clearance+slack, func(x, y int, _ float64) {
				if c := &out[f.cell(x, y, z)]; *c == 0 || *c == owner {
					*c = owner
				} else {
					*c = -1
				}
			})
			if via && !f.takesVias(pad) { // solder would run off through the hole
				f.around(pad.Shape, half+0.05, func(x, y int, _ float64) { block(x, y, z) })
			}
		}
	}
	for _, h := range drills {
		space := 0.0
		if !h.Plated {
			space = half + h.Space()
		}
		if via {
			space = max(space, board.ViaDrill/2+board.HoleToHole)
		}
		if space > 0 {
			f.around(h.Shape, space+slack, func(x, y int, _ float64) {
				block(x, y, 0)
				block(x, y, 1)
			})
		}
	}
	return out
}

// takesVias says whether vias may stand in a pad: only in those that lead heat to the
// ground area.
func (f *field) takesVias(pad board.Copper) bool {
	return pad.Net != board.NoNet && pad.Net == f.d.Ground() && heatPad(f.d, pad)
}

// heatPad says whether a pad is there for the heat: it is not all covered with solder
// paste, or many pads share its number.
func heatPad(d *board.Design, pad board.Copper) bool {
	pads := d.Comps[pad.Comp].Footprint.Pads
	same := 0
	for _, p := range pads {
		if p.Number == pads[pad.Pad].Number {
			same++
		}
	}
	return !pads[pad.Pad].Drilled() && (pads[pad.Pad].Paste < 1 || same >= 4)
}

// around calls visit for the points of a layer that are closer to a shape than far.
func (f *field) around(s geom.Shape, far float64, visit func(x, y int, gap float64)) {
	b := s.Box().Grow(far)
	x0, x1 := max(0, int(math.Ceil(b.Lo[0]/pitch))), min(f.nx-1, int(math.Floor(b.Hi[0]/pitch)))
	y0, y1 := max(0, int(math.Ceil(b.Lo[1]/pitch))), min(f.ny-1, int(math.Floor(b.Hi[1]/pitch)))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if gap := s.GapTo(geom.Point{float64(x) * pitch, float64(y) * pitch}); gap < far {
				visit(x, y, gap)
			}
		}
	}
}

// onto lists the cells in the middle of a pad, where a track may start.
func (f *field) onto(pad board.Copper) []cell {
	type deep struct {
		gap float64
		at  cell
	}
	var in []deep
	lowest := 0.0
	for z, on := range pad.On {
		if on {
			f.around(pad.Shape, 0, func(x, y int, gap float64) {
				if gap <= -0.05 {
					in = append(in, deep{gap, f.cell(x, y, z)})
					lowest = min(lowest, gap)
				}
			})
		}
	}
	enough := max(lowest+0.06, -f.widths[0]/2)
	var out []cell
	for _, d := range in {
		if d.gap <= enough {
			out = append(out, d.at)
		}
	}
	return out
}

func (f *field) allows(k int, c cell, net int) bool {
	owner := f.owner[k][c]
	return owner == 0 || int(owner) == net+1
}
