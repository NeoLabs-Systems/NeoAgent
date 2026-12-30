// Package circuit judges a design by its circuit alone, before anything is placed:
// which voltages and currents there are, and whether every part gets what its
// datasheet asks for.
package circuit

import (
	"fmt"
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// Study is what follows from the circuit alone. All values are for the worst case
// that the declared supplies, the loads and the datasheets allow.
type Study struct {
	// Volts is the voltage against ground of each net that is a supply: ground
	// itself, what comes from outside, what a regulator makes of it, and what a small
	// series resistor lets through. It is not Known for signals.
	Volts []Range
	// Amps is the current that flows through each supply net at most, all of its
	// loads together: a track that everything runs through has to carry it. It is 0
	// for signals, whose current is too small to matter, and for ground, whose
	// current returns through the filled area.
	Amps []float64
	// Watts is the most heat each component makes: the loss of a regulator, a
	// resistor or an LED, and everything a chip draws. It is 0 where nothing is known.
	Watts []float64

	design *board.Design
	rails  []rail // by net
	lamps  []lamp // the LEDs
}

// Range is what a voltage can be.
type Range struct {
	Min, Nom, Max float64
	Known         bool
}

// live says whether it is a supply other than ground.
func (r Range) live() bool { return r.Known && r.Max > 0 }

// Analyse works out voltages, currents and heat.
func Analyse(d *board.Design) *Study {
	s := &Study{design: d, Volts: make([]Range, len(d.Nets)), Amps: make([]float64, len(d.Nets)), Watts: make([]float64, len(d.Comps))}
	s.supply()
	for i, r := range s.rails {
		s.Volts[i] = r.Range
	}
	for i, c := range d.Comps {
		if c.Record != nil && c.Record.Kind == "led" {
			s.lamps = append(s.lamps, s.lamp(i))
		}
	}
	s.heat()
	return s
}

// Check judges the circuit.
func (s *Study) Check() *verdict.Report {
	c := &checker{Study: s, Report: verdict.Report{Stage: "circuit"}}
	c.connections()
	c.supplies()
	c.powered()
	c.regulators()
	c.temperatures()
	c.required()
	c.lights()
	c.signals()
	c.passives()
	for i := range s.design.Comps {
		c.usb(i)
	}
	return &c.Report
}

// checker collects what the checks find.
type checker struct {
	*Study
	verdict.Report
}

// net is the net of a pin of a component, board.NoNet for an open one.
func (s *Study) net(comp int, pin string) int {
	return s.design.NetOf(board.Pin{Comp: comp, Number: pin})
}

// nets are the nets of all pins of a part with a name.
func (s *Study) nets(comp int, name string) []int {
	var out []int
	for _, p := range s.design.Comps[comp].Record.Named(name) {
		if n := s.net(comp, p.Number); n != board.NoNet && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

func (s *Study) name(net int) string { return s.design.Nets[net].Name }

// other is the net at the other end of a resistor or a capacitor.
func (s *Study) other(pin board.Pin) int {
	if pin.Number == "1" {
		return s.net(pin.Comp, "2")
	}
	return s.net(pin.Comp, "1")
}

// between lists the components of a kind that connect one of these nets with one
// that passes.
func (s *Study) between(kind string, from []int, to func(net int) bool) []int {
	var out []int
	for i, c := range s.design.Comps {
		if c.Kind != kind {
			continue
		}
		a, b := s.net(i, "1"), s.net(i, "2")
		if a == board.NoNet || b == board.NoNet {
			continue
		}
		if slices.Contains(from, a) && to(b) || slices.Contains(from, b) && to(a) {
			out = append(out, i)
		}
	}
	return out
}

// The values of a message.
func volts(v float64) string { return units.Brief(v, units.Volt) }
func amps(a float64) string  { return units.Brief(a, units.Ampere) }
func ohms(o float64) string  { return units.Brief(o, units.Ohm) }
func watts(w float64) string { return units.Brief(w, units.Watt) }

func celsius(t float64) string { return fmt.Sprintf("%.0f °C", math.Round(t)) }

// source says where a value stands.
func source(r *parts.Record, s parts.Source) string {
	return fmt.Sprintf("datasheet of the %s, page %d", r.MPN, s.Page)
}

// value is a fact in base units, NaN where the record has none.
func value(r *parts.Record, pin *parts.Pin, quantity string, supply float64) float64 {
	if v, ok := r.Value(pin, quantity, supply); ok {
		return v
	}
	return math.NaN()
}

// or is v, or the other one where there is none.
func or(v, other float64) float64 {
	if math.IsNaN(v) {
		return other
	}
	return v
}

// supplied is the voltage of the supply that a pin belongs to.
func (s *Study) supplied(comp int, pin *parts.Pin) Range {
	if pin.Domain == "" {
		return Range{}
	}
	for _, p := range s.design.Comps[comp].Record.Pins {
		if p.Type == parts.PowerIn && (p.Name == pin.Domain || p.Domain == pin.Domain) {
			if n := s.net(comp, p.Number); n != board.NoNet {
				return s.Volts[n]
			}
		}
	}
	return Range{}
}
