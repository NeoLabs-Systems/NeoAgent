package studio

import (
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
)

// triangle is a corner and the two sides that start there.
type triangle struct {
	at, ab, ac vec
	body       int32
	number     int32 // in its body
}

// node is a box of a tree. Its two halves lie behind each other at first; if it has a
// count it is a leaf, and that many triangles start at first.
type node struct {
	middle, half vec // the half is from the middle to the sides
	first, count int32
}

// tree finds the triangles that a ray meets without asking all of them.
type tree struct {
	nodes     []node
	triangles []triangle
}

const (
	leafSize = 4
	bins     = 16
	// aside is how many triangles are worth a goroutine of their own.
	aside = 4096
)

type box struct{ lo, hi vec }

var nothing = box{gray(math.MaxFloat32), gray(-math.MaxFloat32)}

func (b box) with(c box) box {
	return box{vec{min(b.lo.x, c.lo.x), min(b.lo.y, c.lo.y), min(b.lo.z, c.lo.z)}, vec{max(b.hi.x, c.hi.x), max(b.hi.y, c.hi.y), max(b.hi.z, c.hi.z)}}
}

func (b box) surface() float32 {
	d := b.hi.sub(b.lo)
	return d.x*d.y + d.y*d.z + d.z*d.x
}

func (v vec) axis(i int) float32 {
	switch i {
	case 0:
		return v.x
	case 1:
		return v.y
	}
	return v.z
}

func (t *triangle) box() box {
	b, c := t.at.add(t.ab), t.at.add(t.ac)
	return box{t.at, t.at}.with(box{b, b}).with(box{c, c})
}

// leaf is what the tree is built from: a triangle by its number, and where it is.
type leaf struct {
	box    box
	middle vec
	of     int32
}

func newTree(triangles []triangle) *tree {
	leaves := make([]leaf, len(triangles))
	for i := range triangles {
		b := triangles[i].box()
		leaves[i] = leaf{b, b.lo.add(b.hi).scale(0.5), int32(i)}
	}
	t := &tree{nodes: make([]node, max(2, 2*len(triangles))), triangles: make([]triangle, len(triangles))}
	if len(leaves) > 0 {
		t.build(0, 2, leaves, 0)
	}
	for i, l := range leaves {
		t.triangles[i] = triangles[l.of]
	}
	return t
}

// build fills in a node. The nodes below it have their place from free on, and its
// leaves start at first.
func (t *tree) build(at, free int32, leaves []leaf, first int32) {
	all, middles := nothing, nothing
	for i := range leaves {
		all = all.with(leaves[i].box)
		middles = middles.with(box{leaves[i].middle, leaves[i].middle})
	}
	n := &t.nodes[at]
	n.middle, n.half = all.lo.add(all.hi).scale(0.5), all.hi.sub(all.lo).scale(0.5000001)
	half := split(leaves, all, middles)
	if half == 0 {
		n.first, n.count = first, int32(len(leaves))
		return
	}
	// n triangles have at most 2n-2 nodes below the first.
	n.first = free
	right := free + 2 + 2*int32(half) - 2
	if len(leaves) < aside {
		t.build(free, free+2, leaves[:half], first)
		t.build(free+1, right, leaves[half:], first+int32(half))
		return
	}
	var both parallel.Group
	both.Go(func() { t.build(free, free+2, leaves[:half], first) })
	both.Go(func() { t.build(free+1, right, leaves[half:], first+int32(half)) })
	both.Wait()
}

// split sorts the leaves into two halves that rays meet as seldom as possible, and
// returns the size of the first. 0 is better left whole.
func split(leaves []leaf, all, middles box) int {
	if len(leaves) <= 1 {
		return 0
	}
	best, axis, where := float32(len(leaves))*all.surface(), -1, 0
	for k := range 3 {
		lo, wide := middles.lo.axis(k), middles.hi.axis(k)-middles.lo.axis(k)
		if wide <= 0 {
			continue
		}
		var boxes [bins]box
		var counts [bins]int
		for i := range boxes {
			boxes[i] = nothing
		}
		for i := range leaves {
			b := bin(leaves[i].middle.axis(k), lo, wide)
			boxes[b], counts[b] = boxes[b].with(leaves[i].box), counts[b]+1
		}
		var right [bins]float32
		sum, count := nothing, 0
		for b := bins - 1; b > 0; b-- {
			sum, count = sum.with(boxes[b]), count+counts[b]
			if count > 0 {
				right[b] = sum.surface() * float32(count)
			}
		}
		sum, count = nothing, 0
		for b := range bins - 1 {
			sum, count = sum.with(boxes[b]), count+counts[b]
			if count == 0 || count == len(leaves) {
				continue
			}
			if cost := 0.5*all.surface() + sum.surface()*float32(count) + right[b+1]; cost < best {
				best, axis, where = cost, k, b
			}
		}
	}
	if axis < 0 {
		if len(leaves) <= leafSize {
			return 0
		}
		return len(leaves) / 2 // all in one place
	}
	lo, wide := middles.lo.axis(axis), middles.hi.axis(axis)-middles.lo.axis(axis)
	first := 0
	for i := range leaves {
		if bin(leaves[i].middle.axis(axis), lo, wide) <= where {
			leaves[first], leaves[i] = leaves[i], leaves[first]
			first++
		}
	}
	return first
}

