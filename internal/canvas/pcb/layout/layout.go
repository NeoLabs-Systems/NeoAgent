// Package layout finds a layout for a design: it places the components, routes the
// tracks, tidies them up and fills the rest with ground. The same design always gives
// the same layout. The best of several attempts is the one the check in drc has the
// least against; that knows nothing of how it was made.
package layout

import (
	"cmp"
	"context"
	"math"
	"runtime"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/drc"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
)

// effort is how hard the search tries.
type effort struct {
	starts int // arrangements to begin with
	steps  int // of a search, with a quarter of them more for each component
	perGap int // of the best with the same space between components are routed
	rounds int // of the router
}

var full = effort{starts: 32, steps: 60000, perGap: 3, rounds: 45}

// The widths of tracks that carry more than a signal, in mm.
const (
	groundWide = 0.4
	supplyWide = 0.4 // at least
)

// extra is the space added between components, once more each time that nothing could
// be routed.
var extra = []float64{0, 0.3, 0.7}

// busy limits how much of the machine all layouts together may use.
var busy = make(chan struct{}, max(1, runtime.NumCPU()/2))

// Make finds a layout. If something cannot be connected the best attempt comes back;
// the check tells what is open.
func Make(ctx context.Context, d *board.Design, s *circuit.Study) (*board.Layout, error) {
	return search(ctx, d, s, full)
}

func search(ctx context.Context, d *board.Design, s *circuit.Study, hard effort) (*board.Layout, error) {
	widths, rails := trackWidths(d, s), make([]bool, len(d.Nets))
	for i, v := range s.Volts {
		rails[i] = v.Known
	}
	p := newPlacer(d, rails)
	var best attempt
	for _, more := range extra {
		found, err := each(ctx, hard.starts, func(i int) placed { return p.search(i, hard.steps+hard.steps/4*len(d.Comps), more) })
		if err != nil {
			return nil, err
		}
		tried := shortlist(found, hard.perGap)
		attempts, err := each(ctx, len(tried), func(i int) attempt { return p.finish(ctx, tried[i], s, widths, hard.rounds) })
		if err != nil {
			return nil, err
		}
		slices.SortStableFunc(attempts, func(a, b attempt) int { return cmp.Or(a.open-b.open, cmp.Compare(a.cost, b.cost)) })
		if best.Layout == nil || attempts[0].open < best.open {
			best = attempts[0]
		}
		if best.open == 0 || !p.open[0] && !p.open[1] {
			break
		}
	}
	return best.Layout, nil
}

// Sketch places the components roughly and connects nothing, for a board that is still
// being described.
func Sketch(d *board.Design) *board.Layout {
	p := newPlacer(d, make([]bool, len(d.Nets)))
	return p.unrouted(p.search(0, 4000+1000*len(d.Comps), 0))
}

// each runs n pieces of work side by side.
func each[T any](ctx context.Context, n int, work func(i int) T) ([]T, error) {
	out := make([]T, n)
	var wait parallel.Group
	for i := range n {
		select {
		case busy <- struct{}{}:
		case <-ctx.Done():
			wait.Wait()
			return nil, ctx.Err()
		}
		wait.Go(func() {
			defer func() { <-busy }()
			out[i] = work(i)
		})
	}
	wait.Wait()
	return out, ctx.Err()
}

// shortlist takes the best arrangements of every gap: the tightest ones win, but often
// cannot be routed.
func shortlist(found []placed, perGap int) []placed {
	slices.SortStableFunc(found, better)
	taken := map[float64]int{}
	var out []placed
	for _, f := range found {
		if taken[f.gap]++; taken[f.gap] <= perGap {
			out = append(out, f)
		}
	}
	return out
}

// attempt is a finished layout. open counts what the check has against it.
type attempt struct {
	*board.Layout
	open int
	cost float64
}

func (p *placer) unrouted(from placed) *board.Layout {
	return &board.Layout{Outline: board.Outline{W: from.w, H: from.h, Corner: p.d.Corner}, Places: from.at, FillNet: board.NoNet}
}

// finish routes an arrangement.
func (p *placer) finish(ctx context.Context, from placed, s *circuit.Study, widths []float64, rounds int) attempt {
	l := p.unrouted(from)
	r := newRouter(newField(p.d, l.Outline, l.Places, widths), widths)
	for _, net := range r.run(ctx, rounds) { // rather open than short
		r.paths[net] = path{}
	}
	l.Tracks, l.Vias = r.tracks()
	tidy(p.d, l, widths)
	pour(p.d, l)
	stitch(p.d, l)
	out := attempt{Layout: l, open: drc.Check(p.d, l, s, ink.Draw(p.d, l)).Open(), cost: from.cost + 1.5*float64(len(l.Vias))}
	for _, t := range l.Tracks {
		length := t.A.To(t.B)
		if t.Layer == board.Back {
			length *= 1.5
		}
		out.cost += length
	}
	return out
}

// trackWidths gives supplies tracks for the current they carry, and signals the usual
// ones.
func trackWidths(d *board.Design, s *circuit.Study) []float64 {
	out := make([]float64, len(d.Nets))
	for i, n := range d.Nets {
		w := board.TrackWidth
		switch {
		case n.Width > 0:
			w = n.Width
		case i == d.Ground():
			w = groundWide
		case s.Volts[i].Known:
			w = max(supplyWide, 1.5*board.WidthFor(s.Amps[i]))
		}
		out[i] = math.Ceil(w*20-1e-9) / 20
	}
	return out
}

// nameRoom is the space the names of a header's pins need beside it.
func nameRoom(d *board.Design, header int) float64 {
	longest := 0.0
	for _, pin := range d.Comps[header].Pins() {
		if net := d.NetOf(board.Pin{Comp: header, Number: pin}); net != board.NoNet {
			longest = max(longest, ink.Width(d.Nets[net].Name, board.InkHeight))
		}
	}
	return longest + 0.5
}
