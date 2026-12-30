package drc

import (
	"math"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// room checks that every component has space of its own.
func (c *checker) room() {
	for i, a := range c.courts {
		c.Judged++
		comp := &c.d.Comps[i]
		for j, b := range c.courts[:i] {
			if gap := a.Gap(b); gap < -tiny {
				c.Fault("L-COURT", c.d.Comps[j].Ref+" / "+comp.Ref, "they are %.2f mm in each other's way", -gap).On(c.l.Places[i].At)
			}
		}
		if _, ok := c.d.Edges[i]; ok {
			continue
		}
		for _, p := range a.Corners() {
			if c.l.Outline.Gap(p) < -tiny {
				c.Fault("L-COURT", comp.Ref, "it reaches over the edge of the board").On(c.l.Places[i].At)
				break
			}
		}
	}
	for i, comp := range c.d.Comps {
		for _, k := range comp.Footprint.Keepout {
			c.Judged++
			area := geom.Shape{Core: c.l.Places[i].Box(k).Corners()}
			for j, x := range c.copper {
				if x.Comp != i && x.Shape.Gap(area) < -tiny {
					c.Fault("L-KEEPOUT", c.name(x), "it is in the area that %s needs free of copper", comp.Ref).On(c.boxes[j].Middle())
				}
			}
			for _, f := range c.l.Fills {
				if f.Gap(area, 0) < -tiny {
					c.Fault("L-KEEPOUT", comp.Ref, "the ground area reaches into the space it needs free of copper").On(c.l.Places[i].At)
				}
			}
		}
	}
}

// apart is the smallest gap between the pads of two pins.
func (c *checker) apart(a, b board.Pin) float64 {
	on := func(pin board.Pin) (out []geom.Shape) {
		for _, p := range c.d.Comps[pin.Comp].Footprint.Pads {
			for _, n := range p.Pins() {
				if n == pin.Number && !p.Bare {
					out = append(out, c.l.Places[pin.Comp].Shape(p.Shape()))
				}
			}
		}
		return out
	}
	gap := math.Inf(1)
	for _, p := range on(a) {
		for _, q := range on(b) {
			gap = min(gap, p.Gap(q))
		}
	}
	return gap
}

// wishes checks where the datasheets and the author want things.
func (c *checker) wishes() {
	d := c.d
	for _, w := range d.Closeness() {
		c.Judged++
		if gap := c.apart(w.A, w.B); gap > w.MM {
			c.Fault("L-NEAR", d.Comps[w.A.Comp].Ref+" at "+d.Label(w.B), "%.1f mm apart, at most %.1f mm are wanted (%s)", gap, w.MM, w.Why).On(c.l.Places[w.A.Comp].At)
		}
	}
	for _, w := range d.Away {
		c.Judged++
		if gap := max(0, c.courts[w.Comp].Gap(c.courts[w.From])); gap < w.MM-tiny {
			c.Fault("L-AWAY", d.Comps[w.Comp].Ref+" / "+d.Comps[w.From].Ref, "%.1f mm apart, at least %.1f mm are wanted", gap, w.MM).On(c.l.Places[w.Comp].At)
		}
	}
	for _, w := range d.Between {
		c.Judged++
		slot := c.courts[w.Slot]
		a, b := geom.Point{slot.Lo[0], slot.Middle()[1]}, geom.Point{slot.Hi[0], slot.Middle()[1]}
		if slot.H() > slot.W() {
			a, b = geom.Point{slot.Middle()[0], slot.Lo[1]}, geom.Point{slot.Middle()[0], slot.Hi[1]}
		}
		if geom.Line(a, b, 0).Gap(geom.Line(c.courts[w.A].Middle(), c.courts[w.B].Middle(), 0)) > 1e-6 {
			c.Fault("L-BARRIER", d.Comps[w.Slot].Ref, "the slot does not stand between %s and %s, so it holds nothing back there", d.Comps[w.A].Ref, d.Comps[w.B].Ref).On(slot.Middle())
		}
	}
	for _, pair := range d.Pairs {
		c.Judged++
		var length [2]float64
		for i, net := range pair {
			for _, t := range c.l.Tracks {
				if t.Net == net {
					length[i] += t.A.To(t.B)
				}
			}
		}
		if off := math.Abs(length[0] - length[1]); off > 10 {
			c.Add(verdict.Warning, "L-PAIR", c.net(pair[0])+" / "+c.net(pair[1]), "their tracks are %.1f and %.1f mm long and should be about the same", length[0], length[1])
		}
	}
	if d.Width > 0 && d.Height > 0 && len(d.Comps) > 2 && Covered(d, c.l) < 0.35 {
		c.Add(verdict.Warning, "L-SPACE", "board", "components cover only %.0f %% of the board; leave out width and height to get the smallest board that works", 100*Covered(d, c.l))
	}
}

// Covered is the share of the board that components take.
func Covered(d *board.Design, l *board.Layout) float64 {
	area, whole := 0.0, geom.Box{Hi: geom.Point{l.Outline.W, l.Outline.H}}
	for i, comp := range d.Comps {
		b := l.Places[i].Box(comp.Footprint.Court)
		area += max(0, min(b.Hi[0], whole.Hi[0])-max(b.Lo[0], 0)) * max(0, min(b.Hi[1], whole.Hi[1])-max(b.Lo[1], 0))
	}
	return area / (whole.W() * whole.H())
}

// print checks that whoever solders and uses the board can tell what is what.
func (c *checker) print(i *ink.Ink) {
	c.Judged++
	if len(i.Nameless) > 0 {
		c.Add(verdict.Warning, "L-PINNAMES", strings.Join(i.Nameless, ","), "there is no room for the names of the pins on either side, and someone will plug it in the wrong way; use shorter names for the nets, or more room")
	}
	if len(i.Unmarked) > 0 {
		c.Add(verdict.Warning, "L-POLARITY", strings.Join(i.Unmarked, ","), "there is no room for the mark that shows which way round it goes; give it more space, or check it by hand when it is assembled")
	}
	if len(i.Left) > 0 {
		c.Add(verdict.Note, "L-NAMES", strings.Join(i.Left, ","), "the names are not printed, there is no room for all of them")
	}
}

// The values for cooling in datasheets hold for a test board of the JEDEC. A much
// smaller one cools less, how much less nobody says.
const (
	testBoard = 76 * 114 // mm²
	worse     = 1.5      // assumed for a small board
)

// heat warns of components that a small board may not cool well enough.
func (c *checker) heat() {
	size := c.l.Outline.W * c.l.Outline.H
	for i, watts := range c.study.Watts {
		comp := &c.d.Comps[i]
		if comp.Record == nil || watts == 0 {
			continue
		}
		cooling, ok := comp.Record.Value(nil, "theta_ja", 0)
		limit, known := comp.Record.Value(nil, "t_j_max", 0)
		if !ok || !known {
			continue
		}
		c.Judged++
		hot := c.d.Ambient + watts*cooling
		if small := c.d.Ambient + worse*watts*cooling; size < testBoard/2 && small > limit {
			c.Add(verdict.Warning, "L-HEAT", comp.Ref, "at full load it gets %.0f °C by its datasheet, which measured on a board of 76 x 114 mm. This one has %.0f x %.0f mm; if it cools %.1f times worse (assumed) that makes %.0f °C, the limit is %.0f °C. Short peaks are fine; for lasting full load take a larger board, a lower input voltage or a part that loses less",
				hot, c.l.Outline.W, c.l.Outline.H, worse, small, limit).On(c.l.Places[i].At)
		}
	}
}
