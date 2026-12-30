// Package board describes a circuit board: the circuit with the wishes for its
// layout, and the layout itself. Everything that makes, checks or draws a board
// reads only these two.
package board

import (
	"fmt"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// Design is what the author wrote, with every name looked up.
type Design struct {
	Name    string
	Version string
	Color   string // of the solder mask
	// Width and Height are zero where the smallest board that works is wanted.
	Width, Height float64
	Corner        float64 // radius
	Ambient       float64 // highest temperature around the board, °C

	Comps    []Comp
	Nets     []Net
	Supplies []Supply
	Loads    []Load
	Unused   []Unused

	Near    []Near
	Away    []Away
	Between []Between
	Edges   map[int]Edge // by component
	Fixed   map[int]Place
	Pairs   [][2]int // nets that run side by side
	Waivers []Waiver

	nets map[Pin]int
}

// The kinds of components without a part record. The others have the kind of theirs.
const (
	Resistor  = "resistor"
	Capacitor = "capacitor"
	Header    = "header"
	TestPoint = "testpoint"
	Hole      = "hole"
	Slot      = "slot"
)

// Comp is one component on the board.
type Comp struct {
	Ref  string // R1
	Kind string
	// ID names the part record; both are empty for the plain kinds.
	ID     string
	Record *parts.Record
	// Text is the value as it was written, or what a header is called.
	Text string
	// Value is the resistance or the capacitance.
	Value float64
	// Volts is the voltage a capacitor may see.
	Volts     float64
	Package   string
	Footprint parts.Footprint
	Line      int // in the source
}

// Pin is a connection of a component.
type Pin struct {
	Comp   int
	Number string
}

// Net is a set of connected pins. Width is that of its tracks, zero for the usual one.
type Net struct {
	Name  string
	Pins  []Pin
	Width float64
}

// Supply is a voltage that comes from outside.
type Supply struct {
	Net           int
	Min, Nom, Max float64
	Amps          float64 // it can deliver
	Why           string
}

// Load is a current that leaves the board.
type Load struct {
	Net  int
	Amps float64
	Why  string
}

// Unused is a pin that is meant to stay open.
type Unused struct {
	Pin Pin
	Why string
}

// Near wants a component close to a pin of another one.
type Near struct {
	Comp int
	To   Pin
	MM   float64
}

// Away wants space between two components.
type Away struct {
	Comp, From int
	MM         float64
}

// Between wants a slot to stand between two components.
type Between struct{ Slot, A, B int }

// Side is an edge of the board.
type Side string

// The sides.
const (
	Left   Side = "left"
	Right  Side = "right"
	Bottom Side = "bottom"
	Up     Side = "top"
)

// Edge wants a component at an edge.
type Edge struct {
	Side Side
	Turn int
	// At is where along the edge, from the lower left; negative for anywhere.
	At     float64
	Center bool
	// Over is how far it reaches over the edge.
	Over float64
}

// Waiver accepts a finding, with a reason.
type Waiver struct{ Rule, At, Why string }

// Comp finds a component by its name.
func (d *Design) Comp(ref string) (int, bool) {
	i := slices.IndexFunc(d.Comps, func(c Comp) bool { return c.Ref == ref })
	return i, i >= 0
}

// Net finds a net by its name.
func (d *Design) Net(name string) (int, bool) {
	i := slices.IndexFunc(d.Nets, func(n Net) bool { return n.Name == name })
	return i, i >= 0
}

// NetOf is the net of a pin, NoNet for an open one.
func (d *Design) NetOf(pin Pin) int {
	if net, ok := d.nets[pin]; ok {
		return net
	}
	return NoNet
}

// NoNet stands for copper that is connected to nothing.
const NoNet = -1

// Connect puts pins on a net, which is made if it does not exist.
func (d *Design) Connect(name string, pins ...Pin) error {
	if name == "" {
		return fmt.Errorf("a net needs a name")
	}
	net, ok := d.Net(name)
	if !ok {
		net = len(d.Nets)
		d.Nets = append(d.Nets, Net{Name: name})
	}
	if d.nets == nil {
		d.nets = map[Pin]int{}
	}
	for _, pin := range pins {
		if other := d.NetOf(pin); other != NoNet && other != net {
			return fmt.Errorf("%s is on the net %s and on the net %s", d.Label(pin), d.Nets[other].Name, name)
		} else if other == NoNet {
			d.nets[pin] = net
			d.Nets[net].Pins = append(d.Nets[net].Pins, pin)
		}
	}
	return nil
}

// Label is how a pin is called: "U1.5(OUT)", or "R1.2" where it has only a number.
func (d *Design) Label(pin Pin) string {
	c := &d.Comps[pin.Comp]
	if p := c.Pin(pin.Number); p != nil && p.Name != p.Number {
		return c.Ref + "." + p.Number + "(" + p.Name + ")"
	}
	return c.Ref + "." + pin.Number
}

// Pin is what the record says about a pin, nil if there is none.
func (c *Comp) Pin(number string) *parts.Pin {
	if c.Record == nil {
		return nil
	}
	return c.Record.Pin(number)
}

// Type is what a pin does; the pins of plain components are passive.
func (c *Comp) Type(number string) parts.PinType {
	if p := c.Pin(number); p != nil {
		return p.Type
	}
	return parts.Passive
}

// Pins lists the numbers of all pins, each once.
func (c *Comp) Pins() []string {
	var out []string
	if c.Record != nil {
		for _, p := range c.Record.Pins {
			out = append(out, p.Number)
		}
		return out
	}
	for _, p := range c.Footprint.Pads {
		if p.Number != "" && !slices.Contains(out, p.Number) {
			out = append(out, p.Number)
		}
	}
	return out
}

// Two says whether the component is a resistor or a capacitor.
func (c *Comp) Two() bool { return c.Kind == Resistor || c.Kind == Capacitor }

// Named finds the pins of a component by name or number.
func (d *Design) Named(comp int, name string) ([]Pin, error) {
	c := &d.Comps[comp]
	var out []Pin
	if c.Record != nil {
		for _, p := range c.Record.Named(name) {
			out = append(out, Pin{comp, p.Number})
		}
	} else if slices.Contains(c.Pins(), name) {
		out = append(out, Pin{comp, name})
	}
	if out == nil {
		have := make([]string, 0, len(c.Pins()))
		for _, n := range c.Pins() {
			if p := c.Pin(n); p != nil && p.Name != n {
				n += "=" + p.Name
			}
			have = append(have, n)
		}
		return nil, fmt.Errorf("%s has no pin %q. Its pins are %v", c.Ref, name, have)
	}
	return out, nil
}

// Ground is the net with the most ground pins, NoNet without one.
func (d *Design) Ground() int {
	best, most := NoNet, 0
	for i, n := range d.Nets {
		count := 0
		for _, p := range n.Pins {
			if d.Comps[p.Comp].Type(p.Number) == parts.Ground {
				count++
			}
		}
		if count > most || best == NoNet && n.Name == "GND" {
			best, most = i, count
		}
	}
	return best
}

// Amount writes the value of a component.
func (c *Comp) Amount() string {
	switch c.Kind {
	case Resistor:
		return units.Write(c.Value, string(units.Ohm))
	case Capacitor:
		return units.Write(c.Value, string(units.Farad))
	}
	return c.Text
}
