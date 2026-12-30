package layout

import (
	"cmp"
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// Tidying makes routed tracks shorter and straighter: fewer bends, ends in the
// middle of their pads, the full width wherever it fits. It only moves copper to
// places that keep every distance.

// obstacle is something a track has to keep away from.
type obstacle struct {
	shape geom.Shape
	box   geom.Box
	space float64
}

type obstacles struct {
	outline board.Outline
	all     []obstacle
}

// around lists what is in the way of a net on a layer.
func around(d *board.Design, l *board.Layout, net int, layer board.Layer) *obstacles {
	o := &obstacles{outline: l.Outline}
	add := func(s geom.Shape, space float64) { o.all = append(o.all, obstacle{s, s.Box(), space}) }
	for _, c := range l.Copper(d) {
		if (c.Net != net || net == board.NoNet) && c.On[layer] {
			add(c.Shape, board.Clearance)
		}
	}
	for _, h := range d.Drills(l.Places) {
		if !h.Plated {
			add(h.Shape, h.Space())
		}
	}
	for _, k := range d.Keepouts(l.Places) {
		add(geom.Shape{Core: k.Corners()}, 0.01)
	}
	return o
}

// free says whether a track can go here.
func (o *obstacles) free(a, b geom.Point, width float64) bool {
	track := geom.Line(a, b, width)
	if o.outline.GapTo(track) < board.EdgeSpace {
		return false
	}
	box := track.Box()
	for i := range o.all {
		if x := &o.all[i]; x.box.Gap(box) < x.space && x.shape.Gap(track) < x.space+1e-6 {
			return false
		}
	}
	return true
}

func same(a, b geom.Point) bool { return math.Abs(a[0]-b[0]) < 1e-4 && math.Abs(a[1]-b[1]) < 1e-4 }

// heading is the direction from a to b in steps of 45 degrees, -1 for any other.
func heading(a, b geom.Point) int {
	const tiny = 1e-5
	d := b.Sub(a)
	level, upright := math.Abs(d[1]) < tiny, math.Abs(d[0]) < tiny
	if level && upright || !level && !upright && math.Abs(math.Abs(d[0])-math.Abs(d[1])) >= tiny {
		return -1
	}
	return (int(math.Round(math.Atan2(d[1], d[0])/(math.Pi/4))) + 8) % 8
}

// bendPrice is what a bend costs, in mm of track.
func bendPrice(a, b int) float64 {
	if a < 0 || b < 0 {
		return 0
	}
	switch (a - b + 8) % 8 {
	case 0:
		return 0
	case 1, 7:
		return 0.8
	case 2, 6:
		return 4
	}
	return 50
}

// ways are the ones from a to b with one gentle bend at most.
func ways(a, b geom.Point) [][]geom.Point {
	switch {
	case same(a, b):
		return [][]geom.Point{{a}}
	case heading(a, b) >= 0:
		return [][]geom.Point{{a, b}}
	}
	d := b.Sub(a)
	short := min(math.Abs(d[0]), math.Abs(d[1]))
	slope := geom.Point{math.Copysign(short, d[0]), math.Copysign(short, d[1])}
	return [][]geom.Point{{a, a.Add(slope), b}, {a, b.Sub(slope), b}}
}

// tidy goes over all nets until nothing gets better. widths are the full ones.
func tidy(d *board.Design, l *board.Layout, widths []float64) {
	pads := d.Pads(l.Places)
	for range 3 {
		changed := false
		for net := range d.Nets {
			for _, layer := range board.Layers {
				t := &tidier{obstacles: around(d, l, net, layer)}
				for _, p := range pads {
					if p.Net == net && p.On[layer] {
						t.pads = append(t.pads, p.Shape)
					}
				}
				for _, v := range l.Vias {
					if v.Net == net {
						t.vias = append(t.vias, v.At)
					}
				}
				if next, better := t.redo(l.Tracks, net, layer, widths[net]); better {
					l.Tracks, changed = next, true
				}
			}
		}
		if !changed {
			return
		}
	}
}

// tidier works on the tracks of a net on a layer.
type tidier struct {
	*obstacles
	pads []geom.Shape
	vias []geom.Point

	nodes []geom.Point
	edges []edge
	at    [][]int // the edges at a node
}

type edge struct {
	a, b  int
	width float64
}

func (e edge) other(node int) int {
	if e.a == node {
		return e.b
	}
	return e.a
}

// redo replaces the tracks of a net on a layer by better ones.
func (t *tidier) redo(all []board.Track, net int, layer board.Layer, width float64) ([]board.Track, bool) {
	var mine, rest []board.Track
	for _, k := range all {
		if k.Net == net && k.Layer == layer {
			mine = append(mine, k)
		} else {
			rest = append(rest, k)
		}
	}
	if len(mine) == 0 {
		return all, false
	}
	better := false
	for i, k := range mine {
		if k.Width < width-1e-6 && t.free(k.A, k.B, width) {
			mine[i].Width, better = width, true
		}
	}
	t.connect(mine)
	fixed := make([]bool, len(t.nodes))
	for i, at := range t.at {
		fixed[i] = len(at) != 2 || t.onVia(t.nodes[i]) || t.inPad(t.nodes[i]) >= 0 || t.edges[at[0]].width != t.edges[at[1]].width
	}
	used := make([]bool, len(t.edges))
	for i := range t.nodes {
		if !fixed[i] {
			continue
		}
		for _, first := range t.at[i] {
			if used[first] {
				continue
			}
			chain, w := []int{i}, t.edges[first].width
			for k, node := first, i; ; {
				used[k] = true
				node = t.edges[k].other(node)
				chain = append(chain, node)
				if fixed[node] {
					break
				}
				if next := t.at[node]; next[0] == k {
					k = next[1]
				} else {
					k = next[0]
				}
			}
			old := make([]geom.Point, len(chain))
			for j, node := range chain {
				old[j] = t.nodes[node]
			}
			way := t.shorten(old, t.ends(chain[0], w), t.ends(chain[len(chain)-1], w), w)
			better = better || !slices.EqualFunc(way, old, same)
			for j := 1; j < len(way); j++ {
				rest = append(rest, board.Track{Net: net, Layer: layer, A: way[j-1], B: way[j], Width: w})
			}
		}
	}
	for i, e := range t.edges {
		if !used[i] { // a loop without a fixed point
			rest = append(rest, board.Track{Net: net, Layer: layer, A: t.nodes[e.a], B: t.nodes[e.b], Width: e.width})
		}
	}
	return rest, better
}

func (t *tidier) onVia(p geom.Point) bool {
	return slices.ContainsFunc(t.vias, func(v geom.Point) bool { return same(v, p) })
}

func (t *tidier) inPad(p geom.Point) int {
	return slices.IndexFunc(t.pads, func(s geom.Shape) bool { return s.GapTo(p) < 1e-6 })
}

// connect makes a graph of tracks. They are split where something joins them on the
// way, so that every joint is an end.
func (t *tidier) connect(tracks []board.Track) {
	joints := slices.Clone(t.vias)
	for _, k := range tracks {
		joints = append(joints, k.A, k.B)
		for _, pad := range t.pads { // one that only passes through a pad joins it there
			if pad.GapTo(k.A) >= 0 && pad.GapTo(k.B) >= 0 && pad.Gap(k.Shape()) < 0 {
				joints = append(joints, geom.Nearest(pad.Box().Middle(), k.A, k.B))
			}
		}
	}
	node := func(p geom.Point) int {
		i := slices.IndexFunc(t.nodes, func(q geom.Point) bool { return same(p, q) })
		if i < 0 {
			i = len(t.nodes)
			t.nodes = append(t.nodes, p)
		}
		return i
	}
	for _, k := range tracks {
		way := k.B.Sub(k.A)
		on := []geom.Point{k.A, k.B}
		for _, j := range joints {
			if j.To(geom.Nearest(j, k.A, k.B)) < 1e-4 {
				on = append(on, j)
			}
		}
		slices.SortStableFunc(on, func(p, q geom.Point) int { return cmp.Compare(p.Sub(k.A).Dot(way), q.Sub(k.A).Dot(way)) })
		on = slices.CompactFunc(on, same)
		for i := 1; i < len(on); i++ {
			a, b := node(on[i-1]), node(on[i])
			t.edges = append(t.edges, edge{min(a, b), max(a, b), k.Width})
		}
	}
	slices.SortFunc(t.edges, func(a, b edge) int {
		return cmp.Or(cmp.Compare(a.a, b.a), cmp.Compare(a.b, b.b), cmp.Compare(b.width, a.width))
	})
	t.edges = slices.CompactFunc(t.edges, func(a, b edge) bool { return a.a == b.a && a.b == b.b })
	t.edges = slices.DeleteFunc(t.edges, func(e edge) bool { return e.a == e.b })
	t.at = make([][]int, len(t.nodes))
	for i, e := range t.edges {
		t.at[e.a], t.at[e.b] = append(t.at[e.a], i), append(t.at[e.b], i)
	}
}

// ends are the points a chain may end at instead of its last joint: where nothing else
// joins, any along the middle of the pad.
func (t *tidier) ends(node int, width float64) []geom.Point {
	p := t.nodes[node]
	out := []geom.Point{p}
	pad := t.inPad(p)
	if len(t.at[node]) != 1 || t.onVia(p) || pad < 0 {
		return out
	}
	b := t.pads[pad].Box()
	out = append(out, b.Middle())
	axis, reach := 0, (b.W()-width)/2
	if b.H() > b.W() {
		axis, reach = 1, (b.H()-width)/2
	}
	if reach > 0.05 {
		for _, f := range []float64{-1, -0.5, 0.5, 1} {
			q := b.Middle()
			q[axis] += f * reach
			out = append(out, q)
		}
	}
	return out
}

// partial is a way to a joint that arrives with a heading.
type partial struct {
	cost   float64
	points []geom.Point
}

// shorten finds the cheapest way along a chain: over its joints, or past them.
func (t *tidier) shorten(old, first, last []geom.Point, width float64) []geom.Point {
	const headings = 9 // the last one is for ways that have none
	n := len(old)
	best := make([][headings]*partial, n)
	goal := partial{price(old) - 1e-6, old}
	for j := 1; j < n; j++ {
		targets := old[j : j+1]
		if j == n-1 {
			targets = last
		}
		for i := range j {
			step := func(from partial, arrived int) {
				a := from.points[len(from.points)-1]
				for _, b := range targets {
					for _, way := range ways(a, b) {
						cost, head := from.cost, arrived
						for k := 1; k < len(way); k++ {
							next := heading(way[k-1], way[k])
							cost += way[k-1].To(way[k]) + bendPrice(head, next)
							head = next
						}
						if head < 0 {
							head = headings - 1
						}
						slot := best[j][head]
						if len(way) == 1 && len(from.points) == 1 || cost >= goal.cost || j < n-1 && slot != nil && slot.cost <= cost || !t.clear(way, width) {
							continue
						}
						found := partial{cost, append(slices.Clone(from.points), way[1:]...)}
						if j == n-1 {
							goal = found
						} else {
							best[j][head] = &found
						}
					}
				}
			}
			if i == 0 {
				for _, a := range first {
					step(partial{0, []geom.Point{a}}, -1)
				}
				continue
			}
			for head, from := range best[i] {
				if from != nil {
					step(*from, map[bool]int{true: head, false: -1}[head < headings-1])
				}
			}
		}
	}
	return straighten(goal.points)
}

func (t *tidier) clear(way []geom.Point, width float64) bool {
	for i := 1; i < len(way); i++ {
		if !t.free(way[i-1], way[i], width) {
			return false
		}
	}
	return true
}

func price(way []geom.Point) float64 {
	cost, head := 0.0, -1
	for i := 1; i < len(way); i++ {
		next := heading(way[i-1], way[i])
		cost += way[i-1].To(way[i]) + bendPrice(head, next)
		if next < 0 {
			cost++
		}
		head = next
	}
	return cost
}

// straighten joins pieces with the same heading.
func straighten(way []geom.Point) []geom.Point {
	var out []geom.Point
	for _, p := range way {
		n := len(out)
		if n > 0 && same(out[n-1], p) {
			continue
		}
		if n > 1 && heading(out[n-2], out[n-1]) >= 0 && heading(out[n-2], out[n-1]) == heading(out[n-1], p) {
			out = out[:n-1]
		}
		out = append(out, p)
	}
	return out
}
