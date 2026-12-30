package cad

import (
	"cmp"
	"encoding/binary"
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/cad/kernel"
)

type vec [3]float64

func (a vec) add(b vec) vec         { return vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a vec) sub(b vec) vec         { return vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a vec) scale(k float64) vec   { return vec{a[0] * k, a[1] * k, a[2] * k} }
func (a vec) dot(b vec) float64     { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (a vec) length() float64       { return math.Sqrt(a.dot(a)) }
func (a vec) angleTo(b vec) float64 { return math.Atan2(a.cross(b).length(), a.dot(b)) }
func (a vec) cross(b vec) vec {
	return vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func (a vec) unit() vec {
	if l := a.length(); l > 0 {
		return a.scale(1 / l)
	}
	return a
}

// body is a part's mesh somewhere in space.
type body struct {
	name, color string
	points      []vec
	triangles   []uint32
}

func newBody(p part, m kernel.Mesh) body {
	b := body{name: p.Name, color: p.Color, triangles: m.Triangles, points: make([]vec, len(m.Positions)/3)}
	for i := range b.points {
		for k := range 3 {
			b.points[i][k] = float64(m.Positions[3*i+k])
		}
	}
	return b
}

func (b body) corner(i int) vec { return b.points[b.triangles[i]] }

func (b body) bounds() (lo, hi vec) {
	lo, hi = vec{math.Inf(1), math.Inf(1), math.Inf(1)}, vec{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, p := range b.points {
		for k := range 3 {
			lo[k], hi[k] = min(lo[k], p[k]), max(hi[k], p[k])
		}
	}
	return lo, hi
}

func (b body) moved(by vec) body {
	points := make([]vec, len(b.points))
	for i, p := range b.points {
		points[i] = p.add(by)
	}
	b.points = points
	return b
}

// rotated turns the body around x, then y, then z, like rotate in the scripts.
func (b body) rotated(degrees [3]float64) body {
	points := slices.Clone(b.points)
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
	b.points = points
	return b
}

// plateGap is the space between two parts on the print bed.
const plateGap = 6

// plate lays every piece of the parts on the print bed the way it should be
// printed, in rows that together come out about square.
func plate(parts []part) []body {
	var bodies []body
	var area float64
	for _, p := range parts {
		b := newBody(p, p.single).rotated(p.Print)
		lo, hi := b.bounds()
		b = b.moved(vec{-lo[0], -lo[1], -lo[2]})
		for range max(1, p.Count) {
			bodies = append(bodies, b)
			area += (hi[0] - lo[0] + plateGap) * (hi[1] - lo[1] + plateGap)
		}
	}
	if len(bodies) == 1 {
		_, hi := bodies[0].bounds()
		return []body{bodies[0].moved(vec{-hi[0] / 2, -hi[1] / 2, 0})}
	}
	order := make([]int, len(bodies))
	for i := range order {
		order[i] = i
	}
	depth := func(i int) float64 { _, hi := bodies[i].bounds(); return hi[1] }
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(depth(b), depth(a)) })
	row, x, y, deep := math.Sqrt(area)*1.2, 0.0, 0.0, 0.0
	for _, i := range order {
		_, hi := bodies[i].bounds()
		if x > 0 && x+hi[0] > row {
			x, y, deep = 0, y+deep+plateGap, 0
		}
		bodies[i] = bodies[i].moved(vec{x, y, 0})
		x, deep = x+hi[0]+plateGap, max(deep, hi[1])
	}
	return bodies
}

// assembled returns the parts where the model puts them.
func assembled(parts []part) []body {
	bodies := make([]body, len(parts))
	for i, p := range parts {
		bodies[i] = newBody(p, p.mesh)
	}
	return bodies
}

// pose is where a part is while it moves, compared to where the model puts it:
// how far its pivot is shifted, and a turn around it as a quaternion.
type pose [7]float32

// poseAt is the pose at a share of the cycle, between two frames.
func poseAt(poses []pose, share float64) pose {
	at := share * float64(len(poses)-1)
	i := min(int(at), len(poses)-2)
	from, to, part := poses[i], poses[i+1], at-float64(i)
	alike := 0.0
	for k := 3; k < 7; k++ {
		alike += float64(from[k]) * float64(to[k])
	}
	first, second := 1-part, part
	if angle := math.Acos(min(1, alike)); angle > 1e-4 {
		first, second = math.Sin(first*angle)/math.Sin(angle), math.Sin(second*angle)/math.Sin(angle)
	}
	var out pose
	for k := range 3 {
		out[k] = from[k] + (to[k]-from[k])*float32(part)
	}
	for k := 3; k < 7; k++ {
		out[k] = from[k]*float32(first) + to[k]*float32(second)
	}
	return out
}

func (b body) posed(pivot vec, p pose) body {
	shift, w, turn := vec{float64(p[0]), float64(p[1]), float64(p[2])}, float64(p[6]), vec{float64(p[3]), float64(p[4]), float64(p[5])}
	points := make([]vec, len(b.points))
	for i, v := range b.points {
		side := turn.cross(v.sub(pivot)).scale(2)
		points[i] = v.add(side.scale(w)).add(turn.cross(side)).add(shift)
	}
	b.points = points
	return b
}

// crease is the angle from which an edge looks like an edge.
const crease = 35 * math.Pi / 180

// normals gives every corner of every triangle a normal that makes curved
// surfaces look curved and keeps edges sharp.
func (b body) normals() []vec {
	count := len(b.triangles) / 3
	faces, angles := make([]vec, count), make([][3]float64, count)
	ids, at := make([]int, len(b.points)), make(map[[3]float32]int, len(b.points))
	for i, p := range b.points {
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
		p, q, r := b.corner(3*t), b.corner(3*t+1), b.corner(3*t+2)
		faces[t] = q.sub(p).cross(r.sub(p)).unit()
		angles[t] = [3]float64{q.sub(p).angleTo(r.sub(p)), r.sub(q).angleTo(p.sub(q)), p.sub(r).angleTo(q.sub(r))}
		for k := range 3 {
			id := ids[b.triangles[3*t+k]]
			around[id] = append(around[id], 3*t+k)
		}
	}
	out, limit := make([]vec, len(b.triangles)), math.Cos(crease)
	for i := range out {
		face := faces[i/3]
		var sum vec
		for _, other := range around[ids[b.triangles[i]]] {
			if faces[other/3].dot(face) >= limit {
				sum = sum.add(faces[other/3].scale(angles[other/3][other%3]))
			}
		}
		if out[i] = sum.unit(); out[i] == (vec{}) {
			out[i] = face
		}
	}
	return out
}

// meshAsset is a mesh the way the viewer reads it: the counts of points and of
// triangles, then x, y and z as float32 and the corners as uint32.
func meshAsset(m kernel.Mesh) []byte {
	out := make([]byte, 0, 8+4*(len(m.Positions)+len(m.Triangles)))
	out = binary.LittleEndian.AppendUint32(out, uint32(len(m.Positions)/3))
	out = binary.LittleEndian.AppendUint32(out, uint32(len(m.Triangles)/3))
	for _, v := range m.Positions {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(v))
	}
	for _, i := range m.Triangles {
		out = binary.LittleEndian.AppendUint32(out, i)
	}
	return out
}

// pathAsset is the poses of a part the way the viewer reads them.
func pathAsset(poses []pose) []byte {
	out := make([]byte, 0, 28*len(poses))
	for _, p := range poses {
		for _, v := range p {
			out = binary.LittleEndian.AppendUint32(out, math.Float32bits(v))
		}
	}
	return out
}
