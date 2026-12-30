package look

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

const measured = "#2f6fd0"

// Pads draws the pads of a part with their numbers and dimensions as a PNG, to be
// compared with the drawing in the datasheet. It needs no board.
func Pads(name string, f parts.Footprint) ([]byte, error) {
	img := pads(f, largeWidth, largeHeight)
	render.Write(img, 16, 24, name+": pads seen from above, in mm")
	return render.PNG(img)
}

func pads(f parts.Footprint, width, height int) *image.NRGBA {
	all := f.Body
	for _, p := range f.Pads {
		all = all.Join(geom.Around(p.At, p.W, p.H))
	}
	size := max(all.W(), all.H())
	room := all.Grow(0.24 * size)
	scale := fit(room, width, height)
	extra := geom.Point{float64(width)/scale - room.W(), float64(height)/scale - room.H()}.Scale(0.5)
	p := newPlot(geom.Box{Lo: room.Lo.Sub(extra), Hi: room.Hi.Add(extra)}, scale, paper)
	letter, thin := 17/scale, 1.4/scale

	body := f.Body.Corners()
	p.fill("#f1f1ee", body)
	p.line(quiet, thin, append(body, body[0])...)
	for _, k := range f.Keepout {
		ring := k.Corners()
		p.dashes("#c2451e", thin, append(ring, ring[0])...)
	}
	for _, pad := range f.Pads {
		if !pad.Bare {
			p.fill(coppers[0][ofTrack], pad.Shape().Outline(0))
		}
		if pad.Drilled() {
			p.fill(paper, pad.Hole().Outline(0))
			ring := pad.Hole().Outline(0)
			p.line(quiet, thin, append(ring, ring[0])...)
		}
		if pad.Number != "" {
			long := ink.Width(pad.Number, letter)
			upright := pad.H > pad.W && long > 0.95*pad.W
			tall := min(letter, letter*0.95*max(pad.W, pad.H)/long)
			p.text(inked, paper, pad.Number, pad.At, tall, upright)
		}
	}
	// All pads together are measured below and at the right, the body at the other two
	// sides, and the distance of the first pins between that.
	copper := geom.Nothing()
	for _, pad := range f.Pads {
		if !pad.Bare {
			copper = copper.Join(geom.Around(pad.At, pad.W, pad.H))
		}
	}
	far := 0.11 * size
	p.measure("pads", copper.Lo, geom.Point{copper.Hi[0], copper.Lo[1]}, geom.Point{0, all.Lo[1] - far - copper.Lo[1]}, letter)
	p.measure("pads", geom.Point{copper.Hi[0], copper.Lo[1]}, copper.Hi, geom.Point{all.Hi[0] + far - copper.Hi[0], 0}, letter)
	p.measure("body", geom.Point{f.Body.Lo[0], f.Body.Hi[1]}, f.Body.Hi, geom.Point{0, all.Hi[1] + far - f.Body.Hi[1]}, letter)
	p.measure("body", f.Body.Lo, geom.Point{f.Body.Lo[0], f.Body.Hi[1]}, geom.Point{all.Lo[0] - far - f.Body.Lo[0], 0}, letter)
	p.pitch(f, all, 0.5*far, letter)
	for i, line := range sizes(f) {
		render.Write(p.NRGBA, 16, 54+20*i, line)
	}
	return p.NRGBA
}

// pitch measures from pin 1 to the pin beside it.
func (p *plot) pitch(f parts.Footprint, all geom.Box, far, letter float64) {
	first := slices.IndexFunc(f.Pads, func(o parts.Pad) bool { return !o.Bare })
	if first < 0 {
		return
	}
	a := f.Pads[first]
	next, least := -1, math.Inf(1)
	for i, b := range f.Pads {
		if i != first && !b.Bare && b.W == a.W && b.H == a.H && (b.At[0] == a.At[0] || b.At[1] == a.At[1]) && a.At.To(b.At) < least {
			next, least = i, a.At.To(b.At)
		}
	}
	if next < 0 {
		return
	}
	b := f.Pads[next].At
	by := geom.Point{all.Lo[0] - far - b[0], 0}
	if a.At[1] == b[1] {
		by = geom.Point{0, all.Lo[1] - far - b[1]}
		if a.At[1] > all.Middle()[1] {
			by[1] = all.Hi[1] + far - b[1]
		}
	}
	p.measure("", a.At, b, by, letter)
}

// sizes lists the sizes of the pads with the pins that have them.
func sizes(f parts.Footprint) []string {
	var order []string
	pins := map[string][]string{}
	for _, pad := range f.Pads {
		n := render.Number
		text := n(pad.W) + " x " + n(pad.H)
		if pad.Form == parts.Round {
			text = "round " + n(pad.W)
		}
		hole := n(pad.Drill[0])
		if pad.Drill[0] != pad.Drill[1] {
			hole += " x " + n(pad.Drill[1])
		}
		number := pad.Number
		if pad.Bare {
			text, number = hole, "holes without copper"
		} else if pad.Drilled() {
			text += ", hole " + hole
		}
		if pins[text] == nil {
			order = append(order, text)
		}
		if !slices.Contains(pins[text], number) {
			pins[text] = append(pins[text], number)
		}
	}
	for i, text := range order {
		names := pins[text]
		if len(names) > 8 {
			names = append(names[:7:7], fmt.Sprintf("... %d in all", len(names)))
		}
		order[i] = strings.Join(names, " ") + ": " + text
	}
	return order
}

// dashes is a broken line.
func (p *plot) dashes(color string, width float64, points ...geom.Point) {
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		step := 8 * width
		for at := 0.0; at < a.To(b); at += 2 * step {
			along := b.Sub(a).Unit()
			p.line(color, width, a.Add(along.Scale(at)), a.Add(along.Scale(math.Min(at+step, a.To(b)))))
		}
	}
}

// measure writes the distance of two points beside a line that is moved away from
// them.
func (p *plot) measure(what string, a, b, by geom.Point, letter float64) {
	c, d := a.Add(by), b.Add(by)
	thin := 1.4 / p.scale
	p.line(measured, 0.6*thin, a, c)
	p.line(measured, 0.6*thin, b, d)
	p.line(measured, thin, c, d)
	along := b.Sub(a).Unit()
	tick := geom.Point{along[0] - along[1], along[0] + along[1]}.Scale(0.35 * letter)
	for _, end := range []geom.Point{c, d} {
		p.line(measured, 1.5*thin, end.Sub(tick), end.Add(tick))
	}
	text := strings.TrimSpace(what + " " + render.Number(a.To(b)))
	room := geom.Point{ink.Width(text, letter) + letter, 1.4 * letter}
	upright, at := math.Abs(along[1]) > 0.5, c.Mid(d)
	if room[0]+letter > a.To(b) { // too short to be written on
		at = at.Add(by.Unit().Scale(1.3 * letter))
	}
	if upright {
		room[0], room[1] = room[1], room[0]
	}
	p.fill(paper, geom.Around(at, room[0], room[1]).Corners())
	p.text(measured, paper, text, at, letter, upright)
}
