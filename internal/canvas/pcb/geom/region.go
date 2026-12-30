package geom

import (
	"math"

	clipper "github.com/ctessum/go.clipper"
)

// Region is an area: an outer ring, counter-clockwise, and the rings of its holes.
type Region [][]Point

// Has says whether a point is in the area.
func (r Region) Has(p Point) bool {
	in := false
	for _, ring := range r {
		for i, a := range ring {
			b := ring[(i+1)%len(ring)]
			if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < (b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1])+a[0] {
				in = !in
			}
		}
	}
	return in
}

// Gap is the free space between the area and a shape, zero or less when they touch.
// More than upTo is not measured, that is the answer then.
func (r Region) Gap(s Shape, upTo float64) float64 {
	for _, p := range s.Core {
		if r.Has(p) {
			return -s.Radius
		}
	}
	gap := upTo
	reach := s.Box().Grow(gap)
	for _, ring := range r {
		a := ring[len(ring)-1]
		for _, b := range ring {
			from := a
			a = b
			if max(from[0], b[0]) < reach.Lo[0] || min(from[0], b[0]) > reach.Hi[0] || max(from[1], b[1]) < reach.Lo[1] || min(from[1], b[1]) > reach.Hi[1] {
				continue
			}
			if s.coreHas(b) {
				return -s.Radius
			}
			s.edges(func(c, d Point) { gap = min(gap, between(from, b, c, d)-s.Radius) })
		}
	}
	return gap
}

// Area of the region in mm².
func (r Region) Area() float64 {
	var sum float64
	for _, ring := range r {
		sum += Area(ring)
	}
	return sum
}

// Area inside a ring, below zero when it runs clockwise.
func Area(ring []Point) float64 {
	var sum float64
	for i, p := range ring {
		sum += p.Cross(ring[(i+1)%len(ring)])
	}
	return sum / 2
}

// Box is the box around a ring.
func RingBox(ring []Point) Box { return Shape{Core: ring}.Box() }

// The clipping library counts in whole numbers: tenths of a micrometre.
const fine = 1e4

func toPath(ring []Point) clipper.Path {
	out := make(clipper.Path, len(ring))
	for i, p := range ring {
		out[i] = clipper.NewIntPoint(clipper.CInt(math.Round(p[0]*fine)), clipper.CInt(math.Round(p[1]*fine)))
	}
	return out
}

func fromPath(path clipper.Path) []Point {
	out := make([]Point, len(path))
	for i, p := range path {
		out[i] = Point{float64(p.X) / fine, float64(p.Y) / fine}
	}
	return out
}

func paths(rings [][]Point) clipper.Paths {
	out := make(clipper.Paths, 0, len(rings))
	for _, ring := range rings {
		if len(ring) > 2 {
			out = append(out, toPath(ring))
		}
	}
	return out
}

// combine joins or cuts two sets of rings and takes the answer apart into areas.
func combine(how clipper.ClipType, subject, clip clipper.Paths) []Region {
	c := clipper.NewClipper(clipper.IoStrictlySimple)
	c.AddPaths(subject, clipper.PtSubject, true)
	c.AddPaths(clip, clipper.PtClip, true)
	tree, ok := c.Execute2(how, clipper.PftNonZero, clipper.PftNonZero)
	if !ok {
		return nil
	}
	var out []Region
	var take func(nodes []*clipper.PolyNode)
	take = func(nodes []*clipper.PolyNode) {
		for _, outer := range nodes {
			r := Region{fromPath(outer.Contour())}
			for _, hole := range outer.Childs() {
				r = append(r, fromPath(hole.Contour()))
				take(hole.Childs())
			}
			out = append(out, r)
		}
	}
	take(tree.Childs())
	return out
}

func rings(regions []Region) [][]Point {
	var out [][]Point
	for _, r := range regions {
		out = append(out, r...)
	}
	return out
}

// Union joins areas; rings may overlap.
func Union(areas ...[]Point) []Region { return combine(clipper.CtUnion, paths(areas), nil) }

// Subtract takes areas away from regions.
func Subtract(from []Region, areas [][]Point) []Region {
	return combine(clipper.CtDifference, paths(rings(from)), paths(areas))
}

// Merge adds areas to regions.
func Merge(to []Region, areas [][]Point) []Region {
	return combine(clipper.CtUnion, paths(append(rings(to), areas...)), nil)
}

// Common is what regions and areas share.
func Common(a []Region, areas [][]Point) []Region {
	return combine(clipper.CtIntersection, paths(rings(a)), paths(areas))
}

// Offset moves every border outwards, or inwards when by is below zero.
func Offset(regions []Region, by float64) []Region {
	o := clipper.NewClipperOffset()
	o.ArcTolerance = 0.005 * fine
	o.AddPaths(paths(rings(regions)), clipper.JtRound, clipper.EtClosedPolygon)
	return combine(clipper.CtUnion, o.Execute(by*fine), nil)
}
