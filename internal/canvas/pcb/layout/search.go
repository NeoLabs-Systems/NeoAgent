package layout

import (
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
)

// What a way costs, in cells of track.
const (
	viaCost    = 12
	narrowCost = 1.25 // a narrow piece of a wide track
	backCost   = 2.2  // the back should stay one ground area
)

// search finds the cheapest way from one of the cells to a goal. A way of the ground
// net may also end in a new via, which reaches the area on the back.
func (r *router) search(net int, from, goals, vias []cell) ([]step, bool) {
	r.number++
	number, drop := r.number, net == r.ground
	x0, y0, x1, y1 := r.nx, r.ny, 0, 0
	for _, c := range goals {
		r.goal[c] = number
		x, y, _ := r.xy(c)
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	left := func(x, y int) float32 { // at least
		if drop {
			return 0
		}
		dx, dy := float32(max(x0-x, x-x1, 0)), float32(max(y0-y, y-y1, 0))
		return max(dx, dy) + 0.414*min(dx, dy)
	}
	reach := func(s step, cost float32, x, y int) {
		if r.seen[s.to] != number || cost < r.cost[s.to]-1e-4 {
			r.seen[s.to], r.cost[s.to], r.origin[s.to] = number, cost, s
			r.queue.push(entry{cost + left(x, y), cost, s.to})
		}
	}
	r.queue = r.queue[:0]
	for _, c := range from {
		x, y, _ := r.xy(c)
		reach(step{c, c, start}, 0, x, y)
	}
	for len(r.queue) > 0 {
		e := r.queue.pop()
		c := e.at
		if e.cost > r.cost[c] {
			continue
		}
		if r.goal[c] == number {
			return r.trace(c), true
		}
		x, y, z := r.xy(c)
		if crowd, ok := r.viaAt(net, x, y, vias); ok {
			top, back := r.cell(x, y, 0), r.cell(x, y, 1)
			if drop && (crowd == 0 || e.cost > 60) {
				return append(r.trace(c), step{top, back, change}), true
			}
			if !drop {
				cost := e.cost + viaCost + float32(crowd)*r.price*6 + r.history[top] + r.history[back]
				reach(step{c, r.cell(x, y, 1-z), change}, cost, x, y)
			}
		}
		px, py, pz := r.xy(r.origin[c].from)
		straight := [2]int{x - px, y - py}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				u, v := x+dx, y+dy
				if dx == 0 && dy == 0 || u < 0 || v < 0 || u >= r.nx || v >= r.ny {
					continue
				}
				to := r.cell(u, v, z)
				width, price, ok := r.stretch(net, c, to)
				if !ok {
					continue
				}
				if z == int(board.Back) {
					price *= backCost
				}
				if dx != 0 && dy != 0 {
					price *= math.Sqrt2
				}
				if pz == z {
					price += bendCost(straight, [2]int{dx, dy})
				}
				reach(step{c, to, width}, e.cost+price, u, v)
			}
		}
	}
	return nil, false
}

// bendCost makes ways straight, and turns gentle.
func bendCost(a, b [2]int) float32 {
	if a == ([2]int{}) || a == b {
		return 0
	}
	switch dot := a[0]*b[0] + a[1]*b[1]; {
	case dot > 0:
		return 1.2
	case dot == 0:
		return 5
	}
	return 12
}

// stretch is the cheapest track for a piece between two neighbouring cells.
func (r *router) stretch(net int, from, to cell) (width int8, price float32, ok bool) {
	wide := r.class[net]
	try := func(k int, cost float32) {
		if !r.allows(k, to, net) || !r.allows(k, from, net) {
			return
		}
		cost *= (1 + r.history[to]) * (1 + r.price*float32(max(r.used[k][to], r.used[k][from])))
		if !ok || cost < price {
			width, price, ok = int8(k), cost, true
		}
	}
	try(wide, 1)
	if wide != 0 && r.narrow[to] == int32(net+1) {
		try(0, narrowCost)
	}
	return width, price, ok
}

// viaAt says whether a via of the net may stand here, and how many others claim the
// space.
func (r *router) viaAt(net, x, y int, own []cell) (crowd uint8, ok bool) {
	k, top, back := r.via(), r.cell(x, y, 0), r.cell(x, y, 1)
	if !r.allows(k, top, net) || !r.allows(k, back, net) {
		return 0, false
	}
	for _, v := range own {
		u, w, _ := r.xy(v)
		if math.Hypot(float64(u-x), float64(w-y))*pitch < board.ViaDrill+board.HoleToHole {
			return 0, false
		}
	}
	return max(r.used[k][top], r.used[k][back]), true
}

func (r *router) trace(c cell) []step {
	var out []step
	for {
		s := r.origin[c]
		out = append(out, s)
		if s.width == start {
			slices.Reverse(out)
			return out
		}
		c = s.from
	}
}

// entry is a cell to look at next, queue a heap of them.
type entry struct {
	total, cost float32
	at          cell
}

func (e entry) before(o entry) bool { return e.total < o.total || e.total == o.total && e.at < o.at }

type queue []entry

func (q *queue) push(e entry) {
	h := append(*q, e)
	i := len(h) - 1
	for i > 0 && e.before(h[(i-1)/2]) {
		h[i] = h[(i-1)/2]
		i = (i - 1) / 2
	}
	h[i] = e
	*q = h
}

func (q *queue) pop() entry {
	h := *q
	first, last := h[0], h[len(h)-1]
	h = h[:len(h)-1]
	*q = h
	i := 0
	for {
		child := 2*i + 1
		if child >= len(h) {
			break
		}
		if child+1 < len(h) && h[child+1].before(h[child]) {
			child++
		}
		if !h[child].before(last) {
			break
		}
		h[i] = h[child]
		i = child
	}
	if len(h) > 0 {
		h[i] = last
	}
	return first
}
