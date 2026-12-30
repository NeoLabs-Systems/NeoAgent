// Package drc checks a finished layout with exact distances. It knows nothing about
// how the layout was made.
package drc

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// tiny is what numbers may be off by, in mm.
const tiny = 0.001

// Check judges a layout.
func Check(d *board.Design, l *board.Layout, s *circuit.Study, i *ink.Ink) *verdict.Report {
	c := &checker{Report: verdict.Report{Stage: "layout"}, d: d, l: l, study: s, copper: l.Copper(d), drills: l.Drills(d)}
	for _, x := range c.copper {
		c.boxes = append(c.boxes, x.Shape.Box())
	}
	for k, comp := range d.Comps {
		c.courts = append(c.courts, l.Places[k].Box(comp.Footprint.Court))
	}
	c.distances()
	c.areas()
	c.holes()
	c.connections()
	c.ends()
	c.room()
	c.wishes()
	c.print(i)
	c.heat()
	return &c.Report
}

type checker struct {
	verdict.Report
	d      *board.Design
	l      *board.Layout
	study  *circuit.Study
	copper []board.Copper
	boxes  []geom.Box
	drills []board.Drill
	courts []geom.Box
}

func (c *checker) net(net int) string {
	if net == board.NoNet {
		return "no net"
	}
	return c.d.Nets[net].Name
}

// name is what a piece of copper is called.
func (c *checker) name(x board.Copper) string {
	switch {
	case x.Comp != board.NoComp:
		comp := &c.d.Comps[x.Comp]
		return comp.Ref + "." + comp.Footprint.Pads[x.Pad].Number
	case x.Via:
		return "via " + c.net(x.Net)
	}
	return "track " + c.net(x.Net)
}

// tooClose names the rule for copper that is too close.
func tooClose(gap float64) string {
	if gap <= 0 {
		return "L-SHORT"
	}
	return "L-CLEAR"
}

// distances checks copper against copper and against the edge.
func (c *checker) distances() {
	for i, a := range c.copper {
		c.Judged++
		for j, b := range c.copper[:i] {
			if !a.Shares(b) || a.Net == b.Net && a.Net != board.NoNet || c.boxes[i].Gap(c.boxes[j]) >= board.Clearance {
				continue
			}
			if a.Comp != board.NoComp && a.Comp == b.Comp {
				continue // that is up to the datasheet, and checked with the part
			}
			if gap := a.Shape.Gap(b.Shape); gap < board.Clearance-tiny {
				c.Fault(tooClose(gap), c.name(b)+" / "+c.name(a), "%.3f mm apart, %.2f mm are needed", max(0, gap), board.Clearance).On(c.boxes[i].Middle())
			}
		}
		if gap := c.l.Outline.GapTo(a.Shape); gap < board.EdgeSpace-tiny {
			c.Fault("L-EDGE", c.name(a), "the copper is %.2f mm from the edge of the board, %.2f mm are needed", gap, board.EdgeSpace).On(c.boxes[i].Middle())
		}
	}
	for _, t := range c.l.Tracks {
		if t.Width < board.TrackWidth-tiny {
			c.Fault("L-WIDTH", "track "+c.net(t.Net), "it is %.3f mm wide, the thinnest that can be made well is %.2f mm", t.Width, board.TrackWidth).On(t.A.Mid(t.B))
		}
	}
}

// areas checks the fills.
func (c *checker) areas() {
	for _, f := range c.l.Fills {
		c.Judged++
		at := c.net(c.l.FillNet) + " area"
		for i, x := range c.copper {
			if !x.On[f.Layer] || x.Net == c.l.FillNet {
				continue
			}
			if gap := f.Gap(x.Shape, board.Clearance); gap < board.Clearance-tiny {
				c.Fault(tooClose(gap), at+" / "+c.name(x), "%.3f mm apart, %.2f mm are needed", max(0, gap), board.Clearance).On(c.boxes[i].Middle())
			}
		}
		for _, h := range c.drills {
			if h.Plated {
				continue
			}
			if gap := f.Gap(h.Shape, h.Space()); gap < h.Space()-tiny {
				c.Fault("L-HOLE", at, "the copper is %.2f mm from a bare hole, %.2f mm are needed", gap, h.Space()).On(h.Shape.Core[0])
			}
		}
		for _, p := range f.Region[0] {
			if gap := c.l.Outline.Gap(p); gap < board.EdgeSpace-tiny {
				c.Fault("L-EDGE", at, "the copper is %.2f mm from the edge of the board, %.2f mm are needed", gap, board.EdgeSpace).On(p)
				break
			}
		}
	}
}

