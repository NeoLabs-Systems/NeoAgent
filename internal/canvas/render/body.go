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

// crease is the angle from which an edge looks like an edge.
const crease = 35 * math.Pi / 180

// Normals gives every corner of every triangle a normal that makes curved
// surfaces look curved and keeps edges sharp. Large faces count for more: a flat one
// stays flat up to the small ones that round its edge.
func (b Body) Normals() []Vec {
	count := len(b.Triangles) / 3
	faces, weights := make([]Vec, count), make([][3]float64, count)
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
		faces[t] = across.Unit()
		weights[t] = Vec{q.Sub(p).AngleTo(r.Sub(p)), r.Sub(q).AngleTo(p.Sub(q)), p.Sub(r).AngleTo(q.Sub(r))}.Scale(across.Length())
		for k := range 3 {
			id := ids[b.Triangles[3*t+k]]
			around[id] = append(around[id], 3*t+k)
		}
	}
	out, limit := make([]Vec, len(b.Triangles)), math.Cos(crease)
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
