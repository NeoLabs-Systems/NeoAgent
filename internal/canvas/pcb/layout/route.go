package layout

import (
	"cmp"
	"context"
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// Routing is negotiated congestion, known as PathFinder: every net takes its
// cheapest way and may cross others at a price, which rises from round to round
// until nobody shares space.

// step is one move on the grid. width is the class of the track, or one of the two
// below.
type step struct {
	from, to cell
	width    int8
}

const (
	start  int8 = -1
	change int8 = -2 // of the layer, by a via
)

// path is the copper of a net.
type path struct {
	steps []step
	vias  []cell // on the top layer
	// claims are by width the cells in which others would come too close.
	claims [][]cell
}

type router struct {
	*field
	class  []int // of the width, by net
	ground int
	paths  []path

	used    [][]uint8 // by width: how many nets claim a cell
	history []float32 // cells that were fought for become more expensive
	price   float32   // of a shared cell

	// The search, whose fields count only where seen has the current number.
	seen, goal, narrow []int32
	number             int32
	cost               []float32
	origin             []step
	queue              queue

	marks []int32
	mark  int32
	discs map[float64][][2]int
}

func newRouter(f *field, widths []float64) *router {
	n := 2 * f.layer
	r := &router{
		field: f, ground: f.d.Ground(), paths: make([]path, len(f.d.Nets)), history: make([]float32, n),
		seen: make([]int32, n), goal: make([]int32, n), narrow: make([]int32, n), cost: make([]float32, n), origin: make([]step, n),
		marks: make([]int32, n), discs: map[float64][][2]int{},
	}
	for range f.widths {
		r.used = append(r.used, make([]uint8, n))
	}
	for _, w := range widths {
		r.class = append(r.class, slices.Index(f.widths, w))
	}
	return r
}

// run routes everything that can be. It returns the nets that still cross others in
// the end.
func (r *router) run(ctx context.Context, rounds int) (crossing []int) {
	order := r.order()
	r.price = 0.4
	for round := range rounds {
		if ctx.Err() != nil {
			break
		}
		for _, net := range order {
			if round > 0 {
				old := r.lift(net)
				if len(r.shared(old)) == 0 {
					r.lay(net, old)
					continue
				}
			}
			next := r.net(net)
			next.claims = r.claim(next)
			r.lay(net, next)
		}
		crossing = nil
		for _, net := range order {
			p := r.lift(net)
			fought := r.shared(p)
			for _, c := range fought {
				r.history[c] += 0.35
			}
			if len(fought) > 0 {
				crossing = append(crossing, net)
			}
			r.lay(net, p)
		}
		if len(crossing) == 0 {
			break
		}
		r.price = min(60, r.price*1.5)
	}
	return crossing
}

// order is ground first, then wide nets, then short ones.
func (r *router) order() []int {
	var out []int
	size := make([]float64, len(r.d.Nets))
	for net := range r.d.Nets {
		if len(r.d.Nets[net].Pins) > 1 {
			out = append(out, net)
		}
		b := geom.Nothing()
		for _, p := range r.pads {
			if p.Net == net {
				b = b.Join(p.Shape.Box())
			}
		}
		size[net] = b.W() + b.H()
	}
	slices.SortStableFunc(out, func(a, b int) int {
		if a == r.ground || b == r.ground {
			return cmp.Compare(btoi(b == r.ground), btoi(a == r.ground))
		}
		return cmp.Or(cmp.Compare(r.class[b], r.class[a]), cmp.Compare(size[a], size[b]))
	})
	return out
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// lay puts the claims of a path on the grid, lift takes them off.
func (r *router) lay(net int, p path) {
	r.paths[net] = p
	for k, cells := range p.claims {
		for _, c := range cells {
			r.used[k][c]++
		}
	}
}

func (r *router) lift(net int) path {
	p := r.paths[net]
	for k, cells := range p.claims {
		for _, c := range cells {
			r.used[k][c]--
		}
	}
	return p
}

// shared lists the cells of a path that others claim as well.
func (r *router) shared(p path) []cell {
	var out []cell
	for _, s := range p.steps {
		if r.used[s.width][s.to] > 0 {
			out = append(out, s.to)
		}
		if r.used[s.width][s.from] > 0 {
			out = append(out, s.from)
		}
	}
	for _, v := range p.vias {
		for z := range board.Layers {
			if c := v + cell(z*r.layer); r.used[r.via()][c] > 0 {
				out = append(out, c)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// claim works out what a path claims for every width others may have.
func (r *router) claim(p path) [][]cell {
	out := make([][]cell, len(r.widths))
	for k, width := range r.widths {
		r.mark++
		add := func(c cell, far float64, layers int) {
			x, y, z := r.xy(c)
			for _, o := range r.disc(far) {
				u, v := x+o[0], y+o[1]
				if u < 0 || v < 0 || u >= r.nx || v >= r.ny {
					continue
				}
				for l := range layers {
					if i := r.cell(u, v, (z+l)%2); r.marks[i] != r.mark {
						r.marks[i] = r.mark
						out[k] = append(out[k], i)
					}
				}
			}
		}
		for _, s := range p.steps {
			far := (r.widths[s.width]+width)/2 + board.Clearance + slack
			add(s.from, far, 1)
			add(s.to, far, 1)
		}
		far := (board.ViaDiameter+width)/2 + board.Clearance + slack
		if k == r.via() {
			far = max(far, board.ViaDrill+board.HoleToHole)
		}
		for _, v := range p.vias {
			add(v, far, 2)
		}
	}
	return out
}

// disc lists the steps to all points closer than far.
func (r *router) disc(far float64) [][2]int {
	if d, ok := r.discs[far]; ok {
		return d
	}
	var out [][2]int
	reach := int(math.Ceil(far / pitch))
	for y := -reach; y <= reach; y++ {
		for x := -reach; x <= reach; x++ {
			if math.Hypot(float64(x), float64(y))*pitch < far {
				out = append(out, [2]int{x, y})
			}
		}
	}
	r.discs[far] = out
	return out
}

// net finds the copper of a net, pad after pad. Pads that are walled in stay open.
func (r *router) net(net int) path {
	var p path
	var todo []int
	r.number++
	for i, pad := range r.pads {
		if pad.Net != net {
			continue
		}
		for z, on := range pad.On { // a wide track may become narrow close to its pads
			if on {
				r.around(pad.Shape, 1.6, func(x, y int, _ float64) { r.narrow[r.cell(x, y, z)] = int32(net + 1) })
			}
		}
		if net != r.ground || !pad.On[board.Back] { // holes reach the ground area by themselves
			todo = append(todo, i)
		}
	}
	var tree []cell
	if net != r.ground {
		tree = r.onto(r.pads[todo[0]])
		todo = todo[1:]
	}
	for len(todo) > 0 {
		from, goals := tree, []cell(nil)
		if net == r.ground {
			from, goals = r.onto(r.pads[todo[0]]), tree
		} else {
			for _, i := range todo {
				goals = append(goals, r.onto(r.pads[i])...)
			}
		}
		way, ok := r.search(net, from, goals, p.vias)
		if !ok && net == r.ground {
			todo = todo[1:]
			continue
		} else if !ok {
			break
		}
		end := way[len(way)-1]
		for _, s := range way {
			tree = append(tree, s.to)
			switch s.width {
			case start:
			case change:
				p.vias = append(p.vias, s.to%cell(r.layer))
				tree = append(tree, s.from)
			default:
				p.steps = append(p.steps, s)
			}
		}
		if net == r.ground {
			todo = todo[1:]
			continue
		}
		todo = slices.DeleteFunc(todo, func(i int) bool {
			cells := r.onto(r.pads[i])
			if !slices.Contains(cells, end.to) {
				return false
			}
			tree = append(tree, cells...)
			return true
		})
	}
	slices.Sort(p.vias)
	p.vias = slices.Compact(p.vias)
	return p
}
