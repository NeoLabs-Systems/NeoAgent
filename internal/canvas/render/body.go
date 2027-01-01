package render

import (
	"math"
	"slices"
)

// Vec is a point or a direction in space.
type Vec [3]float64

func (a Vec) Add(b Vec) Vec         { return Vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a Vec) Sub(b Vec) Vec         { return Vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a Vec) Scale(k float64) Vec   { return Vec{a[0] * k, a[1] * k, a[2] * k} }
func (a Vec) Dot(b Vec) float64     { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (a Vec) Length() float64       { return math.Sqrt(a.Dot(a)) }
func (a Vec) AngleTo(b Vec) float64 { return math.Atan2(a.Cross(b).Length(), a.Dot(b)) }
func (a Vec) Cross(b Vec) Vec {
	return Vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func (a Vec) Unit() Vec {
	if l := a.Length(); l > 0 {
		return a.Scale(1 / l)
	}
	return a
}

// Body is a closed surface somewhere in space. Triangles are counter-clockwise
// seen from outside.
type Body struct {
	Name, Color string
	Points      []Vec
	Triangles   []uint32
	// Finish and Paint are what a photo shows besides the color.
	Finish Finish
	Paint  Paint
}

// Corner is a corner of a triangle, counted over all triangles.
func (b Body) Corner(i int) Vec { return b.Points[b.Triangles[i]] }

// Bounds are the lowest and the highest x, y and z.
func (b Body) Bounds() (lo, hi Vec) {
	lo, hi = Vec{math.Inf(1), math.Inf(1), math.Inf(1)}, Vec{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, p := range b.Points {
		for k := range 3 {
			lo[k], hi[k] = min(lo[k], p[k]), max(hi[k], p[k])
		}
	}
	return lo, hi
}

// Moved shifts the body.
func (b Body) Moved(by Vec) Body {
	points := make([]Vec, len(b.Points))
	for i, p := range b.Points {
		points[i] = p.Add(by)
	}
	b.Points = points
	return b
}

// Place is where something rigid stands compared to where it was made: what became of
// the x, y and z directions, and how far the origin moved.
type Place struct {
	Axes  [3]Vec
	Shift Vec
}

// Still is the place of what stays where it is.
var Still = Place{Axes: [3]Vec{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}}

// Turn is where a direction points now.
func (p Place) Turn(v Vec) Vec {
	return p.Axes[0].Scale(v[0]).Add(p.Axes[1].Scale(v[1])).Add(p.Axes[2].Scale(v[2]))
}

// Of is where a point is now.
func (p Place) Of(v Vec) Vec { return p.Turn(v).Add(p.Shift) }

// Placed puts the body somewhere else.
func (b Body) Placed(at Place) Body {
	points := make([]Vec, len(b.Points))
	for i, p := range b.Points {
		points[i] = at.Of(p)
	}
	b.Points = points
	return b
}

// Rotated turns the body around x, then y, then z, like rotate in the scripts.
func (b Body) Rotated(degrees [3]float64) Body {
	points := slices.Clone(b.Points)
	for axis, angle := range degrees {
		if angle == 0 {
			continue
		}
		sin, cos := math.Sincos(angle * math.Pi / 180)
		u, v := (axis+1)%3, (axis+2)%3
		for i := range points {
			p := &points[i]
			p[u], p[v] = p[u]*cos-p[v]*sin, p[u]*sin+p[v]*cos
		}
	}
	b.Points = points
	return b
}

// Crease is the angle from which an edge looks like an edge.
const Crease = 35 * math.Pi / 180

// Normals gives every corner of every triangle a normal that makes curved
// surfaces look curved and keeps edges sharp. Flat faces stay flat: each counts as
// much as it is large.
func (b Body) Normals() []Vec {
	count := len(b.Triangles) / 3
	faces, weights, areas := make([]Vec, count), make([][3]float64, count), make([]float64, count)
	ids, at := make([]int, len(b.Points)), make(map[[3]float32]int, len(b.Points))
	for i, p := range b.Points {
		key := [3]float32{float32(p[0]), float32(p[1]), float32(p[2])}
		id, ok := at[key]
		if !ok {
			id = len(at)
			at[key] = id
		}
		ids[i] = id
	}
	around := make([][]int, len(at))
	for t := range count {
		p, q, r := b.Corner(3*t), b.Corner(3*t+1), b.Corner(3*t+2)
		across := q.Sub(p).Cross(r.Sub(p))
		faces[t], areas[t] = across.Unit(), across.Length()/2
		weights[t] = [3]float64{q.Sub(p).AngleTo(r.Sub(p)), r.Sub(q).AngleTo(p.Sub(q)), p.Sub(r).AngleTo(q.Sub(r))}
		for k := range 3 {
			id := ids[b.Triangles[3*t+k]]
			around[id] = append(around[id], 3*t+k)
		}
	}
	for t, area := range flatAreas(faces, areas, around) {
		for k := range weights[t] {
			weights[t][k] *= area
		}
	}
	out, limit := make([]Vec, len(b.Triangles)), math.Cos(Crease)
	for i := range out {
		face := faces[i/3]
		var sum Vec
		for _, other := range around[ids[b.Triangles[i]]] {
			if faces[other/3].Dot(face) >= limit {
				sum = sum.Add(faces[other/3].Scale(weights[other/3][other%3]))
			}
		}
		if out[i] = sum.Unit(); out[i] == (Vec{}) {
			out[i] = face
		}
	}
	return out
}

// flatAreas is for every triangle the area of the flat face it is a part of. around are
// the corners that meet in each point.
func flatAreas(faces []Vec, areas []float64, around [][]int) []float64 {
	const flat = 1 - 1e-6
	part := make([]int, len(faces)) // leads to one triangle that stands for the face
	for t := range part {
		part[t] = t
	}
	first := func(t int) int {
		for part[t] != t {
			part[t] = part[part[t]]
			t = part[t]
		}
		return t
	}
	var seen []int // one of each direction
	for _, corners := range around {
		seen = seen[:0]
		for _, c := range corners {
			at := slices.IndexFunc(seen, func(t int) bool { return faces[t].Dot(faces[c/3]) > flat })
			if at < 0 {
				seen = append(seen, c/3)
				continue
			}
			part[first(c/3)] = first(seen[at])
		}
	}
	sums, out := make([]float64, len(faces)), make([]float64, len(faces))
	for t, area := range areas {
		sums[first(t)] += area
	}
	for t := range out {
		out[t] = sums[first(t)]
	}
	return out
}
