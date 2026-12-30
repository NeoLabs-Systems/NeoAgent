// Package render draws bodies as a technical illustration does: without
// perspective, with soft light and thin lines at the edges. It needs no graphics
// card and no other program.
package render

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"strconv"
	"sync"
)

// supersample is how many times finer than its picture a view is drawn.
const supersample = 2

// Camera looks at the model without perspective, so that lengths compare.
type Camera struct{ right, up, toward Vec }

// LookFrom is a camera at these angles, in degrees. Azimuth 0 looks from the
// front, elevation 90 from above.
func LookFrom(azimuth, elevation float64) Camera {
	sa, ca := math.Sincos(azimuth * math.Pi / 180)
	se, ce := math.Sincos(elevation * math.Pi / 180)
	right, toward := Vec{ca, sa, 0}, Vec{sa * ce, -ca * ce, se}
	return Camera{right: right, up: toward.Cross(right), toward: toward}
}

// Sees is how much of a face across an axis the camera sees, 0 for none.
func (c Camera) Sees(axis int) float64 { return c.toward[axis] }

// Cameras are the usual views by name.
var Cameras = map[string]Camera{
	"front": LookFrom(0, 0), "right": LookFrom(90, 0), "back": LookFrom(180, 0), "left": LookFrom(270, 0),
	"top": LookFrom(0, 90), "bottom": LookFrom(0, -90),
	"iso": LookFrom(35, 30), "iso-back": LookFrom(215, 30), "iso-below": LookFrom(35, -30),
}

// Section cuts the bodies open across x, y or z: what lies on the camera's side
// of the plane is left away.
type Section struct {
	Axis int
	At   float64
}

// pixel is what a view found at one point of the picture.
type pixel struct {
	depth  float64
	normal Vec
	body   int16 // 0 is the background
	cut    bool  // the inside of material that a section opened
}

type view struct {
	width, height int
	pixels        []pixel
	shadow        []float64 // how dark the ground is, if there is one
	scale         float64   // pixels per millimetre
	midX, midY    float64   // what is in the middle of the picture
}

// place turns a point of the model into one of the picture and its depth.
func (v *view) place(p Vec, cam Camera) Vec {
	return Vec{
		(p.Dot(cam.right)-v.midX)*v.scale + float64(v.width)/2,
		float64(v.height)/2 - (p.Dot(cam.up)-v.midY)*v.scale,
		p.Dot(cam.toward) * v.scale,
	}
}

// aim points the camera so that all of the bodies fit into the picture.
func aim(bodies []Body, cam Camera, width, height int) *view {
	width, height = width*supersample, height*supersample
	v := &view{width: width, height: height, pixels: make([]pixel, width*height)}
	for i := range v.pixels {
		v.pixels[i].depth = math.Inf(-1)
	}
	lo, hi := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, b := range bodies {
		for _, p := range b.Points {
			x, y := p.Dot(cam.right), p.Dot(cam.up)
			lo[0], lo[1], hi[0], hi[1] = min(lo[0], x), min(lo[1], y), max(hi[0], x), max(hi[1], y)
		}
	}
	const margin = 0.8
	v.scale = margin * min(float64(width)/max(hi[0]-lo[0], 1e-6), float64(height)/max(hi[1]-lo[1], 1e-6))
	v.midX, v.midY = (lo[0]+hi[0])/2, (lo[1]+hi[1])/2
	return v
}

func (v *view) fill(b Body, id int16, cam Camera, cut *Section) {
	normals, flat := b.Normals(), make([]Vec, len(b.Points))
	for i, p := range b.Points {
		flat[i] = v.place(p, cam)
	}
	for t := 0; t < len(b.Triangles); t += 3 {
		p, q, r := flat[b.Triangles[t]], flat[b.Triangles[t+1]], flat[b.Triangles[t+2]]
		area := (q[0]-p[0])*(r[1]-p[1]) - (q[1]-p[1])*(r[0]-p[0])
		if area == 0 || (cut == nil && area > 0) {
			continue // edge on, or facing away
		}
		v.cover(p, q, r, area, func(x, y int, wp, wq, wr float64) {
			depth := wp*p[2] + wq*q[2] + wr*r[2]
			at := &v.pixels[y*v.width+x]
			if depth <= at.depth {
				return
			}
			if cut != nil {
				height := wp*b.Corner(t)[cut.Axis] + wq*b.Corner(t + 1)[cut.Axis] + wr*b.Corner(t + 2)[cut.Axis]
				if (height-cut.At)*cam.toward[cut.Axis] > 1e-9 {
					return
				}
			}
			*at = pixel{
				depth: depth, body: id, cut: area > 0,
				normal: normals[t].Scale(wp).Add(normals[t+1].Scale(wq)).Add(normals[t+2].Scale(wr)).Unit(),
			}
		})
	}
}

