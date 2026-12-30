package look

import (
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// solid collects the surface of one body.
type solid struct {
	points    []render.Vec
	triangles []uint32
}

func (s *solid) body(color string, finish render.Finish) render.Body {
	return render.Body{Color: color, Finish: finish, Points: s.points, Triangles: s.triangles}
}

// face adds a triangle between points, unless it has no area: such a one looks nowhere.
func (s *solid) face(a, b, c uint32) {
	p := s.points[a]
	if s.points[b].Sub(p).Cross(s.points[c].Sub(p)).Length() > 1e-9 {
		s.triangles = append(s.triangles, a, b, c)
	}
}

// loft puts a skin around rings that have the same number of points and run
// counter-clockwise seen from the last one. It returns the solid, to be closed.
func (s *solid) loft(rings ...[]render.Vec) *solid {
	n := uint32(len(rings[0]))
	at := uint32(len(s.points))
	for _, r := range rings {
		s.points = append(s.points, r...)
	}
	for k := range uint32(len(rings) - 1) {
		for i := range n {
			a, b := at+k*n+i, at+k*n+(i+1)%n
			s.face(a, b, b+n)
			s.face(a, b+n, a+n)
		}
	}
	return s
}

// lid closes a ring without dents; it is seen from where the ring runs
// counter-clockwise.
func (s *solid) lid(ring []render.Vec) *solid {
	at := uint32(len(s.points))
	s.points = append(s.points, ring...)
	for i := uint32(2); i < uint32(len(ring)); i++ {
		s.face(at, at+i-1, at+i)
	}
	return s
}

// closed is a loft with a lid at both ends.
func (s *solid) closed(rings ...[]render.Vec) *solid {
	first := reversed(rings[0])
	return s.loft(rings...).lid(rings[len(rings)-1]).lid(first)
}

func reversed(ring []render.Vec) []render.Vec {
	out := make([]render.Vec, len(ring))
	for i, p := range ring {
		out[len(ring)-1-i] = p
	}
	return out
}

func level(ring []geom.Point, z float64) []render.Vec {
	out := make([]render.Vec, len(ring))
	for i, p := range ring {
		out[i] = up(p, z)
	}
	return out
}

// round is a box with round corners, counter-clockwise. All have the same number of
// points, so that they can be lofted.
func round(b geom.Box, radius float64) []geom.Point { return rounder(b, radius, 3) }

// rounder is round with so many steps in each corner.
func rounder(b geom.Box, radius float64, steps int) []geom.Point {
	radius = max(0, min(radius, b.W()/2, b.H()/2))
	out := make([]geom.Point, 0, 4*(steps+1))
	for corner, middle := range b.Grow(-radius).Corners() {
		for i := range steps + 1 {
			sin, cos := math.Sincos(math.Pi * (1 + 0.5*(float64(corner)+float64(i)/float64(steps))))
			out = append(out, middle.Add(geom.Point{radius * cos, radius * sin}))
		}
	}
	return out
}

func circle(middle geom.Point, radius float64, corners int) []geom.Point {
	out := make([]geom.Point, corners)
	for i := range out {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(corners))
		out[i] = middle.Add(geom.Point{radius * cos, radius * sin})
	}
	return out
}

// block is a box with round corners and a round upper edge.
func (s *solid) block(b geom.Box, z0, z1, corner, edge float64) *solid {
	edge = min(edge, (z1-z0)/2, b.W()/2.5, b.H()/2.5)
	rings := [][]render.Vec{level(round(b, corner), z0), level(round(b, corner), z1-edge)}
	if edge > 0 {
		const steps = 3
		for i := 1; i <= steps; i++ {
			sin, cos := math.Sincos(math.Pi / 2 * float64(i) / steps)
			in := edge * (1 - cos)
			rings = append(rings, level(round(b.Grow(-in), corner-in), z1-edge+edge*sin))
		}
		// The lid gets a rim of its own, or its light would bend with the edge.
		rings = append(rings, level(round(b.Grow(-1.1*edge), corner-1.1*edge), z1))
	}
	return s.closed(rings...)
}

