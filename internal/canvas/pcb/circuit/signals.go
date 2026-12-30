package circuit

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// tap is a pin of a part on a signal.
type tap struct {
	comp   int
	pin    *parts.Pin
	record *parts.Record
	label  string
	supply Range // the pin belongs to
}

// drives says whether the pin can set the level of a net.
func (t *tap) drives() bool {
	return t.pin.Type == parts.Output || t.pin.Type == parts.Both || t.pin.Type == parts.OpenDrain
}

// listens says whether the pin reads the level of a net.
func (t *tap) listens() bool { return t.pin.Type == parts.Input || t.pin.Type == parts.Both }

// pull is a resistor from a signal to a supply or to ground.
type pull struct {
	comp, net int
	ohms      float64
}

// signal is a net that carries no supply.
type signal struct {
	net    int
	taps   []tap
	pulls  []pull
	driven bool
}

// signals checks the levels of everything that is not a supply.
func (c *checker) signals() {
	for n := range c.design.Nets {
		if c.powers(n) {
			continue
		}
		s := c.signal(n)
		for i := range s.taps {
			c.steady(&s, &s.taps[i])
			c.pulled(&s, &s.taps[i])
		}
		for i := range s.taps {
			for j := range s.taps {
				if from, to := &s.taps[i], &s.taps[j]; from.comp != to.comp && from.drives() && to.listens() {
					c.levels(&s, from, to)
				}
			}
		}
		c.bus(&s)
	}
}

func (c *checker) signal(net int) signal {
	d, s := c.design, signal{net: net}
	for _, p := range d.Nets[net].Pins {
		comp := &d.Comps[p.Comp]
		if comp.Kind == board.Resistor {
			if o := c.other(p); o != board.NoNet && c.powers(o) {
				s.pulls = append(s.pulls, pull{p.Comp, o, comp.Value})
			}
		}
		s.driven = s.driven || comp.Kind == board.Header || comp.Kind == "connector" || comp.Kind == "switch"
		if pin := comp.Pin(p.Number); pin != nil {
			s.taps = append(s.taps, tap{p.Comp, pin, comp.Record, d.Label(p), c.supplied(p.Comp, pin)})
		}
	}
	s.driven = s.driven || slices.ContainsFunc(s.taps, func(t tap) bool { return t.drives() })
	return s
}

// steady checks that something sets the level of a pin.
func (c *checker) steady(s *signal, t *tap) {
	switch t.pin.Type {
	case parts.Input:
		c.Judged++
		if !s.driven && len(s.pulls) == 0 {
			c.Fault("E-FLOAT", t.label, "nothing sets the level of this input: it needs a driver, a pull resistor or a supply")
		}
	case parts.OpenDrain:
		c.Judged++
		if !slices.ContainsFunc(s.pulls, func(p pull) bool { return p.net != c.design.Ground() }) {
			c.Fault("E-PULLUP", t.label, "this output can only pull low: it needs a pull-up resistor from %s to its supply", c.name(s.net))
		}
	}
}

// aboveSupply is how far a pin may be above its supply when its datasheet gives no
// other limit: its protection diode starts to conduct there.
const aboveSupply = 0.3

// pulled checks that no resistor lifts a pin above what it takes.
func (c *checker) pulled(s *signal, t *tap) {
	if !t.supply.live() {
		return
	}
	limit, why := t.supply.Max+aboveSupply, "its own supply and 0.3 V"
	if t.pin.Domain != t.pin.Name { // the pin is no supply itself, so a fact of its own name is about it
		for _, key := range []string{t.pin.Name + ".v_max", t.pin.Number + ".v_max", t.pin.Name + ".v_abs_max", t.pin.Number + ".v_abs_max"} {
			if f, ok := t.record.Facts[key]; ok {
				u, _ := units.ParseUnit(f.Unit)
				limit, why = f.Value*u.Scale, source(t.record, f.Cite)
				break
			}
		}
	}
	for _, p := range s.pulls {
		v := c.Volts[p.net]
		if !v.live() {
			continue
		}
		c.Judged++
		if v.Max > limit {
			c.Fault("E-LEVEL", t.label, "%s pulls this pin up to %s on %s, but it takes only %s (%s)", c.design.Comps[p.comp].Ref, volts(v.Max), c.name(p.net), volts(limit), why)
		}
	}
}

