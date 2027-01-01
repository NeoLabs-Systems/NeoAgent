package studio

import (
	"context"
	"errors"
	"image"
	"math"
	"sync/atomic"
)

// negative is a picture in the making, or some rows of it. What the camera sees of the bodies and of the
// floor is kept apart, and light apart from the color it falls on, so that each can be
// cleaned without blurring the others.
type negative struct {
	size image.Point // of the whole picture
	area image.Rectangle
	eye  view
	// covered is how much of a pixel the bodies take.
	covered     []float32
	color, tint []vec
	things      sheet
	matte       layer
	shiny       layer
	ground      sheet
	shade       layer // how much of its light the floor still gets
	mirror      layer // what the floor mirrors, if it does
	hidden      []float32
}

func newNegative(size image.Point, area image.Rectangle, eye view, polished bool) *negative {
	area = area.Intersect(image.Rectangle{Max: size})
	pixels := area.Dx() * area.Dy()
	vecs := func() []vec { return make([]vec, pixels) }
	ground := sheet{width: area.Dx(), height: area.Dy(), at: vecs(), there: make([]bool, pixels), eye: eye.eye, grain: 2 * eye.wide / float32(size.X)}
	things := ground
	things.at, things.there, things.normal, things.made = vecs(), make([]bool, pixels), vecs(), vecs()
	out := &negative{size: size, area: area, eye: eye, covered: make([]float32, pixels), color: vecs(), tint: vecs(),
		things: things, matte: newLayer(pixels), shiny: newLayer(pixels), ground: ground, shade: newLayer(pixels)}
	if polished {
		out.mirror, out.hidden = newLayer(pixels), make([]float32, pixels)
	}
	return out
}

// tile is the side of the squares in which a picture is taken.
const tile = 16

func (f *negative) expose(ctx context.Context, st *stage, q Quality, c Crew) error {
	wide, high := (f.area.Dx()+tile-1)/tile, (f.area.Dy()+tile-1)/tile
	var done atomic.Int64
	return c.rows(ctx, wide*high, func(i int) {
		area := image.Rect(0, 0, tile, tile).Add(image.Pt(i%wide*tile, i/wide*tile)).Add(f.area.Min).Intersect(f.area)
		f.square(st, q, area)
		if c.Progress != nil {
			c.Progress(float64(done.Add(1)) / float64(wide*high))
		}
	})
}

// cell is what the light paths of one pixel add up to.
type cell struct {
	count, on             float32
	color, tint           vec
	normal, at, made      vec
	matte, shiny          vec
	matte2, shiny2        float32 // squares, for the noise
	color2                float32
	groundAt              vec
	floor                 float32
	given, full           vec
	given2, full2, across float32
	mirrored              vec
	mirrored2, hidden     float32
}

// square takes the part of a picture in an area.
func (f *negative) square(st *stage, q Quality, area image.Rectangle) {
	var cells [tile * tile]cell
	wide := area.Dx()
	more := func(i, to int) {
		x, y, c := area.Min.X+i%wide, area.Min.Y+i/wide, &cells[i]
		for n := int(c.count); n < to; n++ {
			d := newDice(x, y, n, q.Most)
			f.peek(st, c, x, y, &d)
		}
	}
	for to := q.Least; ; to = min(2*to, q.Most) {
		var off float32
		for i := range wide * area.Dy() {
			more(i, to)
			off += cells[i].unsure()
		}
		if to >= q.Most || sqrt(off/float32(wide*area.Dy())) < q.Smooth {
			break
		}
	}
	for i := range wide * area.Dy() {
		if cells[i].mixed() {
			more(i, q.Most)
		}
		f.keep(&cells[i], (area.Min.Y-f.area.Min.Y+i/wide)*f.size.X+area.Min.X+i%wide)
	}
}

// unsure is how noisy the pixel still looks, as a variance.
func (c *cell) unsure() float32 {
	var out float32
	if c.on > 1 {
		mean := c.color.mul(c.matte).add(c.tint.mul(c.shiny)).scale(1 / (c.on * c.on)).light()
		k := c.color.light() / c.on
		noise := k*k*variance(c.matte.light(), c.matte2, c.on) + variance(c.shiny.light(), c.shiny2, c.on)
		out += noise / (mean + 0.05) * (c.on / c.count) * 0.5
	}
	if c.floor > 1 {
		out += c.shadeNoise() * (c.floor / c.count)
	}
	return out
}

