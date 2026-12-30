// Package ink makes what is printed on a board. In front stand outlines, marks for
// the right way round and names, on the back the title and the names of the pins.
// All names of a side have one height, and they come complete or not at all: a board
// with half of its names looks unfinished.
package ink

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
)

// Stroke is a line of ink.
type Stroke struct {
	Points []geom.Point
	Width  float64
}

// Label is a printed text. Comp is board.NoComp for the texts of the board itself,
// Pin is empty for the name of a component.
type Label struct {
	Text   string
	Comp   int
	Pin    string
	Layer  board.Layer
	Box    geom.Box // with the space around it
	Height float64
}

// Ink is the print on both sides, seen from the front; texts on the back are mirrored
// so that they read right from behind.
type Ink struct {
	Strokes [2][]Stroke
	Dots    [2][]geom.Shape // filled marks beside pin 1
	Labels  []Label
	// Left are the components whose name found no room.
	Left []string
	// Nameless are the headers whose pins have a name on neither side.
	Nameless []string
	// Unmarked are the components that could be soldered the wrong way round and
	// have no room for a mark.
	Unmarked []string
}

// smallHeight is that of names where the usual height finds no room.
const smallHeight = 0.8

// Draw makes the print of a board.
func Draw(d *board.Design, l *board.Layout) *Ink {
	out := &Ink{}
	front := newSheet(d, l, board.Top)
	for i := range d.Comps {
		if printed(&d.Comps[i]) {
			front.outline(i)
			if !front.mark(i) {
				out.Unmarked = append(out.Unmarked, d.Comps[i].Ref)
			}
		}
	}
	pinsNamed := front.names()
	back := newSheet(d, l, board.Back)
	unnamed := back.headers()
	back.title()
	if !pinsNamed {
		out.Nameless = unnamed
	}
	for _, s := range []*sheet{front, back} {
		out.Strokes[s.layer], out.Dots[s.layer] = s.strokes, s.dots
		out.Labels = append(out.Labels, s.labels...)
	}
	out.Left = front.left
	return out
}

// printed says whether a component gets any ink; holes have none.
func printed(c *board.Comp) bool { return c.Kind != board.Hole && c.Kind != board.Slot }

// sheet is one side while it is printed.
type sheet struct {
	d      *board.Design
	l      *board.Layout
	layer  board.Layer
	blocks []block    // where no ink may be
	taken  []geom.Box // by texts and marks
	bodies []geom.Box // by component, in front only

	print
}

type block struct {
	shape geom.Shape
	box   geom.Box
}

// print is what has been put on a sheet.
type print struct {
	strokes []Stroke
	dots    []geom.Shape
	labels  []Label
	left    []string
}

func newSheet(d *board.Design, l *board.Layout, layer board.Layer) *sheet {
	s := &sheet{d: d, l: l, layer: layer}
	add := func(shape geom.Shape, grow float64) {
		shape.Radius += grow
		s.blocks = append(s.blocks, block{shape, shape.Box()})
	}
	for _, p := range d.Pads(l.Places) {
		if p.On[layer] {
			add(p.Shape, board.MaskGrow+0.05)
		}
	}
	for _, h := range d.Drills(l.Places) {
		add(h.Shape, 0.1)
	}
	for i := range d.Comps {
		body := geom.Nothing()
		if c := &d.Comps[i]; layer == board.Top && printed(c) {
			body = l.Places[i].Box(c.Footprint.Body)
		}
		s.bodies = append(s.bodies, body)
	}
	return s
}

// free says whether a straight line of ink can be there.
func (s *sheet) free(a, b geom.Point, width float64) bool {
	line := geom.Line(a, b, width)
	box := line.Box()
	return s.l.Outline.GapTo(line) > 0.15 && !slices.ContainsFunc(s.blocks, func(x block) bool {
		return x.box.Gap(box) <= 0 && x.shape.Gap(line) < 0
	})
}

// court is the room of a component on the board.
func (s *sheet) court(comp int) geom.Box {
	return s.l.Places[comp].Box(s.d.Comps[comp].Footprint.Court)
}

// outline draws the body where there is room. Small chips have none, their pads show
// where they are.
func (s *sheet) outline(comp int) {
	body := s.bodies[comp]
	if max(body.W(), body.H()) <= 1.8 {
		return
	}
	corners := body.Grow(0.1).Corners()
	for i, a := range corners {
		b := corners[(i+1)%len(corners)]
		steps := int(math.Ceil(a.To(b) / 0.1))
		at := func(step int) geom.Point { return a.Add(b.Sub(a).Scale(float64(step) / float64(steps))) }
		start := 0
		for step := range steps + 1 {
			if step < steps && s.free(at(step), at(step+1), board.InkWidth) {
				continue
			}
			if step-start >= 3 { // shorter ones look like dirt
				s.strokes = append(s.strokes, Stroke{[]geom.Point{at(start), at(step)}, board.InkWidth})
			}
			start = step + 1
		}
	}
}

