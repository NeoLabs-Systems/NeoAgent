package layout

import (
	"math"
	"math/rand/v2"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// annealer is one search on its way.
type annealer struct {
	*placer
	r *rand.Rand
	s *state

	gap   float64 // wanted between the courts of two components
	press float64 // price of an overlap
	heat  float64 // how much worse a move may be
	reach float64 // how far a component may jump
}

func (a *annealer) run(steps int) {
	sizing := a.open[0] || a.open[1]
	for step := range steps {
		t := float64(step) / float64(steps)
		a.heat = 25 * math.Pow(0.002, t)
		a.press = 0.3 * math.Pow(200, t)
		a.reach = max(0.3, max(a.s.w, a.s.h)*0.5*(1-t)*(1-t))
		if sizing && t > 0.8 { // whole millimetres, and then only tidying up
			sizing = false
			a.round()
		}
		if sizing && a.r.Float64() < 0.04 {
			a.size()
			continue
		}
		i := a.free[a.r.IntN(len(a.free))]
		switch kind := a.r.Float64(); {
		case a.edge[i] != nil:
			a.slide(i, kind)
		case kind < 0.07:
			a.swap(i)
		case kind < 0.2:
			a.try(i, board.Place{At: a.s.at[i].At, Turn: 90 * a.r.IntN(4)})
		case kind < 0.45:
			if at, ok := a.snap(i); ok {
				a.try(i, at)
			}
		default:
			a.try(i, a.jump(i, kind > 0.75))
		}
	}
}

// accept says whether a change of the cost is taken.
func (a *annealer) accept(change float64) bool {
	return change <= 0 || a.r.Float64() < math.Exp(-change/a.heat)
}

// try moves a component if the result is accepted.
func (a *annealer) try(i int, to board.Place) {
	old := a.s.at[i]
	before := a.local(i)
	a.put(a.s, i, to)
	if !a.accept(a.local(i) - before) {
		a.put(a.s, i, old)
	}
}

// swap changes the places of two components.
func (a *annealer) swap(i int) {
	j := a.free[a.r.IntN(len(a.free))]
	if j == i || a.edge[j] != nil {
		return
	}
	pi, pj := a.s.at[i], a.s.at[j]
	before := a.local(i) + a.local(j)
	a.put(a.s, i, board.Place{At: pj.At, Turn: pi.Turn})
	a.put(a.s, j, board.Place{At: pi.At, Turn: pj.Turn})
	if !a.accept(a.local(i) + a.local(j) - before) {
		a.put(a.s, i, pi)
		a.put(a.s, j, pj)
	}
}

// jump is a random place nearby, or one straight to the side.
func (a *annealer) jump(i int, straight bool) board.Place {
	old := a.s.at[i]
	at := old
	at.At[0] = grid(min(a.s.w, max(0, old.At[0]+(2*a.r.Float64()-1)*a.reach)))
	at.At[1] = grid(min(a.s.h, max(0, old.At[1]+(2*a.r.Float64()-1)*a.reach)))
	if straight {
		axis := a.r.IntN(2)
		at.At[axis] = old.At[axis]
	}
	return at
}

// snap is a place that looks deliberate: in line with a neighbour, right beside it,
// opposite of an equal component, or on the middle axis.
func (a *annealer) snap(i int) (board.Place, bool) {
	n := len(a.s.at)
	if n < 2 {
		return board.Place{}, false
	}
	j := a.r.IntN(n - 1)
	if j >= i {
		j++
	}
	at := a.s.at[i]
	if a.two[i] && a.two[j] && a.r.Float64() < 0.5 {
		at.Turn = a.s.at[j].Turn
	}
	court := a.courts[i][quarter(at.Turn)]
	middle := court.Middle().Add(at.At)
	half := geom.Point{court.W() / 2, court.H() / 2}
	other := a.s.courts[j]
	center := other.Middle()
	apart := middle.Sub(center)
	near := max(math.Abs(apart[0]), math.Abs(apart[1])) < max(a.reach, 4)
	to := middle
	switch way := a.r.IntN(6); {
	case way < 2 && near: // the same left, middle or right; the same bottom, middle or top
		to[way] = [3]float64{other.Lo[way] + half[way], other.Hi[way] - half[way], center[way]}[a.r.IntN(3)]
	case way == 2 || way == 3: // beside it
		axis := way - 2
		to[1-axis] = center[1-axis]
		to[axis] = other.Hi[axis] + a.gap + half[axis]
		if a.r.Float64() < 0.5 {
			to[axis] = other.Lo[axis] - a.gap - half[axis]
		}
	case way == 4 && a.class[i] == a.class[j]:
		to = geom.Point{a.s.w - center[0], center[1]}
	case way == 5:
		to[0] = a.s.w / 2
	default:
		return at, false
	}
	at.At = at.At.Add(to.Sub(middle))
	return at, true
}

// slide moves a component along its edge: anywhere, to the middle, or level with one
// at an edge that runs the same way.
func (a *annealer) slide(i int, kind float64) {
	axis := a.along(i)
	length := a.s.side(axis)
	body := a.bodies[i][quarter(a.s.at[i].Turn)]
	half := (body.Hi[axis] - body.Lo[axis]) / 2
	now := body.Middle()[axis] + a.s.at[i].At[axis]
	to := grid(now + (2*a.r.Float64()-1)*a.reach)
	switch {
	case kind < 0.1:
		to = length / 2
	case kind < 0.35:
		j := a.r.IntN(len(a.edge))
		if j == i || a.edge[j] == nil || a.along(j) != axis {
			break
		}
		o := a.bodies[j][quarter(a.s.at[j].Turn)]
		shift := a.s.at[j].At[axis]
		to = [3]float64{o.Lo[axis] + shift + half, o.Hi[axis] + shift - half, o.Middle()[axis] + shift}[a.r.IntN(3)]
	}
	a.try(i, a.atEdge(i, a.within(i, to, length), a.s.w, a.s.h))
}

// size makes the board a little larger or smaller.
func (a *annealer) size() {
	axis := a.r.IntN(2)
	if !a.open[axis] {
		axis = 1 - axis
	}
	by := 0.2 * float64(1+a.r.IntN(min(20, max(1, int(2*a.reach)))))
	if a.r.Float64() < 0.6 {
		by = -by
	}
	length := a.s.side(axis)
	if length+by < a.least[axis] {
		return
	}
	next := a.resize(a.s, axis, a.r.Float64()*length, by)
	now, _ := a.total(a.s)
	then, _ := a.total(next)
	if a.accept(then - now) {
		a.s = next
	}
}

// round brings the board up to whole millimetres.
func (a *annealer) round() {
	for axis, open := range a.open {
		length := a.s.side(axis)
		if up := math.Ceil(length-1e-6) - length; open && up > 1e-6 {
			a.s = a.resize(a.s, axis, length/2, up)
		}
	}
}