// levels checks that a pin understands what another one says.
func (c *checker) levels(s *signal, from, to *tap) {
	if !from.supply.live() || !to.supply.live() {
		return
	}
	c.Judged++
	if from.supply.Max > to.supply.Max+aboveSupply {
		most := value(to.record, to.pin, "v_abs_max", 0)
		if math.IsNaN(most) {
			c.Add(verdict.Gap, "E-LEVEL", to.label, "%s has a higher supply, and the record does not say what this pin survives (v_abs_max)", from.label)
		} else if from.supply.Max > most {
			c.Fault("E-LEVEL", to.label, "%s can drive it to %s, and above %s it is damaged", from.label, volts(from.supply.Max), volts(most))
		}
	}
	// A pull-up sets the high level, whatever the driver can do.
	high := math.NaN()
	for _, p := range s.pulls {
		if v := c.Volts[p.net]; v.live() {
			high = max(or(high, 0), v.Min)
		}
	}
	if math.IsNaN(high) {
		high = value(from.record, from.pin, "voh_min", from.supply.Min)
	}
	low := value(from.record, from.pin, "vol_max", from.supply.Max)
	needs, allows := value(to.record, to.pin, "vih_min", to.supply.Max), value(to.record, to.pin, "vil_max", to.supply.Min)
	switch {
	case math.IsNaN(high) || math.IsNaN(needs):
		c.Add(verdict.Gap, "E-LEVEL", to.label, "nobody knows whether it understands a high level from %s: voh_min of that pin or vih_min of this one is missing, or a pull-up resistor if %s can only pull low", from.label, from.label)
	case high < needs:
		c.Fault("E-LEVEL", to.label, "a high level from %s can be only %s, this pin needs %s", from.label, volts(high), volts(needs))
	}
	switch {
	case math.IsNaN(low) || math.IsNaN(allows):
		c.Add(verdict.Gap, "E-LEVEL", to.label, "nobody knows whether it understands a low level from %s: vol_max of that pin or vil_max of this one is missing", from.label)
	case low > allows:
		c.Fault("E-LEVEL", to.label, "a low level from %s can be %s, this pin needs %s or less", from.label, volts(low), volts(allows))
	}
}

// What the I2C specification says, and what a pin and the tracks are taken to add.
const (
	busSink     = 3e-3    // A that every pin can pull low
	busLow      = 0.4     // V at that current
	busRise     = 1000e-9 // s, at 100 kHz
	busRiseFast = 300e-9  // s, at 400 kHz
	riseFactor  = 0.8473  // from 30 % to 70 % of an RC curve
	pinFarads   = 10e-12
	trackFarads = 20e-12
)

// bus checks the pull-ups of an I2C line: strong enough for the edge, weak enough
// for the pins. The line is recognised by its name.
func (c *checker) bus(s *signal) {
	name := strings.ToUpper(c.name(s.net))
	if !strings.Contains(name, "SCL") && !strings.Contains(name, "SDA") {
		return
	}
	var conductance, top float64
	for _, p := range s.pulls {
		if v := c.Volts[p.net]; v.live() {
			conductance += 1 / max(p.ohms, 1e-3)
			top = max(top, v.Max)
		}
	}
	if conductance == 0 {
		return // steady and required look for a missing one
	}
	c.Judged++
	farads := trackFarads
	for i := range s.taps {
		farads += or(value(s.taps[i].record, s.taps[i].pin, "c_pin", 0), pinFarads)
	}
	pullup := 1 / conductance
	rise := riseFactor * pullup * farads
	switch net := c.name(s.net); {
	case (top-busLow)*conductance > busSink:
		c.Fault("E-I2C", net, "a pull-up of %s asks for more than the 3 mA that an I2C pin can pull low. 2.2 kΩ to 10 kΩ are usual", ohms(pullup))
	case rise > busRise:
		c.Fault("E-I2C", net, "a pull-up of %s makes the line rise in %s, 1 us is allowed even at 100 kHz. 2.2 kΩ to 10 kΩ are usual", ohms(pullup), units.Brief(rise, units.Second))
	case rise > busRiseFast:
		c.Add(verdict.Note, "E-I2C", net, "the line rises in about %s with %s, which is good for 100 kHz", units.Brief(rise, units.Second), ohms(pullup))
	default:
		c.Add(verdict.Note, "E-I2C", net, "the line rises in about %s with %s, which is good for 400 kHz", units.Brief(rise, units.Second), ohms(pullup))
	}
}