// mixed says that there are several things in a pixel. Cleaning does not help there: only
// more light paths make a smooth line between them.
func (c *cell) mixed() bool {
	const different = 0.01
	if c.on == 0 || c.on < c.count {
		return c.on > 0
	}
	bright := c.color.light()
	return c.color2*c.on > (1+different)*bright*bright || c.normal.dot(c.normal) < (1-different)*c.on*c.on
}

// variance of a mean, from a sum and a sum of squares.
func variance(sum, squares, count float32) float32 {
	if count < 2 {
		return sum * sum
	}
	mean := sum / count
	return max(0, squares/count-mean*mean) / (count - 1)
}

func (c *cell) shadeNoise() float32 {
	if c.floor < 2 || c.full.light() <= 0 {
		return 0
	}
	// Both are measured with the same paths, so what counts is how they differ.
	mean, ratio := c.full.light()/c.floor, c.given.light()/c.full.light()
	rest := c.given2 - 2*ratio*c.across + ratio*ratio*c.full2
	return max(0, rest) / (c.floor * (c.floor - 1) * mean * mean)
}

// peek follows one light path through a pixel.
func (f *negative) peek(st *stage, c *cell, x, y int, d *dice) {
	c.count++
	u, v := d.pair()
	r := ray{from: f.eye.eye, toward: f.eye.toward(float32(x)+0.5+tent(u), float32(y)+0.5+tent(v))}
	p, _, ok := st.meet(r)
	switch {
	case !ok:
		c.floor++
		c.groundAt = c.groundAt.add(r.from.plus(r.toward, 10))
		c.full, c.given = c.full.add(gray(1)), c.given.add(gray(1))
		c.full2, c.given2, c.across = c.full2+1, c.given2+1, c.across+1
		return
	case p.body < 0:
		given, full := st.shaded(p.at, d)
		c.floor++
		c.groundAt = c.groundAt.add(p.at)
		c.full, c.given = c.full.add(full), c.given.add(given)
		a, b := given.light(), full.light()
		c.full2, c.given2, c.across = c.full2+b*b, c.given2+a*a, c.across+a*b
		if st.polish > 0 {
			light, hides := st.mirrored(p.at, r.toward, d)
			c.mirrored, c.hidden = c.mirrored.add(light), c.hidden+hides
			a := light.light()
			c.mirrored2 += a * a
		}
		return
	}
	var matte, shiny vec
	tinted := gray(1).mix(p.color, p.metal)
	if p.clear > 0 && (p.clear >= 1 || d.one() < p.clear) {
		shiny, tinted = st.pass(&p, r, d), gray(1)
	} else {
		matte, shiny = st.shade(&p, r.toward.scale(-1), d, 0)
	}
	if p.glow > 0 {
		matte = matte.add(gray(p.glow * glowing))
	}
	shiny = vec{shiny.x / max(tinted.x, 0.02), shiny.y / max(tinted.y, 0.02), shiny.z / max(tinted.z, 0.02)}
	c.on++
	c.color, c.tint = c.color.add(p.color), c.tint.add(tinted)
	c.normal, c.at, c.made = c.normal.add(p.normal), c.at.add(p.at), c.made.add(vec{p.metal, p.rough, p.clear + p.glow})
	c.matte, c.shiny = c.matte.add(matte), c.shiny.add(shiny)
	a, b, k := matte.light(), shiny.light(), p.color.light()
	c.color2 += k * k
	c.matte2, c.shiny2 = c.matte2+a*a, c.shiny2+b*b
}

// tent spreads the paths of a pixel a little over the ones beside it, which makes
// smooth edges.
func tent(u float32) float32 {
	const reach = 0.85
	if u < 0.5 {
		return reach * (sqrt(2*u) - 1)
	}
	return reach * (1 - sqrt(2-2*u))
}

