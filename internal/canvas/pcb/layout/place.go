package layout

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// Placing is simulated annealing: components move, turn and swap at random, worse
// states are allowed less and less, and overlaps cost more and more. If the size of
// the board is open, it takes part in the search.

// state is one arrangement.
type state struct {
	w, h   float64
	at     []board.Place
	courts []geom.Box
}

func (s *state) clone() *state {
	return &state{s.w, s.h, slices.Clone(s.at), slices.Clone(s.courts)}
}

func (s *state) side(axis int) float64 {
	if axis == 0 {
		return s.w
	}
	return s.h
}

// placer knows what a design asks of an arrangement.
type placer struct {
	d      *board.Design
	courts [][4]geom.Box // by component and turn
	bodies [][4]geom.Box
	wires  []wire
	of     [][]int // wires by component
	close  []nearby
	nearTo [][]int // close by component
	edge   []*board.Edge
	fixed  []*board.Place
	free   []int // components the search may move

	names []float64 // room for the pin names beside a header
	small []bool    // lines up with its neighbours
	two   []bool    // has two pads, so half a turn makes no difference to the eye
	class []int     // equal components have the same one

	open  [2]bool    // sides of the board without a given length
	least [2]float64 // lengths they cannot go below
	start [2]float64
}

type wire struct {
	pins   []spot
	weight float64
}

// spot is a pad of a component, by turn.
type spot struct {
	comp int
	at   [4]geom.Point
}

type nearby struct {
	a, b spot
	mm   float64
}

func quarter(turn int) int { return (turn/90%4 + 4) % 4 }

func turned(b geom.Box) (out [4]geom.Box) {
	for i := range out {
		out[i] = b.Place(geom.Point{}, 90*i)
	}
	return out
}

func newPlacer(d *board.Design, rails []bool) *placer {
	n := len(d.Comps)
	p := &placer{
		d: d, of: make([][]int, n), nearTo: make([][]int, n), edge: make([]*board.Edge, n), fixed: make([]*board.Place, n),
		names: make([]float64, n), small: make([]bool, n), two: make([]bool, n), class: make([]int, n),
		open: [2]bool{d.Width == 0, d.Height == 0}, least: [2]float64{4, 4},
	}
	pad := func(pin board.Pin) spot {
		s := spot{comp: pin.Comp}
		at := d.Comps[pin.Comp].Footprint.Middle(pin.Number)
		for i := range s.at {
			s.at[i] = at.Turn(90 * i)
		}
		return s
	}
	for i, net := range d.Nets {
		if i == d.Ground() {
			continue // it is an area, not a track
		}
		w := wire{weight: 1}
		if rails[i] {
			w.weight = 0.5
		}
		for _, pin := range net.Pins {
			w.pins = append(w.pins, pad(pin))
			if !slices.Contains(p.of[pin.Comp], len(p.wires)) {
				p.of[pin.Comp] = append(p.of[pin.Comp], len(p.wires))
			}
		}
		p.wires = append(p.wires, w)
	}
	for i, c := range d.Closeness() {
		p.close = append(p.close, nearby{pad(c.A), pad(c.B), c.MM})
		p.nearTo[c.A.Comp] = append(p.nearTo[c.A.Comp], i)
		p.nearTo[c.B.Comp] = append(p.nearTo[c.B.Comp], i)
	}
	area := 0.0
	for i, c := range d.Comps {
		p.courts = append(p.courts, turned(c.Footprint.Court))
		p.bodies = append(p.bodies, turned(c.Footprint.Body))
		if e, ok := d.Edges[i]; ok {
			p.edge[i] = &e
		}
		if at, ok := d.Fixed[i]; ok {
			p.fixed[i] = &at
		}
		if p.fixed[i] == nil && (p.edge[i] == nil || p.edge[i].At < 0 && !p.edge[i].Center) {
			p.free = append(p.free, i)
		}
		body := c.Footprint.Body
		p.small[i] = max(body.W(), body.H()) < 5 && c.Bodied() && p.edge[i] == nil
		p.two[i] = len(c.Footprint.Pads) == 2
		if c.Kind == board.Header {
			p.names[i] = nameRoom(d, i)
		}
		p.class[i] = slices.IndexFunc(d.Comps[:i+1], func(o board.Comp) bool {
			return o.Kind == c.Kind && o.Package == c.Package
		})
		area += p.floor(i)
	}
	for i := range d.Comps { // two headers at edges belong together, whatever their length
		if d.Comps[i].Kind == board.Header && p.edge[i] != nil {
			p.class[i] = slices.IndexFunc(d.Comps, func(o board.Comp) bool {
				k, _ := d.Comp(o.Ref)
				return o.Kind == board.Header && p.edge[k] != nil
			})
		}
	}
	for axis := range p.start {
		p.start[axis] = max(p.least[axis], 0.8*math.Sqrt(area))
	}
	return p
}

// floor makes sure that a component fits the board, and returns its area.
func (p *placer) floor(i int) float64 {
	court := p.courts[i][0]
	if e := p.edge[i]; e != nil {
		court = p.courts[i][quarter(e.Turn)]
		size := [2]float64{court.W(), court.H()}
		along := p.along(i)
		p.least[along] = max(p.least[along], size[along]+0.6)
		p.least[1-along] = max(p.least[1-along], size[1-along]-e.Over)
	} else {
		narrow := min(court.W(), court.H())
		p.least[0], p.least[1] = max(p.least[0], narrow), max(p.least[1], narrow)
	}
	return court.W() * court.H()
}