func bin(at, lo, wide float32) int { return min(bins-1, int((at-lo)/wide*bins)) }

// hit is where a ray meets a triangle: how far along the ray, and how far along the
// two sides of the triangle.
type hit struct {
	far, u, v float32
	triangle  int32 // -1 for none
}

// line is a ray prepared for boxes: what its steps along x, y and z are divided by, and
// where it starts in those steps.
type line struct{ over, size, start vec }

func newLine(from, toward vec) line {
	over := func(step float32) float32 {
		if abs(step) < 1e-9 {
			return 1e9
		}
		return 1 / step
	}
	steps := vec{over(toward.x), over(toward.y), over(toward.z)}
	return line{over: steps, size: vec{abs(steps.x), abs(steps.y), abs(steps.z)}, start: from.mul(steps)}
}

// into is when a ray enters a box, or a far number if it misses it or only meets it
// after limit.
func (n *node) into(l *line, limit float32) float32 {
	x, y, z := n.middle.x*l.over.x-l.start.x, n.middle.y*l.over.y-l.start.y, n.middle.z*l.over.z-l.start.z
	dx, dy, dz := n.half.x*l.size.x, n.half.y*l.size.y, n.half.z*l.size.z
	near, far := x-dx, x+dx
	if v := y - dy; v > near {
		near = v
	}
	if v := z - dz; v > near {
		near = v
	}
	if v := y + dy; v < far {
		far = v
	}
	if v := z + dz; v < far {
		far = v
	}
	if near > far || far < 0 || near > limit {
		return math.MaxFloat32
	}
	return near
}

// visit calls each for the triangles that a ray meets before limit, the near ones
// first as far as possible. each returns the new limit; 0 ends it.
func (t *tree) visit(from, toward vec, limit float32, each func(h hit) float32) {
	l := newLine(from, toward)
	var stack [64]int32
	var nears [64]float32
	depth, at := 0, int32(0)
	if len(t.triangles) == 0 || t.nodes[0].into(&l, limit) == math.MaxFloat32 {
		return
	}
	for {
		n := &t.nodes[at]
		if n.count == 0 {
			a, b := n.first, n.first+1
			nearA, nearB := t.nodes[a].into(&l, limit), t.nodes[b].into(&l, limit)
			if nearA > nearB {
				a, b, nearA, nearB = b, a, nearB, nearA
			}
			if nearA != math.MaxFloat32 {
				if nearB != math.MaxFloat32 {
					stack[depth&63], nears[depth&63] = b, nearB
					depth++
				}
				at = a
				continue
			}
		} else {
			for i := n.first; i < n.first+n.count; i++ {
				s := &t.triangles[i]
				p := toward.cross(s.ac)
				turned := s.ab.dot(p)
				if turned == 0 {
					continue
				}
				turned = 1 / turned
				d := from.sub(s.at)
				u := d.dot(p) * turned
				if u < 0 || u > 1 {
					continue
				}
				q := d.cross(s.ab)
				v := toward.dot(q) * turned
				if v < 0 || u+v > 1 {
					continue
				}
				if far := s.ac.dot(q) * turned; far > 0 && far < limit {
					if limit = each(hit{far, u, v, i}); limit == 0 {
						return
					}
				}
			}
		}
		for {
			if depth == 0 {
				return
			}
			depth--
			if nears[depth&63] < limit {
				at = stack[depth&63]
				break
			}
		}
	}
}

// nearest is the first triangle that a ray meets.
func (t *tree) nearest(from, toward vec, limit float32) hit {
	out := hit{far: limit, triangle: -1}
	t.visit(from, toward, limit, func(h hit) float32 {
		out = h
		return h.far
	})
	return out
}
