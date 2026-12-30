package look

import (
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/vector"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// sheet is a place to draw flat things: a box of the board and how many pixels a
// millimetre has.
type sheet struct {
	box   geom.Box
	scale float64
}

func (s sheet) size() image.Rectangle {
	return image.Rect(0, 0, int(math.Ceil(s.box.W()*s.scale)), int(math.Ceil(s.box.H()*s.scale)))
}

// pixel is where a point lies; the rows of a picture go down.
func (s sheet) pixel(p geom.Point) (x, y float64) {
	return (p[0] - s.box.Lo[0]) * s.scale, (s.box.Hi[1] - p[1]) * s.scale
}

// stencil is how much of every pixel some areas cover, for the part of the picture
// they are in. Rings that run clockwise are holes.
func (s sheet) stencil(rings ...[]geom.Point) *image.Alpha {
	box := geom.Nothing()
	for _, ring := range rings {
		for _, p := range ring {
			box = box.Join(geom.Box{Lo: p, Hi: p})
		}
	}
	area := image.Rectangle{}
	if len(rings) > 0 {
		x0, y0 := s.pixel(geom.Point{box.Lo[0], box.Hi[1]})
		x1, y1 := s.pixel(geom.Point{box.Hi[0], box.Lo[1]})
		area = image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1))).Intersect(s.size())
	}
	return s.stencilIn(area, rings...)
}

// stencilIn is a stencil for a certain part of the picture.
func (s sheet) stencilIn(area image.Rectangle, rings ...[]geom.Point) *image.Alpha {
	out := image.NewAlpha(area)
	if area.Empty() || len(rings) == 0 {
		return out
	}
	z := vector.NewRasterizer(area.Dx(), area.Dy())
	for _, ring := range rings {
		for i, p := range ring {
			x, y := s.pixel(p)
			x, y = x-float64(area.Min.X), y-float64(area.Min.Y)
			if i == 0 {
				z.MoveTo(float32(x), float32(y))
			} else {
				z.LineTo(float32(x), float32(y))
			}
		}
		z.ClosePath()
	}
	z.DrawOp = draw.Src
	z.Draw(out, area, image.Opaque, image.Point{})
	return out
}
