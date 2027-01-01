package studio

import (
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// vec is a point, a direction or a color. Tracing takes many millions of them, so
// they are small, and no arrays, which Go keeps in memory instead of in registers.
type vec struct{ x, y, z float32 }

func small(v render.Vec) vec { return vec{float32(v[0]), float32(v[1]), float32(v[2])} }

func gray(v float32) vec { return vec{v, v, v} }

func (a vec) add(b vec) vec             { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) sub(b vec) vec             { return vec{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec) mul(b vec) vec             { return vec{a.x * b.x, a.y * b.y, a.z * b.z} }
func (a vec) scale(k float32) vec       { return vec{a.x * k, a.y * k, a.z * k} }
func (a vec) dot(b vec) float32         { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) plus(b vec, k float32) vec { return vec{a.x + b.x*k, a.y + b.y*k, a.z + b.z*k} }
func (a vec) mix(b vec, k float32) vec {
	return vec{a.x + (b.x-a.x)*k, a.y + (b.y-a.y)*k, a.z + (b.z-a.z)*k}
}

func (a vec) cross(b vec) vec {
	return vec{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x}
}

func (a vec) unit() vec {
	if l := a.dot(a); l > 0 {
		return a.scale(1 / sqrt(l))
	}
	return a
}

// light is how bright a color looks.
func (a vec) light() float32 { return 0.2126*a.x + 0.7152*a.y + 0.0722*a.z }

func (a vec) most() float32 { return max(a.x, a.y, a.z) }

func sqrt(v float32) float32 { return float32(math.Sqrt(float64(v))) }

// frame makes two directions that stand upright on a third and on each other.
func frame(n vec) (s, t vec) { // Duff et al. 2017
	sign := float32(1)
	if n.z < 0 {
		sign = -1
	}
	a := -1 / (sign + n.z)
	b := n.x * n.y * a
	return vec{1 + sign*n.x*n.x*a, sign * b, -sign * n.x}, vec{b, sign + n.y*n.y*a, -n.y}
}
