package studio

import "math"

// lamp is a soft box so far away that its light comes from the same directions
// everywhere: a rectangle across its middle direction, measured at distance 1.
type lamp struct {
	toward, right, up vec
	wide, high        float32 // from the middle to the edge
	color             vec     // how bright it is to look at
	share             float32 // how often it is asked, of all lamps
}

// lamps are the light of a studio: soft boxes, and a dome that is a little bright
// everywhere.
type lamps struct {
	boxes        []lamp
	above, level vec // the dome
}

// newLamp is a lamp at angles from the camera: around it to the right, and above the
// ground.
func newLamp(around, above, wide, high float64, color vec) lamp {
	sa, ca := math.Sincos(around * math.Pi / 180)
	se, ce := math.Sincos(above * math.Pi / 180)
	l := lamp{toward: vec{float32(sa * ce), float32(-ca * ce), float32(se)}, right: vec{float32(ca), float32(sa), 0},
		wide: float32(wide), high: float32(high), color: color}
	l.up = l.toward.cross(l.right)
	return l
}

// shine is how bright a place on the lamp is: less at its edges.
func (l *lamp) shine(u, v float32) float32 {
	edge := func(at float32) float32 {
		at = min(1, (1-abs(at))*4)
		return at * at * (3 - 2*at)
	}
	return edge(u) * edge(v)
}

// dense is how likely one try hits this direction of the lamp, if it asks that lamp.
func (l *lamp) dense(far2 float32) float32 { return far2 * sqrt(far2) / (4 * l.wide * l.high) }

func abs(v float32) float32 { return max(v, -v) }

// turned are the lamps seen from a camera that stands around the set.
func (l lamps) turned(around float64) lamps {
	sin, cos := math.Sincos(around * math.Pi / 180)
	s, c := float32(sin), float32(cos)
	turn := func(v vec) vec { return vec{v.x*c - v.y*s, v.x*s + v.y*c, v.z} }
	boxes := make([]lamp, len(l.boxes))
	for i, b := range l.boxes {
		b.toward, b.right, b.up = turn(b.toward), turn(b.right), turn(b.up)
		boxes[i] = b
	}
	l.boxes = boxes
	return l
}

// balanced makes the light so bright that white paper on the ground looks white, and
// shares out how often each lamp is asked.
func (l lamps) balanced(level float32) lamps {
	var ground vec
	given := make([]float32, len(l.boxes))
	var sum float32
	const steps = 24
	for i := range l.boxes {
		b := &l.boxes[i]
		for y := range steps {
			for x := range steps {
				u, v := (float32(x)+0.5)/steps*2-1, (float32(y)+0.5)/steps*2-1
				d := b.toward.plus(b.right, u*b.wide).plus(b.up, v*b.high)
				far2 := d.dot(d)
				part := b.shine(u, v) / b.dense(far2) / (steps * steps)
				ground = ground.plus(b.color, part*max(0, d.z/sqrt(far2)))
				given[i] += part * b.color.light()
			}
		}
		sum += given[i]
	}
	// The dome over the ground: its brightness times the height, over all directions.
	ground = ground.plus(l.level, math.Pi/3).plus(l.above, 2*math.Pi/3)
	gain := level * math.Pi / max(ground.light(), 1e-6)
	for i := range l.boxes {
		l.boxes[i].color = l.boxes[i].color.scale(gain)
		l.boxes[i].share = given[i] / max(sum, 1e-9)
	}
	l.above, l.level = l.above.scale(gain), l.level.scale(gain)
	return l
}

// dome is the light from a direction without the lamps.
func (l *lamps) dome(toward vec) vec { return l.level.mix(l.above, max(0, toward.z)) }

