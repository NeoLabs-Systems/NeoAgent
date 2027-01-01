package studio

import (
	"image"
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// Angle is where a camera stands: degrees around the set, 0 in front of it and 90 to
// the right, and above the ground.
type Angle struct{ Around, Above float64 }

// Lens is how a camera looks at things. Length is measured like on a camera for 35 mm
// film, Zoom 2 shows things twice as large, and Place is where in the picture their
// middle lies, from 0 to 1 to the right and down.
type Lens struct {
	Length, Zoom float64
	Place        [2]float64
}

// Camera looks at the set through a lens.
type Camera struct {
	around             float64
	eye, right, up, to render.Vec
	wide, high         float64 // half of what it sees at distance 1
	place              [2]float64
}

// filled is how much of the picture the set fills.
const filled = 0.74

// Framed puts a camera at every angle so that the points fit into a picture of this
// size. They all look at the same place from the same distance, so nothing jumps in a
// film.
func Framed(points []render.Vec, angles []Angle, lens Lens, size image.Point) []Camera {
	points = Outermost(points)
	cameras := turned(angles, lens, size)
	lo, hi := render.Body{Points: points}.Bounds()
	middle, away := lo.Add(hi).Scale(0.5), 0.0
	for range 6 {
		away = 1e-6
		for _, c := range cameras {
			for _, p := range points {
				p = p.Sub(middle)
				away = max(away, -p.Dot(c.to)+max(math.Abs(p.Dot(c.right))/c.wide, math.Abs(p.Dot(c.up))/c.high)/filled)
			}
		}
		var off render.Vec
		for _, c := range cameras {
			lo, hi := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
			for _, p := range points {
				p = p.Sub(middle)
				far := away + p.Dot(c.to)
				for k, v := range [2]float64{p.Dot(c.right) / far, p.Dot(c.up) / far} {
					lo[k], hi[k] = min(lo[k], v), max(hi[k], v)
				}
			}
			off = off.Add(c.right.Scale((lo[0] + hi[0]) / 2)).Add(c.up.Scale((lo[1] + hi[1]) / 2))
		}
		middle = middle.Add(off.Scale(away / float64(len(cameras))))
	}
	return placed(cameras, middle, away, lens.Zoom)
}

// Aimed puts a camera at every angle so that it looks right at a point, and a ball of
// this radius around it fits into a picture of this size.
func Aimed(at render.Vec, radius float64, angles []Angle, lens Lens, size image.Point) []Camera {
	cameras, away := turned(angles, lens, size), 1e-6
	for _, c := range cameras {
		away = max(away, radius*math.Hypot(1, 1/(min(c.wide, c.high)*filled)))
	}
	return placed(cameras, at, away, lens.Zoom)
}

// turned are cameras that look in the right direction, but do not stand anywhere yet.
func turned(angles []Angle, lens Lens, size image.Point) []Camera {
	cameras := make([]Camera, len(angles))
	longer := float64(max(size.X, size.Y))
	for i, a := range angles {
		sa, ca := math.Sincos(a.Around * math.Pi / 180)
		se, ce := math.Sincos(a.Above * math.Pi / 180)
		c := Camera{around: a.Around, place: lens.Place, right: render.Vec{ca, sa, 0}, to: render.Vec{-sa * ce, ca * ce, -se}}
		c.up = c.right.Cross(c.to)
		c.wide, c.high = 18/lens.Length*float64(size.X)/longer, 18/lens.Length*float64(size.Y)/longer
		cameras[i] = c
	}
	return cameras
}

// placed puts cameras so far away from what they look at, and zooms in.
func placed(cameras []Camera, middle render.Vec, away, zoom float64) []Camera {
	for i := range cameras {
		c := &cameras[i]
		c.eye = middle.Sub(c.to.Scale(away))
		c.wide, c.high = c.wide/zoom, c.high/zoom
	}
	return cameras
}

// Outermost leaves those points that lie farthest out in some direction, which are all
// that matters for a frame.
func Outermost(points []render.Vec) []render.Vec {
	const directions = 400
	if len(points) <= directions {
		return points
	}
	out := make([]render.Vec, 0, directions)
	for i := range directions {
		z := 1 - (2*float64(i)+1)/directions
		sin, cos := math.Sincos(float64(i) * math.Pi * (3 - math.Sqrt(5)))
		d := render.Vec{cos * math.Sqrt(1-z*z), sin * math.Sqrt(1-z*z), z}
		best, most := 0, math.Inf(-1)
		for k, p := range points {
			if at := p.Dot(d); at > most {
				best, most = k, at
			}
		}
		out = append(out, points[best])
	}
	return out
}

// view is the camera in the units of the studio.
type view struct {
	eye, right, up, to vec
	wide, high         float32
	middle             [2]float32
	size               image.Point
}

func (s *Set) view(c Camera, size image.Point) view {
	return view{eye: s.inside(c.eye), right: small(c.right), up: small(c.up), to: small(c.to), wide: float32(c.wide), high: float32(c.high), middle: [2]float32{float32(c.place[0]), float32(c.place[1])}, size: size}
}

// toward is the direction in which a place of the picture lies, in pixels.
func (v *view) toward(x, y float32) vec {
	u, w := 2*(x/float32(v.size.X)-v.middle[0])*v.wide, 2*(v.middle[1]-y/float32(v.size.Y))*v.high
	return v.to.plus(v.right, u).plus(v.up, w).unit()
}

// place is where in the picture a direction lies, from 0 to 1.
func (v *view) place(toward vec) (x, y float32) {
	ahead := max(0.05, toward.dot(v.to))
	return v.middle[0] + toward.dot(v.right)/ahead/v.wide/2, v.middle[1] - toward.dot(v.up)/ahead/v.high/2
}
