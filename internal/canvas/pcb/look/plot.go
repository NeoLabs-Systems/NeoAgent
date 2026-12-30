package look

import (
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// plot is a flat picture.
type plot struct {
	sheet
	*image.NRGBA
}

func newPlot(box geom.Box, scale float64, paper string) *plot {
	p := &plot{sheet: sheet{box, scale}}
	p.NRGBA = image.NewNRGBA(p.size())
	draw.Draw(p.NRGBA, p.Rect, image.NewUniform(render.ParseColor(paper).NRGBA()), image.Point{}, draw.Src)
	return p
}

// fill colors areas.
func (p *plot) fill(color string, rings ...[]geom.Point) {
	if mask := p.stencil(rings...); !mask.Rect.Empty() {
		draw.DrawMask(p.NRGBA, mask.Rect, image.NewUniform(render.ParseColor(color).NRGBA()), image.Point{}, mask, mask.Rect.Min, draw.Over)
	}
}

// line draws along points.
func (p *plot) line(color string, width float64, points ...geom.Point) {
	rings := make([][]geom.Point, 0, len(points))
	for i := 1; i < len(points); i++ {
		rings = append(rings, geom.Line(points[i-1], points[i], width).Outline(0))
	}
	p.fill(color, rings...)
}

// text writes around a middle, with a seam so that it reads on everything. An upright
// one reads from below to above.
func (p *plot) text(color, around, text string, middle geom.Point, height float64, upright bool) {
	var letters, seam [][]geom.Point
	for _, s := range ink.Text(text, geom.Point{}, height, height*0.14) {
		for i := 1; i < len(s.Points); i++ {
			a, b := s.Points[i-1], s.Points[i]
			if upright {
				a, b = a.Turn(90), b.Turn(90)
			}
			line := geom.Line(a.Add(middle), b.Add(middle), s.Width)
			letters, seam = append(letters, line.Outline(0)), append(seam, line.Outline(height*0.16))
		}
	}
	p.fill(around, seam...)
	p.fill(color, letters...)
}

// fit is the scale at which a box fills a picture.
func fit(box geom.Box, width, height int) float64 {
	return math.Min(float64(width)/box.W(), float64(height)/box.H())
}

// letters writes the texts of a drawing in type.
type letters struct {
	on    *plot
	faces map[float64]font.Face // by height of the capitals
}

// write puts a text left of, right of or around a point.
func (l letters) write(color, text string, at geom.Point, height float64, side int) error {
	face, ok := l.faces[height]
	if !ok {
		const capitals = 0.72 // of the size of the type
		var err error
		if face, err = render.Face(height * l.on.scale / capitals); err != nil {
			return err
		}
		l.faces[height] = face
	}
	x, y := l.on.pixel(at.Sub(geom.Point{0, height / 2}))
	d := font.Drawer{Dst: l.on.NRGBA, Src: image.NewUniform(render.ParseColor(color).NRGBA()), Face: face}
	long := float64(d.MeasureString(text)) / 64
	d.Dot = fixed.P(int(x-long*float64(1-side)/2+0.5), int(y+0.5))
	d.DrawString(text)
	return nil
}
