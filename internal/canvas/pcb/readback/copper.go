package readback

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// node is what a pad has to be connected to: a net, or only itself.
type node struct {
	net int
	pin board.Pin // of an open pin
}

// wiring is the copper of both layers, joined by the holes.
type wiring struct {
	layers [2]*areas
	joined sets
}

// wire joins the layers. A plated hole touches everything within a distance around it.
func wire(copper [2]*raster, corners bool, plated []hole, around float64) *wiring {
	w := &wiring{}
	w.layers[0] = copper[0].find(0, corners)
	w.layers[1] = copper[1].find(w.layers[0].count, corners)
	w.joined = newSets(w.layers[0].count + w.layers[1].count)
	for _, h := range plated {
		first := nowhere
		for _, layer := range w.layers {
			layer.stadium(h.a, h.b, h.diameter/2+around, func(s span) {
				for _, touched := range layer.in(s) {
					if first == nowhere {
						first = touched.area
					}
					w.joined.join(first, touched.area)
				}
			})
		}
	}
	return w
}

// pad is one pad of the design on one layer.
type pad struct {
	node
	name  string
	layer int
	shape geom.Shape
}

func (r *reader) pads() []pad {
	var out []pad
	for _, c := range r.d.Pads(r.l.Places) {
		pin := board.Pin{Comp: c.Comp, Number: r.d.Comps[c.Comp].Footprint.Pads[c.Pad].Pins()[0]}
		p := pad{node: node{net: c.Net}, name: r.d.Label(pin), shape: c.Shape}
		if c.Net == board.NoNet {
			p.pin = pin
		}
		for layer, on := range c.On {
			if on {
				p.layer = layer
				out = append(out, p)
			}
		}
	}
	return out
}

// copper compares the copper of the files with the netlist.
func (r *reader) copper(c *contents) {
	w := wire(c.copper, false, c.plated, 0.11)
	r.rings(c)
	pads := r.pads()
	broken := false
	for _, p := range pads {
		broken = !r.whole(c, p) || broken
	}
	owners := r.netlist(w, pads)
	if !broken { // it would only find the same again
		r.necks(c, w, pads)
	}
	r.gaps(w, owners)
}

// rings checks that copper surrounds every plated hole and keeps away from the bare
// ones.
func (r *reader) rings(c *contents) {
	for layer, copper := range c.copper {
		for _, h := range c.plated {
			r.Judged++
			if covered(copper, h, 0.11) < 1 {
				r.Fault("F-DRILL", "plated hole", "copper does not surround the hole at (%.2f, %.2f) on the %s", h.a[0], h.a[1], side(layer)).On(h.a)
			}
		}
		for _, h := range c.bare {
			r.Judged++
			if covered(copper, h, 0.1) > 0 {
				r.Fault("F-DRILL", "bare hole", "copper on the %s comes closer than 0.1 mm to the hole at (%.2f, %.2f)", side(layer), h.a[0], h.a[1]).On(h.a)
			}
		}
	}
}

func side(layer int) string { return [2]string{"front", "back"}[layer] }

// covered is the share of a hole and some space around it that is copper.
func covered(copper *raster, h hole, around float64) float64 {
	dark, all := 0, 0
	copper.stadium(h.a, h.b, h.diameter/2+around, func(s span) {
		dark += copper.count(s)
		all += s.x1 - s.x0 + 1
	})
	return float64(dark) / float64(max(all, 1))
}

// whole checks that all of a pad is copper and free of the solder mask.
func (r *reader) whole(c *contents, p pad) bool {
	r.Judged++
	middle := p.shape.Box().Middle()
	if r.l.Outline.Gap(middle) < 0 {
		r.Fault("F-PAD", p.name, "the pad lies outside of the board").On(middle)
		return false
	}
	share := func(layer *raster) float64 {
		dark, all := 0, 0
		layer.shape(p.shape, -0.01, func(s span) { // half a pixel is a matter of rounding
			dark += layer.count(s)
			all += s.x1 - s.x0 + 1
		})
		return 100 * (1 - float64(dark)/float64(max(all, 1)))
	}
	missing, covered := share(c.copper[p.layer]), share(c.mask[p.layer])
	if missing > 0 {
		r.Fault("F-PAD", p.name, "%.0f %% of the pad have no copper on the %s", math.Ceil(missing), side(p.layer)).On(middle)
	}
	if covered > 0 {
		r.Fault("F-MASK", p.name, "the solder mask covers %.0f %% of the pad on the %s", math.Ceil(covered), side(p.layer)).On(middle)
	}
	return missing == 0
}