// mark shows which way round a component goes: a dot beside pin 1, or a bar at the
// cathode of a diode. It says whether there was room, or no need.
func (s *sheet) mark(comp int) bool {
	c := &s.d.Comps[comp]
	switch {
	case c.Record == nil:
		return true
	case len(c.Footprint.Pads) > 2:
		return s.dot(comp)
	case c.Kind == "led" || c.Kind == "diode":
		return s.bar(comp)
	}
	return true
}

func (s *sheet) dot(comp int) bool {
	const radius, space = 0.2, 0.35
	place, pads := s.l.Places[comp], s.d.Comps[comp].Footprint.Pads
	first := pads[max(0, slices.IndexFunc(pads, func(p parts.Pad) bool { return slices.Contains(p.Pins(), "1") || slices.Contains(p.Pins(), "A1") }))]
	for _, beside := range []geom.Point{{-first.W/2 - space, 0}, {0, first.H/2 + space}, {0, -first.H/2 - space}, {first.W/2 + space, 0}} {
		at := place.Point(first.At.Add(beside))
		if s.free(at, at, 2*radius) {
			s.dots = append(s.dots, geom.Disc(at, 2*radius))
			s.taken = append(s.taken, geom.Around(at, 2*radius, 2*radius))
			return true
		}
	}
	return false
}

func (s *sheet) bar(comp int) bool {
	const width = 0.25
	c, place := &s.d.Comps[comp], s.l.Places[comp]
	at := slices.IndexFunc(c.Footprint.Pads, func(p parts.Pad) bool {
		pin := c.Pin(p.Number)
		return pin != nil && strings.ContainsAny(strings.ToLower(pin.Name)[:min(1, len(pin.Name))], "kc-")
	})
	if at < 0 {
		return false
	}
	pad := c.Footprint.Pads[at]
	// Outwards is away from the middle of the component, across runs along the bar.
	out, half, long := geom.Point{math.Copysign(1, pad.At[0]), 0}, pad.W/2, pad.H/2
	if math.Abs(pad.At[0]) < math.Abs(pad.At[1]) {
		out, half, long = geom.Point{0, math.Copysign(1, pad.At[1])}, pad.H/2, pad.W/2
	}
	across := out.Turn(90)
	for _, gap := range []float64{0.3, 0.45, 0.6} {
		for _, part := range []float64{1, 0.6} {
			middle := pad.At.Add(out.Scale(half + gap))
			a, b := place.Point(middle.Add(across.Scale(long*part))), place.Point(middle.Sub(across.Scale(long*part)))
			if s.free(a, b, width) {
				s.strokes = append(s.strokes, Stroke{[]geom.Point{a, b}, width})
				s.taken = append(s.taken, geom.Shape{Core: []geom.Point{a, b}, Radius: 0.15}.Box())
				return true
			}
		}
	}
	return false
}

// word is a text and where it could stand.
type word struct {
	text   string
	at     geom.Point // its middle
	height float64
	width  float64 // of the lines
	turned bool    // reads from below upwards
	own    int     // the component whose body it may cover
	air    float64 // to other texts
}

// put prints a word if there is room for it.
func (s *sheet) put(w word) (geom.Box, bool) {
	long, high := Width(w.text, w.height), w.height
	if w.turned {
		long, high = high, long
	}
	above := 0.12
	if w.air >= 0.4 {
		above = 0.6
	}
	box := geom.Around(w.at, long+2*w.air, high+2*above)
	hits := func(o geom.Box) bool { return o.Gap(box) < 0 }
	if slices.ContainsFunc(s.taken, hits) {
		return box, false
	}
	for i, body := range s.bodies {
		if i != w.own && hits(body) {
			return box, false
		}
	}
	strokes := Text(w.text, geom.Point{}, w.height, w.width)
	for _, stroke := range strokes {
		for i, p := range stroke.Points {
			if s.layer == board.Back {
				p[0] = -p[0]
			}
			if w.turned {
				p = p.Turn(90)
			}
			stroke.Points[i] = p.Add(w.at)
			if i > 0 && !s.free(stroke.Points[i-1], stroke.Points[i], w.width) {
				return box, false
			}
		}
	}
	s.strokes = append(s.strokes, strokes...)
	s.taken = append(s.taken, box)
	return box, true
}