// along is the axis a component at an edge can slide on.
func (p *placer) along(i int) int {
	if s := p.edge[i].Side; s == board.Left || s == board.Right {
		return 1
	}
	return 0
}

// put moves a component.
func (p *placer) put(s *state, i int, at board.Place) {
	s.at[i] = at
	c := p.courts[i][quarter(at.Turn)]
	s.courts[i] = geom.Box{Lo: c.Lo.Add(at.At), Hi: c.Hi.Add(at.At)}
}

// atEdge is the place at which the body of a component meets its edge.
func (p *placer) atEdge(i int, along, w, h float64) board.Place {
	e := p.edge[i]
	body := p.bodies[i][quarter(e.Turn)]
	at := geom.Point{along, along}.Sub(body.Middle())
	switch e.Side {
	case board.Left:
		at[0] = -e.Over - body.Lo[0]
	case board.Right:
		at[0] = w + e.Over - body.Hi[0]
	case board.Bottom:
		at[1] = -e.Over - body.Lo[1]
	default:
		at[1] = h + e.Over - body.Hi[1]
	}
	return board.Place{At: at, Turn: e.Turn}
}

// within keeps a component that slides along an edge on the board, off its corners.
func (p *placer) within(i int, along, length float64) float64 {
	body, axis := p.bodies[i][quarter(p.edge[i].Turn)], p.along(i)
	room := (body.Hi[axis]-body.Lo[axis])/2 + max(p.d.Corner, 0.5)
	if 2*room > length {
		return length / 2
	}
	return min(length-room, max(room, along))
}

// atFixed is where the author wants a component; below zero counts from the right
// and the upper edge.
func (p *placer) atFixed(i int, w, h float64) board.Place {
	at := *p.fixed[i]
	if at.At[0] < 0 {
		at.At[0] += w
	}
	if at.At[1] < 0 {
		at.At[1] += h
	}
	return at
}

// grid rounds to a tenth of a millimetre.
func grid(v float64) float64 { return math.Round(v*10) / 10 }

// first scatters the components.
func (p *placer) first(r *rand.Rand, shape float64) *state {
	n := len(p.d.Comps)
	s := &state{w: p.d.Width, h: p.d.Height, at: make([]board.Place, n), courts: make([]geom.Box, n)}
	if p.open[0] {
		s.w = math.Ceil(p.start[0] * shape)
	}
	if p.open[1] {
		s.h = math.Ceil(p.start[1] * 2.25 / shape)
	}
	for i := range n {
		switch {
		case p.fixed[i] != nil:
			p.put(s, i, p.atFixed(i, s.w, s.h))
		case p.edge[i] != nil:
			length := s.side(p.along(i))
			along := p.within(i, grid(length*(0.25+0.5*r.Float64())), length)
			if e := p.edge[i]; e.Center {
				along = length / 2
			} else if e.At >= 0 {
				along = e.At
			}
			p.put(s, i, p.atEdge(i, along, s.w, s.h))
		default:
			at := geom.Point{grid(s.w * (0.15 + 0.7*r.Float64())), grid(s.h * (0.15 + 0.7*r.Float64()))}
			p.put(s, i, board.Place{At: at, Turn: 90 * r.IntN(4)})
		}
	}
	return s
}

// resize takes a strip out of the board, or puts one in: what is beyond the cut moves
// along.
func (p *placer) resize(s *state, axis int, cut, by float64) *state {
	out := s.clone()
	by = math.Round((s.side(axis)+by)*1e4)/1e4 - s.side(axis)
	if axis == 0 {
		out.w += by
	} else {
		out.h += by
	}
	for i := range out.at {
		switch {
		case p.fixed[i] != nil:
			p.put(out, i, p.atFixed(i, out.w, out.h))
		case p.edge[i] != nil:
			slide := p.along(i)
			along := p.bodies[i][quarter(s.at[i].Turn)].Middle().Add(s.at[i].At)[slide]
			if p.edge[i].Center {
				along = out.side(slide) / 2
			} else if p.edge[i].At < 0 && slide == axis {
				if along > cut {
					along += by
				}
				along = p.within(i, along, out.side(slide))
			}
			p.put(out, i, p.atEdge(i, along, out.w, out.h))
		case s.at[i].At[axis] > cut:
			at := out.at[i]
			at.At[axis] = grid(at.At[axis] + by)
			p.put(out, i, at)
		}
	}
	return out
}

// placed is what one search found. overlap above zero means that components have no
// room of their own.
type placed struct {
	*state
	cost, overlap float64
	gap           float64
}

// better orders arrangements, the best first.
func better(a, b placed) int {
	full := func(p placed) int {
		if p.overlap > 0.05 {
			return 1
		}
		return 0
	}
	return cmp.Or(full(a)-full(b), cmp.Compare(a.cost, b.cost))
}

// search anneals from one start. Starts differ in the space between components and in
// the shape of the board: tight ones look best, but cannot always be routed.
func (p *placer) search(start int, steps int, more float64) placed {
	r := rand.New(rand.NewPCG(uint64(start), 0))
	a := &annealer{placer: p, r: r, gap: [4]float64{0.1, 0.2, 0.3, 0.5}[start%4] + more}
	a.s = p.first(r, [3]float64{1.5, 1.1, 1.9}[start/4%3])
	if len(p.free) > 0 {
		a.run(steps)
	}
	a.press = 50
	cost, overlap := a.total(a.s)
	return placed{a.s, cost, overlap, a.gap}
}
