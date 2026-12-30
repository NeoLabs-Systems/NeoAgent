package render

import (
	"image"
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
)

// Finish is how a surface takes the light, from 0 to 1: Metal mirrors in its own
// color, Gloss is how sharp what it mirrors is.
type Finish struct{ Metal, Gloss float64 }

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

var (
	table   = Vec{linear(240), linear(239), linear(236)}
	toLight = Vec{-0.42, 0.30, 1}.Unit()
)

// Photo is the shot as a camera in a studio would take it: with materials, soft
// light and shadows, on a light table.
func (s Shot) Photo(width, height int) *image.NRGBA {
	frame := s.Frame
	if frame == nil {
		frame = s.Bodies
	}
	v := aim(frame, s.Camera, width, height)
	v.see(s.Bodies, s.Camera, nil)
	v.ground(s.Bodies, s.Camera, [2]float64{-toLight[0] / toLight[2], -toLight[1] / toLight[2]})
	light := lamp(s.Bodies)
	colors := make([]Vec, len(s.Bodies))
	for i, b := range s.Bodies {
		colors[i] = ParseColor(b.Color)
	}

	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	parallel.Rows(height, func(y int) {
		for x := range width {
			var sum Vec
			for i := range supersample * supersample {
				fx, fy := x*supersample+i%supersample, y*supersample+i/supersample
				c := v.develop(fx, fy, s.Bodies, colors, s.Camera, light)
				for k := range c { // averaged as the eye does, or bright edges look jagged
					sum[k] += math.Pow(min(1, max(0, c[k])), 1/2.2)
				}
			}
			sum = sum.Scale(1.0 / (supersample * supersample))
			at := out.PixOffset(x, y)
			for k := range sum {
				out.Pix[at+k] = uint8(sum[k]*255 + 0.5)
			}
			out.Pix[at+3] = 255
		}
	})
	return out
}

// develop is the light that comes from one fine pixel.
func (v *view) develop(x, y int, bodies []Body, colors []Vec, cam Camera, light *shadows) Vec {
	at := v.pixels[y*v.width+x]
	if at.body == 0 {
		dx, dy := float64(x)/float64(v.width)-0.5, float64(y)/float64(v.height)-0.45
		return table.Scale((1 - 0.16*(dx*dx+dy*dy)) * (1 - 0.62*v.shadow[y*v.width+x]))
	}
	p := v.find(x, y, at.depth, cam)
	look := Look{Color: colors[at.body-1], Finish: bodies[at.body-1].Finish}
	if paint := bodies[at.body-1].Paint; paint != nil {
		look = paint(p)
	}
	n := at.normal.Add(look.Tilt).Unit()
	eye := cam.toward
	if cam.distance != 0 {
		eye = cam.middle.Add(cam.toward.Scale(cam.distance)).Sub(p).Unit()
	}
	open := 1 - 0.75*v.closeness(x, y)
	lit := light.reach(p.Add(at.normal.Scale(0.03)))
	key := max(0, n.Dot(toLight)) * lit
	mirrored := n.Scale(2 * n.Dot(eye)).Sub(eye)
	seen := studio(mirrored, look.Finish.Gloss).Scale(open * (0.55 + 0.45*lit))

	matte := look.Color.Scale((0.42+0.08*n[2])*open + 0.76*key)
	facing := 1 - max(0, n.Dot(eye))
	sheen := (0.03 + 0.5*math.Pow(facing, 5)) * look.Finish.Gloss
	matte = matte.Scale(1 - sheen).Add(seen.Scale(sheen))
	metal := Vec{look.Color[0] * seen[0], look.Color[1] * seen[1], look.Color[2] * seen[2]}.Add(look.Color.Scale(0.04 + 0.16*key))
	return matte.Scale(1 - look.Finish.Metal).Add(metal.Scale(look.Finish.Metal))
}

// studio is what a surface mirrors from a direction: a large soft lamp above, a
// strip at the side, and the light table below. Little gloss blurs all of it.
func studio(d Vec, gloss float64) Vec {
	soft := 0.10 + 0.9*(1-gloss)
	step := func(v float64) float64 { return 0.5 + 0.5*math.Tanh(v/soft) }
	above := 0.12 + 0.34*max(0, d[2])
	box := 0.95 * step(d.Dot(toLight)-0.90)
	strip := 0.5 * step(0.22-math.Abs(d[0]-0.72)) * step(d[2]+0.1)
	below := 0.5 * step(-d[2]-0.1)
	light := above + box + strip + below
	return Vec{light * 0.985, light * 0.99, light}
}

// shadows is what the lamp sees: the nearest thing for every pixel.
type shadows struct {
	view
	cam     Camera
	nearest []float32
}

// lamp looks at the bodies from where the light is.
func lamp(bodies []Body) *shadows {
	right := Vec{0, 1, 0}.Cross(toLight).Unit()
	s := &shadows{cam: Camera{right: right, up: toLight.Cross(right), toward: toLight}}
	s.view = *aim(bodies, s.cam, 800, 800)
	s.nearest = make([]float32, s.width*s.height)
	for i := range s.nearest {
		s.nearest[i] = float32(math.Inf(-1))
	}
	for _, b := range bodies {
		for t := 0; t < len(b.Triangles); t += 3 {
			p, q, r := s.place(b.Corner(t), s.cam), s.place(b.Corner(t+1), s.cam), s.place(b.Corner(t+2), s.cam)
			area := (q[0]-p[0])*(r[1]-p[1]) - (q[1]-p[1])*(r[0]-p[0])
			if area == 0 {
				continue
			}
			s.cover(p, q, r, area, func(x, y int, wp, wq, wr float64) {
				depth := wp*p[2] + wq*q[2] + wr*r[2]
				at := &s.nearest[y*s.width+x]
				if float32(depth) > *at && (b.Paint == nil || !b.Paint(s.find(x, y, depth, s.cam)).Gone) {
					*at = float32(depth)
				}
			})
		}
	}
	return s
}

// softly are the places around a point that reach looks at, as parts of the soft edge
// of a shadow.
var softly = func() (out [36][2]float64) {
	for i := range out {
		sin, cos := math.Sincos(float64(i)*2*math.Pi/9 + float64(i/9)*0.35)
		far := (float64(i/9) + 0.5) / 4
		out[i] = [2]float64{cos * far, sin * far}
	}
	return out
}()

// reach is how much of the light gets to a point, from 0 to 1.
func (s *shadows) reach(p Vec) float64 {
	at, free := s.place(p, s.cam), 0
	spread := 0.22 * s.scale // millimetres of soft edge
	for _, o := range softly {
		x, y := int(at[0]+o[0]*spread), int(at[1]+o[1]*spread)
		if x < 0 || y < 0 || x >= s.width || y >= s.height || float64(s.nearest[y*s.width+x]) <= at[2]+0.02*s.scale {
			free++
		}
	}
	return float64(free) / float64(len(softly))
}