// holes checks what is drilled and milled.
func (c *checker) holes() {
	for i, h := range c.drills {
		c.Judged++
		at := h.Shape.Box().Middle()
		for _, o := range c.drills[:i] {
			if h.Comp != board.NoComp && h.Comp == o.Comp {
				continue
			}
			if gap := h.Shape.Gap(o.Shape); gap < board.HoleToHole-tiny {
				c.Fault("L-HOLE", "holes", "two holes are %.2f mm apart, %.2f mm are needed", gap, board.HoleToHole).On(at)
			}
		}
		if gap := c.l.Outline.GapTo(h.Shape); gap < board.EdgeSpace-tiny {
			c.Fault("L-EDGE", "holes", "a hole is %.2f mm from the edge of the board, %.2f mm are needed", gap, board.EdgeSpace).On(at)
		}
		if h.Plated {
			if ring := c.ring(h); ring < board.Ring-tiny {
				c.Fault("L-RING", "holes", "the copper around a hole is %.2f mm wide, %.2f mm are needed", max(0, ring), board.Ring).On(at)
			}
			continue
		}
		for j, x := range c.copper {
			if gap := x.Shape.Gap(h.Shape); x.Comp != h.Comp && gap < h.Space()-tiny {
				c.Fault("L-HOLE", c.name(x), "the copper is %.2f mm from a bare hole, %.2f mm are needed", gap, h.Space()).On(c.boxes[j].Middle())
			}
		}
	}
}

// ring is the copper that is left around a plated hole, on its thinnest side.
func (c *checker) ring(h board.Drill) float64 {
	best, hole := math.Inf(-1), h.Shape.Box()
	for i, x := range c.copper {
		if (x.Via || x.Comp != board.NoComp) && x.Shape.GapTo(hole.Middle()) < 0 {
			b := c.boxes[i]
			best = max(best, min(hole.Lo[0]-b.Lo[0], hole.Lo[1]-b.Lo[1], b.Hi[0]-hole.Hi[0], b.Hi[1]-hole.Hi[1]))
		}
	}
	return best
}

// connections checks that every net is one piece, and wide enough for its current.
func (c *checker) connections() {
	links := board.Link(c.copper, c.l.Fills, c.l.FillNet)
	for net, n := range c.d.Nets {
		c.Judged++
		groups := map[int][]string{}
		var order []int
		for i, x := range c.copper {
			if x.Net != net || x.Comp == board.NoComp {
				continue
			}
			root := links.Root(i)
			if groups[root] == nil {
				order = append(order, root)
			}
			groups[root] = append(groups[root], c.name(x))
		}
		if len(order) > 1 {
			slices.SortStableFunc(order, func(a, b int) int { return len(groups[b]) - len(groups[a]) })
			var cut []string
			for _, root := range order[1:] {
				g := groups[root]
				cut = append(cut, strings.Join(g[:min(4, len(g))], "+"))
			}
			c.Fault("L-OPEN", n.Name, "the net is in %d pieces, cut off: %s. Give the board more room, or let components stand closer to what they connect to", len(order), strings.Join(cut, " | "))
		}
		amps, width := c.study.Amps[net], math.Inf(1)
		for _, t := range c.l.Tracks {
			if t.Net == net {
				width = min(width, t.Width)
			}
		}
		if need := board.WidthFor(amps); amps > 0.05 && width < need-tiny {
			c.Fault("L-CURRENT", n.Name, "%.2f A run through a track of %.2f mm, %.2f mm are needed", amps, width, need)
		}
	}
}

// ends looks for tracks that lead nowhere.
func (c *checker) ends() {
	for _, t := range c.l.Tracks {
		for _, end := range [2]geom.Point{t.A, t.B} {
			tip := board.Copper{Net: t.Net, On: [2]bool{t.Layer == board.Top, t.Layer == board.Back}, Shape: geom.Disc(end, t.Width)}
			own := 0
			joined := slices.ContainsFunc(c.copper, func(x board.Copper) bool {
				if x.Net != t.Net || !x.Shares(tip) || x.Shape.Gap(tip.Shape) >= 0 {
					return false
				}
				own++ // the track itself is always one
				return own > 1
			}) || t.Net == c.l.FillNet && slices.ContainsFunc(c.l.Fills, func(f board.Fill) bool { return f.Layer == t.Layer && f.Gap(tip.Shape, 0) < 0 })
			if !joined {
				c.Add(verdict.Warning, "L-DANGLE", "track "+c.net(t.Net), "it ends in nothing").On(end)
			}
		}
	}
}
