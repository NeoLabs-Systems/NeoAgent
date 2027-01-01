package studio

import (
	"image"
	"math"

	"golang.org/x/image/draw"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// Backdrop is what stands behind and under the set.
type Backdrop struct {
	// Clear leaves the background open, with only the shadow on it.
	Clear bool
	// Top and Bottom are colors in light, as render.ParseColor returns them.
	Top, Bottom render.Vec
	// Fades is how much darker it is in the corners, and Polish how much the floor
	// mirrors, both from 0 to 1.
	Fades, Polish float64
	// Picture stands behind everything, cut to fill the frame.
	Picture image.Image
}

// Plain is a backdrop of one color.
func Plain(color string) Backdrop {
	c := render.ParseColor(color)
	return Backdrop{Top: c, Bottom: c}
}

// backdrop is a Backdrop for one size of picture.
type backdrop struct {
	Backdrop
	top, bottom vec
	floor       vec // the color of the floor
	size        image.Point
	picture     []vec
	// What the picture says about the light where it was taken: how bright it is, and
	// the colors from above and from the side.
	bright       float32
	above, level vec
}

func (b Backdrop) behind(size image.Point) *backdrop {
	out := &backdrop{Backdrop: b, top: small(b.Top), bottom: small(b.Bottom), size: size, bright: 1, above: gray(1), level: gray(1)}
	out.floor = out.top.mix(out.bottom, 0.75)
	if b.Clear {
		out.floor = gray(0.8)
	}
	if b.Picture != nil {
		out.hang(b.Picture)
	}
	return out
}

// hang scales the picture to fill the frame and learns the light from it.
func (b *backdrop) hang(picture image.Image) {
	from := picture.Bounds()
	wide, high := from.Dx(), from.Dx()*b.size.Y/b.size.X
	if high > from.Dy() {
		wide, high = from.Dy()*b.size.X/b.size.Y, from.Dy()
	}
	from = image.Rect(0, 0, wide, high).Add(from.Min).Add(image.Pt((from.Dx()-wide)/2, (from.Dy()-high)/2))
	flat := image.NewRGBA(image.Rectangle{Max: b.size})
	draw.CatmullRom.Scale(flat, flat.Bounds(), picture, from, draw.Src, nil)

	b.picture = make([]vec, b.size.X*b.size.Y)
	var rows [3]vec // above, in the middle and below
	for i := range b.picture {
		p := flat.Pix[4*i:]
		c := vec{lightOf[p[0]], lightOf[p[1]], lightOf[p[2]]}
		b.picture[i] = c
		third := 3 * (i / b.size.X) / b.size.Y
		rows[third] = rows[third].plus(c, 3/float32(len(b.picture)))
	}
	all := rows[0].add(rows[1]).add(rows[2]).scale(1.0 / 3)
	b.floor = rows[2]
	b.bright = min(1.15, max(0.3, 0.3+1.5*all.light()))
	hue := func(c vec) vec { return gray(1).mix(c.scale(1/max(c.light(), 0.02)), 0.6) }
	b.above, b.level = hue(rows[0]), hue(all)
}

// lightOf is how much light a value of a picture stands for.
var lightOf = func() (out [256]float32) {
	for i := range out {
		v := float64(i) / 255
		if v <= 0.04045 {
			out[i] = float32(v / 12.92)
		} else {
			out[i] = float32(math.Pow((v+0.055)/1.055, 2.4))
		}
	}
	return out
}()

// at is the color at a place of the picture, from 0 to 1.
func (b *backdrop) at(x, y float32) vec {
	if b.picture != nil {
		column, row := int(x*float32(b.size.X)), int(y*float32(b.size.Y))
		return b.picture[min(b.size.Y-1, max(0, row))*b.size.X+min(b.size.X-1, max(0, column))]
	}
	x, y = min(1, max(0, x)), min(1, max(0, y))
	dx, dy := x-0.5, y-0.45
	return b.top.mix(b.bottom, y).scale(1 - float32(b.Fades)*2*(dx*dx+dy*dy))
}
