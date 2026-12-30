package parts

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

const (
	sumSlack  = 0.021 // mm a sum on a drawing can be off by rounding
	landSlack = 0.35  // mm between recommended and computed pads
	padSpace  = 0.1   // mm between two pads
)

// pkg checks the package and the pads that follow from it.
func (c *check) pkg() {
	p := &c.Package
	for _, name := range slices.Sorted(maps.Keys(p.Dims)) {
		c.Judged++
		d := p.Dims[name]
		switch values := d.Values(); {
		case len(values) == 0:
			c.Fault("P-DIM", c.at(name), "this dimension has no value")
		case !slices.IsSorted(values):
			c.Fault("P-DIM", c.at(name), "min, nom and max are out of order")
		case d.Min == nil && d.Max == nil && p.Land == nil && p.IPC != nil && slices.Contains([]string{p.IPC.Foot, p.IPC.Width, p.IPC.SpanX, p.IPC.SpanY}, name):
			c.Add(verdict.Warning, "P-DIM", c.at(name), "there is no tolerance: the pads computed from it come out too small")
		}
	}
	for _, sum := range p.Checks {
		c.Judged++
		if _, wrong := p.sum(sum); wrong != "" {
			c.Fault("P-CHECK", c.at("package.checks"), "%q %s", sum, wrong)
		}
	}
	for _, text := range p.expressions() {
		if e, err := read(text); err == nil && e.typed() {
			c.Fault("P-FOOTPRINT", c.at("package"), "%q has a length typed in: put it into dims with its place in the datasheet, and use its name", text)
		}
	}
	f, err := p.Footprint()
	if err != nil {
		c.Fault("P-FOOTPRINT", c.at("package"), "%s", err)
		return
	}
	c.pads(&f)
	c.outline(&f)
	c.numbering(&f)
	if apart, both := p.apart(); both {
		c.Judged++
		if apart > landSlack {
			c.Fault("P-CROSS", c.at("package"), "the land pattern of the datasheet and the pads computed from the body are %.2f mm apart: one of the two was misread", apart)
		} else {
			c.Add(verdict.Note, "P-CROSS", c.at("package"), "the land pattern and the body agree within %.2f mm", apart)
		}
	}
}

// sum works out a sum such as "L = top + 8*e + bottom". It returns the dimensions
// that are proven by it, or what is wrong.
func (p *Package) sum(text string) (proven map[string]bool, wrong string) {
	left, right, ok := strings.Cut(text, "=")
	if !ok {
		return nil, "must have the form A = B + C"
	}
	var values [2]float64
	proven = map[string]bool{}
	for i, side := range []string{left, right} {
		e, err := read(strings.TrimSpace(side))
		if err != nil {
			return nil, "cannot be read"
		}
		if values[i], err = e.value(p.Dims); err != nil {
			return nil, "cannot be worked out: " + err.Error()
		}
		names := e.names()
		if len(names) == 0 || e.typed() {
			return nil, "proves nothing: each side needs dimensions, and no typed lengths"
		}
		for _, name := range slices.Sorted(maps.Keys(names)) {
			if proven[name] && i == 1 {
				return nil, "proves nothing: " + name + " stands on both sides"
			}
		}
		maps.Copy(proven, names)
	}
	if math.Abs(values[0]-values[1]) > sumSlack {
		return nil, "does not hold, " + strconv.FormatFloat(values[0], 'f', 3, 64) + " is not " + strconv.FormatFloat(values[1], 'f', 3, 64) + ": a dimension was read from the wrong place"
	}
	return proven, ""
}

// apart is how far the recommended pads and the computed ones differ, if the package
// has both.
func (p *Package) apart() (mm float64, both bool) {
	w := &work{dims: p.Dims}
	land, computed := p.landPads(w), p.ipcPads(w)
	if w.err != nil || land == nil || computed == nil {
		return 0, false
	}
	for i, a := range land {
		b := computed[i]
		mm = max(mm, math.Abs(a.At[0]-b.At[0]), math.Abs(a.At[1]-b.At[1]), math.Abs(a.W-b.W)/2, math.Abs(a.H-b.H)/2)
	}
	return mm, true
}

// Unproven lists the dimensions that nothing else on the drawing confirms: no sum,
// and no second way to the same pads.
func (p *Package) Unproven() []string {
	if apart, both := p.apart(); both && apart <= landSlack {
		return nil
	}
	proven := map[string]bool{}
	for _, sum := range p.Checks {
		names, _ := p.sum(sum)
		maps.Copy(proven, names)
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(p.Dims)) {
		if !proven[name] {
			out = append(out, name)
		}
	}
	return out
}

