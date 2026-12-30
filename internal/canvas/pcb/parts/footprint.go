package parts

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// Form is the outline of a pad.
type Form string

// The forms of pads.
const (
	Rect  Form = "rect"
	Round Form = "round"
	Oval  Form = "oval"
)

// Pad is a piece of copper a pin is soldered to, or a bare hole.
type Pad struct {
	// Number is the pin, "A1+B12" when two share the pad, empty for a bare hole.
	Number string
	At     geom.Point
	W, H   float64
	Form   Form
	// Drill is the size of the hole, zero without one.
	Drill [2]float64
	Bare  bool    // no copper around the hole
	Paste float64 // the share that gets solder paste
}

// Drilled says whether the pad has a hole.
func (p Pad) Drilled() bool { return p.Drill[0] > 0 }

// Pins are the numbers of the pins on the pad.
func (p Pad) Pins() []string { return strings.Split(p.Number, "+") }

// Shape is the pad on the footprint.
func (p Pad) Shape() geom.Shape { return form(p.Form, p.At, p.W, p.H) }

// Hole is the hole on the footprint.
func (p Pad) Hole() geom.Shape { return form(Oval, p.At, p.Drill[0], p.Drill[1]) }

func form(f Form, at geom.Point, w, h float64) geom.Shape {
	switch {
	case f == Rect:
		return geom.Shape{Core: geom.Around(at, w, h).Corners()}
	case w > h:
		reach := geom.Point{(w - h) / 2, 0}
		return geom.Line(at.Sub(reach), at.Add(reach), h)
	default:
		reach := geom.Point{0, (h - w) / 2}
		return geom.Line(at.Sub(reach), at.Add(reach), w)
	}
}

// Footprint is what a part needs on the board, seen from the side it stands on.
type Footprint struct {
	Pads []Pad
	Body geom.Box
	// Court is the room the part takes with the space around it.
	Court   geom.Box
	Keepout []geom.Box
}

// finish puts the court around pads and body.
func finish(pads []Pad, body geom.Box, margin float64) Footprint {
	court := body
	for _, p := range pads {
		court = court.Join(geom.Around(p.At, p.W, p.H))
	}
	return Footprint{Pads: pads, Body: body, Court: court.Grow(margin)}
}

// Footprint computes the pads.
func (p *Package) Footprint() (Footprint, error) {
	w := &work{dims: p.Dims}
	pads := p.landPads(w)
	if pads == nil {
		pads = p.ipcPads(w)
	}
	for _, x := range p.Extra {
		pads = append(pads, x.pads(w)...)
	}
	if w.err == nil && len(pads) == 0 {
		w.err = errors.New("the package has no pads: give rows with ipc or land, or extra pads")
	}
	var middle geom.Point
	if p.BodyAt != nil {
		middle = w.point(*p.BodyAt)
	}
	size := w.point(p.Body)
	out := finish(pads, geom.Around(middle, size[0], size[1]), 0.25)
	for _, k := range p.Keepout {
		out.Keepout = append(out.Keepout, geom.Box{Lo: w.point([2]string{k[0], k[1]}), Hi: w.point([2]string{k[2], k[3]})})
	}
	return out, w.err
}

func (x ExtraPad) pads(w *work) []Pad {
	size := w.point(x.Size)
	one := Pad{Number: x.Pin, W: size[0], H: size[1], Form: Form(x.Form), Bare: x.Bare, Paste: 1}
	switch one.Form {
	case "":
		one.Form = Rect
	case Rect, Round, Oval:
	default:
		w.err = errors.Join(w.err, fmt.Errorf("the pad shape %q is unknown: use rect, round or oval", x.Form))
	}
	if x.Paste != nil {
		one.Paste = *x.Paste
	}
	if x.Drill != nil {
		one.Drill, one.Paste = w.point(*x.Drill), 0
	}
	var out []Pad
	for _, at := range x.At {
		one.At = w.point(at)
		out = append(out, one)
	}
	return out
}

// landPads are the pads of the recommended pattern, nil if there is none.
func (p *Package) landPads(w *work) []Pad {
	if p.Rows == nil || p.Land == nil {
		return nil
	}
	between := func(text string) float64 {
		if text == "" {
			return 0
		}
		return w.out(text)
	}
	return p.Rows.pads(w, between(p.Land.CX), between(p.Land.CY), w.out(p.Land.Length), w.out(p.Land.Width))
}