// cover calls visit for every pixel of a triangle with the shares that its three
// corners have there.
func (v *view) cover(p, q, r Vec, area float64, visit func(x, y int, wp, wq, wr float64)) {
	x0, x1 := int(math.Ceil(min(p[0], q[0], r[0])-0.5)), int(math.Floor(max(p[0], q[0], r[0])-0.5))
	y0, y1 := int(math.Ceil(min(p[1], q[1], r[1])-0.5)), int(math.Floor(max(p[1], q[1], r[1])-0.5))
	for y := max(y0, 0); y <= min(y1, v.height-1); y++ {
		for x := max(x0, 0); x <= min(x1, v.width-1); x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			wq := ((px-p[0])*(r[1]-p[1]) - (py-p[1])*(r[0]-p[0])) / area
			wr := ((q[0]-p[0])*(py-p[1]) - (q[1]-p[1])*(px-p[0])) / area
			if wp := 1 - wq - wr; wp >= 0 && wq >= 0 && wr >= 0 {
				visit(x, y, wp, wq, wr)
			}
		}
	}
}

// ground puts the shadow of the bodies on the plane they stand on.
func (v *view) ground(bodies []Body, cam Camera) {
	floor := math.Inf(1)
	for _, b := range bodies {
		lo, _ := b.Bounds()
		floor = min(floor, lo[2])
	}
	v.shadow = make([]float64, len(v.pixels))
	for _, b := range bodies {
		flat := make([]Vec, len(b.Points))
		for i, p := range b.Points {
			up := p[2] - floor
			flat[i] = v.place(Vec{p[0] + 0.35*up, p[1] + 0.2*up, floor}, cam)
		}
		for t := 0; t < len(b.Triangles); t += 3 {
			p, q, r := flat[b.Triangles[t]], flat[b.Triangles[t+1]], flat[b.Triangles[t+2]]
			if area := (q[0]-p[0])*(r[1]-p[1]) - (q[1]-p[1])*(r[0]-p[0]); area != 0 {
				v.cover(p, q, r, area, func(x, y int, _, _, _ float64) { v.shadow[y*v.width+x] = 1 })
			}
		}
	}
	for range 3 { // three box blurs look like one soft one
		v.shadow = blur(v.shadow, v.width, v.height, v.width/60)
	}
}

// blur averages over a square around every pixel, first along rows and then,
// by turning the picture twice, along columns.
func blur(in []float64, width, height, radius int) []float64 {
	for range 2 {
		out := make([]float64, len(in))
		rows(height, func(y int) {
			line, sum := in[y*width:(y+1)*width], 0.0
			for x := -radius; x < width; x++ {
				if x+radius < width {
					sum += line[x+radius]
				}
				if x-radius > 0 {
					sum -= line[x-radius-1]
				}
				if x >= 0 {
					out[x*height+y] = sum / float64(2*radius+1)
				}
			}
		})
		in, width, height = out, height, width
	}
	return in
}

var (
	paper  = color.NRGBA{250, 249, 246, 255}
	pencil = Vec{0.10, 0.09, 0.08}
	cutRed = Vec{0.80, 0.25, 0.18}
	keyTo  = Vec{-0.45, 0.75, 0.80}.Unit() // the lights, in camera space
	fillTo = Vec{0.85, 0.15, 0.45}.Unit()
)

