package readback

import (
	"math"
	"math/bits"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// pixel is the distance between two points a layer is looked at, in mm.
const pixel = 0.02

// raster is a layer as pixels, one bit each. A pixel is dark when its middle is.
type raster struct {
	w, h, stride int
	bits         []uint64
}

func newRaster(w, h float64) *raster {
	r := &raster{w: int(w/pixel) + 2, h: int(h/pixel) + 2}
	r.stride = (r.w + 63) / 64
	r.bits = make([]uint64, r.stride*r.h)
	return r
}

func (r *raster) row(y int) []uint64 { return r.bits[y*r.stride : (y+1)*r.stride] }

// blank says whether nothing is dark.
func (r *raster) blank() bool {
	return !slices.ContainsFunc(r.bits, func(b uint64) bool { return b != 0 })
}

// span is a row of pixels from x0 to x1, both included.
type span struct{ y, x0, x1 int }

// each calls do for the rows between two heights that a shape covers. reach gives
// the ends of the shape at a height, the first above the second for none.
func (r *raster) each(low, high float64, reach func(y float64) (float64, float64), do func(span)) {
	for y := max(0, int(math.Ceil(low/pixel))); y <= min(r.h-1, int(math.Floor(high/pixel))); y++ {
		if s, ok := r.cut(y, reach); ok {
			do(s)
		}
	}
}

func (r *raster) cut(y int, reach func(y float64) (float64, float64)) (span, bool) {
	a, b := reach(float64(y) * pixel)
	if !(a <= b) {
		return span{}, false
	}
	s := span{y, max(0, int(math.Ceil(a/pixel-1e-9))), min(r.w-1, int(math.Floor(b/pixel+1e-9)))}
	return s, s.x0 <= s.x1
}

// words calls do for the parts of a span in each word, with a mask of its bits.
func (r *raster) words(s span, do func(word *uint64, mask uint64) bool) bool {
	row := r.row(s.y)
	for i := s.x0 / 64; i <= s.x1/64; i++ {
		mask := ^uint64(0)
		if i == s.x0/64 {
			mask <<= uint(s.x0 % 64)
		}
		if i == s.x1/64 {
			mask &= ^uint64(0) >> uint(63-s.x1%64)
		}
		if !do(&row[i], mask) {
			return false
		}
	}
	return true
}

func (r *raster) paint(s span, dark bool) {
	r.words(s, func(word *uint64, mask uint64) bool {
		if dark {
			*word |= mask
		} else {
			*word &^= mask
		}
		return true
	})
}

// count is how many pixels of a span are dark.
func (r *raster) count(s span) int {
	n := 0
	r.words(s, func(word *uint64, mask uint64) bool { n += bits.OnesCount64(*word & mask); return true })
	return n
}

func (r *raster) dark(p geom.Point) bool {
	x, y, ok := r.at(p)
	return ok && r.row(y)[x/64]>>uint(x%64)&1 == 1
}

// at is the pixel of a point; ok is false outside.
func (r *raster) at(p geom.Point) (x, y int, ok bool) {
	x, y = int(math.Round(p[0]/pixel)), int(math.Round(p[1]/pixel))
	return x, y, x >= 0 && y >= 0 && x < r.w && y < r.h
}

// stadium calls do for a line with round ends.
func (r *raster) stadium(a, b geom.Point, radius float64, do func(span)) {
	if a[1] > b[1] {
		a, b = b, a
	}
	d := b.Sub(a)
	side := geom.Point{}
	if length := d.Length(); length > 0 {
		side = geom.Point{-d[1], d[0]}.Scale(radius / length)
	}
	corners := []geom.Point{a.Add(side), a.Sub(side), b.Sub(side), b.Add(side)}
	r.each(a[1]-radius, b[1]+radius, func(y float64) (float64, float64) {
		low, high := crossing(corners, y)
		for _, end := range []geom.Point{a, b} {
			if up := y - end[1]; math.Abs(up) <= radius {
				half := math.Sqrt(radius*radius - up*up)
				low, high = min(low, end[0]-half), max(high, end[0]+half)
			}
		}
		return low, high
	}, do)
}

// crossing is where a convex polygon begins and ends at a height.
func crossing(corners []geom.Point, y float64) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for i, a := range corners {
		b := corners[(i+1)%len(corners)]
		if (a[1] <= y) != (b[1] <= y) {
			x := a[0] + (y-a[1])/(b[1]-a[1])*(b[0]-a[0])
			low, high = min(low, x), max(high, x)
		}
	}
	return low, high
}

