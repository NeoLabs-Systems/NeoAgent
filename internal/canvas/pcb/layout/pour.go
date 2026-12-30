package layout

import (
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

const (
	spokeWidth   = 0.3
	thinnest     = 0.2  // piece of a ground area that is kept
	smallest     = 0.25 // area that is kept, in mm²
	viaDistance  = 4.0  // between the vias that join the two areas
	reliefAround = 0.2  // the gap the spokes cross
)

// pour fills both sides with ground around everything else.
func pour(d *board.Design, l *board.Layout) {
	l.Fills, l.FillNet = nil, d.Ground()
	if l.FillNet == board.NoNet {
		return
	}
	copper, drills, keepouts := l.Copper(d), l.Drills(d), d.Keepouts(l.Places)
	base := []geom.Region{{l.Outline.Ring(board.EdgeSpace + 0.05)}}
	for _, layer := range board.Layers {
		var others, gaps, spokes [][]geom.Point
		for _, c := range copper {
			switch {
			case !c.On[layer]:
			case c.Net != l.FillNet:
				others = append(others, c.Shape.Outline(board.FillClearance))
			case c.Comp != board.NoComp && !heatPad(d, c):
				// Without spokes the area would draw off the heat while soldering.
				gaps = append(gaps, c.Shape.Outline(reliefAround))
				b := c.Shape.Box().Grow(2 * reliefAround)
				spokes = append(spokes, geom.Around(b.Middle(), b.W(), spokeWidth).Corners(), geom.Around(b.Middle(), spokeWidth, b.H()).Corners())
			}
		}
		for _, h := range drills {
			if !h.Plated {
				others = append(others, h.Shape.Outline(h.Space()+0.05))
			}
		}
		for _, k := range keepouts {
			others = append(others, k.Corners())
		}
		area := geom.Subtract(base, others)
		if len(gaps) > 0 {
			area = geom.Subtract(area, gaps)
			for _, s := range geom.Common(geom.Subtract(geom.Union(spokes...), others), base[0]) {
				area = geom.Merge(area, s)
			}
		}
		// What is thinner than a track is lost when the area shrinks, and stays lost.
		wide := geom.Offset(geom.Offset(area, -thinnest/2), thinnest/2)
		for _, r := range wide {
			for _, part := range geom.Common(area, r) {
				if part.Area() > smallest {
					l.Fills = append(l.Fills, board.Fill{Layer: layer, Region: part})
				}
			}
		}
	}
}

// stitch joins the two areas with vias: first wherever a piece is cut off, then in a
// regular pattern that mirrors at the middle of the board. Pieces that still hang on
// nothing are removed.
func stitch(d *board.Design, l *board.Layout) {
	if l.FillNet == board.NoNet {
		return
	}
	pads := d.Pads(l.Places)
	for _, step := range []float64{0.5, viaDistance} {
		s := &stitcher{Layout: l, pads: pads, drills: l.Drills(d)}
		copper := l.Copper(d)
		s.links, s.first = board.Link(copper, l.Fills, l.FillNet), len(copper)
		for _, y := range fromMiddle(l.Outline.H, step) {
			for _, x := range fromMiddle(l.Outline.W, step) {
				s.try(geom.Point{x, y}, step == viaDistance)
			}
		}
	}
	copper := l.Copper(d)
	links := board.Link(copper, l.Fills, l.FillNet)
	grounded := map[int]bool{}
	for i, c := range copper {
		if c.Net == l.FillNet && (c.Via || c.Comp != board.NoComp) {
			grounded[links.Root(i)] = true
		}
	}
	kept := l.Fills[:0]
	for i, f := range l.Fills {
		if grounded[links.Root(len(copper)+i)] {
			kept = append(kept, f)
		}
	}
	l.Fills = kept
}

// fromMiddle lists the places along a side, the same to both sides of its middle.
func fromMiddle(length, step float64) []float64 {
	n := int(length / 2 / step)
	out := make([]float64, 0, 2*n+1)
	for i := -n; i <= n; i++ {
		out = append(out, snap(length/2+float64(i)*step))
	}
	return out
}

type stitcher struct {
	*board.Layout
	pads   []board.Copper
	drills []board.Drill
	links  *board.Links
	first  int // number of the first fill in links
}

// try sets a via if it helps: it joins two pieces, or with pattern keeps the usual
// distance.
func (s *stitcher) try(at geom.Point, pattern bool) {
	var fills [2]int
	for _, layer := range board.Layers {
		fills[layer] = slices.IndexFunc(s.Fills, func(f board.Fill) bool { return f.Layer == layer && f.Has(at) })
		if fills[layer] < 0 {
			return
		}
	}
	top, back := s.first+fills[board.Top], s.first+fills[board.Back]
	joined := s.links.Root(top) == s.links.Root(back)
	if joined && (!pattern || s.nearest(at) <= 0.6*viaDistance) {
		return
	}
	via := geom.Disc(at, board.ViaDiameter+0.1)
	for _, f := range fills {
		for _, ring := range s.Fills[f].Region {
			for i, a := range ring {
				if at.To(geom.Nearest(at, a, ring[(i+1)%len(ring)])) < board.ViaDiameter/2+0.02 {
					return
				}
			}
		}
	}
	for _, h := range s.drills {
		if h.Shape.GapTo(at) < board.ViaDrill/2+board.HoleToHole+0.01 {
			return
		}
	}
	for _, p := range s.pads {
		if p.Shape.Gap(via) < 0 {
			return
		}
	}
	s.Vias = append(s.Vias, board.Via{Net: s.FillNet, At: at, Diameter: board.ViaDiameter, Drill: board.ViaDrill})
	s.drills = append(s.drills, board.Drill{Shape: geom.Disc(at, board.ViaDrill), Plated: true, Net: s.FillNet, Comp: board.NoComp})
	s.links.Join(top, back)
}

// nearest is the distance to the closest via of the area.
func (s *stitcher) nearest(at geom.Point) float64 {
	far := math.Inf(1)
	for _, v := range s.Vias {
		if v.Net == s.FillNet {
			far = min(far, at.To(v.At))
		}
	}
	return far
}
