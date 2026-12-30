package drc_test

import (
	"fmt"
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/drc"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// eachExample runs a test for both example boards.
func eachExample(t *testing.T, test func(t *testing.T, d *board.Design)) {
	t.Parallel()
	for _, name := range []string{pcbtest.Small, pcbtest.Large} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			test(t, pcbtest.Example(t, name))
		})
	}
}

func TestExamplesPass(t *testing.T) {
	eachExample(t, func(t *testing.T, d *board.Design) {
		l := pcbtest.Laid(d)
		r := drc.Check(d, l, circuit.Analyse(d), ink.Draw(d, l))
		for _, f := range r.Findings {
			if f.Level == verdict.Fault || f.Level == verdict.Gap {
				t.Errorf("%s %s: %s", f.Rule, f.At, f.Text)
			}
		}
		if r.Judged < 100 {
			t.Errorf("only %d things were looked at", r.Judged)
		}
	})
}

// broken is a layout with one thing wrong.
type broken struct {
	what   string
	rules  []string // any of them has to speak up; empty for any at all
	layout *board.Layout
}

// Every single track, via and component of a good board is spoiled once.
func TestEveryFaultIsFound(t *testing.T) {
	canvastest.SkipUnderRace(t)
	eachExample(t, func(t *testing.T, d *board.Design) {
		var all []broken
		spoil := func(what string, change func(l *board.Layout), rules ...string) {
			l := pcbtest.Laid(d)
			change(l)
			all = append(all, broken{what, rules, l})
		}
		good := pcbtest.Laid(d)
		for i, track := range good.Tracks {
			name := fmt.Sprintf("track %d of %s", i, d.Nets[track.Net].Name)
			// The area connects what a ground track did, and where the piece between two
			// others is tiny their round ends still touch.
			if track.Net != good.FillNet && track.A.To(track.B) > (track.Width+board.ViaDiameter)/2 {
				spoil(name+" removed", func(l *board.Layout) { l.Tracks = slices.Delete(l.Tracks, i, i+1) }, "L-OPEN")
			}
			spoil(name+" too thin", func(l *board.Layout) { l.Tracks[i].Width = 0.08 }, "L-WIDTH")
		}
		for i, via := range good.Vias {
			name := fmt.Sprintf("via %d of %s", i, d.Nets[via.Net].Name)
			if via.Net != good.FillNet {
				spoil(name+" removed", func(l *board.Layout) { l.Vias = slices.Delete(l.Vias, i, i+1) }, "L-OPEN")
			}
			spoil(name+" without copper around it", func(l *board.Layout) { l.Vias[i].Drill = via.Diameter - 0.1 }, "L-RING")
			spoil(name+" over the edge", func(l *board.Layout) { l.Vias[i].At = geom.Point{0, l.Outline.H / 2} }, "L-EDGE")
		}
		for i, comp := range d.Comps {
			spoil(comp.Ref+" moved", func(l *board.Layout) { l.Places[i].At[0] += 0.6 })
			spoil(comp.Ref+" turned", func(l *board.Layout) { l.Places[i].Turn += 90 })
			if i > 0 {
				spoil(comp.Ref+" on another one", func(l *board.Layout) { l.Places[i].At = l.Places[0].At }, "L-COURT")
			}
		}
		spoil("no ground areas", func(l *board.Layout) { l.Fills = nil }, "L-OPEN")

		study := circuit.Analyse(d)
		var wait sync.WaitGroup
		slots := make(chan struct{}, runtime.NumCPU()/2)
		for _, b := range all {
			slots <- struct{}{}
			wait.Go(func() {
				defer func() { <-slots }()
				r := drc.Check(d, b.layout, study, ink.Draw(d, b.layout))
				if !slices.ContainsFunc(r.Findings, func(f verdict.Finding) bool {
					return f.Level == verdict.Fault && (b.rules == nil || slices.Contains(b.rules, f.Rule))
				}) {
					t.Errorf("%s was not noticed", b.what)
				}
			})
		}
		wait.Wait()
		t.Logf("%d broken layouts", len(all))
	})
}

func TestExamplesAreSmallAndTidy(t *testing.T) {
	eachExample(t, func(t *testing.T, d *board.Design) {
		l := pcbtest.Laid(d)
		if covered := drc.Covered(d, l); covered < 0.45 {
			t.Errorf("components cover only %.0f %%", 100*covered)
		}
		small, inLine := 0, 0
		for i, comp := range d.Comps {
			box := l.Places[i].Box(comp.Footprint.Court)
			if side, ok := d.Edges[i]; ok && side.Center {
				slide := 0
				if side.Side == board.Left || side.Side == board.Right {
					slide = 1
				}
				if size := [2]float64{l.Outline.W, l.Outline.H}[slide]; !near(box.Middle()[slide], size/2) {
					t.Errorf("%s is not in the middle of its side", comp.Ref)
				}
			}
			if !comp.Two() {
				continue
			}
			small++
			for k, other := range d.Comps {
				o := l.Places[k].Box(other.Footprint.Court)
				if i != k && box.Gap(o) < 3 && (inOneLine(box, o, 0) || inOneLine(box, o, 1)) {
					inLine++
					break
				}
			}
		}
		if share := float64(inLine) / float64(small); small >= 8 && share < 0.8 { // a few make no row
			t.Errorf("only %.0f %% of the small components stand in line with another", 100*share)
		}
	})
}

func inOneLine(a, b geom.Box, axis int) bool {
	return near(a.Lo[axis], b.Lo[axis]) || near(a.Hi[axis], b.Hi[axis]) || near(a.Middle()[axis], b.Middle()[axis])
}

func near(a, b float64) bool { return a-b < 0.06 && b-a < 0.06 }
