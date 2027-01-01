package cad

import (
	"cmp"
	"encoding/binary"
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/photo"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/studio"
)

func newBody(p part, m kernel.Mesh) render.Body {
	b := render.Body{Name: p.Name, Color: p.Color, Triangles: m.Triangles, Points: make([]render.Vec, len(m.Positions)/3)}
	for i := range b.Points {
		for k := range 3 {
			b.Points[i][k] = float64(m.Positions[3*i+k])
		}
	}
	return b.Of(render.Materials[p.Material])
}

// plateGap is the space between two parts on the print bed.
const plateGap = 6

// plate lays every piece of the parts on the print bed the way it should be
// printed, in rows that together come out about square.
func plate(parts []part) []render.Body {
	var bodies []render.Body
	var area float64
	for _, p := range parts {
		b := newBody(p, p.single).Rotated(p.Print)
		lo, hi := b.Bounds()
		b = b.Moved(render.Vec{-lo[0], -lo[1], -lo[2]})
		for range max(1, p.Count) {
			bodies = append(bodies, b)
			area += (hi[0] - lo[0] + plateGap) * (hi[1] - lo[1] + plateGap)
		}
	}
	if len(bodies) == 1 {
		_, hi := bodies[0].Bounds()
		return []render.Body{bodies[0].Moved(render.Vec{-hi[0] / 2, -hi[1] / 2, 0})}
	}
	order := make([]int, len(bodies))
	for i := range order {
		order[i] = i
	}
	depth := func(i int) float64 { _, hi := bodies[i].Bounds(); return hi[1] }
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(depth(b), depth(a)) })
	row, x, y, deep := math.Sqrt(area)*1.2, 0.0, 0.0, 0.0
	for _, i := range order {
		_, hi := bodies[i].Bounds()
		if x > 0 && x+hi[0] > row {
			x, y, deep = 0, y+deep+plateGap, 0
		}
		bodies[i] = bodies[i].Moved(render.Vec{x, y, 0})
		x, deep = x+hi[0]+plateGap, max(deep, hi[1])
	}
	return bodies
}

// assembled returns the parts where the model puts them.
func assembled(parts []part) []render.Body {
	bodies := make([]render.Body, len(parts))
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

// placeOf is where a pose puts the points of a part.
func placeOf(pivot render.Vec, p pose) render.Place {
	w, turn := float64(p[6]), render.Vec{float64(p[3]), float64(p[4]), float64(p[5])}
	turned := func(v render.Vec) render.Vec {
		side := turn.Cross(v).Scale(2)
		return v.Add(side.Scale(w)).Add(turn.Cross(side))
	}
	out := render.Place{Axes: [3]render.Vec{turned(render.Vec{1, 0, 0}), turned(render.Vec{0, 1, 0}), turned(render.Vec{0, 0, 1})}}
	out.Shift = pivot.Add(render.Vec{float64(p[0]), float64(p[1]), float64(p[2])}).Sub(turned(pivot))
	return out
}

// thing is the model as it stands before a camera.
func (m model) thing() photo.Thing {
	out := photo.Thing{Bodies: assembled(m.parts), Groups: make([]string, len(m.parts)), From: studio.Angle{Around: 30, Above: 20}}
	for i, p := range m.parts {
		out.Groups[i] = p.Group
	}
	if m.motion != nil {
		out.Motion = &photo.Motion{Until: m.motion.Until, Seconds: m.motion.Seconds, Places: func(t float64) []render.Place {
			places := make([]render.Place, len(m.parts))
			for i, p := range m.parts {
				places[i] = render.Still
				if p.Poses != nil {
					places[i] = placeOf(p.Pivot, poseAt(p.Poses, t/m.motion.Until))
				}
			}
			return places
		}}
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
