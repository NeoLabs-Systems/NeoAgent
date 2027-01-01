package studio

import (
	"math"
	"sort"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

const (
	// skip is how far from a surface a ray starts, so as not to meet it again.
	skip = 5e-5
	// worn is how far from an edge it looks rounded, as every real edge is.
	worn = 0.0035
	// brightest keeps the rare very bright path from leaving a white dot.
	brightest = 12
	// clearMore is through how many more surfaces a ray goes that only passes clear ones.
	clearMore = 6
	// The floor is a table that fades out from table to tableEnd, counted from the middle
	// of the set. Only the eye sees it go on for ever. So what stands upright mirrors the
	// lamps beside the table and not just white floor.
	table, tableEnd = 0.6, 1.5
)

// stage is a set with its light, ready for rays.
type stage struct {
	*tree
	solids []solid
	set    *Set
	places []render.Place
	lamps  lamps
	// ground is the height of the floor and its color; without a floor, grounded is
	// false.
	floor    float32
	ground   vec
	grounded bool
	polish   float32
	// glowing are the triangles that give light, with the sum of their areas so far.
	glowing []int32
	areas   []float32
	gives   float32 // how bright they are for what they shine on
	bounces int
	// behind is what stands behind everything in a direction.
	behind func(toward vec) vec
}

// ray is a line of sight.
type ray struct {
	from, toward vec
	// likely is how likely the surface it comes from picked its direction, so that
	// light is not counted twice that was also asked for. 0 is from the eye or a
	// mirror, where nobody asks, and below 0 all of it has been counted.
	likely float32
	// clear says that the eye looks along it through glass.
	clear bool
	depth int
}

const (
	// What glows looks this bright itself. More would only make it pale.
	glowing = 2.5
	// What it gives is more, as with any real lamp: up to this much, and less if it is
	// large, so that a screen does not outshine a bulb.
	lampLight, lampSize = 200, 3.5
)

// glow notes which triangles give light.
func (s *stage) glow() {
	var sum float32
	for i := range s.triangles {
		t := &s.triangles[i]
		if s.solids[t.body].look.glow > 0 {
			sum += sqrt(square(t.ab.cross(t.ac))) / 2
			s.glowing, s.areas = append(s.glowing, int32(i)), append(s.areas, sum)
		}
	}
	s.gives = min(lampLight, lampSize/max(sum, 1e-9))
}

func square(v vec) float32 { return v.dot(v) }

// lookAt is what the surface is like at a hit.
func (s *stage) lookAt(h hit) look {
	t := &s.triangles[h.triangle]
	b := &s.solids[t.body]
	if b.Paint == nil {
		return b.look
	}
	w, u, v := float64(1-h.u-h.v), float64(h.u), float64(h.v)
	at := b.Corner(int(3 * t.number)).Scale(w).Add(b.Corner(int(3*t.number + 1)).Scale(u)).Add(b.Corner(int(3*t.number + 2)).Scale(v))
	painted := b.Paint(at)
	if painted.Gone {
		return look{clear: -1}
	}
	return newLook(painted)
}

// meet finds what a ray arrives at, and how far away.
func (s *stage) meet(r ray) (surface, float32, bool) {
	from, gone := r.from, float32(0)
	for {
		h := s.nearest(from, r.toward, math.MaxFloat32)
		if s.grounded && r.toward.z < 0 {
			if far := (s.floor - from.z) / r.toward.z; far > 0 && far < h.far {
				return surface{look: look{color: s.ground, rough: 1}, at: from.plus(r.toward, far).plus(vec{z: 1}, skip),
					face: vec{z: 1}, normal: vec{z: 1}, body: -1}, gone + far, true
			}
		}
		if h.triangle < 0 {
			return surface{}, 0, false
		}
		what := s.lookAt(h)
		if what.clear < 0 { // a hole
			from, gone = from.plus(r.toward, h.far+skip), gone+h.far+skip
			continue
		}
		return s.surfaceAt(h, what, from, r.toward), gone + h.far, true
	}
}

func (s *stage) surfaceAt(h hit, what look, from, toward vec) surface {
	t := &s.triangles[h.triangle]
	b := &s.solids[t.body]
	corner := 3 * t.number
	w := 1 - h.u - h.v
	na, nb, nc := b.normals[corner], b.normals[corner+1], b.normals[corner+2]
	n := na.scale(w).plus(nb, h.u).plus(nc, h.v)
	cross := t.ab.cross(t.ac)
	twice := sqrt(square(cross))
	for k, part := range [3]float32{w, h.u, h.v} {
		ridge := b.ridges[corner+int32(k)]
		if ridge == (vec{}) {
			continue
		}
		side := t.ac.sub(t.ab)
		switch k {
		case 1:
			side = t.ac
		case 2:
			side = t.ab
		}
		if high := twice / sqrt(square(side)); part*high < min(worn, high/4) {
			n = n.unit().mix(ridge, 1-part*high/min(worn, high/4))
		}
	}
	n = n.add(what.tilt)
	p := surface{look: what, at: from.plus(toward, h.far), face: cross.scale(1 / twice), body: t.body}
	turn := func(v vec) vec { return v }
	if s.places != nil {
		axes := s.places[t.body].Axes
		x, y, z := small(axes[0]), small(axes[1]), small(axes[2])
		turn = func(v vec) vec { return x.scale(v.x).plus(y, v.y).plus(z, v.z) }
	}
	p.normal = turn(n).unit()
	side := float32(1)
	if p.face.dot(toward) > 0 {
		p.inside, side = true, -1
		p.face, p.normal = p.face.scale(-1), p.normal.scale(-1)
	}
	if away := -p.normal.dot(toward); away < 0.01 { // leaning away from the eye
		p.normal = p.normal.plus(toward, away-0.01).unit()
	}
	if what.clear == 0 {
		// Round shapes are made of flat pieces. The light should not notice, so the
		// place moves out to where the round one would be (Hanika 2021).
		out := func(part float32, at, normal vec) vec {
			normal = turn(normal).scale(side)
			return normal.scale(-min(0, p.at.sub(at).dot(normal)) * part)
		}
		p.at = p.at.add(out(w, t.at, na).add(out(h.u, t.at.add(t.ab), nb)).add(out(h.v, t.at.add(t.ac), nc)))
	}
	p.at = p.at.plus(p.face, skip)
	return p
}

// free is how much light gets from a place to another one this far away.
func (s *stage) free(from, toward vec, far float32) vec {
	rest := gray(1)
	if s.grounded && toward.z < 0 && far == math.MaxFloat32 { // a lamp beside the table
		at := from.plus(toward, (s.floor-from.z)/toward.z)
		if rest = gray(beside(at)); rest.x == 0 {
			return rest
		}
	}
	s.visit(from, toward, far, func(h hit) float32 {
		what := &s.solids[s.triangles[h.triangle].body].look
		if what.clear == 0 && s.solids[s.triangles[h.triangle].body].Paint == nil {
			rest = vec{}
			return 0
		}
		painted := s.lookAt(h)
		switch {
		case painted.clear < 0:
		case painted.clear == 0:
			rest = vec{}
			return 0
		default:
			rest = rest.mul(tint(painted.color).scale(0.92 * painted.clear))
		}
		return far
	})
	return rest
}

// beside is how far a place of the floor is off the table, from 0 to 1.
func beside(at vec) float32 {
	return min(1, max(0, (sqrt(at.x*at.x+at.y*at.y)-table)/(tableEnd-table)))
}

// tint is what one surface of clear material leaves of the light: it has two.
func tint(color vec) vec { return vec{sqrt(color.x), sqrt(color.y), sqrt(color.z)} }

// see is the light that comes back along a ray.
func (s *stage) see(r ray, d *dice) vec {
	p, far, ok := s.meet(r)
	if !ok || p.body < 0 && d.one() < beside(p.at) {
		return s.sky(r)
	}
	var out vec
	if p.glow > 0 && !p.inside {
		out = s.shining(&p, r, far)
	}
	if p.clear > 0 && (p.clear >= 1 || d.one() < p.clear) {
		return out.add(s.pass(&p, r, d))
	}
	if r.depth >= s.bounces {
		return out.add(p.color.scale(0.3))
	}
	matte, shiny := s.shade(&p, r.toward.scale(-1), d, r.depth)
	return out.add(matte.mul(p.color)).add(shiny)
}

// sky is what a ray finds that meets nothing.
func (s *stage) sky(r ray) vec {
	var out vec
	if r.clear {
		out = s.behind(r.toward)
	} else {
		out = s.lamps.dome(r.toward)
	}
	if r.likely >= 0 {
		out = out.add(s.lamps.seen(r.toward, r.likely))
	}
	return out
}

// shining is the light that a glowing surface sends along the ray.
func (s *stage) shining(p *surface, r ray, far float32) vec {
	switch {
	case r.likely < 0:
		return vec{}
	case r.likely == 0:
		return p.color.scale(p.glow * glowing)
	}
	other := far * far / (max(1e-4, -p.face.dot(r.toward)) * s.areas[len(s.areas)-1])
	return p.color.scale(p.glow * s.gives * r.likely / (r.likely + other))
}

// askGlow picks a place that glows. light is what comes from there, and likely how
// likely that direction was.
func (s *stage) askGlow(from vec, d *dice) (toward vec, far float32, light vec, likely float32) {
	all := s.areas[len(s.areas)-1]
	wanted := d.one() * all
	t := &s.triangles[s.glowing[min(len(s.glowing)-1, sort.Search(len(s.areas), func(i int) bool { return s.areas[i] > wanted }))]]
	x, y := d.pair()
	if x+y > 1 {
		x, y = 1-x, 1-y
	}
	line := t.at.plus(t.ab, x).plus(t.ac, y).sub(from)
	far = sqrt(square(line))
	toward = line.scale(1 / max(far, 1e-9))
	facing := -t.ab.cross(t.ac).unit().dot(toward)
	if facing <= 1e-4 {
		return toward, far, vec{}, 1
	}
	what := &s.solids[t.body].look
	return toward, far, what.color.scale(what.glow * s.gives), far * far / (facing * all)
}

// shade is the light that a surface sends to the eye: matte as white paper would, and
// shiny.
func (s *stage) shade(p *surface, eye vec, d *dice, depth int) (matte, shiny vec) {
	take := func(toward, light vec, likely, far float32) {
		m, g, own := p.bends(eye, toward)
		if own <= 0 || light.most() <= 0 {
			return
		}
		if light = light.mul(s.free(p.at, toward, far)); light.most() > 0 {
			light = light.scale(1 / (likely + own))
			matte, shiny = matte.plus(light, m), shiny.add(light.mul(g))
		}
	}
	toward, light, likely := s.lamps.ask(d)
	take(toward, light, likely, math.MaxFloat32)
	if len(s.glowing) > 0 {
		toward, far, light, likely := s.askGlow(p.at, d)
		take(toward, light, likely, far*(1-1e-3))
	}
	onward := p.sends(eye, d)
	if m, g, own := p.bends(eye, onward); own > 0 {
		light := s.see(ray{from: p.at, toward: onward, likely: own, depth: depth + 1}, d)
		if most := light.most(); most > brightest && depth > 0 {
			light = light.scale(brightest / most)
		}
		light = light.scale(1 / own)
		matte, shiny = matte.plus(light, m), shiny.add(light.mul(g))
	}
	return matte, shiny
}

// pass is the light that comes through a clear surface, and what it mirrors.
func (s *stage) pass(p *surface, r ray, d *dice) vec {
	if r.depth >= s.bounces+clearMore {
		return p.color.scale(0.3)
	}
	onward, mirrored := p.through(r.toward)
	likely := float32(0)
	if r.likely != 0 {
		likely = -1
	}
	back := func() vec {
		toward := r.toward.plus(p.normal, -2*r.toward.dot(p.normal))
		return s.see(ray{from: p.at, toward: toward, likely: likely, depth: r.depth + 1}, d)
	}
	on := func() vec {
		next := ray{from: p.at.plus(p.face, -2*skip), toward: onward, likely: likely, clear: r.clear, depth: r.depth + 1}
		return s.see(next, d).mul(tint(p.color))
	}
	if r.depth == 0 && mirrored < 1 { // both, as it is right before the eye
		return back().scale(mirrored).add(on().scale(1 - mirrored))
	}
	if d.one() < mirrored {
		return back()
	}
	return on()
}

// shaded is how much light a place on the floor gets, and how much it would get if
// nothing stood there.
func (s *stage) shaded(at vec, d *dice) (given, full vec) {
	up := vec{z: 1}
	toward, light, likely := s.lamps.ask(d)
	if toward.z > 0 {
		full = light.scale(toward.z / (likely * math.Pi))
		given = full.mul(s.free(at, toward, math.MaxFloat32))
	}
	if len(s.glowing) > 0 {
		toward, far, light, likely := s.askGlow(at, d)
		if toward.z > 0 && light.most() > 0 {
			given = given.add(light.mul(s.free(at, toward, far*(1-1e-3))).scale(toward.z / (likely * math.Pi)))
		}
	}
	x, y := d.pair()
	sin, cos := sincos(x)
	out := vec{cos * sqrt(y), sin * sqrt(y), 0}.plus(up, sqrt(max(1e-6, 1-y)))
	full = full.add(s.lamps.dome(out))
	given = given.add(s.see(ray{from: at, toward: out, likely: -1, depth: 1}, d))
	return given, full
}

// mirrored is what of the set the floor mirrors at a place, and how much of the floor
// one sees no longer because of that.
func (s *stage) mirrored(at, toward vec, d *dice) (light vec, hides float32) {
	toward.z = -toward.z
	u, v := d.pair()
	sin, cos := sincos(u)
	spread := 0.05 * sqrt(v) // not quite a mirror
	toward = toward.plus(vec{cos, sin, 0}, spread).unit()
	h := s.nearest(at, toward, math.MaxFloat32)
	if h.triangle < 0 {
		return vec{}, 0
	}
	part := s.polish * mirrors(gray(bare), toward.z).x
	return s.see(ray{from: at, toward: toward, depth: 1}, d).scale(part), part
}
