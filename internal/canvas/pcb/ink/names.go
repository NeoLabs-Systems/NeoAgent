package ink

import (
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// wish is a set of names for the front.
type wish struct {
	pins   bool // of the headers
	who    group
	long   bool // headers with what they are for
	height float64
	some   bool // take those that fit
}

// group are the components with a name.
type group int

const (
	all        group = iota
	notSmall         // without resistors and capacitors
	onlyByHand       // what is plugged or probed
)

// wishes are the sets worth trying, the fullest first.
func wishes() []wish {
	var out []wish
	for _, pins := range []bool{true, false} {
		for _, who := range []group{all, notSmall, onlyByHand} {
			for _, long := range []bool{true, false} {
				for _, height := range []float64{board.InkHeight, smallHeight} {
					out = append(out, wish{pins, who, long, height, false})
				}
			}
		}
	}
	out[len(out)-1].some = true
	return out
}

// byHand says whether people plug or probe the component.
func byHand(c *board.Comp) bool { return c.Kind == board.Header || c.Kind == board.TestPoint }

// save remembers the sheet and gives the way back to it.
func (s *sheet) save() func() {
	before, taken := s.print, len(s.taken)
	return func() { s.print, s.taken = before, s.taken[:taken] }
}

// names prints the fullest set of names that fits, and says whether the pins of the
// headers are among them.
func (s *sheet) names() bool {
	back := s.save()
	for _, w := range wishes() {
		if s.try(w) {
			return w.pins
		}
		back()
	}
	return false
}

func (s *sheet) try(w wish) bool {
	var small, others []int
	for i := range s.d.Comps {
		switch c := &s.d.Comps[i]; {
		case !printed(c):
		case c.Two():
			small = append(small, i)
		default:
			others = append(others, i)
		}
	}
	if w.pins {
		for _, i := range others {
			if s.d.Comps[i].Kind == board.Header && !s.pinsBeside(i, w.height) {
				return false
			}
		}
	}
	for _, i := range append(others, small...) { // the small ones make do with what is left
		c := &s.d.Comps[i]
		wanted := w.who == all || byHand(c) || w.who == notSmall && !c.Two()
		if wanted && s.name(i, w) {
			continue
		}
		if wanted && !w.some {
			return false
		}
		s.left = append(s.left, c.Ref)
	}
	return true
}

// pinsBeside prints the names of all pins of a header in front, on the side with room.
func (s *sheet) pinsBeside(comp int, height float64) bool {
	for _, gap := range []float64{0.2, 0.45} {
		if s.pins(comp, height, 1, gap) || s.pins(comp, height, -1, gap) {
			return true
		}
	}
	return false
}

// pins prints beside each pin of a header what it carries, across the row. side is 1
// for the right of it or above, -1 for the other one.
func (s *sheet) pins(comp int, height, side, gap float64) bool {
	back := s.save()
	court := s.court(comp)
	flat := court.W() > court.H()
	for _, p := range s.d.Comps[comp].Footprint.Pads {
		net := s.d.NetOf(board.Pin{Comp: comp, Number: p.Number})
		if net == board.NoNet {
			continue
		}
		name := s.d.Nets[net].Name
		at, away := s.l.Places[comp].Point(p.At), side*(Width(name, height)/2+gap)
		if flat {
			at[1] = court.Middle()[1] + side*court.H()/2 + away
		} else {
			at[0] = court.Middle()[0] + side*court.W()/2 + away
		}
		box, ok := s.put(word{text: name, at: at, height: height, width: board.InkWidth, turned: flat, own: comp, air: 0.1})
		if !ok {
			back()
			return false
		}
		s.labels = append(s.labels, Label{name, comp, p.Number, s.layer, box, height})
	}
	return true
}

// name prints the name of a component beside it.
func (s *sheet) name(comp int, w wish) bool {
	c := &s.d.Comps[comp]
	text := c.Ref
	if w.long && byHand(c) && c.Text != "" {
		text += " " + c.Text
	}
	back := s.save()
	for _, at := range s.spots(comp, text, w) {
		box, ok := s.put(word{text: text, at: at, height: w.height, width: board.InkWidth, own: comp, air: 0.3})
		if ok && (w.some || s.closest(comp, box)) {
			s.labels = append(s.labels, Label{text, comp, "", s.layer, box, w.height})
			return true
		}
		if ok {
			back()
		}
	}
	return false
}

// closest says whether no other component is as close: people read a name as that of
// the component next to it.
func (s *sheet) closest(comp int, box geom.Box) bool {
	own := max(0, s.bodies[comp].Gap(box))
	return !slices.ContainsFunc(s.bodies, func(b geom.Box) bool { return b != s.bodies[comp] && max(0, b.Gap(box)) <= own+0.05 })
}

// spots are the places for a name, the best first: around the middle of each side,
// then further along it.
func (s *sheet) spots(comp int, text string, w wish) []geom.Point {
	court, c := s.court(comp), &s.d.Comps[comp]
	middle, long, high := court.Middle(), Width(text, w.height)/2, w.height/2
	row := byHand(c) && len(c.Footprint.Pads) > 1
	count := 13
	if row {
		count = 25
	}
	var out []geom.Point
	if court.W() > 6 {
		out = append(out, middle)
	}
	for i := range count {
		along := swing(i) * 0.4
		out = append(out,
			geom.Point{middle[0] + along, court.Hi[1] + high + 0.1}, geom.Point{middle[0] + along, court.Lo[1] - high - 0.1},
			geom.Point{court.Hi[0] + long + 0.15, middle[1] + along}, geom.Point{court.Lo[0] - long - 0.15, middle[1] + along})
	}
	if !row {
		return out
	}
	// Beside its pins the name of a header would look like one more of theirs.
	across := 0
	if court.W() > court.H() {
		across = 1
	}
	beside := func(p geom.Point) bool {
		in := func(axis int) bool { return p[axis] > court.Lo[axis] && p[axis] < court.Hi[axis] }
		return in(1-across) && !in(across)
	}
	slices.SortStableFunc(out, func(a, b geom.Point) int {
		switch {
		case beside(a) == beside(b):
			return 0
		case beside(b):
			return -1
		}
		return 1
	})
	if w.long {
		out = slices.DeleteFunc(out, beside)
	}
	return out
}

// swing counts 0, -1, 1, -2, 2, …
func swing(i int) float64 {
	step := math.Ceil(float64(i) / 2)
	if i%2 == 1 {
		return -step
	}
	return step
}
