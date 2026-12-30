package cad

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

// camera looks at the model without perspective, so that lengths compare.
type camera struct{ right, up, toward vec }

func lookFrom(azimuth, elevation float64) camera {
	sa, ca := math.Sincos(azimuth * math.Pi / 180)
	se, ce := math.Sincos(elevation * math.Pi / 180)
	right, toward := vec{ca, sa, 0}, vec{sa * ce, -ca * ce, se}
	return camera{right: right, up: toward.cross(right), toward: toward}
}

// The views by the names of the guide. Azimuth 0 looks from the front.
var cameras = map[string]camera{
	"front": lookFrom(0, 0), "right": lookFrom(90, 0), "back": lookFrom(180, 0), "left": lookFrom(270, 0),
	"top": lookFrom(0, 90), "bottom": lookFrom(0, -90),
	"iso": lookFrom(35, 30), "iso-back": lookFrom(215, 30), "iso-below": lookFrom(35, -30),
}

// section cuts the model open: what lies on the camera's side of the plane is
// left away.
type section struct {
	axis int
	at   float64
}

// pixel is what a view found at one point of the picture.
type pixel struct {
	depth  float64
	normal vec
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
func (v *view) place(p vec, cam camera) vec {
	return vec{
		(p.dot(cam.right)-v.midX)*v.scale + float64(v.width)/2,
		float64(v.height)/2 - (p.dot(cam.up)-v.midY)*v.scale,
		p.dot(cam.toward) * v.scale,
	}
}

// look finds what the camera sees of the bodies.
func look(bodies []body, cam camera, cut *section, width, height int) *view {
	width, height = width*supersample, height*supersample
	v := &view{width: width, height: height, pixels: make([]pixel, width*height)}
	for i := range v.pixels {
		v.pixels[i].depth = math.Inf(-1)
	}
	lo, hi := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, b := range bodies {
		for _, p := range b.points {
			x, y := p.dot(cam.right), p.dot(cam.up)
			lo[0], lo[1], hi[0], hi[1] = min(lo[0], x), min(lo[1], y), max(hi[0], x), max(hi[1], y)
		}
	}
	const margin = 0.8
	v.scale = margin * min(float64(width)/max(hi[0]-lo[0], 1e-6), float64(height)/max(hi[1]-lo[1], 1e-6))
	v.midX, v.midY = (lo[0]+hi[0])/2, (lo[1]+hi[1])/2
	for i, b := range bodies {
		v.fill(b, int16(i+1), cam, cut)
	}
	return v
}

func (v *view) fill(b body, id int16, cam camera, cut *section) {
	normals, flat := b.normals(), make([]vec, len(b.points))
	for i, p := range b.points {
		flat[i] = v.place(p, cam)
	}
	for t := 0; t < len(b.triangles); t += 3 {
		p, q, r := flat[b.triangles[t]], flat[b.triangles[t+1]], flat[b.triangles[t+2]]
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
				height := wp*b.corner(t)[cut.axis] + wq*b.corner(t + 1)[cut.axis] + wr*b.corner(t + 2)[cut.axis]
				if (height-cut.at)*cam.toward[cut.axis] > 1e-9 {
					return
				}
			}
			*at = pixel{
				depth: depth, body: id, cut: area > 0,
				normal: normals[t].scale(wp).add(normals[t+1].scale(wq)).add(normals[t+2].scale(wr)).unit(),
			}
		})
	}
}

// cover calls visit for every pixel of a triangle with the shares that its three
// corners have there.
func (v *view) cover(p, q, r vec, area float64, visit func(x, y int, wp, wq, wr float64)) {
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
func (v *view) ground(bodies []body, cam camera) {
	floor := math.Inf(1)
	for _, b := range bodies {
		lo, _ := b.bounds()
		floor = min(floor, lo[2])
	}
	v.shadow = make([]float64, len(v.pixels))
	for _, b := range bodies {
		flat := make([]vec, len(b.points))
		for i, p := range b.points {
			up := p[2] - floor
			flat[i] = v.place(vec{p[0] + 0.35*up, p[1] + 0.2*up, floor}, cam)
		}
		for t := 0; t < len(b.triangles); t += 3 {
			p, q, r := flat[b.triangles[t]], flat[b.triangles[t+1]], flat[b.triangles[t+2]]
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
	pencil = vec{0.10, 0.09, 0.08}
	cutRed = vec{0.80, 0.25, 0.18}
	keyTo  = vec{-0.45, 0.75, 0.80}.unit() // the lights, in camera space
	fillTo = vec{0.85, 0.15, 0.45}.unit()
)

// shade turns a view into a picture.
func (v *view) shade(bodies []body, cam camera) *image.NRGBA {
	colors := make([]vec, len(bodies)+1)
	for i, b := range bodies {
		colors[i+1] = parseColor(b.color)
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
				c := base.scale(0.35).add(cutRed.scale(0.65))
				if (x+y)/(5*supersample)%2 == 0 { // hatched, as on a drawing
					c = c.scale(0.88)
				}
				base = c
			} else {
				n := vec{at.normal.dot(cam.right), at.normal.dot(cam.up), at.normal.dot(cam.toward)}
				light := 0.42 + 0.64*max(0, n.dot(keyTo)) + 0.24*max(0, n.dot(fillTo)) + 0.06*n[1]
				base = base.scale(light * (1 - 0.55*v.closeness(x, y)))
				shine := math.Pow(max(0, n.dot(keyTo.add(vec{0, 0, 1}).unit())), 40) * 0.12
				base = base.add(vec{shine, shine, shine})
			}
			base = base.scale(1 - ink).add(pencil.scale(ink))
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
		case at.normal.dot(other.normal) < 0.82:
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
	back := vec{linear(paper.R), linear(paper.G), linear(paper.B)}
	rows(height, func(y int) {
		for x := range width {
			var sum vec
			for i := range supersample * supersample {
				p := fine[(y*supersample+i/supersample)*v.width+x*supersample+i%supersample]
				sum = sum.add(vec{p[0], p[1], p[2]}.scale(p[3])).add(back.scale(1 - p[3]))
			}
			sum = sum.scale(1.0 / (supersample * supersample))
			out.SetNRGBA(x, y, color.NRGBA{encode(sum[0]), encode(sum[1]), encode(sum[2]), 255})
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

// parseColor reads "#rrggbb"; anything else is gray.
func parseColor(s string) vec {
	if len(s) == 7 && s[0] == '#' {
		if n, err := strconv.ParseUint(s[1:], 16, 32); err == nil {
			return vec{linear(uint8(n >> 16)), linear(uint8(n >> 8)), linear(uint8(n))}
		}
	}
	return vec{0.4, 0.4, 0.4}
}