// seen is the light of the lamps from a direction that a surface mirrors. likely is
// how likely that direction was: what ask finds as well counts only partly, as much
// as this way is the better one (Veach 1995). Without likely all of it counts.
func (l *lamps) seen(toward vec, likely float32) (out vec) {
	for i := range l.boxes {
		b := &l.boxes[i]
		ahead := toward.dot(b.toward)
		if ahead <= 0 {
			continue
		}
		u, v := toward.dot(b.right)/ahead/b.wide, toward.dot(b.up)/ahead/b.high
		if abs(u) >= 1 || abs(v) >= 1 {
			continue
		}
		part := b.shine(u, v)
		if likely > 0 {
			other := b.share * b.dense(1/(ahead*ahead))
			part *= likely / (likely + other)
		}
		out = out.plus(b.color, part)
	}
	return out
}

// ask picks a direction to a lamp. light is what comes from there, and likely how
// likely that direction was.
func (l *lamps) ask(d *dice) (toward, light vec, likely float32) {
	which := d.one()
	x, y := d.pair()
	for i := range l.boxes {
		b := &l.boxes[i]
		if which -= b.share; which > 0 && i < len(l.boxes)-1 {
			continue
		}
		u, v := x*2-1, y*2-1
		toward = b.toward.plus(b.right, u*b.wide).plus(b.up, v*b.high)
		far2 := toward.dot(toward)
		return toward.scale(1 / sqrt(far2)), b.color.scale(b.shine(u, v)), b.share * b.dense(far2)
	}
	return vec{z: 1}, vec{}, 1
}

// Light is how the set is lit, seen from the camera.
type Light struct {
	boxes        []lamp
	above, level vec
	bright       float32
}

var (
	// Soft is large lamps all around, as for a catalog.
	Soft = Light{
		boxes: []lamp{
			newLamp(-48, 48, 0.5, 0.5, gray(11)),
			newLamp(74, 8, 0.15, 0.9, gray(6)),
			newLamp(-88, 4, 0.1, 0.8, gray(4)),
			newLamp(172, 58, 0.8, 0.3, gray(3)),
		},
		above: gray(0.5), level: gray(0.36), bright: 1,
	}
	// Sun is clear daylight with shadows that have an edge.
	Sun = Light{
		boxes: []lamp{newLamp(-58, 42, 0.045, 0.045, vec{1, 0.93, 0.82}.scale(1500))},
		above: vec{0.42, 0.56, 0.78}, level: vec{0.62, 0.66, 0.7}, bright: 1.05,
	}
	// Warm is a low lamp on an evening.
	Warm = Light{
		boxes: []lamp{
			newLamp(-72, 26, 0.3, 0.3, vec{1, 0.72, 0.42}.scale(30)),
			newLamp(120, 40, 0.5, 0.3, vec{1, 0.82, 0.62}.scale(2.2)),
		},
		above: vec{0.34, 0.27, 0.22}, level: vec{0.42, 0.31, 0.22}, bright: 0.9,
	}
	// Dark is a dark room with narrow lamps behind the set, so that its outline
	// shines, and what glows shows.
	Dark = Light{
		boxes: []lamp{
			newLamp(-118, 34, 0.16, 0.9, gray(16)),
			newLamp(112, 30, 0.16, 0.9, gray(13)),
			newLamp(-38, 58, 0.35, 0.35, gray(5)),
		},
		above: gray(0.1), level: gray(0.07), bright: 0.34,
	}
)

// lamps are the lamps around a camera, in the light that the backdrop tells of. below
// puts them where they shine on the underside.
func (l Light) lamps(around float64, below bool, b *backdrop) lamps {
	out := lamps{boxes: append([]lamp(nil), l.boxes...), above: l.above.mul(b.above), level: l.level.mul(b.level)}
	for i := range out.boxes {
		out.boxes[i].color = out.boxes[i].color.mul(b.above)
	}
	out = out.balanced(l.bright * b.bright).turned(around)
	if below {
		for i := range out.boxes {
			box := &out.boxes[i]
			box.toward.z, box.right.z, box.up.z = -box.toward.z, -box.right.z, -box.up.z
		}
		out.above, out.level = out.level, out.above
	}
	return out
}