// molding is the body of a chip: widest in the middle, where the halves of the mold
// met.
func (s *solid) molding(b geom.Box, z0, z1 float64) *solid {
	middle, draft := (z0+z1)/2, min(0.09, 0.12*(z1-z0))
	const edge = 0.04
	return s.closed(
		level(round(b.Grow(-draft), 0.05), z0),
		level(round(b, 0.05), middle),
		level(round(b.Grow(-draft), 0.05), z1-edge),
		level(round(b.Grow(-draft-edge), 0.04), z1),
	)
}

// turned is a round body that stands upright: radius and height of each ring.
func (s *solid) turned(middle geom.Point, corners int, rings ...[2]float64) *solid {
	around := make([][]render.Vec, len(rings))
	for i, r := range rings {
		around[i] = level(circle(middle, r[0], corners), r[1])
	}
	return s.closed(around...)
}

// strip bends a flat piece of metal along a path that runs away from a point in one
// direction: how far, and how high.
func (s *solid) strip(from, direction geom.Point, width, thick float64, path ...[2]float64) *solid {
	aside := geom.Point{-direction[1], direction[0]}.Scale(width / 2)
	rings := make([][]render.Vec, len(path))
	for i, p := range path {
		// Across the path: the mean of the two pieces that meet here.
		before, after := path[max(i-1, 0)], path[min(i+1, len(path)-1)]
		a, b := geom.Point{p[0] - before[0], p[1] - before[1]}, geom.Point{after[0] - p[0], after[1] - p[1]}
		if i == 0 {
			a = b
		} else if i == len(path)-1 {
			b = a
		}
		along := a.Unit().Add(b.Unit()).Unit()
		half := thick / 2 / max(0.5, along.Dot(a.Unit()))
		at := func(side geom.Point, over float64) render.Vec {
			return up(from.Add(direction.Scale(p[0]-along[1]*over)).Add(side), p[1]+along[0]*over)
		}
		back := aside.Scale(-1)
		rings[i] = []render.Vec{at(aside, -half), at(aside, half), at(back, half), at(back, -half)}
	}
	return s.closed(rings...)
}

// line draws a line of ink or metal flat at a height.
func (s *solid) line(points []geom.Point, width, z float64) *solid {
	clean := points[:0:0]
	for _, p := range points {
		if len(clean) == 0 || clean[len(clean)-1].To(p) > 1e-6 {
			clean = append(clean, p)
		}
	}
	if len(clean) < 2 {
		return s
	}
	n, half := len(clean), width/2
	at := uint32(len(s.points))
	for i, p := range clean {
		in, out := clean[min(i+1, n-1)].Sub(p), geom.Point{}
		if i > 0 {
			out = p.Sub(clean[i-1])
		}
		switch i {
		case 0:
			out = in
			p = p.Sub(in.Unit().Scale(half * 0.7))
		case n - 1:
			in = out
			p = p.Add(out.Unit().Scale(half * 0.7))
		}
		along := in.Unit().Add(out.Unit())
		if along.Length() < 0.5 { // back the way it came
			along = in
		}
		along = along.Unit()
		side := geom.Point{-along[1], along[0]}.Scale(half / max(0.55, along.Dot(in.Unit())))
		s.points = append(s.points, up(p.Add(side), z), up(p.Sub(side), z))
	}
	for i := range uint32(n - 1) {
		a := at + 2*i
		s.triangles = append(s.triangles, a, a+1, a+3, a, a+3, a+2)
	}
	return s
}

// write puts a text on a surface, as large as asked or as fits. upright turns it to
// read from below to above.
func (s *solid) write(text string, middle geom.Point, height, room float64, upright bool, z float64) *solid {
	height *= min(1, room/ink.Width(text, height))
	for _, stroke := range ink.Text(text, geom.Point{}, height, height*0.13) {
		points := make([]geom.Point, len(stroke.Points))
		for i, p := range stroke.Points {
			if upright {
				p = p.Turn(90)
			}
			points[i] = p.Add(middle)
		}
		s.line(points, stroke.Width, z)
	}
	return s
}
