package parts

import (
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
)

// Chips are the sizes of resistors and capacitors.
var Chips = []string{"0402", "0603", "0805", "1206", "1210"}

// chips are the pads and bodies by size: the distance of a pad from the middle, its
// size, and the size of the body.
var chips = map[string][5]float64{
	"0402": {0.5, 0.55, 0.6, 1.0, 0.5},
	"0603": {0.8, 0.8, 0.95, 1.6, 0.8},
	"0805": {0.95, 1.05, 1.4, 2.0, 1.25},
	"1206": {1.5, 1.15, 1.8, 3.2, 1.6},
	"1210": {1.5, 1.15, 2.7, 3.2, 2.5},
}

// Screws are the holes there are, and what is drilled for them.
var Screws = map[string]float64{"M2": 2.2, "M2.5": 2.7, "M3": 3.2}

const pinPitch = 2.54

// Chip is the footprint of a resistor or a capacitor.
func Chip(size string) (Footprint, bool) {
	c, ok := chips[size]
	pad := func(number string, x float64) Pad {
		return Pad{Number: number, At: geom.Point{x, 0}, W: c[1], H: c[2], Form: Rect, Paste: 1}
	}
	margin := 0.25
	if size == "0402" {
		margin = 0.15
	}
	return finish([]Pad{pad("1", -c[0]), pad("2", c[0])}, geom.Around(geom.Point{}, c[3], c[4]), margin), ok
}

// Header is a row of pins, the first one on top.
func Header(pins int) Footprint {
	length := float64(pins-1) * pinPitch
	pads := make([]Pad, pins)
	for i := range pads {
		pads[i] = Pad{Number: strconv.Itoa(i + 1), At: geom.Point{0, snap(length/2 - float64(i)*pinPitch)}, W: 1.7, H: 1.7, Form: Round, Drill: [2]float64{1, 1}}
	}
	pads[0].Form = Rect
	return finish(pads, geom.Around(geom.Point{}, pinPitch, length+pinPitch), 0.25)
}

// TestPoint is a bare round pad.
func TestPoint() Footprint {
	return finish([]Pad{{Number: "1", W: 1.5, H: 1.5, Form: Round}}, geom.Around(geom.Point{}, 1.5, 1.5), 0.25)
}

// ScrewHole keeps the space of the screw's head free of copper.
func ScrewHole(screw string) (Footprint, bool) {
	d, ok := Screws[screw]
	head := geom.Around(geom.Point{}, 2*d, 2*d)
	out := finish([]Pad{{W: d, H: d, Form: Round, Drill: [2]float64{d, d}, Bare: true}}, head, 0)
	out.Keepout = []geom.Box{head}
	return out, ok
}

// Slot is milled through the board, for example to keep heat away from a sensor.
func Slot(length, width float64) Footprint {
	return finish([]Pad{{W: length, H: width, Form: Oval, Drill: [2]float64{length, width}, Bare: true}}, geom.Around(geom.Point{}, length, width), 0.2)
}

// outline is a common package: the distance over its leads, their pitch and the
// number of pins. It is a second witness for what was read from a drawing.
type outline struct {
	pins  int
	reach limits
	pitch float64
}

var outlines = map[string]outline{
	"SOT-23-3": {3, limits{2.1, 2.64}, 0.95}, "SOT-23-5": {5, limits{2.6, 3.0}, 0.95}, "SOT-23-6": {6, limits{2.6, 3.0}, 0.95},
	"SOT-223": {4, limits{6.7, 7.3}, 2.3}, "SOT-89": {4, limits{3.94, 4.25}, 1.5},
	"SOT-353": {5, limits{1.8, 2.4}, 0.65}, "SOT-363": {6, limits{1.8, 2.4}, 0.65}, "SOT-563": {6, limits{1.5, 1.7}, 0.5},
	"SOIC-8": {8, limits{5.8, 6.2}, 1.27}, "SOIC-14": {14, limits{5.8, 6.2}, 1.27}, "SOIC-16": {16, limits{5.8, 6.2}, 1.27},
	"TSSOP-8": {8, limits{6.2, 6.6}, 0.65}, "TSSOP-14": {14, limits{6.2, 6.6}, 0.65}, "TSSOP-16": {16, limits{6.2, 6.6}, 0.65}, "TSSOP-20": {20, limits{6.2, 6.6}, 0.65},
	"LQFP-32": {32, limits{8.8, 9.2}, 0.8}, "LQFP-48": {48, limits{8.8, 9.2}, 0.5}, "LQFP-64": {64, limits{11.8, 12.2}, 0.5}, "LQFP-100": {100, limits{15.8, 16.2}, 0.5},
}

// standard finds an outline by name.
func standard(name string) (outline, bool) {
	o, ok := outlines[strings.ToUpper(name)]
	return o, ok
}
