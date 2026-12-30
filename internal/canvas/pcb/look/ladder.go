package look

import (
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// step is a part with two ends in a ladder. nets are the upper and the lower one.
type step struct {
	comp int
	nets [2]int
	pins [2]string
}

// rungs are parts with two ends that are drawn one below the other, from a supply
// down to ground.
type rungs []step

// rank orders nets from ground up.
func (s *sketcher) rank(net int) int {
	switch {
	case net == s.ground:
		return 0
	case net != board.NoNet && s.rails[net]:
		return 2
	}
	return 1
}

// ladders puts all parts with two ends into columns.
func (s *sketcher) ladders() []rungs {
	var out []rungs
	var steps []step
	for i := range s.Design.Comps {
		if s.small(i) {
			steps = append(steps, s.stand(i))
		}
	}
	// Longest chains first: they begin at a supply.
	slices.SortStableFunc(steps, func(a, b step) int { return s.rank(b.nets[0]) - s.rank(a.nets[0]) })
	for _, first := range steps {
		if s.used[first.comp] {
			continue
		}
		s.used[first.comp] = true
		chain := rungs{first}
		for net := first.nets[1]; s.rank(net) == 1; {
			next := slices.IndexFunc(steps, func(t step) bool {
				return !s.used[t.comp] && t.nets[0] == net && (t.nets[1] == s.ground || len(s.Design.Nets[net].Pins) == 2)
			})
			if next < 0 {
				break
			}
			chain = append(chain, steps[next])
			s.used[steps[next].comp] = true
			net = steps[next].nets[1]
		}
		out = append(out, chain)
	}
	return out
}

// stand turns a part so that its higher end is up.
func (s *sketcher) stand(comp int) step {
	pins := s.Design.Comps[comp].Pins()
	t := step{comp: comp}
	for i, number := range pins {
		t.nets[i], t.pins[i] = s.Design.NetOf(board.Pin{Comp: comp, Number: number}), number
	}
	if s.rank(t.nets[1]) > s.rank(t.nets[0]) {
		t.nets[0], t.nets[1] = t.nets[1], t.nets[0]
		t.pins[0], t.pins[1] = t.pins[1], t.pins[0]
	}
	return t
}

// served is the larger part a column belongs to: the one it was wished near to, or
// the closest one that shares a net with it, signals before supplies.
func (s *sketcher) served(l rungs, mains []int) int {
	for _, wish := range s.Design.Near {
		if wish.Comp == l[0].comp && slices.Contains(mains, wish.To.Comp) {
			return wish.To.Comp
		}
	}
	at := func(comp int) geom.Point {
		return s.Layout.Places[comp].Box(s.Design.Comps[comp].Footprint.Body).Middle()
	}
	for _, rank := range []int{1, 2, 0} {
		best, least := board.NoComp, math.Inf(1)
		for _, t := range l {
			for _, net := range t.nets {
				if net == board.NoNet || s.rank(net) != rank {
					continue
				}
				for _, p := range s.Design.Nets[net].Pins {
					far := at(p.Comp).To(at(t.comp))
					if s.Design.Comps[p.Comp].Kind == board.Header {
						far += 1000 // only if there is nothing else
					}
					if far < least && slices.Contains(mains, p.Comp) {
						best, least = p.Comp, far
					}
				}
			}
		}
		if best != board.NoComp {
			return best
		}
	}
	return board.NoComp
}

const stepHeight = 4.4

// ladder draws a column.
func (s *sketcher) ladder(l rungs) *plan {
	p := newPlan()
	y := 0.0
	for i, t := range l {
		p.net = t.nets[0]
		if at := (geom.Point{0, y}); t.nets[0] != board.NoNet {
			switch {
			case i > 0: // between two parts
				p.draw(markWire, at, geom.Point{1, y})
				s.tag(p, t.nets[0], geom.Point{1.4, y}, 1)
			case s.rank(t.nets[0]) == 0:
				p.earth(at)
			default:
				p.draw(markWire, geom.Point{-0.8, y}, geom.Point{0.8, y})
				s.tag(p, t.nets[0], geom.Point{0, y + 0.95}, 0)
			}
		}
		s.symbol(p, t, y)
		y -= stepHeight
	}
	last := l[len(l)-1].nets[1]
	p.net = last
	switch end := (geom.Point{0, y}); {
	case last == board.NoNet:
	case last == s.ground:
		p.earth(end)
	default:
		p.draw(markWire, geom.Point{-0.8, y}, geom.Point{0.8, y})
		s.tag(p, last, geom.Point{0, y - 0.95}, 0)
	}
	return p
}

// symbol draws a part with two ends upright below a point.
func (s *sketcher) symbol(p *plan, t step, top float64) {
	c := &s.Design.Comps[t.comp]
	middle := top - stepHeight/2
	half := 1.1
	at := func(x, y float64) geom.Point { return geom.Point{x, middle + y} }
	p.comp, p.net = t.comp, board.NoNet
	defer func() { p.comp = board.NoComp }()
	switch c.Kind {
	case board.Capacitor:
		half = 0.25
		p.draw(markLine, at(-0.95, half), at(0.95, half))
		p.draw(markLine, at(-0.95, -half), at(0.95, -half))
	case "led", "diode":
		half = 0.75
		down := 1.0 // the way current flows
		if pin := c.Pin(t.pins[0]); pin != nil && cathode(pin.Name) {
			down = -1
		}
		p.draw(markSolid, at(-0.85, 0.75*down), at(0.85, 0.75*down), at(0, -0.75*down))
		p.draw(markLine, at(-0.85, -0.75*down), at(0.85, -0.75*down))
		if c.Kind == "led" {
			for _, y := range []float64{0.45, -0.25} {
				p.draw(markLine, at(-1.05, y), at(-1.75, y+0.55))
				p.draw(markLine, at(-1.75, y+0.15), at(-1.75, y+0.55), at(-1.35, y+0.55))
			}
		}
	case "crystal":
		half = 0.8
		p.draw(markBody, at(-0.9, -0.4), at(0.9, -0.4), at(0.9, 0.4), at(-0.9, 0.4))
		p.draw(markLine, at(-0.9, half), at(0.9, half))
		p.draw(markLine, at(-0.9, -half), at(0.9, -half))
	case "switch":
		half = 0.9
		p.draw(markLine, at(0, -half), at(-0.9, half))
	default:
		p.draw(markBody, at(-0.55, -half), at(0.55, -half), at(0.55, half), at(-0.55, half))
	}
	p.write(markRef, c.Ref, 1.5, middle+0.65, 0.85, 1)
	value := c.Amount()
	if c.Record != nil {
		value = c.Record.MPN
	}
	p.write(markValue, value, 1.5, middle-0.65, 0.75, 1)
	p.net = t.nets[0]
	p.draw(markWire, geom.Point{0, top}, at(0, half))
	p.net = t.nets[1]
	p.draw(markWire, at(0, -half), geom.Point{0, top - stepHeight})
}