// shade turns a view into a picture.
func (v *view) shade(bodies []Body, cam Camera) *image.NRGBA {
	colors := make([]Vec, len(bodies)+1)
	for i, b := range bodies {
		colors[i+1] = ParseColor(b.Color)
	}
	fine := make([][4]float64, len(v.pixels))
	rows(v.height, func(y int) {
		for x := range v.width {
			at := v.pixels[y*v.width+x]
			ink := v.edge(x, y)
			if at.body == 0 {
				if v.shadow != nil {
					ink = max(ink, 0.32*v.shadow[y*v.width+x])
				}
				fine[y*v.width+x] = [4]float64{pencil[0], pencil[1], pencil[2], ink}
				continue
			}
			base := colors[at.body]
			if at.cut {
				c := base.Scale(0.35).Add(cutRed.Scale(0.65))
				if (x+y)/(5*supersample)%2 == 0 { // hatched, as on a drawing
					c = c.Scale(0.88)
				}
				base = c
			} else {
				n := Vec{at.normal.Dot(cam.right), at.normal.Dot(cam.up), at.normal.Dot(cam.toward)}
				light := 0.42 + 0.64*max(0, n.Dot(keyTo)) + 0.24*max(0, n.Dot(fillTo)) + 0.06*n[1]
				base = base.Scale(light * (1 - 0.55*v.closeness(x, y)))
				shine := math.Pow(max(0, n.Dot(keyTo.Add(Vec{0, 0, 1}).Unit())), 40) * 0.12
				base = base.Add(Vec{shine, shine, shine})
			}
			base = base.Scale(1 - ink).Add(pencil.Scale(ink))
			fine[y*v.width+x] = [4]float64{base[0], base[1], base[2], 1}
		}
	})
	return v.reduce(fine)
}

// edge says how much of a line runs through a pixel: around bodies, where one
// thing is in front of another, and where a surface has an edge.
func (v *view) edge(x, y int) float64 {
	at := v.pixels[y*v.width+x]
	var ink float64
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= v.width || ny >= v.height {
			continue
		}
		other := v.pixels[ny*v.width+nx]
		switch {
		case other.body != at.body:
			ink = max(ink, 0.8)
		case at.body == 0:
		case other.cut != at.cut:
			ink = max(ink, 0.7)
		case at.cut:
		case at.depth-other.depth > 4*supersample:
			ink = max(ink, 0.6)
		case at.normal.Dot(other.normal) < 0.82:
			ink = max(ink, 0.45)
		}
	}
	return ink
}

// closeness is how much of the surroundings of a pixel stands in front of it, so
// that corners and holes get darker.
func (v *view) closeness(x, y int) float64 {
	const rings, reach = 3, 7 * supersample
	at := v.pixels[y*v.width+x]
	var hidden float64
	for i := range 8 * rings {
		sin, cos := math.Sincos(float64(i)*math.Pi/4 + float64(i/8)*0.4)
		far := float64(reach * (i/8 + 1))
		nx, ny := x+int(cos*far), y+int(sin*far)
		if nx < 0 || ny < 0 || nx >= v.width || ny >= v.height {
			continue
		}
		other := v.pixels[ny*v.width+nx]
		if other.body == 0 {
			continue
		}
		if rise := (other.depth - at.depth) / far; rise > 0.15 && rise < 6 {
			hidden += min(1, rise)
		}
	}
	return hidden / (8 * rings)
}

// reduce averages the fine pixels over the paper.
func (v *view) reduce(fine [][4]float64) *image.NRGBA {
	width, height := v.width/supersample, v.height/supersample
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	back := Vec{linear(paper.R), linear(paper.G), linear(paper.B)}
	rows(height, func(y int) {
		for x := range width {
			var sum Vec
			for i := range supersample * supersample {
				p := fine[(y*supersample+i/supersample)*v.width+x*supersample+i%supersample]
				sum = sum.Add(Vec{p[0], p[1], p[2]}.Scale(p[3])).Add(back.Scale(1 - p[3]))
			}
			sum = sum.Scale(1.0 / (supersample * supersample))
			out.SetNRGBA(x, y, sum.NRGBA())
		}
	})
	return out
}

// rows runs a function for every row of a picture on all processors.
func rows(height int, each func(y int)) {
	var wait sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	for w := range workers {
		wait.Go(func() {
			for y := w; y < height; y += workers {
				each(y)
			}
		})
	}
	wait.Wait()
}

func linear(v uint8) float64 { return math.Pow(float64(v)/255, 2.2) }

func encode(v float64) uint8 { return uint8(math.Pow(min(1, max(0, v)), 1/2.2)*255 + 0.5) }

// NRGBA is a color in light, as ParseColor returns it, for a picture.
func (a Vec) NRGBA() color.NRGBA { return color.NRGBA{encode(a[0]), encode(a[1]), encode(a[2]), 255} }

// ParseColor reads "#rrggbb" into light; anything else is gray.
func ParseColor(s string) Vec {
	if len(s) == 7 && s[0] == '#' {
		if n, err := strconv.ParseUint(s[1:], 16, 32); err == nil {
			return Vec{linear(uint8(n >> 16)), linear(uint8(n >> 8)), linear(uint8(n))}
		}
	}
	return Vec{0.4, 0.4, 0.4}
}
