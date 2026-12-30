// Package geom has the flat shapes boards are made of, in millimetres with y up.
package geom

import (
	"cmp"
	"math"
	"slices"
)

// Point is a place or a direction.
type Point [2]float64

func (p Point) Add(q Point) Point     { return Point{p[0] + q[0], p[1] + q[1]} }
func (p Point) Sub(q Point) Point     { return Point{p[0] - q[0], p[1] - q[1]} }
func (p Point) Scale(k float64) Point { return Point{p[0] * k, p[1] * k} }
func (p Point) Dot(q Point) float64   { return p[0]*q[0] + p[1]*q[1] }
func (p Point) Cross(q Point) float64 { return p[0]*q[1] - p[1]*q[0] }
func (p Point) Length() float64       { return math.Sqrt(p.Dot(p)) }
func (p Point) To(q Point) float64    { return q.Sub(p).Length() }
func (p Point) Mid(q Point) Point     { return p.Add(q).Scale(0.5) }
func (p Point) Unit() Point           { return p.Scale(1 / p.Length()) }
func (p Point) Compare(q Point) int   { return cmp.Or(cmp.Compare(p[0], q[0]), cmp.Compare(p[1], q[1])) }

// Turn rotates by quarter turns, counter-clockwise; degrees is a multiple of 90.
func (p Point) Turn(degrees int) Point {
	switch ((degrees % 360) + 360) % 360 {
	case 90:
		return Point{-p[1], p[0]}
	case 180:
		return Point{-p[0], -p[1]}
	case 270:
		return Point{p[1], -p[0]}
	}
	return p
}

// Box is an upright rectangle.
type Box struct{ Lo, Hi Point }

// Around is the box with this middle and size.
func Around(middle Point, w, h float64) Box {
	half := Point{w / 2, h / 2}
	return Box{middle.Sub(half), middle.Add(half)}
}

// Nothing is the box that any other one can be joined to.
func Nothing() Box {
	return Box{Point{math.Inf(1), math.Inf(1)}, Point{math.Inf(-1), math.Inf(-1)}}
}

func (b Box) W() float64    { return b.Hi[0] - b.Lo[0] }
func (b Box) H() float64    { return b.Hi[1] - b.Lo[1] }
func (b Box) Middle() Point { return b.Lo.Mid(b.Hi) }

// Join is the box around both.
func (b Box) Join(o Box) Box {
	return Box{Point{min(b.Lo[0], o.Lo[0]), min(b.Lo[1], o.Lo[1])}, Point{max(b.Hi[0], o.Hi[0]), max(b.Hi[1], o.Hi[1])}}
}

// Grow moves every side outwards.
func (b Box) Grow(by float64) Box {
	return Box{Point{b.Lo[0] - by, b.Lo[1] - by}, Point{b.Hi[0] + by, b.Hi[1] + by}}
}

// Gap is the free space between two boxes; below zero it is how deep they are in
// each other.
func (b Box) Gap(o Box) float64 {
	dx, dy := max(b.Lo[0]-o.Hi[0], o.Lo[0]-b.Hi[0]), max(b.Lo[1]-o.Hi[1], o.Lo[1]-b.Hi[1])
	if dx > 0 && dy > 0 {
		return math.Hypot(dx, dy)
	}
	return max(dx, dy)
}

// Has says whether a point is in the box.
func (b Box) Has(p Point) bool {
	return p[0] >= b.Lo[0] && p[0] <= b.Hi[0] && p[1] >= b.Lo[1] && p[1] <= b.Hi[1]
}

// Place shifts and turns the box, as Place of a board does.
func (b Box) Place(at Point, degrees int) Box {
	p, q := b.Lo.Turn(degrees).Add(at), b.Hi.Turn(degrees).Add(at)
	return Box{Point{min(p[0], q[0]), min(p[1], q[1])}, Point{max(p[0], q[0]), max(p[1], q[1])}}
}

// Corners go counter-clockwise from the lower left.
func (b Box) Corners() []Point {
	return []Point{b.Lo, {b.Hi[0], b.Lo[1]}, b.Hi, {b.Lo[0], b.Hi[1]}}
}

// Shape is a convex core, one to many points, grown by a radius: a pad, a track, a
// via or a hole.
type Shape struct {
	Core   []Point
	Radius float64
}