// pads compares the pads with the pins and with each other.
func (c *check) pads(f *Footprint) {
	c.Judged += len(f.Pads)
	padded := map[string]bool{}
	for _, p := range f.Pads {
		if p.Bare {
			continue
		}
		for _, pin := range p.Pins() {
			if padded[pin] = true; c.Pin(pin) == nil {
				c.Fault("P-FOOTPRINT", c.at(pin), "the pad %s has no pin", pin)
			}
		}
	}
	for _, p := range c.Pins {
		if !padded[p.Number] {
			c.Fault("P-FOOTPRINT", c.at(p.Number), "the pin %s (%s) has no pad", p.Number, p.Name)
		}
	}
	for i, a := range f.Pads {
		for _, b := range f.Pads[i+1:] {
			if gap := a.Shape().Gap(b.Shape()); a.Number != b.Number && !a.Bare && !b.Bare && gap < padSpace-1e-4 {
				c.Fault("P-FOOTPRINT", c.at("package"), "the pads %s and %s are %.3f mm apart: a dimension must be wrong", a.Number, b.Number, gap)
			}
		}
	}
}

// outline compares the pads with the common package they claim to be.
func (c *check) outline(f *Footprint) {
	name := c.Package.Standard
	if name == "" {
		return
	}
	o, ok := standard(name)
	if !ok {
		c.Add(verdict.Warning, "P-STD", c.at("package"), "the outline %s is not known here, so nothing was compared; there are %s", name, strings.Join(slices.Sorted(maps.Keys(outlines)), ", "))
		return
	}
	c.Judged++
	if n := len(c.Pins); n != o.pins && n != o.pins+1 { // one more for a thermal pad
		c.Fault("P-STD", c.at("package"), "%s has %d pins, the record has %d", name, o.pins, n)
	}
	w := &work{dims: c.Package.Dims}
	if c.Package.Rows != nil {
		if pitch := w.out(c.Package.Rows.Pitch); w.err == nil && math.Abs(pitch-o.pitch) > 0.011 {
			c.Fault("P-STD", c.at("package"), "%s has a pitch of %v mm, the record says %v", name, o.pitch, pitch)
		}
	}
	outside, inside := 0.0, math.Inf(1)
	for _, p := range f.Pads {
		outside = max(outside, math.Abs(p.At[0])+p.W/2, math.Abs(p.At[1])+p.H/2)
		inside = min(inside, math.Abs(p.At[0])-p.W/2)
	}
	if 2*outside < o.reach.high-0.05 || 2*inside > o.reach.low {
		c.Fault("P-STD", c.at("package"), "the leads of %s reach over %v to %v mm, but the pads go from %.2f to %.2f mm", name, o.reach.low, o.reach.high, 2*inside, 2*outside)
	}
}

// numbering looks for a drawing that was read mirrored: the pins of a chip run
// counter-clockwise seen from above.
func (c *check) numbering(f *Footprint) {
	numbers, counted := map[string]bool{}, 0
	for _, p := range f.Pads {
		if !p.Bare && !numbers[p.Number] {
			numbers[p.Number] = true
			if _, err := strconv.Atoi(p.Number); err == nil {
				counted++
			}
		}
	}
	if len(numbers) > 2 && (c.Kind == "connector" || counted < 3) {
		c.Add(verdict.Look, "P-MIRROR", c.at("package"), "the pin numbers do not run around this part, so nothing here can tell whether its pads are mirrored: compare them with the drawing")
	}
	way := direction(f)
	switch {
	case c.Kind == "connector" || way == around:
	case c.Package.Numbering != nil:
		c.Add(verdict.Look, "P-MIRROR", c.at("package"), "the pins are numbered in an unusual way: compare the pads with the drawing")
	case way == mirrored:
		c.Fault("P-MIRROR", c.at("package"), "the pin numbers run clockwise seen from above: the drawing was read mirrored, it may be a bottom view. If the part really is numbered like this, show it in package.numbering")
	default:
		c.Fault("P-MIRROR", c.at("package"), "the pin numbers do not run around the package: left goes from top to bottom, bottom from left to right, right from bottom to top, top from right to left. If the part really is numbered like this, show it in package.numbering")
	}
}

type way int

const (
	around way = iota // counter-clockwise, or too few pins to tell
	mirrored
	mixed
)

// direction is how the pin numbers go. Pads in the middle and those that share a
// number are left out.
func direction(f *Footprint) way {
	var wide, high float64
	count := map[string]int{}
	for _, p := range f.Pads {
		wide, high = max(wide, math.Abs(p.At[0])), max(high, math.Abs(p.At[1]))
		count[p.Number]++
	}
	type place struct {
		number int
		angle  float64
	}
	var places []place
	for _, p := range f.Pads {
		n, err := strconv.Atoi(p.Number)
		middle := math.Abs(p.At[0]) <= 0.3*wide && math.Abs(p.At[1]) <= 0.3*high
		if err == nil && !p.Bare && !middle && count[p.Number] == 1 {
			places = append(places, place{n, math.Atan2(p.At[1], p.At[0])})
		}
	}
	if len(places) < 3 {
		return around
	}
	slices.SortFunc(places, func(a, b place) int { return cmp.Compare(a.angle, b.angle) })
	up := 0
	for i, p := range places {
		if places[(i+1)%len(places)].number > p.number {
			up++
		}
	}
	switch up {
	case len(places) - 1:
		return around
	case 1:
		return mirrored
	}
	return mixed
}