// netlist checks that pads are connected exactly as the design says. It returns what
// each group of areas belongs to.
func (r *reader) netlist(w *wiring, pads []pad) map[int32]node {
	pieces := map[node]map[int32][]string{} // the names of the pads of each group
	groups := map[int32]map[node]bool{}
	for _, p := range pads {
		area := w.layers[p.layer].area(p.shape.Box().Middle())
		if area == nowhere {
			continue // F-PAD has said so
		}
		group := w.joined.find(area)
		if pieces[p.node] == nil {
			pieces[p.node] = map[int32][]string{}
		}
		if !slices.Contains(pieces[p.node][group], p.name) {
			pieces[p.node][group] = append(pieces[p.node][group], p.name)
		}
		if groups[group] == nil {
			groups[group] = map[node]bool{}
		}
		groups[group][p.node] = true
	}
	for net, n := range r.d.Nets {
		r.Judged++
		if of := pieces[node{net: net}]; len(of) > 1 {
			r.Fault("F-OPEN", n.Name, "the net falls into %d parts in the files; cut off: %s", len(of), cutOff(of))
		}
	}
	owners := map[int32]node{}
	for _, group := range slices.Sorted(maps.Keys(groups)) {
		of := groups[group]
		if len(of) > 1 {
			names := make([]string, 0, len(of))
			for n := range of {
				names = append(names, r.name(n))
			}
			slices.Sort(names)
			r.Fault("F-SHORT", strings.Join(names, " + "), "these are connected in the files")
		}
		for n := range of {
			owners[group] = n
		}
	}
	return owners
}

func (r *reader) name(n node) string {
	if n.net == board.NoNet {
		return r.d.Label(n.pin)
	}
	return r.d.Nets[n.net].Name
}

// cutOff names a few pads of every piece but the largest.
func cutOff(pieces map[int32][]string) string {
	of := slices.SortedFunc(maps.Values(pieces), func(a, b []string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), slices.Compare(a, b))
	})
	var out []string
	for _, names := range of[1:] {
		out = append(out, strings.Join(names[:min(3, len(names))], "+"))
	}
	return strings.Join(slices.Compact(out), " | ")
}

// necks asks again whether each net is connected, with a rim taken off all copper: it
// must not hang on a hair.
func (r *reader) necks(c *contents, w *wiring, pads []pad) {
	r.Judged++
	thin := wire([2]*raster{c.copper[0].shrunk(3), c.copper[1].shrunk(3)}, true, c.plated, 0.03)
	type piece struct {
		pad  string // the first one of it
		thin int32
		told bool
	}
	pieces := map[int32]*piece{}
	for _, p := range pads {
		middle := p.shape.Box().Middle()
		area := thin.layers[p.layer].area(middle)
		if area == nowhere {
			continue // smaller than the rim
		}
		whole, now := w.joined.find(w.layers[p.layer].area(middle)), thin.joined.find(area)
		switch before := pieces[whole]; {
		case before == nil:
			pieces[whole] = &piece{pad: p.name, thin: now}
		case before.thin != now && !before.told:
			before.told = true
			r.Fault("F-NECK", r.name(p.node), "%s and %s are held together only by copper thinner than about 0.14 mm", before.pad, p.name).On(middle)
		}
	}
}

// gaps looks for the smallest distance between copper of different nets.
func (r *reader) gaps(w *wiring, owners map[int32]node) {
	belongs := func(area int32) int32 {
		group := w.joined.find(area)
		if owner, ok := owners[group]; ok && owner.net != board.NoNet {
			return int32(-2 - owner.net) // two pieces of one net are F-OPEN
		}
		return group
	}
	for i, layer := range w.layers {
		r.Judged++
		// Two pixels are in the copper, so the real distance is never larger.
		if gap, at := layer.gap(board.Clearance-0.005, belongs); !math.IsInf(gap, 1) {
			r.Fault("F-GAP", side(i), "copper of two nets comes as close as %.2f mm, %.2f mm are needed", gap, board.Clearance).On(at)
		}
	}
}