// ipcPads are the pads that follow from the body, nil if it is not described.
func (p *Package) ipcPads(w *work) []Pad {
	if p.Rows == nil || p.IPC == nil {
		return nil
	}
	foot, width := span(w.limits(p.IPC.Foot)), span(w.limits(p.IPC.Width))
	pitch := w.out(p.Rows.Pitch)
	var x, y, last pattern
	for _, side := range []struct {
		name string
		to   *pattern
	}{{p.IPC.SpanY, &y}, {p.IPC.SpanX, &x}} {
		if side.name == "" || w.err != nil {
			continue
		}
		got, err := ipc(p.IPC.Lead, span(w.limits(side.name)), foot, width, pitch)
		if err != nil {
			w.err = errors.Join(w.err, err)
		}
		*side.to, last = got, got
	}
	if last.width == 0 && w.err == nil {
		w.err = errors.New("ipc needs span_x or span_y")
	}
	return p.Rows.pads(w, x.between, y.between, last.length, last.width)
}

// pads puts one at every pin of the rows. cx and cy are the distances between the
// middles of opposite rows.
func (r *Rows) pads(w *work, cx, cy, length, width float64) []Pad {
	pitch := w.out(r.Pitch)
	var shift geom.Point
	if r.Shift != nil {
		shift = w.point(*r.Shift)
	}
	var out []Pad
	row := func(pins []*string, between, turn float64, move geom.Point, name string) {
		if len(pins) > 0 && between <= 0 && w.err == nil {
			w.err = fmt.Errorf("the pins at the %s need the distance between the rows", name)
		}
		sin, cos := math.Sincos(turn * math.Pi / 180)
		for i, number := range pins {
			if number == nil {
				continue
			}
			// The left row goes down at -cx/2; the others are the same one turned.
			at := geom.Point{-between / 2, (float64(len(pins)-1)/2 - float64(i)) * pitch}
			at = geom.Point{snap(at[0]*cos - at[1]*sin + move[0]), snap(at[0]*sin + at[1]*cos + move[1])}
			pad := Pad{Number: *number, At: at, W: length, H: width, Form: Rect, Paste: 1}
			if sin != 0 && math.Abs(cos) < 0.5 {
				pad.W, pad.H = pad.H, pad.W
			}
			out = append(out, pad)
		}
	}
	row(r.Left, cx, 0, geom.Point{0, shift[1]}, "left")
	row(r.Bottom, cy, 90, geom.Point{shift[0], 0}, "bottom")
	row(r.Right, cx, 180, geom.Point{0, shift[1]}, "right")
	row(r.Top, cy, 270, geom.Point{shift[0], 0}, "top")
	return out
}

type limits struct{ low, high float64 }

func span(low, high float64) limits { return limits{low, high} }

func (l limits) spread() float64 { return l.high - l.low }

// pattern is what the formula gives: the distance between the middles of two
// opposite pads, their length along the lead and their width.
type pattern struct{ between, length, width float64 }

// ipc computes pads after IPC-7351: the solder joint gets a toe, a heel and a side,
// and the tolerances of part, board and placement add up as squares.
func ipc(lead string, tips, foot, width limits, pitch float64) (pattern, error) {
	var toe, heel, side float64
	switch lead {
	case "gullwing":
		toe, heel, side = 0.35, 0.35, 0.03
		if pitch <= 0.625 {
			side = -0.02
		}
	case "nolead":
		toe, side = 0.3, -0.04
	case "flat":
		toe = 0.2
	case "jlead":
		heel, side = 0.35, 0.03
	default:
		return pattern{}, fmt.Errorf("the lead %q is unknown: use gullwing, nolead, flat or jlead", lead)
	}
	const board, placement = 0.1, 0.05
	add := func(tolerances ...float64) float64 {
		sum := board*board + placement*placement
		for _, t := range tolerances {
			sum += t * t
		}
		return math.Sqrt(sum)
	}
	inner := limits{tips.low - 2*foot.high, tips.high - 2*foot.low}
	spread := math.Sqrt(tips.spread()*tips.spread() + 2*foot.spread()*foot.spread())
	inner.high -= (inner.spread() - spread) / 2
	even := func(v float64) float64 { return math.Round(v/0.05) * 0.05 }
	outside := even(tips.low + 2*toe + add(tips.spread()))
	inside := even(inner.high - 2*heel - add(spread))
	across := even(width.low + 2*side + add(width.spread()))
	if inside >= outside || across <= 0 {
		return pattern{}, fmt.Errorf("the body gives no sensible pads: they would reach from %.2f to %.2f mm and be %.2f mm wide", inside, outside, across)
	}
	return pattern{snap((outside + inside) / 2), snap((outside - inside) / 2), snap(across)}, nil
}

// Middle is the middle of the first pad of a pin.
func (f *Footprint) Middle(pin string) geom.Point {
	for _, p := range f.Pads {
		if slices.Contains(p.Pins(), pin) {
			return p.At
		}
	}
	return geom.Point{}
}
