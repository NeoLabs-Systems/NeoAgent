package look

import (
	"golang.org/x/image/font"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
)

// The colors of plots.
const (
	paper  = "#ffffff"
	inked  = "#1c1d21"
	quiet  = "#7d828c"
	picked = "#e0218a" // what a view asked for
)

// coppers are the colors of a layer: of its tracks, its pads, and the filled ground.
var coppers = [2][3]string{
	board.Top:  {"#d2542c", "#8c2f12", "#f7d8c8"},
	board.Back: {"#2f6fd0", "#173f86", "#cfdff6"},
}

// focus is what a view wants to see: board.NoComp and board.NoNet for no choice.
type focus struct{ comp, net int }

// The columns of coppers.
const (
	ofTrack = iota
	ofPad
	ofFill
)

// tone is the color of copper. Next to a net that was picked everything else is gray.
func (f focus) tone(layer board.Layer, net, of int) string {
	switch {
	case f.net == board.NoNet:
		return coppers[layer][of]
	case f.net == net:
		return [3]string{picked, "#8f0f55", "#fbd3e8"}[of]
	}
	return [3]string{"#c9ccd2", "#8d929c", "#eceef1"}[of]
}

// copper plots a layer as if the board were transparent: the back is not mirrored, so
// that both plots can be laid over each other.
func copper(b Board, layer board.Layer, view geom.Box, width, height int, on focus) *plot {
	d, l := b.Design, b.Layout
	scale := fit(view, width, height)
	extra := geom.Point{float64(width)/scale - view.W(), float64(height)/scale - view.H()}.Scale(0.5)
	p := newPlot(geom.Box{Lo: view.Lo.Sub(extra), Hi: view.Hi.Add(extra)}, scale, paper)
	p.fill("#f6f6f4", l.Outline.Ring(0))
	for _, f := range l.Fills {
		if f.Layer == layer {
			p.fill(on.tone(layer, l.FillNet, ofFill), f.Region...)
		}
	}
	all := l.Copper(d)
	for _, of := range []int{ofTrack, ofPad} {
		for _, c := range all {
			if c.On[layer] && (c.Comp != board.NoComp) == (of == ofPad) {
				p.fill(on.tone(layer, c.Net, of), c.Shape.Outline(0))
			}
		}
	}
	for _, h := range l.Drills(d) {
		p.fill(paper, h.Shape.Outline(0))
	}
	p.line(quiet, 0.12, append(l.Outline.Ring(0), l.Outline.Ring(0)[0])...)
	p.names(b, layer, on)
	return p
}

// names writes which component is where, and what its pads are connected to as far
// as there is room.
func (p *plot) names(b Board, layer board.Layer, on focus) {
	size := min(max(0.75, 13/p.scale), 20/p.scale) // readable at any scale
	for i := range b.Design.Comps {
		c, place := &b.Design.Comps[i], b.Layout.Places[i]
		if c.Kind == board.Hole || c.Kind == board.Slot {
			continue
		}
		body, color := place.Box(c.Footprint.Body), inked
		if i == on.comp {
			color = picked
		}
		at := body.Middle()
		if c.Kind == board.Header { // its pins are more telling
			at = geom.Point{at[0], body.Hi[1] + 0.8*size}
		}
		name := geom.Nothing()
		if layer == board.Top || c.Kind == board.Header {
			name = geom.Around(at, ink.Width(c.Ref, size)+0.3, size+0.3)
		}
		if layer == board.Top {
			ring := body.Corners()
			p.line(color, 1.5/p.scale, append(ring, ring[0])...)
		}
		for _, pad := range c.Footprint.Pads {
			if !pad.Bare && (layer == board.Top || pad.Drilled()) {
				p.pad(b.Design, i, pad, place.Box(geom.Around(pad.At, pad.W, pad.H)), name, layer, on)
			}
		}
		if name.W() > 0 {
			p.text(color, paper, c.Ref, at, size, false)
		}
	}
}

// pad writes the net of a pad on it, or its number, unless the name of the component
// needs the room.
func (p *plot) pad(d *board.Design, comp int, pad parts.Pad, box, name geom.Box, layer board.Layer, on focus) {
	text, net := pad.Number, d.NetOf(board.Pin{Comp: comp, Number: pad.Pins()[0]})
	if net != board.NoNet {
		text = d.Nets[net].Name
	}
	long, short := max(box.W(), box.H()), min(box.W(), box.H())
	height := min(0.8*short, 14/p.scale)
	height = min(height, 0.94*long*height/max(ink.Width(text, height), 1e-6))
	if height*p.scale >= 7 && box.Gap(name) > 0 {
		p.text(paper, on.tone(layer, net, ofPad), text, box.Middle(), height, box.H() > box.W())
	}
}

// drawn is the picture of a circuit.
func drawn(whole *plan, view geom.Box, width, height int, on focus) (*plot, error) {
	scale := fit(view, width, height)
	extra := geom.Point{float64(width)/scale - view.W(), float64(height)/scale - view.H()}.Scale(0.5)
	p := newPlot(geom.Box{Lo: view.Lo.Sub(extra), Hi: view.Hi.Add(extra)}, scale, paper)
	texts := letters{p, map[float64]font.Face{}}
	for _, m := range whole.marks {
		color, width := inks[m.Kind], 0.1
		if m.Comp != board.NoComp && m.Comp == on.comp || m.Net != board.NoNet && m.Net == on.net {
			color, width = picked, 0.2
		}
		closed := append(m.Points[:len(m.Points):len(m.Points)], m.Points[0])
		switch m.Kind {
		case markFrame:
			p.fill("#f7f7f5", m.Points)
			p.line(color, 0.06, closed...)
		case markBody:
			p.fill(paper, m.Points)
			p.line(color, width, closed...)
		case markSolid:
			p.fill(color, geom.Hull(m.Points))
		case markWire, markLine:
			p.line(color, width, m.Points...)
		default:
			if err := texts.write(color, m.Text, m.Points[0], m.Size, m.Side); err != nil {
				return nil, err
			}
		}
	}
	return p, nil
}

// inks are the colors of the marks of a circuit.
var inks = map[string]string{
	markFrame: "#dcdcd6", markBody: "#3f434c", markSolid: "#3f434c", markWire: "#4a7f5a", markLine: "#3f434c",
	markRef: inked, markValue: quiet, markPin: "#3f434c", markNumber: "#a0a4ad", markTag: "#2f6fd0", markRail: "#c2451e",
}