// Disc is a round shape.
func Disc(middle Point, diameter float64) Shape { return Shape{[]Point{middle}, diameter / 2} }

// Line is a stroke with round ends.
func Line(a, b Point, width float64) Shape {
	if a == b {
		return Disc(a, width)
	}
	return Shape{[]Point{a, b}, width / 2}
}

// Box is the box around the shape.
func (s Shape) Box() Box {
	b := Nothing()
	for _, p := range s.Core {
		b = b.Join(Box{p, p})
	}
	return b.Grow(s.Radius)
}

// edges calls each for the sides of the core.
func (s Shape) edges(each func(a, b Point)) {
	switch n := len(s.Core); n {
	case 1, 2:
		each(s.Core[0], s.Core[n-1])
	default:
		for i, p := range s.Core {
			each(p, s.Core[(i+1)%n])
		}
	}
}

// coreHas says whether a point is inside the core.
func (s Shape) coreHas(p Point) bool {
	if len(s.Core) < 3 {
		return false
	}
	var left, right bool
	s.edges(func(a, b Point) {
		side := b.Sub(a).Cross(p.Sub(a))
		left, right = left || side > 0, right || side < 0
	})
	return !left || !right
}

// Gap is the free space between two shapes, zero or less when they touch.
func (s Shape) Gap(o Shape) float64 {
	core := 0.0
	if !s.coreHas(o.Core[0]) && !o.coreHas(s.Core[0]) {
		core = math.Inf(1)
		s.edges(func(a, b Point) { o.edges(func(c, d Point) { core = min(core, between(a, b, c, d)) }) })
	}
	return core - s.Radius - o.Radius
}

// GapTo is the distance of a point; inside it is below zero and grows with depth.
func (s Shape) GapTo(p Point) float64 {
	far := math.Inf(1)
	s.edges(func(a, b Point) { far = min(far, toLine(p, a, b)) })
	if s.coreHas(p) {
		far = -far
	}
	return far - s.Radius
}

// arc is how many corners a full circle gets.
const arc = 32

// Outline is the shape grown by some space, as a polygon. Round parts run outside of
// the true circle, so the polygon always covers it.
func (s Shape) Outline(grow float64) []Point {
	r := s.Radius + grow
	if r <= 1e-9 {
		return s.Core
	}
	r /= math.Cos(math.Pi / arc)
	points := make([]Point, 0, arc*len(s.Core))
	for _, c := range s.Core {
		for i := range arc {
			sin, cos := math.Sincos((float64(i) + 0.5) * 2 * math.Pi / arc)
			points = append(points, c.Add(Point{r * cos, r * sin}))
		}
	}
	return Hull(points)
}

// toLine is the distance of a point from a stretch of a line.
func toLine(p, a, b Point) float64 { return p.To(Nearest(p, a, b)) }

// Nearest is the point of a stretch that is closest to p.
func Nearest(p, a, b Point) Point {
	d := b.Sub(a)
	length := d.Dot(d)
	if length == 0 {
		return a
	}
	return a.Add(d.Scale(min(1, max(0, p.Sub(a).Dot(d)/length))))
}

// between is the distance of two stretches, 0 where they cross.
func between(a, b, c, d Point) float64 {
	side := func(p, q, r Point) float64 { return q.Sub(p).Cross(r.Sub(p)) }
	if side(a, b, c)*side(a, b, d) < 0 && side(c, d, a)*side(c, d, b) < 0 {
		return 0
	}
	return min(toLine(a, c, d), toLine(b, c, d), toLine(c, a, b), toLine(d, a, b))
}

// Hull is the tightest convex polygon around points, counter-clockwise.
func Hull(points []Point) []Point {
	points = slices.Clone(points)
	slices.SortFunc(points, Point.Compare)
	points = slices.Compact(points)
	if len(points) < 3 {
		return points
	}
	half := func(out []Point) []Point {
		start := len(out)
		for _, p := range points {
			for len(out)-start >= 2 && out[len(out)-1].Sub(out[len(out)-2]).Cross(p.Sub(out[len(out)-1])) <= 0 {
				out = out[:len(out)-1]
			}
			out = append(out, p)
		}
		return out[:len(out)-1]
	}
	out := half(nil)
	slices.Reverse(points)
	return half(out)
}
