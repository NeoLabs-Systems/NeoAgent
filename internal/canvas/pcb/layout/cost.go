package layout

import (
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// What an arrangement costs. The unit is about a millimetre of track.

const (
	areaPrice = 0.8 // of a square millimetre of board
	exact     = 0.02
)

// total is the cost of the whole arrangement, and how much its components overlap.
func (a *annealer) total(s *state) (cost, overlap float64) {
	for i := range a.wires {
		cost += a.wire(s, i)
	}
	for i := range a.close {
		cost += a.nearness(s, i)
	}
	for _, w := range a.d.Away {
		cost += a.apart(s, w)
	}
	for _, w := range a.d.Between {
		cost += a.wall(s, w)
	}
	for i := range s.at {
		overlap += a.outside(s, i)
		cost += a.axis(s, i)
		for j := range i {
			overlap += 2 * a.overlap(s, i, j)
			cost += a.covered(s, i, j) + a.covered(s, j, i) + a.looks(s, i, j)
		}
	}
	return cost + areaPrice*s.w*s.h + a.press*overlap, overlap
}

// local is the part of the cost that moving one component changes.
func (a *annealer) local(i int) float64 {
	s := a.s
	cost := a.press*a.outside(s, i) + a.axis(s, i)
	for _, w := range a.of[i] {
		cost += a.wire(s, w)
	}
	for _, c := range a.nearTo[i] {
		cost += a.nearness(s, c)
	}
	for _, w := range a.d.Away {
		if w.Comp == i || w.From == i {
			cost += a.apart(s, w)
		}
	}
	for _, w := range a.d.Between {
		if w.Slot == i || w.A == i || w.B == i {
			cost += a.wall(s, w)
		}
	}
	for j := range s.at {
		if j != i {
			cost += a.press*a.overlap(s, i, j) + a.covered(s, i, j) + a.covered(s, j, i) + a.looks(s, i, j)
		}
	}
	return cost
}

func (s *state) spot(p spot) geom.Point {
	at := &s.at[p.comp]
	return p.at[quarter(at.Turn)].Add(at.At)
}

// wire is half the way around the pads of a net.
func (a *annealer) wire(s *state, i int) float64 {
	w := &a.wires[i]
	b := geom.Nothing()
	for _, p := range w.pins {
		q := s.spot(p)
		b = geom.Box{Lo: geom.Point{min(b.Lo[0], q[0]), min(b.Lo[1], q[1])}, Hi: geom.Point{max(b.Hi[0], q[0]), max(b.Hi[1], q[1])}}
	}
	if len(w.pins) == 0 {
		return 0
	}
	return w.weight * (b.W() + b.H())
}

func (a *annealer) nearness(s *state, i int) float64 {
	c := &a.close[i]
	far := s.spot(c.a).To(s.spot(c.b))
	return 1.5*far + 25*max(0, far-0.85*c.mm)
}

// overlap is how much the courts of two components are in each other's way.
func (a *annealer) overlap(s *state, i, j int) float64 {
	p, q := &s.courts[i], &s.courts[j]
	dx := min(p.Hi[0], q.Hi[0]) - max(p.Lo[0], q.Lo[0]) + a.gap
	if dx <= 1e-6 {
		return 0
	}
	dy := min(p.Hi[1], q.Hi[1]) - max(p.Lo[1], q.Lo[1]) + a.gap
	if dy <= 1e-6 {
		return 0
	}
	return 2 + 4*min(dx, dy) + dx*dy
}

// outside is how far a component is over the edge.
func (a *annealer) outside(s *state, i int) float64 {
	if a.edge[i] != nil {
		return 0
	}
	const margin = 0.4
	c := &s.courts[i]
	cost := 0.0
	for _, over := range [4]float64{margin - c.Lo[0], margin - c.Lo[1], c.Hi[0] - s.w + margin, c.Hi[1] - s.h + margin} {
		if over > 1e-6 {
			cost += 2 + 6*over
		}
	}
	r := a.d.Corner
	if min(c.Lo[0], c.Lo[1], s.w-c.Hi[0], s.h-c.Hi[1]) > r {
		return cost
	}
	outline := board.Outline{W: s.w, H: s.h, Corner: r}
	for _, p := range [4]geom.Point{c.Lo, {c.Hi[0], c.Lo[1]}, c.Hi, {c.Lo[0], c.Hi[1]}} {
		round := min(p[0], s.w-p[0]) < r && min(p[1], s.h-p[1]) < r
		if gap := outline.Gap(p); round && gap < 0.3 {
			cost += 1 + 6*(0.3-gap)
		}
	}
	return cost
}

// covered asks that nothing stands where the pin names of a header are printed. It is
// a wish: a board that is too small may ignore it.
func (a *annealer) covered(s *state, header, other int) float64 {
	room := a.names[header]
	if room == 0 {
		return 0
	}
	strip, o := s.courts[header], &s.courts[other]
	axis := 0 // the names stand to the side the board is on
	if strip.W() > strip.H() {
		axis = 1
	}
	if strip.Lo[axis]+strip.Hi[axis] > s.side(axis) {
		strip.Hi[axis] = strip.Lo[axis]
		strip.Lo[axis] -= room
	} else {
		strip.Lo[axis] = strip.Hi[axis]
		strip.Hi[axis] += room
	}
	dx := min(strip.Hi[0], o.Hi[0]) - max(strip.Lo[0], o.Lo[0])
	dy := min(strip.Hi[1], o.Hi[1]) - max(strip.Lo[1], o.Lo[1])
	if dx <= 0 || dy <= 0 {
		return 0
	}
	cost := 2 + 1.5*dx*dy
	if k := a.d.Comps[other].Kind; k == board.Hole || k == board.Slot {
		cost *= 4 // it takes the room on the back as well
	}
	return cost
}

// apart keeps two components from heating or disturbing each other.
func (a *annealer) apart(s *state, w board.Away) float64 {
	return 12 * max(0, w.MM+0.1-max(0, s.courts[w.Comp].Gap(s.courts[w.From])))
}

// wall wants a slot across the straight way between two components.
func (a *annealer) wall(s *state, w board.Between) float64 {
	from, to := s.courts[w.A].Middle(), s.courts[w.B].Middle()
	way := to.Sub(from)
	length := max(way.Length(), 0.1)
	slot := s.courts[w.Slot]
	at := slot.Middle().Sub(from)
	share := at.Dot(way) / (length * length)
	cost := 3 * math.Abs(at.Cross(way)) / length
	if share < 0.1 || share > 0.9 {
		cost += 20 + 5*length*math.Abs(share-0.5)
	}
	if lies, upright := slot.W() > slot.H(), math.Abs(way[1]) >= math.Abs(way[0]); lies != upright {
		cost += 25
	}
	return cost
}

// lineUp is how far two stretches are from sharing an end or the middle.
func lineUp(a0, a1, b0, b1 float64) float64 {
	return min(math.Abs(a0-b0), math.Abs(a1-b1), math.Abs(a0+a1-b0-b1)/2)
}

// looks rewards two components that stand in line, turned alike, evenly spaced or
// mirrored; to be nearly in line looks worst.
func (a *annealer) looks(s *state, i, j int) float64 {
	small, same := a.small[i] && a.small[j], a.class[i] == a.class[j]
	if !small && !same {
		return 0
	}
	p, q := &s.courts[i], &s.courts[j]
	gx, gy := max(p.Lo[0]-q.Hi[0], q.Lo[0]-p.Hi[0]), max(p.Lo[1]-q.Hi[1], q.Lo[1]-p.Hi[1])
	gap := max(gx, gy)
	if !same && gap >= 3 {
		return 0
	}
	offX, offY := lineUp(p.Lo[0], p.Hi[0], q.Lo[0], q.Hi[0]), lineUp(p.Lo[1], p.Hi[1], q.Lo[1], q.Hi[1])
	cost := 0.0
	if small && gap < 3 {
		weight := 1 - max(0, gap)/3
		off := offX // one above the other
		if gx > gy {
			off = offY
		}
		if off < exact {
			cost -= 3 * weight
		} else if off < 0.7 {
			cost += 2 * weight
		}
		if a.two[i] && a.two[j] {
			if (s.at[i].Turn-s.at[j].Turn)%180 == 0 {
				cost -= weight
			} else {
				cost += 1.5 * weight
			}
		}
		if same && min(offX, offY) < exact && math.Abs(gap-a.gap) < exact {
			cost -= 1.5
		}
	}
	if same {
		weight := 1.0
		if !small {
			weight = 7 // two connectors at opposite edges set the look of the board
		}
		mirrorX, mirrorY := math.Abs(p.Lo[0]+p.Hi[0]+q.Lo[0]+q.Hi[0]-2*s.w)/2, math.Abs(p.Lo[1]+p.Hi[1]+q.Lo[1]+q.Hi[1]-2*s.h)/2
		if mirrorX < exact && offY < exact {
			cost -= 5 * weight
		} else if mirrorX < 1 && offY < 1 {
			cost += 2 * weight
		}
		if mirrorY < exact && offX < exact {
			cost -= 2
		}
	}
	return cost
}

// axis wants the larger components on the middle of the board, not just beside it.
func (a *annealer) axis(s *state, i int) float64 {
	c := &s.courts[i]
	if max(c.W(), c.H()) < 2.5 {
		return 0
	}
	switch off := math.Abs(c.Lo[0]+c.Hi[0]-s.w) / 2; {
	case off < exact:
		return -3
	case off < 0.6:
		return 1.5
	}
	return 0
}
