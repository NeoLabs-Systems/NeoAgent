package look

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
)

// The drawing of the circuit is a sheet of groups: a larger part with the names of
// its pins, and below it the resistors and capacitors that serve it. Nets are named
// where they end instead of being drawn across the sheet. One unit is the height of
// a text; y points up.

// sketcher draws the circuit of a board.
type sketcher struct {
	Board
	ground int
	rails  []bool // by net: whether it is a supply
	used   []bool // by component: already drawn
}

// How far apart things are.
const (
	rowGap    = 2.0
	columnGap = 2.0
	framePad  = 1.4
	groupGap  = 1.2
)

// The shapes of a sheet, as width by height.
const (
	wide = 1.6
	tall = 0.7
)

// circuit draws all of it on one sheet.
func circuit(b Board) *plan {
	groups := b.groups()
	at, _ := spread(groups, wide)
	out := newPlan()
	for i, g := range groups {
		out.put(g, at[i])
	}
	return out
}

// groups draws the circuit in pieces: each larger part with what serves it.
func (b Board) groups() []*plan {
	s := &sketcher{Board: b, ground: b.Design.Ground(), rails: b.rails(), used: make([]bool, len(b.Design.Comps))}
	return s.groups()
}

// rails says of each net whether it is a supply other than ground.
func (b Board) rails() []bool {
	d := b.Design
	out, ground := make([]bool, len(d.Nets)), d.Ground()
	for i, n := range d.Nets {
		out[i] = i != ground && slices.ContainsFunc(n.Pins, func(p board.Pin) bool {
			t := d.Comps[p.Comp].Type(p.Number)
			return t == parts.PowerIn || t == parts.PowerOut
		})
	}
	for _, supply := range d.Supplies {
		out[supply.Net] = supply.Net != ground
	}
	return out
}

// role orders the groups as current flows: from the plug over the regulator to what
// uses it.
func role(c *board.Comp) int {
	return slices.Index([]string{board.TestPoint, board.Header, "other", "switch", "sensor", "ic", "module", "ldo", "esd", "connector"}, c.Kind)
}

// groups draws each larger part with what serves it.
func (s *sketcher) groups() []*plan {
	var mains []int
	for i := range s.Design.Comps {
		if c := &s.Design.Comps[i]; !s.small(i) && c.Kind != board.Hole && c.Kind != board.Slot {
			mains = append(mains, i)
		}
	}
	slices.SortStableFunc(mains, func(a, b int) int { return role(&s.Design.Comps[b]) - role(&s.Design.Comps[a]) })
	columns := map[int][]*plan{}
	for _, l := range s.ladders() {
		main := s.served(l, mains)
		columns[main] = append(columns[main], s.ladder(l))
	}
	var out []*plan
	for _, main := range append(mains, board.NoComp) {
		if main != board.NoComp || len(columns[main]) > 0 {
			out = append(out, s.group(main, columns[main]))
		}
	}
	return out
}

// small says whether a component has two ends and is drawn as a symbol.
func (s *sketcher) small(i int) bool {
	c := &s.Design.Comps[i]
	return c.Kind != board.Header && len(c.Pins()) == 2
}

// group frames a part and the columns that belong to it.
func (s *sketcher) group(main int, columns []*plan) *plan {
	inside, room := newPlan(), 24.0
	top := 0.0
	if main != board.NoComp {
		inside.put(s.block(main), geom.Point{})
		room = max(room, inside.box.W())
		top = inside.box.Lo[1] - rowGap
	}
	x, low := 0.0, top
	for _, c := range columns {
		if x > 0 && x+c.box.W() > room {
			x, top = 0, low-rowGap
		}
		inside.put(c, geom.Point{x, top})
		x += c.box.W() + columnGap
		low = min(low, top-c.box.H())
	}
	out := newPlan()
	out.draw(markFrame, inside.box.Grow(framePad).Corners()...)
	out.put(inside, geom.Point{inside.box.Lo[0], inside.box.Hi[1]})
	return out
}

// spread finds places for the groups on a sheet, for their upper left corners: in so
// many columns that all of it shows largest on a sheet of this shape.
func spread(groups []*plan, shape float64) (at path, box geom.Box) {
	least := math.Inf(1)
	for n := range groups {
		places, room := columns(groups, n+1)
		if size := max(room.W()/shape, room.H()); size < least {
			at, box, least = places, room, size
		}
	}
	return at, box
}

// columns puts each group into the column that is the shortest so far.
func columns(groups []*plan, n int) (at path, box geom.Box) {
	column, high, wide := make([]int, len(groups)), make([]float64, n), make([]float64, n)
	at = make(path, len(groups))
	for i, g := range groups {
		c := 0
		for k := range high {
			if high[k] < high[c]-1e-9 {
				c = k
			}
		}
		column[i], at[i][1] = c, -high[c]
		high[c] += g.box.H() + groupGap
		wide[c] = max(wide[c], g.box.W())
	}
	box = geom.Nothing()
	for i, g := range groups {
		for _, w := range wide[:column[i]] {
			at[i][0] += w + groupGap
		}
		box = box.Join(geom.Box{Lo: at[i].Sub(geom.Point{0, g.box.H()}), Hi: at[i].Add(geom.Point{g.box.W(), 0})})
	}
	return at, box
}

// row is a connection of a block: pins that have the same name and the same net.
type row struct {
	name    string
	numbers []string
	kind    parts.PinType
	net     int
}

