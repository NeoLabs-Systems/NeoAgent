package readback

import (
	"math"
	"math/bits"
	"sort"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// sets are numbers that are joined into groups.
type sets []int32

func newSets(n int) sets {
	s := make(sets, n)
	for i := range s {
		s[i] = int32(i)
	}
	return s
}

func (s sets) find(i int32) int32 {
	for s[i] != i {
		s[i] = s[s[i]]
		i = s[i]
	}
	return i
}

func (s sets) join(a, b int32) {
	a, b = s.find(a), s.find(b)
	s[max(a, b)] = min(a, b)
}

// run is a stretch of dark pixels in a row, from x0 to x1, and the area it is in.
type run struct{ x0, x1, area int32 }

// areas are the connected pieces of a layer.
type areas struct {
	*raster
	runs  []run
	first []int // the first run of each row, and one more
	count int
}

// find takes a layer apart. The numbers of its areas start at from. Pixels that touch
// at a corner belong together where corners says so.
func (r *raster) find(from int, corners bool) *areas {
	a := &areas{raster: r, first: make([]int, r.h+1)}
	for y := range r.h {
		a.first[y] = len(a.runs)
		a.runs = appendRuns(a.runs, r.row(y))
	}
	a.first[r.h] = len(a.runs)
	same := newSets(len(a.runs))
	reach := int32(0)
	if corners {
		reach = 1
	}
	for y := 1; y < r.h; y++ {
		i, end := a.first[y-1], a.first[y]
		for j := end; j < a.first[y+1]; {
			switch above, here := a.runs[i:end], a.runs[j]; {
			case len(above) == 0:
				j = a.first[y+1]
			case above[0].x1+reach < here.x0:
				i++
			case here.x1+reach < above[0].x0:
				j++
			default:
				same.join(int32(i), int32(j))
				if above[0].x1 < here.x1 {
					i++
				} else {
					j++
				}
			}
		}
	}
	number := make([]int32, len(a.runs))
	for i := range a.runs {
		root := same.find(int32(i)) // the first run of an area, so it has its number already
		if root == int32(i) {
			number[i] = int32(from + a.count)
			a.count++
		}
		a.runs[i].area = number[root]
	}
	return a
}

func appendRuns(runs []run, row []uint64) []run {
	start := int32(-1)
	for i, word := range row {
		for x := 0; x < 64; {
			rest := word >> uint(x)
			if start < 0 {
				skip := bits.TrailingZeros64(rest)
				if skip == 64 {
					break
				}
				x += skip
				start = int32(i*64 + x)
				continue
			}
			dark := bits.TrailingZeros64(^rest) // counts what the shift brought in as well
			if x+dark >= 64 {
				break
			}
			x += dark
			runs = append(runs, run{x0: start, x1: int32(i*64+x) - 1})
			start = -1
		}
	}
	if start >= 0 {
		runs = append(runs, run{x0: start, x1: int32(len(row)*64) - 1})
	}
	return runs
}

// in lists the runs that share pixels with a span.
func (a *areas) in(s span) []run {
	row := a.runs[a.first[s.y]:a.first[s.y+1]]
	from := sort.Search(len(row), func(i int) bool { return int(row[i].x1) >= s.x0 })
	to := from
	for to < len(row) && int(row[to].x0) <= s.x1 {
		to++
	}
	return row[from:to]
}

const nowhere = int32(-1)

// area is the one at a point.
func (a *areas) area(p geom.Point) int32 {
	if x, y, ok := a.at(p); ok {
		if found := a.in(span{y, x, x}); len(found) > 0 {
			return found[0].area
		}
	}
	return nowhere
}

// gap finds the smallest distance below a limit between areas that belong to
// different groups, and where it is.
func (a *areas) gap(limit float64, group func(area int32) int32) (float64, geom.Point) {
	best, where := math.Inf(1), geom.Point{}
	rows := int(limit / pixel)
	for y := range a.h {
		for i := a.first[y]; i < a.first[y+1]; i++ {
			here := a.runs[i]
			look := func(there run, up int) {
				across := max(0, there.x0-here.x1, here.x0-there.x1)
				d := math.Hypot(float64(across), float64(up)) * pixel
				if d < best && d < limit && group(here.area) != group(there.area) {
					best = d
					where = geom.Point{float64(max(here.x0, there.x0)) * pixel, (float64(y) + float64(up)/2) * pixel}
				}
			}
			if i+1 < a.first[y+1] {
				look(a.runs[i+1], 0)
			}
			for up := 1; up <= rows && y+up < a.h; up++ {
				for _, there := range a.in(span{y + up, int(here.x0) - rows, int(here.x1) + rows}) {
					look(there, up)
				}
			}
		}
	}
	return best, where
}