func (r *raster) box(b geom.Box, do func(span)) {
	r.each(b.Lo[1]-1e-9, b.Hi[1]+1e-9, func(float64) (float64, float64) { return b.Lo[0], b.Hi[0] }, do)
}

// shape calls do for a shape as pads have it: upright rectangles, and lines with
// round ends.
func (r *raster) shape(s geom.Shape, grow float64, do func(span)) {
	if len(s.Core) > 2 {
		r.box(s.Box().Grow(grow), do)
		return
	}
	if s.Radius+grow > 0 {
		r.stadium(s.Core[0], s.Core[len(s.Core)-1], s.Radius+grow, do)
	}
}

// area calls do for the inside of a ring.
func (r *raster) area(ring []geom.Point, do func(span)) {
	box := geom.RingBox(ring)
	first := max(0, int(math.Ceil(box.Lo[1]/pixel)))
	rows := make([][]float64, max(0, min(r.h-1, int(math.Floor(box.Hi[1]/pixel)))-first+1))
	for i, a := range ring {
		b := ring[(i+1)%len(ring)]
		if a[1] > b[1] {
			a, b = b, a
		}
		for y := max(first, int(math.Ceil(a[1]/pixel))); y-first < len(rows); y++ {
			at := float64(y) * pixel
			if at >= b[1] {
				break
			}
			rows[y-first] = append(rows[y-first], a[0]+(at-a[1])/(b[1]-a[1])*(b[0]-a[0]))
		}
	}
	for i, ends := range rows {
		slices.Sort(ends)
		for j := 1; j < len(ends); j += 2 {
			if s, ok := r.cut(first+i, func(float64) (float64, float64) { return ends[j-1], ends[j] }); ok {
				do(s)
			}
		}
	}
}

// expose draws a plot.
func (p *plot) expose(w, h float64) *raster {
	r := newRaster(w, h)
	for _, o := range p.objects {
		do := func(s span) { r.paint(s, o.dark) }
		at := o.reach[0]
		switch {
		case o.kind == area:
			r.area(o.reach, do)
		case o.kind == line:
			r.stadium(at, o.reach[1], o.tool.w/2, do)
		case o.tool.form == 'R':
			r.box(geom.Around(at, o.tool.w, o.tool.h), do)
		default:
			long := geom.Point{max(0, o.tool.w-o.tool.h) / 2, max(0, o.tool.h-o.tool.w) / 2}
			r.stadium(at.Sub(long), at.Add(long), min(o.tool.w, o.tool.h)/2, do)
		}
	}
	return r
}

// overlap counts the pixels that are dark in both.
func (r *raster) overlap(o *raster) int {
	n := 0
	for i, b := range r.bits {
		n += bits.OnesCount64(b & o.bits[i])
	}
	return n
}

// shrunk is the layer without a rim of some pixels. What falls apart was held
// together by a neck.
func (r *raster) shrunk(rim int) *raster {
	out := &raster{r.w, r.h, r.stride, slices.Clone(r.bits)}
	from := make([]uint64, len(r.bits))
	for step := range rim {
		copy(from, out.bits)
		diagonal := step%2 == 1 // by turns, so that the rim is about as deep in all directions
		for y := range r.h {
			row := out.row(y)
			if y == 0 || y == r.h-1 {
				clear(row)
				continue
			}
			here, below, above := from[y*r.stride:(y+1)*r.stride], from[(y-1)*r.stride:y*r.stride], from[(y+1)*r.stride:(y+2)*r.stride]
			for i := range row {
				keep := here[i] & below[i] & above[i] & shifted(here, i)
				if diagonal {
					keep &= shifted(below, i) & shifted(above, i)
				}
				row[i] = keep
			}
		}
	}
	return out
}

// shifted has a bit where both neighbours in the row are dark.
func shifted(row []uint64, i int) uint64 {
	left, right := row[i]<<1, row[i]>>1
	if i > 0 {
		left |= row[i-1] >> 63
	}
	if i+1 < len(row) {
		right |= row[i+1] << 63
	}
	return left & right
}
