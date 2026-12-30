package look

import (
	"math"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// chip is the black body of a semiconductor with its name and the dot at pin 1.
func (m *maker) chip(b geom.Box, height float64) {
	m.add((&solid{}).molding(b, 0.06, height), molded, matte)
	top, short := height+0.006, min(b.W(), b.H())
	upright := b.H() > 1.05*b.W()
	r := m.comp.Record
	text := strings.TrimRight(r.MPN[:min(7, len(r.MPN))], "-/")
	middle, room := b.Middle(), 0.72*max(b.W(), b.H())
	opening := m.comp.Kind == "sensor" && strings.Contains(strings.ToLower(r.Description), "humidity")
	switch {
	case opening: // the air gets in through the lid
		m.add((&solid{}).turned(middle, 24, [2]float64{0.21 * short, height - 0.05}, [2]float64{0.21 * short, height + 0.004}), "#08090a", matte)
		m.add((&solid{}).ring(middle, 0.21*short, 0.25*short, height+0.008), "#4a4c52", satin)
	case len(r.Pins) == 2 && m.comp.Kind != "sensor":
		m.band(b, height)
		fallthrough
	default:
		m.add((&solid{}).write(text, middle, 0.27*short, room, upright, top), marked, matte)
	}
	if len(r.Pins) > 2 {
		dot := min(0.25, max(0.09, 0.07*short))
		inside := b.Grow(-2.4 * dot)
		at := m.comp.Footprint.Middle("1")
		at = geom.Point{min(max(at[0], inside.Lo[0]), inside.Hi[0]), min(max(at[1], inside.Lo[1]), inside.Hi[1])}
		m.add((&solid{}).lid(level(circle(at, dot, 16), height+0.005)), "#6e7178", matte)
	}
}

// band marks the cathode of a diode.
func (m *maker) band(b geom.Box, height float64) {
	for _, p := range m.comp.Record.Pins {
		if !cathode(p.Name) {
			continue
		}
		at, box := m.comp.Footprint.Middle(p.Number).Sub(b.Middle()), b.Grow(-0.12)
		if math.Abs(at[0]) > math.Abs(at[1]) {
			if at[0] < 0 {
				box.Hi[0] = box.Lo[0] + 0.12*b.W()
			} else {
				box.Lo[0] = box.Hi[0] - 0.12*b.W()
			}
		} else if at[1] < 0 {
			box.Hi[1] = box.Lo[1] + 0.12*b.H()
		} else {
			box.Lo[1] = box.Hi[1] - 0.12*b.H()
		}
		m.add((&solid{}).lid(level(box.Corners(), height+0.005)), "#d5d6da", matte)
	}
}

func cathode(name string) bool {
	switch strings.ToUpper(name) {
	case "C", "K", "CATHODE":
		return true
	}
	return false
}

// ring is a flat band around a middle.
func (s *solid) ring(middle geom.Point, inner, outer, z float64) *solid {
	return s.loft(level(circle(middle, outer, 48), z), level(circle(middle, inner, 48), z))
}

// lights are what the lens of an LED looks like, by a word of its description.
var lights = []struct{ word, color string }{
	{"red", "#e8574a"}, {"green", "#7fd08a"}, {"blue", "#7fa8f0"}, {"yellow", "#f0cf5a"}, {"orange", "#f0a050"}, {"amber", "#f0b050"},
}

func (m *maker) led(b geom.Box) {
	height, short := m.height(b), min(b.W(), b.H())
	m.add((&solid{}).block(b, 0.06, height, 0.08, 0.05), "#f1efe6", satin)
	color, about := "#f2ecd0", strings.ToLower(m.comp.Record.Description)
	for _, l := range lights {
		if strings.Contains(about, l.word) {
			color = l.color
			break
		}
	}
	middle := b.Middle()
	m.add((&solid{}).ring(middle, 0.36*short, 0.41*short, height+0.004), "#d9d6ca", satin)
	m.add((&solid{}).lid(level(circle(middle, 0.36*short, 48), height+0.004)), color, glossy)
	m.add((&solid{}).lid(level(geom.Around(middle, 0.16*short, 0.16*short).Corners(), height+0.007)), "#5a4a3a", satin)
	for _, p := range m.comp.Record.Pins { // a corner is cut off at the cathode
		if cathode(p.Name) {
			at := m.comp.Footprint.Middle(p.Number).Sub(middle)
			corner := middle.Add(geom.Point{math.Copysign(b.W()/2-0.06, at[0]), math.Copysign(b.H()/2-0.06, 1)})
			inwards := geom.Point{-math.Copysign(0.22*short, at[0]), -0.22 * short}
			tri := geom.Hull([]geom.Point{corner, corner.Add(geom.Point{inwards[0], 0}), corner.Add(geom.Point{0, inwards[1]})})
			m.add((&solid{}).lid(level(tri, height+0.005)), "#7aa06a", matte)
		}
	}
}

func (m *maker) crystal(b geom.Box) {
	short := min(b.W(), b.H())
	height := min(1.2, max(0.6, 0.3*short))
	m.add((&solid{}).block(b, 0.05, 0.4*height, 0.15, 0), "#d8d3c4", matte)
	m.add((&solid{}).block(b.Grow(-0.12), 0.4*height, height, 0.3, 0.12), steel, brushed)
	m.add((&solid{}).write(m.comp.Text[:min(9, len(m.comp.Text))], b.Middle(), 0.22*short, 0.75*max(b.W(), b.H()), b.H() > b.W(), height+0.005), "#6a6d74", matte)
}

func (m *maker) button(b geom.Box) {
	short := min(b.W(), b.H())
	height := min(3.4, max(0.9, 0.5*short))
	m.leads(b, height)
	m.add((&solid{}).block(b, 0.05, 0.75*height, 0.1, 0.03), molded, satin)
	m.add((&solid{}).block(b.Grow(-0.02), 0.75*height, 0.85*height, 0.1, 0.05), steel, brushed)
	m.add((&solid{}).turned(b.Middle(), 32, [2]float64{0.29 * short, 0.85 * height}, [2]float64{0.29 * short, 1.25 * height}, [2]float64{0.27 * short, 1.3 * height}), "#17181b", satin)
}

// connector is one of no particular make: a light housing that is open above.
func (m *maker) connector(b geom.Box) {
	height := min(6, max(2.4, 0.8*min(b.W(), b.H())))
	inner := b.Grow(-min(0.8, 0.16*min(b.W(), b.H())))
	s := &solid{}
	s.loft(level(round(b, 0.2), 0.05), level(round(b, 0.2), height-0.1), level(round(b.Grow(-0.1), 0.15), height), level(round(inner, 0.1), height), level(round(inner, 0.1), 0.35*height))
	s.lid(level(round(inner, 0.1), 0.35*height)).lid(reversed(level(round(b, 0.2), 0.05)))
	m.add(s, "#e6dfca", satin)
	pins := &solid{}
	for _, p := range m.comp.Footprint.Pads {
		if p.Bare {
			continue
		}
		if at := p.At; inner.Has(at) || p.Drilled() {
			low := 0.05
			if p.Drilled() {
				low = -2.6
			}
			at = geom.Point{min(max(at[0], inner.Lo[0]+0.3), inner.Hi[0]-0.3), min(max(at[1], inner.Lo[1]+0.3), inner.Hi[1]-0.3)}
			pins.pin(at, 0.5, low, 0.85*height)
		}
	}
	m.add(pins, gold, metal)
	m.leads(b, height/3)
}

// pin is a square one with pointed ends.
func (s *solid) pin(at geom.Point, width, z0, z1 float64) *solid {
	body, tip := geom.Around(at, width, width).Corners(), geom.Around(at, 0.45*width, 0.45*width).Corners()
	return s.closed(level(tip, z0), level(body, z0+width), level(body, z1-width), level(tip, z1))
}

const headerHeight = 2.54

// header is a row of pins in black plastic, soldered from below.
func (m *maker) header() {
	housing, pins, joints := &solid{}, &solid{}, &solid{}
	for _, p := range m.comp.Footprint.Pads {
		box := geom.Around(p.At, headerHeight, headerHeight)
		housing.block(box.Grow(-0.01), 0.05, headerHeight, 0.42, 0.08)
		pins.pin(p.At, 0.64, -board.Thickness-1.5, headerHeight+5.9)
		joints.turned(p.At, 16, [2]float64{0.33, -board.Thickness - 0.95}, [2]float64{0.42, -board.Thickness - 0.45}, [2]float64{0.78, -board.Thickness - 0.03})
	}
	m.add(housing, "#1a1b1e", satin)
	m.add(pins, gold, metal)
	m.add(joints, tin, metal)
}

// module is a small board of its own, with pads that wrap around its edge, an
// antenna and a metal lid.
func (m *maker) module(b geom.Box) {
	const base, high = 0.8, 3.1
	m.add((&solid{}).block(b, 0.03, base, 0, 0), "#17181b", satin)
	contacts := &solid{}
	for _, p := range m.comp.Footprint.Pads {
		out, edge, _, across := reach(b, p)
		if p.Paste < 1 || out == (geom.Point{}) {
			continue
		}
		side := geom.Point{p.At[0] * math.Abs(out[1]), p.At[1] * math.Abs(out[0])}
		from := side.Add(geom.Point{edge * math.Abs(out[0]), edge * math.Abs(out[1])})
		contacts.strip(from, out, min(0.95, across), base+0.02, [2]float64{-0.85, 0.03 + base/2}, [2]float64{0.012, 0.03 + base/2})
	}
	m.add(contacts, gold, metal)

	lid := b.Grow(-0.75)
	if free, ok := m.antenna(b); ok {
		trace := &solid{}
		trace.line(meander(free.Grow(-0.9)), 0.42, base+0.006)
		m.add(trace, "#c9a45c", brushed)
		switch { // the lid ends where the antenna begins
		case free.W() >= free.H() && free.Middle()[1] > b.Middle()[1]:
			lid.Hi[1] = free.Lo[1] - 0.25
		case free.W() >= free.H():
			lid.Lo[1] = free.Hi[1] + 0.25
		case free.Middle()[0] > b.Middle()[0]:
			lid.Hi[0] = free.Lo[0] - 0.25
		default:
			lid.Lo[0] = free.Hi[0] + 0.25
		}
	}
	m.add((&solid{}).block(lid, base, high, 0.5, 0.22), steel, brushed)
	upright := lid.H() > 1.6*lid.W()
	long, middle := lid.W(), lid.Middle()
	down := geom.Point{0, -1}
	if upright {
		long, down = lid.H(), geom.Point{1, 0}
	}
	size := min(1.35, 0.07*long)
	words := &solid{}
	words.write(m.comp.Record.Manufacturer, middle.Sub(down.Scale(1.1*size)), 0.8*size, 0.8*long, upright, high+0.006)
	words.write(m.comp.Record.MPN, middle.Add(down.Scale(0.9*size)), size, 0.84*long, upright, high+0.006)
	m.add(words, "#575a62", matte)
}

// antenna is the part of the body that has to stay free of copper.
func (m *maker) antenna(b geom.Box) (geom.Box, bool) {
	for _, k := range m.comp.Footprint.Keepout {
		free := geom.Box{Lo: geom.Point{max(k.Lo[0], b.Lo[0]), max(k.Lo[1], b.Lo[1])}, Hi: geom.Point{min(k.Hi[0], b.Hi[0]), min(k.Hi[1], b.Hi[1])}}
		if free.W() > 3 && free.H() > 3 {
			return free, true
		}
	}
	return geom.Box{}, false
}

// meander fills a box with a line that goes to and fro.
func meander(b geom.Box) []geom.Point {
	const turns = 9
	var out []geom.Point
	for i := range turns + 1 {
		share := float64(i) / turns
		a, c := geom.Point{b.Lo[0] + b.W()*share, b.Lo[1]}, geom.Point{b.Lo[0] + b.W()*share, b.Hi[1]}
		if b.H() > b.W() {
			a, c = geom.Point{b.Lo[0], b.Lo[1] + b.H()*share}, geom.Point{b.Hi[0], b.Lo[1] + b.H()*share}
		}
		if i%2 == 1 {
			a, c = c, a
		}
		out = append(out, a, c)
	}
	return out
}

// usb is a receptacle: a rounded metal shell with its mouth away from the contacts.
func (m *maker) usb(b geom.Box) {
	var contacts geom.Point
	count := 0.0
	for _, p := range m.comp.Footprint.Pads {
		if !p.Drilled() && !p.Bare {
			contacts, count = contacts.Add(p.At), count+1
		}
	}
	contacts = contacts.Scale(1 / max(1, count)).Sub(b.Middle())
	out, long, wide := geom.Point{0, math.Copysign(1, -contacts[1])}, b.H(), b.W()
	if math.Abs(contacts[0]) > math.Abs(contacts[1]) {
		out, long, wide = geom.Point{math.Copysign(1, -contacts[0]), 0}, b.W(), b.H()
	}
	const wall = 0.3
	high := min(3.2, 0.36*wide)
	aside := geom.Point{-out[1], out[0]}
	// A ring of the shell: in from its outer wall, and along from the back to the mouth.
	ring := func(in, along float64) []render.Vec {
		flat := rounder(geom.Around(geom.Point{0, 0.04 + high/2}, wide-2*in, high-2*in), high/2-in, 10)
		points := make([]render.Vec, len(flat))
		for i, p := range flat {
			points[i] = up(b.Middle().Add(aside.Scale(p[0])).Add(out.Scale(along-long/2)), p[1])
		}
		return points
	}
	const depth = 5.5
	shell := &solid{}
	shell.loft(ring(0.1, 0), ring(0, 0.1), ring(0, long-0.08), ring(0.08, long), ring(wall-0.05, long), ring(wall, long-0.06)).lid(reversed(ring(0.1, 0)))
	m.add(shell, steel, brushed)
	inside := &solid{}
	inside.loft(ring(wall, long-0.06), ring(wall, long-depth)).lid(ring(wall, long-depth))
	m.add(inside, "#3b3d42", brushed)
	tongue := &solid{}
	from := b.Middle().Add(out.Scale(long/2 - depth))
	tongue.strip(from, out, 0.74*wide, 0.7, [2]float64{0, 0.04 + high/2}, [2]float64{depth - 0.7, 0.04 + high/2})
	m.add(tongue, "#0e0f11", satin)
	strips := &solid{}
	for i := range 12 {
		at := from.Add(aside.Scale((float64(i) - 5.5) * 0.5))
		strips.strip(at, out, 0.24, 0.02, [2]float64{1, 0.4 + high/2}, [2]float64{depth - 1.1, 0.4 + high/2})
	}
	m.add(strips, gold, metal)
	tabs := &solid{}
	for _, p := range m.comp.Footprint.Pads {
		if p.Drilled() && !p.Bare {
			tabs.block(geom.Around(p.At, max(0.3, p.Drill[0]-0.25), max(0.3, p.Drill[1]-0.25)), -board.Thickness-0.5, 1.1, 0.05, 0.05)
		}
	}
	m.add(tabs, steel, brushed)
}
