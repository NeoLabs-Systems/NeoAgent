package studio

import "math"

// surface is the place where a ray arrived.
type surface struct {
	look
	at     vec
	face   vec // across the triangle, on the side the ray came from
	normal vec // across the shape that the triangle is a part of
	body   int32
	inside bool // the ray came from within
}

// How much bare plastic, glass or paint mirrors when looked at straight.
const bare = 0.04

// mirrors is how much is mirrored at an angle, given how much is straight on
// (Schlick 1994).
func mirrors(straight vec, along float32) vec {
	k := 1 - min(1, max(0, along))
	k *= k * k * k * k
	return straight.scale(1 - k).add(gray(k))
}

// straight is how much the surface mirrors straight on.
func (s *surface) straight() vec { return gray(bare).mix(s.color, s.metal) }

// bends is how the surface sends light from a direction to the eye, times how much
// of it arrives: matte without the color of the surface, and shiny with it. likely is
// how likely sends would have picked this direction. The little mirrors of rough
// surfaces are those of GGX (Walter et al. 2007).
func (s *surface) bends(eye, light vec) (matte float32, shiny vec, likely float32) {
	toEye, toLight := s.normal.dot(eye), s.normal.dot(light)
	if toLight <= 0 || toEye <= 0 || light.dot(s.face) <= 0 {
		return 0, vec{}, 0
	}
	half := eye.add(light).unit()
	a2 := s.rough * s.rough
	across := s.normal.dot(half)
	d := across*across*(a2-1) + 1
	spread := a2 / (math.Pi * d * d)
	hidden := func(along float32) float32 { return sqrt(a2 + (1-a2)*along*along) }
	eyeSide, lightSide := hidden(toEye), hidden(toLight)
	fresnel := mirrors(s.straight(), eye.dot(half))
	shiny = fresnel.scale(spread * toLight / (2 * (toLight*eyeSide + toEye*lightSide)))
	under := 1 - mirrors(s.straight(), toEye).light()
	matte = (1 - s.metal) * under * toLight / math.Pi
	often := s.shines(toEye)
	likely = often*spread/(2*(toEye+eyeSide)) + (1-often)*toLight/math.Pi
	return matte, shiny, likely
}

// shines is how often sends tries the shiny part.
func (s *surface) shines(toEye float32) float32 {
	if s.metal > 0.99 {
		return 1
	}
	shiny := mirrors(s.straight(), toEye).light()
	matte := (1 - s.metal) * s.color.light() * (1 - shiny)
	return min(0.9, max(0.2, shiny/(shiny+matte+1e-6)))
}

// sends picks a direction that light to the eye is likely to come from.
func (s *surface) sends(eye vec, d *dice) vec {
	right, up := frame(s.normal)
	x, y := d.pair()
	if d.one() >= s.shines(s.normal.dot(eye)) {
		sin, cos := sincos(x)
		far := sqrt(y)
		return right.scale(cos*far).plus(up, sin*far).plus(s.normal, sqrt(max(0, 1-y)))
	}
	// One of the little mirrors that the eye sees (Dupuy and Benyoub 2023).
	e := vec{eye.dot(right) * s.rough, eye.dot(up) * s.rough, eye.dot(s.normal)}.unit()
	sin, cos := sincos(x)
	z := (1-y)*(1+e.z) - e.z
	far := sqrt(max(0, 1-z*z))
	h := vec{cos*far + e.x, sin*far + e.y, z + e.z}
	half := right.scale(h.x*s.rough).plus(up, h.y*s.rough).plus(s.normal, max(0, h.z)).unit()
	return half.scale(2 * eye.dot(half)).sub(eye)
}

func sincos(turn float32) (sin, cos float32) {
	s, c := math.Sincos(float64(turn) * 2 * math.Pi)
	return float32(s), float32(c)
}

// glass is how much dense material bends light.
const glass = 1.5

// through is where a ray goes on behind a clear surface, and how much is mirrored
// instead. Nothing gets through at a flat angle from within.
func (s *surface) through(toward vec) (onward vec, mirrored float32) {
	ratio := float32(1 / glass)
	if s.inside {
		ratio = glass
	}
	cos := -toward.dot(s.normal)
	rest := 1 - ratio*ratio*(1-cos*cos)
	if rest <= 0 || cos <= 0 {
		return toward, 1
	}
	out := sqrt(rest)
	a := (ratio*cos - out) / (ratio*cos + out)
	b := (cos - ratio*out) / (cos + ratio*out)
	return toward.scale(ratio).plus(s.normal, ratio*cos-out).unit(), (a*a + b*b) / 2
}
