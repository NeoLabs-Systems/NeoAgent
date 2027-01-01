package studio

import (
	"math"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// Set is the bodies that stand in the studio, prepared once for any number of pictures.
type Set struct {
	solids []solid
	middle render.Vec
	// size is the length of the whole in the units of the bodies. In here it is 1,
	// so that it does not matter how large things are.
	size float64
	// still is the tree of the bodies where they were made.
	still func() *tree
}

// solid is a body ready to be traced.
type solid struct {
	render.Body
	look    look
	normals []vec // of every corner
	// ridges are the normals in the middle of sharp edges, by the corner across the
	// edge. Zero where the surface goes on smoothly.
	ridges []vec
}

// look is what a surface is like at one point.
type look struct {
	color                     vec
	metal, rough, clear, glow float32
	tilt                      vec
}

func newLook(l render.Look) look {
	dull := float32(1 - l.Finish.Gloss)
	return look{color: small(l.Color), metal: float32(l.Finish.Metal), rough: max(dull*dull, 0.002),
		clear: float32(l.Finish.Clear), glow: float32(l.Finish.Glow), tilt: small(l.Tilt)}
}

// NewSet prepares bodies.
func NewSet(bodies []render.Body) *Set {
	s := &Set{solids: make([]solid, len(bodies)), size: 1}
	if len(bodies) > 0 {
		lo, hi := render.Extent(bodies)
		s.middle, s.size = lo.Add(hi).Scale(0.5), max(hi.Sub(lo).Length(), 1e-9)
	}
	var all parallel.Group
	for i, b := range bodies {
		all.Go(func() {
			one := solid{Body: b, look: newLook(render.Look{Color: render.ParseColor(b.Color), Finish: b.Finish})}
			normals := b.Normals()
			one.normals = make([]vec, len(normals))
			for k, n := range normals {
				one.normals[k] = small(n)
			}
			one.ridges = ridges(b)
			s.solids[i] = one
		})
	}
	all.Wait()
	s.still = sync.OnceValue(func() *tree { return newTree(s.standing(nil)) })
	return s
}

// tree finds the bodies in their places.
func (s *Set) tree(places []render.Place) *tree {
	if places == nil {
		return s.still()
	}
	return newTree(s.standing(places))
}

// inside is a point in the units of the studio.
func (s *Set) inside(p render.Vec) vec { return small(p.Sub(s.middle).Scale(1 / s.size)) }

// ridges finds the sharp edges that stick out.
func ridges(b render.Body) []vec {
	type spot [3]float32
	type side struct{ from, to spot }
	spotOf := func(i int) spot {
		p := b.Corner(i)
		return spot{float32(p[0]), float32(p[1]), float32(p[2])}
	}
	count := len(b.Triangles) / 3
	faces, sides := make([]render.Vec, count), make(map[side]int, len(b.Triangles))
	for t := range count {
		p := b.Corner(3 * t)
		faces[t] = b.Corner(3*t + 1).Sub(p).Cross(b.Corner(3*t + 2).Sub(p)).Unit()
		for k := range 3 {
			sides[side{spotOf(3*t + (k+1)%3), spotOf(3*t + (k+2)%3)}] = 3*t + k
		}
	}
	out := make([]vec, len(b.Triangles))
	for t := range count {
		for k := range 3 {
			other, ok := sides[side{spotOf(3*t + (k+2)%3), spotOf(3*t + (k+1)%3)}]
			if !ok || faces[t].Dot(faces[other/3]) > math.Cos(render.Crease) {
				continue
			}
			if b.Corner(other).Sub(b.Corner(3*t+(k+1)%3)).Dot(faces[t]) < 0 { // not a corner inside
				out[3*t+k] = small(faces[t].Add(faces[other/3]).Unit())
			}
		}
	}
	return out
}

// standing are the triangles of the set with its bodies in their places; nil is where
// they were made.
func (s *Set) standing(places []render.Place) []triangle {
	count := 0
	for _, b := range s.solids {
		count += len(b.Triangles) / 3
	}
	out := make([]triangle, 0, count)
	for i, b := range s.solids {
		if places != nil {
			b.Body = b.Placed(places[i])
		}
		points := make([]vec, len(b.Points))
		for k, p := range b.Points {
			points[k] = s.inside(p)
		}
		for t := 0; t < len(b.Triangles); t += 3 {
			at := points[b.Triangles[t]]
			out = append(out, triangle{at: at, ab: points[b.Triangles[t+1]].sub(at), ac: points[b.Triangles[t+2]].sub(at), body: int32(i), number: int32(t / 3)})
		}
	}
	return out
}
