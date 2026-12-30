package layout

import (
	"cmp"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
)

// tracks turns the steps on the grid into straight pieces of copper.
func (r *router) tracks() (tracks []board.Track, vias []board.Via) {
	for net, p := range r.paths {
		tracks = append(tracks, r.join(net, p.steps)...)
		for _, v := range p.vias {
			vias = append(vias, board.Via{Net: net, At: r.point(v), Diameter: board.ViaDiameter, Drill: board.ViaDrill})
		}
	}
	return tracks, vias
}

// join puts steps of the same direction and width together.
func (r *router) join(net int, steps []step) []board.Track {
	steps = slices.Clone(steps)
	for i, s := range steps {
		steps[i].from, steps[i].to = min(s.from, s.to), max(s.from, s.to)
	}
	// Steps of a kind stand behind each other, those that go on in one line in order.
	line := func(s step) cell { return s.from % (s.to - s.from) }
	slices.SortFunc(steps, func(a, b step) int {
		return cmp.Or(cmp.Compare(a.to-a.from, b.to-b.from), cmp.Compare(line(a), line(b)), cmp.Compare(a.from, b.from), cmp.Compare(b.width, a.width))
	})
	steps = slices.CompactFunc(steps, func(a, b step) bool { return a.from == b.from && a.to == b.to })
	var out []board.Track
	for i := 0; i < len(steps); {
		first := steps[i]
		end := first.to
		for i++; i < len(steps) && steps[i].from == end && steps[i].to-end == first.to-first.from && steps[i].width == first.width; i++ {
			end = steps[i].to
		}
		_, _, z := r.xy(first.from)
		out = append(out, board.Track{Net: net, Layer: board.Layer(z), A: r.point(first.from), B: r.point(end), Width: r.widths[first.width]})
	}
	return out
}