// rows lists the connections of a component, supplies first and ground last.
func (s *sketcher) rows(comp int) []row {
	c := &s.Design.Comps[comp]
	var out []row
	for _, number := range c.Pins() {
		r := row{numbers: []string{number}, kind: c.Type(number), net: s.Design.NetOf(board.Pin{Comp: comp, Number: number})}
		if p := c.Pin(number); p != nil && p.Name != number {
			r.name = p.Name
		}
		same := func(o row) bool { return o.name == r.name && o.net == r.net && r.name != "" }
		if i := slices.IndexFunc(out, same); i >= 0 {
			out[i].numbers = append(out[i].numbers, number)
			continue
		}
		out = append(out, r)
	}
	slices.SortStableFunc(out, func(a, b row) int { return s.weight(a) - s.weight(b) })
	return out
}

func (s *sketcher) weight(r row) int {
	switch {
	case r.net == board.NoNet:
		return 2
	case r.net == s.ground:
		return 3
	case s.rails[r.net]:
		return 0
	}
	return 1
}

// sides splits the connections: in on the left, out on the right.
func (s *sketcher) sides(comp int) (left, right []row) {
	kind := s.Design.Comps[comp].Kind
	for _, r := range s.rows(comp) {
		switch r.kind {
		case parts.PowerOut, parts.Output, parts.OpenDrain, parts.Both, parts.NoConnect:
			right = append(right, r)
		default:
			if kind == board.Header || kind == "connector" {
				right = append(right, r)
			} else {
				left = append(left, r)
			}
		}
	}
	if more := (len(right) - len(left)) / 2; more > 1 && len(left) > 0 && len(right) > 5 {
		left = append(left, right[len(right)-more:]...)
		right = right[:len(right)-more]
		slices.SortStableFunc(left, func(a, b row) int { return s.weight(a) - s.weight(b) })
	}
	return left, right
}

const (
	pinSize    = 0.8
	numberSize = 0.62
)

// block draws a part as a box with its pins.
func (s *sketcher) block(comp int) *plan {
	c := &s.Design.Comps[comp]
	left, right := s.sides(comp)
	names := func(rows []row) (long float64) {
		for _, r := range rows {
			long = max(long, ink.Width(r.name, pinSize))
		}
		return long
	}
	p := newPlan()
	p.comp = comp
	wide := max(3.2, names(left)+names(right)+3)
	high := rowGap * (float64(max(len(left), len(right))) + 0.2)
	p.draw(markBody, geom.Box{Lo: geom.Point{0, -high}, Hi: geom.Point{wide, 0}}.Corners()...)
	p.write(markRef, c.Ref, 0, 1.1, 1.1, 1)
	p.write(markValue, title(c), ink.Width(c.Ref, 1.1)+1, 1, 0.85, 1)
	for i, r := range left {
		s.pin(p, r, geom.Point{0, -rowGap * (float64(i) + 0.6)}, -1, stub(left), i+1 < len(left))
	}
	for i, r := range right {
		s.pin(p, r, geom.Point{wide, -rowGap * (float64(i) + 0.6)}, 1, stub(right), i+1 < len(right))
	}
	return p
}

// title is what a part is called besides its name.
func title(c *board.Comp) string {
	if c.Record != nil {
		return c.Record.MPN
	}
	return c.Text
}

// stub is how long the lines of a side are, so that the numbers fit above them.
func stub(rows []row) float64 {
	long := 1.6
	for _, r := range rows {
		long = max(long, ink.Width(r.label(), numberSize)+0.6)
	}
	return long
}

// label lists the numbers of the pins, or counts them if they are many.
func (r row) label() string {
	if len(r.numbers) > 4 {
		return strings.Join(r.numbers[:3], " ") + " ..."
	}
	return strings.Join(r.numbers, " ")
}

// pin draws a connection that leaves a block to one side, with what it goes to. Those
// to ground come last, so if there is more after one, it is ground too.
func (s *sketcher) pin(p *plan, r row, at geom.Point, side int, long float64, more bool) {
	out := float64(side)
	end := at.Add(geom.Point{out * long, 0})
	p.net = r.net
	defer func() { p.net = board.NoNet }()
	p.draw(markWire, at, end)
	p.write(markPin, r.name, at[0]-0.5*out, at[1], pinSize, -side)
	p.write(markNumber, r.label(), at[0]+out*long/2, at[1]+0.62, numberSize, 0)
	switch {
	case r.net == board.NoNet:
		const arm = 0.35
		p.draw(markLine, end.Add(geom.Point{-arm, -arm}), end.Add(geom.Point{arm, arm}))
		p.draw(markLine, end.Add(geom.Point{-arm, arm}), end.Add(geom.Point{arm, -arm}))
	case r.net == s.ground && more:
		p.draw(markWire, end, end.Sub(geom.Point{0, rowGap}))
	case r.net == s.ground:
		p.earth(end)
	default:
		s.tag(p, r.net, end.Add(geom.Point{0.45 * out, 0}), side)
	}
}

// tag names a net.
func (s *sketcher) tag(p *plan, net int, at geom.Point, side int) {
	kind := markTag
	if s.rails[net] {
		kind = markRail
	}
	p.write(kind, s.Design.Nets[net].Name, at[0], at[1], 0.9, side)
}

// earth is the symbol for ground.
func (p *plan) earth(at geom.Point) {
	at[1] -= 0.5
	p.draw(markWire, at.Add(geom.Point{0, 0.5}), at)
	for i, half := range []float64{0.8, 0.5, 0.2} {
		y := at[1] - 0.3*float64(i)
		p.draw(markWire, geom.Point{at[0] - half, y}, geom.Point{at[0] + half, y})
	}
}
