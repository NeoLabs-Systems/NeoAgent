package look

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// Part is a component as bodies in millimetres; the board's upper face is at 0.
type Part struct {
	Comp   int
	Bodies []render.Body
}

// maker builds one component where its footprint is, and collects the bodies.
type maker struct {
	comp   *board.Comp
	bodies []render.Body
}

func (m *maker) add(s *solid, color string, finish render.Finish) {
	if len(s.triangles) > 0 {
		m.bodies = append(m.bodies, s.body(color, finish))
	}
}

// Bodies are the components that stand on the board, at their places.
func Bodies(b Board) []Part {
	var out []Part
	for i := range b.Design.Comps {
		m := &maker{comp: &b.Design.Comps[i]}
		m.build()
		if len(m.bodies) == 0 {
			continue
		}
		place := b.Layout.Places[i]
		for _, body := range m.bodies {
			for k, p := range body.Points {
				body.Points[k] = up(place.Point(geom.Point{p[0], p[1]}), p[2])
			}
		}
		out = append(out, Part{Comp: i, Bodies: m.bodies})
	}
	return out
}

func (m *maker) build() {
	body := m.comp.Footprint.Body
	switch m.comp.Kind {
	case board.Resistor:
		m.solder()
		m.resistor(body)
	case board.Capacitor:
		m.solder()
		m.capacitor(body)
	case board.Header:
		m.header()
	case "module":
		m.solder()
		m.module(body)
	case "connector":
		m.solder()
		if usb(m.comp) {
			m.usb(body)
		} else {
			m.connector(body)
		}
	case "led":
		m.solder()
		m.leads(body, m.height(body))
		m.led(body)
	case "crystal":
		m.solder()
		m.crystal(body)
	case "switch":
		m.solder()
		m.button(body)
	case board.Hole, board.Slot, board.TestPoint:
	default:
		m.solder()
		m.leads(body, m.height(body))
		m.chip(body, m.height(body))
	}
}

// usb tells a USB receptacle from other connectors.
func usb(c *board.Comp) bool {
	return strings.Contains(strings.ToLower(c.Text+" "+c.Record.Description), "usb")
}

// solder puts some on every pad that gets paste: a low mound.
func (m *maker) solder() {
	s := &solid{}
	for _, p := range m.comp.Footprint.Pads {
		if p.Drilled() || p.Bare || p.Paste == 0 {
			continue
		}
		box := geom.Around(p.At, p.W, p.H)
		corner := min(0.12, 0.25*min(p.W, p.H))
		s.closed(level(round(box, corner), 0.004), level(round(box.Grow(-0.05), corner), 0.035), level(round(box.Grow(-0.14*min(1, min(p.W, p.H))), corner), 0.055))
	}
	m.add(s, tin, metal)
}

// lying says which way a component with two ends lies: its box as if it lay along
// x, and how to turn that back.
func lying(b geom.Box) (geom.Box, bool) {
	if b.W() >= b.H() {
		return b, false
	}
	return geom.Around(b.Middle(), b.H(), b.W()), true
}

// turn stands what was built lying around a middle upright.
func (m *maker) turn(from int, middle geom.Point, upright bool) {
	if !upright {
		return
	}
	for _, body := range m.bodies[from:] {
		for i, p := range body.Points {
			q := geom.Point{p[0], p[1]}.Sub(middle).Turn(90).Add(middle)
			body.Points[i] = up(q, p[2])
		}
	}
}

// ends are the metal caps of a chip, with solder that climbs them.
func (m *maker) ends(b geom.Box, long, height float64) {
	caps, fillets := &solid{}, &solid{}
	for _, side := range []float64{-1, 1} {
		edge := b.Hi[0]
		if side < 0 {
			edge = b.Lo[0]
		}
		end := geom.Around(geom.Point{edge - side*long/2, b.Middle()[1]}, long, b.H())
		caps.block(end, 0.03, height, 0.05, 0.05)
		foot := geom.Box{Lo: geom.Point{edge - 0.05, b.Lo[1]}, Hi: geom.Point{edge + 0.32, b.Hi[1]}}
		ridge := geom.Box{Lo: geom.Point{edge - 0.05, b.Lo[1] + 0.06}, Hi: geom.Point{edge + 0.02, b.Hi[1] - 0.06}}
		if side < 0 {
			foot = geom.Box{Lo: geom.Point{edge - 0.32, b.Lo[1]}, Hi: geom.Point{edge + 0.05, b.Hi[1]}}
			ridge = geom.Box{Lo: geom.Point{edge - 0.02, b.Lo[1] + 0.06}, Hi: geom.Point{edge + 0.05, b.Hi[1] - 0.06}}
		}
		between := geom.Box{Lo: foot.Lo.Mid(ridge.Lo), Hi: foot.Hi.Mid(ridge.Hi)}
		fillets.closed(level(round(foot, 0.05), 0.02), level(round(between, 0.04), 0.14*height), level(round(ridge, 0.02), 0.55*height))
	}
	m.add(caps, steel, brushed)
	m.add(fillets, tin, metal)
}

func (m *maker) resistor(body geom.Box) {
	b, upright := lying(body)
	from, height, long := len(m.bodies), min(0.6, 0.55*b.H()), 0.17*b.W()
	inner := geom.Box{Lo: geom.Point{b.Lo[0] + 0.9*long, b.Lo[1] + 0.01}, Hi: geom.Point{b.Hi[0] - 0.9*long, b.Hi[1] - 0.01}}
	m.ends(b, long, height)
	m.add((&solid{}).block(inner, 0.03, height-0.03, 0.02, 0.02), "#e4e1d8", matte)
	m.add((&solid{}).block(inner.Grow(-0.03), height-0.03, height+0.005, 0.03, 0.02), "#1b1b1e", satin)
	if b.W() > 1.4 {
		m.add((&solid{}).write(code(m.comp.Value), b.Middle(), 0.5*b.H(), 0.85*inner.W(), false, height+0.008), "#eeeeea", matte)
	}
	m.turn(from, b.Middle(), upright)
}

