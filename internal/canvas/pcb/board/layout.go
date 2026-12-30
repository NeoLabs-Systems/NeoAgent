package board

import (
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// What the standard process of low-cost board makers can do, in mm.
const (
	Clearance     = 0.15 // between copper of two nets
	FillClearance = 0.2  // around the ground areas
	TrackWidth    = 0.2
	EdgeSpace     = 0.3 // from copper to the edge of the board
	ViaDiameter   = 0.6
	ViaDrill      = 0.3
	HoleToHole    = 0.5
	HoleToCopper  = 0.2 // around holes without copper
	Ring          = 0.13
	MaskGrow      = 0.05 // how much larger than its pad an opening of the mask is
	MaskWeb       = 0.1  // the thinnest strip of mask that holds
	InkWidth      = 0.15 // of the print
	InkHeight     = 1.0
	Thickness     = 1.6
)

// Layer is a side of the board.
type Layer int

// The layers.
const (
	Top Layer = iota
	Back
)

// Layers are both of them.
var Layers = [2]Layer{Top, Back}

// Place is where a component stands. Turn is in degrees, counter-clockwise, in
// quarters.
type Place struct {
	At   geom.Point
	Turn int
}

// Point moves a point of the footprint onto the board.
func (p Place) Point(q geom.Point) geom.Point { return q.Turn(p.Turn).Add(p.At) }

// Box moves a box.
func (p Place) Box(b geom.Box) geom.Box { return b.Place(p.At, p.Turn) }

// Shape moves a shape.
func (p Place) Shape(s geom.Shape) geom.Shape {
	core := make([]geom.Point, len(s.Core))
	for i, q := range s.Core {
		core[i] = p.Point(q)
	}
	return geom.Shape{Core: core, Radius: s.Radius}
}

// Track is a straight piece of copper.
type Track struct {
	Net   int
	Layer Layer
	A, B  geom.Point
	Width float64
}

// Shape of the track.
func (t Track) Shape() geom.Shape { return geom.Line(t.A, t.B, t.Width) }

// Via connects the layers.
type Via struct {
	Net             int
	At              geom.Point
	Diameter, Drill float64
}

// Fill is an area of copper.
type Fill struct {
	Layer Layer
	geom.Region
}

// Layout is a finished board.
type Layout struct {
	Outline Outline
	Places  []Place // by component
	Tracks  []Track
	Vias    []Via
	Fills   []Fill
	FillNet int
	// Score is how close the placement came to what makes a board look tidy, 0 to 100.
	Score float64
}

// Outline is the edge of the board: a rectangle with round corners, the lower left
// one at the origin.
type Outline struct{ W, H, Corner float64 }

// Gap is the distance of a point from the edge, below zero outside.
func (o Outline) Gap(p geom.Point) float64 {
	x, y := min(p[0], o.W-p[0]), min(p[1], o.H-p[1])
	if u, v := o.Corner-x, o.Corner-y; u > 0 && v > 0 {
		return o.Corner - math.Hypot(u, v)
	}
	return min(x, y)
}

// GapTo is the distance of a shape. The outline has no dents, so the corners decide.
func (o Outline) GapTo(s geom.Shape) float64 {
	gap := math.Inf(1)
	for _, p := range s.Core {
		gap = min(gap, o.Gap(p))
	}
	return gap - s.Radius
}

// Ring is the outline moved inwards, counter-clockwise.
func (o Outline) Ring(inset float64) []geom.Point {
	r := max(o.Corner-inset, 0)
	box := geom.Box{Hi: geom.Point{o.W, o.H}}.Grow(-inset - r)
	if r == 0 {
		return box.Corners()
	}
	const steps = 16
	out := make([]geom.Point, 0, 4*(steps+1))
	for corner, middle := range box.Corners() {
		for i := range steps + 1 {
			sin, cos := math.Sincos(math.Pi * (1 + 0.5*(float64(corner)+float64(i)/steps)))
			out = append(out, middle.Add(geom.Point{r * cos, r * sin}))
		}
	}
	return out
}

// Copper is one piece of copper: a pad, a track or a via.
type Copper struct {
	Net   int
	On    [2]bool // the layers it is on
	Shape geom.Shape
	// Comp and Pad say which pad it is; Comp is NoComp for tracks and vias.
	Comp, Pad int
	Via       bool
}

// NoComp stands for copper that belongs to no component.
const NoComp = -1

// Pads lists the pads of all components at their places.
func (d *Design) Pads(places []Place) []Copper {
	var out []Copper
	for i, c := range d.Comps {
		for j, p := range c.Footprint.Pads {
			if !p.Bare {
				out = append(out, Copper{Net: d.NetOf(Pin{i, p.Pins()[0]}), On: [2]bool{true, p.Drilled()}, Shape: places[i].Shape(p.Shape()), Comp: i, Pad: j})
			}
		}
	}
	return out
}

// Copper lists everything but the fills.
func (l *Layout) Copper(d *Design) []Copper {
	out := d.Pads(l.Places)
	for _, t := range l.Tracks {
		out = append(out, Copper{Net: t.Net, On: [2]bool{t.Layer == Top, t.Layer == Back}, Shape: t.Shape(), Comp: NoComp})
	}
	for _, v := range l.Vias {
		out = append(out, Copper{Net: v.Net, On: [2]bool{true, true}, Shape: geom.Disc(v.At, v.Diameter), Comp: NoComp, Via: true})
	}
	return out
}

// Drill is a hole in the board.
type Drill struct {
	Shape  geom.Shape
	Plated bool
	Net    int
	Comp   int // NoComp for a via
}

// Long says whether it is a slot. One without copper is milled like the edge.
func (h Drill) Long() bool { return len(h.Shape.Core) > 1 }

// Space is what copper of other nets keeps from a hole without copper.
func (h Drill) Space() float64 {
	if h.Long() {
		return max(EdgeSpace, HoleToCopper)
	}
	return HoleToCopper
}

// Drills lists the holes.
func (l *Layout) Drills(d *Design) []Drill {
	out := d.Drills(l.Places)
	for _, v := range l.Vias {
		out = append(out, Drill{Shape: geom.Disc(v.At, v.Drill), Plated: true, Net: v.Net, Comp: NoComp})
	}
	return out
}

// Drills lists the holes of the components.
func (d *Design) Drills(places []Place) []Drill {
	var out []Drill
	for i, c := range d.Comps {
		for _, p := range c.Footprint.Pads {
			if p.Drilled() {
				h := Drill{Shape: places[i].Shape(p.Hole()), Plated: !p.Bare, Net: NoNet, Comp: i}
				if h.Plated {
					h.Net = d.NetOf(Pin{i, p.Pins()[0]})
				}
				out = append(out, h)
			}
		}
	}
	return out
}

// Keepouts lists the areas without copper.
func (d *Design) Keepouts(places []Place) []geom.Box {
	var out []geom.Box
	for i, c := range d.Comps {
		for _, k := range c.Footprint.Keepout {
			out = append(out, places[i].Box(k))
		}
	}
	return out
}

// PinAt is the middle of the pad of a pin.
func (d *Design) PinAt(places []Place, pin Pin) geom.Point {
	return places[pin.Comp].Point(d.Comps[pin.Comp].Footprint.Middle(pin.Number))
}

// Bodied says whether a component has a body that stands on the board.
func (c *Comp) Bodied() bool {
	return c.Kind != Hole && c.Kind != Slot && c.Kind != TestPoint
}

// WidthFor is the width a track on the outside of the board needs for a current: 35 µm
// of copper that may get 10 K warmer, after IPC-2221.
func WidthFor(amps float64) float64 {
	const mil = 0.0254
	area := math.Pow(amps/(0.048*math.Pow(10, 0.44)), 1/0.725) // in square mils
	return area / 1.378 * mil                                  // 1.378 mils are 35 µm
}
