package look

import (
	"image"
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// skin is a face of the board as pictures, both faces seen from the front. Finish
// has the gloss in green and the metal in blue, relief leans the surface over where
// copper lifts the mask, as a normal map does.
type skin struct {
	sheet
	color, finish, relief *image.NRGBA
}

const (
	skinScale  = 40 // pixels per millimetre for the viewer
	photoScale = 44 // for a look at it
	// FineScale is for pictures for people.
	FineScale = 100
	skinSize  = 4096 // the longest side
)

// newSkin paints a face.
func newSkin(b Board, layer board.Layer, scale float64) *skin {
	d, l := b.Design, b.Layout
	o := l.Outline
	s := &skin{sheet: sheet{geom.Box{Hi: geom.Point{o.W, o.H}}, min(scale, skinSize/max(o.W, o.H))}}

	var copper, open, solder, plated, wet, gone, dimples, print [][]geom.Point
	for _, f := range l.Fills {
		if f.Layer == layer {
			copper = append(copper, f.Region...)
		}
	}
	for _, c := range l.Copper(d) {
		if !c.On[layer] {
			continue
		}
		copper = append(copper, c.Shape.Outline(0))
		if c.Comp == board.NoComp {
			continue
		}
		pad := d.Comps[c.Comp].Footprint.Pads[c.Pad]
		open = append(open, c.Shape.Outline(board.MaskGrow))
		if pad.Drilled() || pad.Paste == 0 {
			plated = append(plated, c.Shape.Outline(0))
		} else {
			solder = append(solder, c.Shape.Outline(0))
		}
	}
	for _, h := range l.Drills(d) {
		if h.Comp == board.NoComp {
			dimples = append(dimples, h.Shape.Outline(0)) // the mask covers vias
			continue
		}
		gone = append(gone, h.Shape.Outline(0))
		wet = append(wet, h.Shape.Outline(0.05))
	}
	for _, stroke := range b.Ink.Strokes[layer] {
		for i := 1; i < len(stroke.Points); i++ {
			print = append(print, geom.Line(stroke.Points[i-1], stroke.Points[i], stroke.Width).Outline(0))
		}
	}
	for _, dot := range b.Ink.Dots[layer] {
		print = append(print, dot.Outline(0))
	}

	stencils := make([]*image.Alpha, 7)
	parallel.Rows(len(stencils), func(i int) {
		stencils[i] = s.stencilIn(s.size(), [][][]geom.Point{copper, open, solder, plated, gone, dimples, print}[i]...)
	})
	s.paint(maskOf(d), stencils, s.stencilIn(s.size(), wet...))
	return s
}

// paint puts the layers over each other.
func (s *skin) paint(mask [3][3]uint8, layers []*image.Alpha, rims *image.Alpha) {
	size := s.size()
	s.color, s.finish, s.relief = image.NewNRGBA(size), image.NewNRGBA(size), image.NewNRGBA(size)
	hex := func(c string) [3]float64 {
		v := render.ParseColor(c).NRGBA()
		return [3]float64{float64(v.R), float64(v.G), float64(v.B)}
	}
	flat := func(c [3]uint8) [3]float64 { return [3]float64{float64(c[0]), float64(c[1]), float64(c[2])} }
	bare, over, print := flat(mask[0]), flat(mask[1]), flat(mask[2])
	board, silver, golden := hex("#8f8558"), hex("#c9cbcf"), hex("#d8ae5c")
	mix := func(a, b [3]float64, t float64) [3]float64 {
		return [3]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
	}
	w, h := size.Dx(), size.Dy()
	parallel.Rows(h, func(y int) {
		for x := range w {
			at := y*layers[0].Stride + x
			part := func(i int) float64 { return float64(layers[i].Pix[at]) / 255 }
			copper, open, solder, plated, gone, dimple, printed := part(0), part(1), part(2), part(3), part(4), part(5), part(6)
			c := mix(bare, over, copper)
			c = mix(c, [3]float64{c[0] * 0.62, c[1] * 0.62, c[2] * 0.62}, dimple)
			c = mix(c, board, open)
			c = mix(mix(c, silver, solder), golden, plated)
			ink := printed * (1 - open)
			c = mix(c, print, ink)
			shiny := max(solder, plated)
			gloss := (0.85*(1-open)+0.1*open)*(1-ink) + 0.15*ink
			gloss = gloss*(1-shiny) + 0.7*shiny
			alpha := 1 - gone
			p := s.color.PixOffset(x, y)
			for k := range 3 {
				s.color.Pix[p+k] = uint8(c[k] + 0.5)
			}
			s.color.Pix[p+3] = uint8(255*alpha + 0.5)
			copy(s.finish.Pix[p:], []uint8{0, uint8(255*(1-gloss) + 0.5), uint8(255*shiny + 0.5), 255})
			lean := func(dx, dy int) float64 { // how much the surface rises this way
				a, b := layers[0], rims
				i, j := clamp(y+dy, h)*a.Stride+clamp(x+dx, w), clamp(y-dy, h)*a.Stride+clamp(x-dx, w)
				rise := float64(a.Pix[i]) - float64(a.Pix[j]) - 0.5*(float64(b.Pix[i])-float64(b.Pix[j]))
				return rise / 255 * (1 - 0.6*open)
			}
			tx, ty := -0.55*(lean(1, 0)+lean(2, 0))/2, 0.55*(lean(0, 1)+lean(0, 2))/2
			copy(s.relief.Pix[p:], []uint8{uint8(127.5 + 127*tx + 0.5), uint8(127.5 + 127*ty + 0.5), 255, 255})
		}
	})
}

func clamp(v, n int) int { return min(n-1, max(0, v)) }

// at is what the face looks like at a point, smoothed between the pixels.
func (s *skin) at(p geom.Point) render.Look {
	x, y := s.pixel(p)
	x, y = x-0.5, y-0.5
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	var c render.Vec
	var alpha, rough, shiny, tx, ty float64
	for _, k := range [4]struct {
		dx, dy int
		share  float64
	}{{0, 0, (1 - fx) * (1 - fy)}, {1, 0, fx * (1 - fy)}, {0, 1, (1 - fx) * fy}, {1, 1, fx * fy}} {
		i := s.color.PixOffset(clamp(int(x0)+k.dx, s.color.Rect.Dx()), clamp(int(y0)+k.dy, s.color.Rect.Dy()))
		for n := range 3 {
			c[n] += k.share * light[s.color.Pix[i+n]]
		}
		alpha += k.share * float64(s.color.Pix[i+3]) / 255
		rough += k.share * float64(s.finish.Pix[i+1]) / 255
		shiny += k.share * float64(s.finish.Pix[i+2]) / 255
		tx += k.share * (float64(s.relief.Pix[i]) - 127.5) / 127
		ty += k.share * (float64(s.relief.Pix[i+1]) - 127.5) / 127
	}
	return render.Look{Color: c, Finish: render.Finish{Metal: shiny, Gloss: 1 - rough}, Tilt: render.Vec{tx, ty, 0}, Gone: alpha < 0.5}
}

// light are the shades of a picture as light.
var light = func() (out [256]float64) {
	for i := range out {
		out[i] = math.Pow(float64(i)/255, 2.2)
	}
	return out
}()