// code is what stands on a resistor: 5.1 kΩ is 512, 1 Ω is 1R0.
func code(ohms float64) string {
	switch {
	case ohms <= 0:
		return "0"
	case ohms < 10:
		whole := math.Round(ohms * 10)
		return digits(math.Floor(whole/10)) + "R" + digits(math.Mod(whole, 10))
	}
	zeros := math.Floor(math.Log10(ohms)+1e-9) - 1
	return digits(math.Round(ohms/math.Pow(10, zeros))) + digits(zeros)
}

func digits(v float64) string { return render.Number(v) }

func (m *maker) capacitor(body geom.Box) {
	b, upright := lying(body)
	from, height, long := len(m.bodies), min(1.25, 0.92*b.H()), 0.2*b.W()
	inner := geom.Box{Lo: geom.Point{b.Lo[0] + 0.85*long, b.Lo[1] + 0.02}, Hi: geom.Point{b.Hi[0] - 0.85*long, b.Hi[1] - 0.02}}
	m.ends(b, long, height)
	m.add((&solid{}).block(inner, 0.04, height-0.02, 0.03, 0.05), "#a98458", satin)
	m.turn(from, b.Middle(), upright)
}

// height guesses how high a chip is.
func (m *maker) height(b geom.Box) float64 {
	short := min(b.W(), b.H())
	if m.lead() == "nolead" {
		return min(0.85, max(0.5, 0.45*short))
	}
	return min(1.6, max(0.55, 0.62*short))
}

func (m *maker) lead() string {
	if r := m.comp.Record; r != nil && r.Package.IPC != nil {
		return r.Package.IPC.Lead
	}
	return ""
}

// dim is a dimension of the drawing, or a guess where there is none.
func (m *maker) dim(name func(*parts.IPC) string, guess float64) float64 {
	r := m.comp.Record
	if r == nil || r.Package.IPC == nil {
		return guess
	}
	if v := r.Package.Dims[name(r.Package.IPC)].Values(); len(v) > 0 {
		return (slices.Min(v) + slices.Max(v)) / 2
	}
	return guess
}

// leads go from the body to the pads outside of it, or show at its lower edge.
func (m *maker) leads(b geom.Box, height float64) {
	s, thick := &solid{}, min(0.18, 0.16*height+0.04)
	foot := m.dim(func(i *parts.IPC) string { return i.Foot }, 0.4)
	for _, p := range m.comp.Footprint.Pads {
		if p.Drilled() || p.Bare || p.Paste == 0 {
			continue
		}
		out, edge, tip, across := reach(b, p)
		if out == (geom.Point{}) {
			continue // under the body
		}
		width := min(m.dim(func(i *parts.IPC) string { return i.Width }, 0.7*across), 0.92*across)
		if across > 2.2*width { // a tab
			width = 0.88 * across
		}
		side := geom.Point{p.At[0] * math.Abs(out[1]), p.At[1] * math.Abs(out[0])}
		from := side.Add(geom.Point{edge * math.Abs(out[0]), edge * math.Abs(out[1])})
		switch m.lead() {
		case "nolead":
			s.strip(from, out, width, 0.2, [2]float64{-foot, 0.13}, [2]float64{0.012, 0.13})
		case "jlead":
			rest := 0.03 + thick/2
			s.strip(from, out, width, thick, [2]float64{-0.05, 0.55 * height}, [2]float64{0.10, 0.5 * height}, [2]float64{0.12, 0.2 * height}, [2]float64{0.02, rest + 0.02}, [2]float64{-0.4, rest})
		case "flat":
			s.strip(from, out, width, thick, [2]float64{-0.05, 0.05 + thick/2}, [2]float64{tip - 0.22*across, 0.05 + thick/2})
		default:
			end := max(tip-0.25*foot, 0.5)
			rest, knee := 0.05+thick/2, 0.42*height
			heel := max(end-foot, 0.3*end)
			s.strip(from, out, width, thick,
				[2]float64{-0.05, knee}, [2]float64{0.35 * heel, knee}, [2]float64{0.62 * heel, knee - 0.12*height},
				[2]float64{0.86 * heel, rest + 0.12*height}, [2]float64{1.12 * heel, rest}, [2]float64{end, rest})
		}
	}
	m.add(s, steel, brushed)
}

// reach says in which direction a pad lies outside of the body, where along that the
// body ends, how far beyond that the pad goes, and how wide it is.
func reach(b geom.Box, p parts.Pad) (out geom.Point, edge, tip, across float64) {
	pad := geom.Around(p.At, p.W, p.H)
	best := 0.02
	for _, c := range []struct {
		out       geom.Point
		edge, tip float64
		across    float64
	}{
		{geom.Point{-1, 0}, b.Lo[0], b.Lo[0] - pad.Lo[0], p.H}, {geom.Point{1, 0}, b.Hi[0], pad.Hi[0] - b.Hi[0], p.H},
		{geom.Point{0, -1}, b.Lo[1], b.Lo[1] - pad.Lo[1], p.W}, {geom.Point{0, 1}, b.Hi[1], pad.Hi[1] - b.Hi[1], p.W},
	} {
		if c.tip > best {
			out, edge, tip, across, best = c.out, c.edge, c.tip, c.across, c.tip
		}
	}
	return out, edge, tip, across
}