// keep puts a finished pixel on the negative.
func (f *negative) keep(c *cell, i int) {
	f.covered[i] = c.on / c.count
	if c.on > 0 {
		k := 1 / c.on
		f.color[i], f.tint[i] = c.color.scale(k), c.tint.scale(k)
		f.things.normal[i], f.things.at[i], f.things.made[i], f.things.there[i] = c.normal.unit(), c.at.scale(k), c.made.scale(k), true
		f.matte.light[i], f.matte.noise[i] = c.matte.scale(k), variance(c.matte.light(), c.matte2, c.on)
		f.shiny.light[i], f.shiny.noise[i] = c.shiny.scale(k), variance(c.shiny.light(), c.shiny2, c.on)
	}
	if c.floor > 0 {
		k := 1 / c.floor
		f.ground.at[i], f.ground.there[i] = c.groundAt.scale(k), true
		f.shade.light[i] = vec{c.given.x / c.full.x, c.given.y / c.full.y, c.given.z / c.full.z}
		f.shade.noise[i] = c.shadeNoise()
		if f.hidden != nil {
			f.hidden[i] = c.hidden * k
			f.mirror.light[i], f.mirror.noise[i] = c.mirrored.scale(k), variance(c.mirrored.light(), c.mirrored2, c.floor)
		}
	}
}

func (f *negative) clean(ctx context.Context, c Crew) error {
	work := func(s *sheet, l *layer, upright float32) error {
		cleaned, err := s.clean(ctx, c, *l, upright)
		*l = cleaned
		return err
	}
	if f.hidden != nil {
		if err := work(&f.ground, &f.mirror, 0); err != nil {
			return err
		}
	}
	return errors.Join(work(&f.things, &f.matte, 40), work(&f.things, &f.shiny, 120), work(&f.ground, &f.shade, 0))
}

// develop puts the light back on its colors and the bodies before the backdrop, for the
// rows of a band.
func (f *negative) develop(ctx context.Context, c Crew, b *backdrop, out *image.NRGBA, band image.Rectangle) error {
	return c.rows(ctx, band.Dy(), func(row int) {
		y := band.Min.Y + row
		for x := range f.size.X {
			i := (y-f.area.Min.Y)*f.size.X + x
			cover, alpha := f.covered[i], float32(1)
			var seen vec
			if cover > 0 {
				seen = shown(f.color[i].mul(f.matte.light[i]).add(f.tint[i].mul(f.shiny.light[i]))).scale(cover)
			}
			if cover < 1 {
				shade := f.shade.light[i]
				if b.Clear {
					alpha = cover + (1-cover)*max(0, 1-shade.light())
				} else {
					behind := b.at((float32(x)+0.5)/float32(f.size.X), (float32(y)+0.5)/float32(f.size.Y)).mul(shade)
					if f.hidden != nil {
						behind = behind.scale(1 - f.hidden[i]).add(f.mirror.light[i])
					}
					seen = seen.add(eyes(behind).scale(1 - cover))
				}
			}
			if alpha > 0 {
				seen = seen.scale(1 / alpha)
			}
			at := out.PixOffset(x, y)
			out.Pix[at+3] = uint8(alpha*255 + 0.5)
			// A slow change of color would show steps. Rounding now up, now down hides them.
			round := float32(0.5)
			if b.picture == nil && cover == 0 {
				round = float32(hash(uint32(x), uint32(y))>>8) / (1 << 24)
			}
			for k, v := range [3]float32{seen.x, seen.y, seen.z} {
				out.Pix[at+k] = uint8(min(1, max(0, v))*254.99 + round)
			}
		}
	})
}

// shown fits light into what a screen can show: colors stay as they are, and only what
// is very bright gets softer and paler instead of cut off (after Khronos PBR Neutral).
func shown(c vec) vec {
	const start, room, fades = 0.76, 0.24, 0.15
	if peak := c.most(); peak > start {
		rest := 1 - room*room/(peak+room-start)
		c = c.scale(rest/peak).mix(gray(rest), 1-1/(fades*(peak-rest)+1))
	}
	return eyes(c)
}

// eyes is a color in steps that look even.
func eyes(c vec) vec {
	step := func(v float32) float32 {
		v = min(1, max(0, v))
		if v <= 0.0031308 {
			return 12.92 * v
		}
		return float32(1.055*math.Pow(float64(v), 1/2.4) - 0.055)
	}
	return vec{step(c.x), step(c.y), step(c.z)}
}
