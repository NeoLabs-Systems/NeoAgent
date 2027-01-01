package render

import "math"

// Finish is how a surface takes the light, from 0 to 1: Metal mirrors in its own
// color, Gloss is how sharp what it mirrors is, and Clear lets light through like
// glass. Glow is how much it shines by itself, 1 like a lamp.
type Finish struct{ Metal, Gloss, Clear, Glow float64 }

// Look is what a painted surface is at one point.
type Look struct {
	Color  Vec // in light, as ParseColor returns it
	Finish Finish
	// Tilt leans the surface over, for relief that is too flat to be a shape.
	Tilt Vec
	// Gone says that there is a hole.
	Gone bool
}

// Paint says what a body looks like at a point of its surface.
type Paint func(p Vec) Look

// Material is what something is made of: how it takes the light, and the pattern in it.
type Material struct {
	Finish
	// pattern paints a body of this color, if the material is not the same everywhere.
	pattern func(b Body) Paint
}

// Materials are the ones that models name.
var Materials = map[string]Material{
	"plastic": {Finish: Finish{Gloss: 0.42}},
	"rubber":  {Finish: Finish{Gloss: 0.2}},
	"ceramic": {Finish: Finish{Gloss: 0.9}},
	"paper":   {Finish: Finish{}},
	"wood":    {Finish: Finish{Gloss: 0.38}, pattern: grain},
	"metal":   {Finish: Finish{Metal: 1, Gloss: 0.62}},
	"glass":   {Finish: Finish{Gloss: 1, Clear: 1}},
	"glow":    {Finish: Finish{Gloss: 0.3, Glow: 1}},
}

// Of makes the body of a material.
func (b Body) Of(m Material) Body {
	b.Finish = m.Finish
	if m.pattern != nil {
		b.Paint = m.pattern(b)
	}
	return b
}

// grain is wood that grew along the longest side of the body: rings around a heart
// that lies outside of it, a little uneven, with fine pores.
func grain(b Body) Paint {
	lo, hi := b.Bounds()
	size, along := hi.Sub(lo), 0
	for k := range 3 {
		if size[k] > size[along] {
			along = k
		}
	}
	across, other := (along+1)%3, (along+2)%3
	color, finish := ParseColor(b.Color), b.Finish
	ring := max(size[across], size[other], 20) / 14
	middle := lo.Add(hi).Scale(0.5)
	return func(p Vec) Look {
		q := p.Sub(middle)
		x, y, z := q[across]/ring, q[other]/ring, q[along]/ring
		bent := 1.6 * (cloud(x/9, y/9, z/40) - 0.5)
		far := math.Hypot(x+9+bent, y*0.8-23+2*bent) + 0.5*cloud(x/2, y/2, z/14)
		year := far - math.Floor(far) // light in spring, dark and hard at the end
		late := math.Pow(year, 3) * (1 - smooth(0.93, 1, year))
		pores := smooth(0.62, 0.8, cloud(x*7, y*7, z*0.45)) * (0.35 + 0.65*year)
		tone := 1.1 - 0.34*late - 0.2*pores + 0.14*(cloud(x/5, y/5, z/25)-0.5)
		return Look{Color: Vec{color[0] * tone, color[1] * math.Pow(tone, 1.25), color[2] * math.Pow(tone, 1.5)}, Finish: finish}
	}
}

func smooth(from, to, v float64) float64 {
	v = min(1, max(0, (v-from)/(to-from)))
	return v * v * (3 - 2*v)
}

// cloud is a soft random number from 0 to 1 for every place.
func cloud(x, y, z float64) float64 {
	fx, fy, fz := math.Floor(x), math.Floor(y), math.Floor(z)
	i, j, k := uint32(int32(fx)), uint32(int32(fy)), uint32(int32(fz))
	x, y, z = smooth(0, 1, x-fx), smooth(0, 1, y-fy), smooth(0, 1, z-fz)
	corner := func(a, b, c uint32) float64 {
		h := (i+a)*0x8da6b343 ^ (j+b)*0xd8163841 ^ (k+c)*0xcb1ab31f
		h ^= h >> 13
		h *= 0x5bd1e995
		return float64(h^h>>15) / (1 << 32)
	}
	mix := func(a, b, t float64) float64 { return a + (b-a)*t }
	return mix(
		mix(mix(corner(0, 0, 0), corner(1, 0, 0), x), mix(corner(0, 1, 0), corner(1, 1, 0), x), y),
		mix(mix(corner(0, 0, 1), corner(1, 0, 1), x), mix(corner(0, 1, 1), corner(1, 1, 1), x), y), z)
}
