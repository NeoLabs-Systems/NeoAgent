package circuit

import (
	"fmt"
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// supplies checks that the sources can deliver what the board takes.
func (c *checker) supplies() {
	d := c.design
	for _, w := range Draws(d) {
		if !w.Known {
			c.Add(verdict.Gap, "E-CURRENT", d.Label(board.Pin{Comp: w.Comp, Number: w.Pin.Number}), "nobody knows how much current this part takes at most: the record lacks %s.i_supply_max", domain(w.Pin))
		}
	}
	for n, r := range c.rails {
		if !r.live() || r.feed != board.NoComp {
			continue // what comes through a resistor is part of the rail before it
		}
		c.Judged++
		switch {
		case c.Amps[n] == 0:
		case r.limit == 0:
			c.Add(verdict.Gap, "E-BUDGET", c.name(n), "everything on this net can take %s, but nobody knows how much %s can deliver", amps(c.Amps[n]), r.source)
		case c.Amps[n] > r.limit:
			c.Fault("E-BUDGET", c.name(n), "everything on this net can take %s, but %s gives at most %s", amps(c.Amps[n]), r.source, amps(r.limit))
		}
	}
	for _, p := range d.Supplies {
		c.Judged++
		name, pins := c.name(p.Net), d.Nets[p.Net].Pins
		if p.Net == d.Ground() {
			c.Fault("E-SUPPLY", name, "this net is ground and cannot be a supply")
		}
		bare := slices.IndexFunc(pins, func(q board.Pin) bool { return d.Comps[q.Comp].Kind == board.Header })
		guarded := slices.ContainsFunc(pins, func(q board.Pin) bool {
			return d.Comps[q.Comp].Kind == "diode" || d.Comps[q.Comp].Kind == "mosfet"
		})
		if bare >= 0 && !guarded {
			c.Add(verdict.Warning, "E-REVERSE", d.Label(pins[bare]), "%s comes in over pins that can be wired the wrong way round, and nothing protects against that. Tell the user, or take a connector that fits only one way", name)
		}
	}
}

// powered checks the voltage at every pin that is on a supply.
func (c *checker) powered() {
	for i, comp := range c.design.Comps {
		if comp.Record == nil {
			continue
		}
		for j := range comp.Record.Pins {
			pin := &comp.Record.Pins[j]
			net := c.net(i, pin.Number)
			if net == board.NoNet {
				continue
			}
			at := c.design.Label(board.Pin{Comp: i, Number: pin.Number})
			if pin.Type == parts.PowerIn {
				c.fed(at, comp.Record, pin, net)
			}
			limit, ok := comp.Record.Fact(pin, "v_abs_max")
			if v := c.Volts[net]; ok && v.live() && pin.Type != parts.PowerOut && pin.Type != parts.Ground {
				c.Judged++
				if most := value(comp.Record, pin, "v_abs_max", 0); v.Max > most {
					c.Fault("E-ABSMAX", at, "%s can reach %s, and above %s the part is damaged (%s)", c.name(net), volts(v.Max), volts(most), source(comp.Record, limit.Cite))
				}
			}
			if comp.Record.Kind == "esd" {
				c.blocks(at, comp.Record, pin, net)
			}
		}
	}
}

// blocks checks that a protection part does not conduct before there is anything to
// protect from.
func (c *checker) blocks(at string, r *parts.Record, pin *parts.Pin, net int) {
	limit, ok := r.Fact(pin, "v_r_max")
	if v := c.Volts[net]; ok && v.live() {
		c.Judged++
		if most := value(r, pin, "v_r_max", 0); v.Max > most {
			c.Add(verdict.Warning, "E-ABSMAX", at, "%s can reach %s, and it is only known up to %s that the protection does not conduct (%s)", c.name(net), volts(v.Max), volts(most), source(r, limit.Cite))
		}
	}
}

// fed checks a supply pin against what the part works with.
func (c *checker) fed(at string, r *parts.Record, pin *parts.Pin, net int) {
	v, name := c.Volts[net], c.name(net)
	if !v.live() {
		if net != c.design.Ground() { // that is E-GND
			c.Add(verdict.Gap, "E-SUPPLY", at, "nobody knows the voltage of %s: %s", name, c.unknown(net))
		}
		return
	}
	c.Judged++
	low, high := value(r, pin, "v_min", 0), value(r, pin, "v_max", 0)
	from, _ := r.Fact(pin, "v_min")
	to, _ := r.Fact(pin, "v_max")
	const rounding = 1e-9
	switch {
	case math.IsNaN(low) || math.IsNaN(high):
		c.Add(verdict.Gap, "E-SUPPLY", at, "nobody knows which voltage this part works with: the record lacks v_min or v_max")
	case v.Max > high+rounding:
		c.Fault("E-SUPPLY", at, "%s can reach %s, the part works with up to %s (%s)", name, volts(v.Max), volts(high), source(r, to.Cite))
	case v.Min < low-rounding:
		c.Fault("E-SUPPLY", at, "%s can fall to %s, the part needs at least %s (%s)", name, volts(v.Min), volts(low), source(r, from.Cite))
	default:
		c.Add(verdict.Note, "E-SUPPLY", at, "%s is %s to %s, the part works with %s to %s", name, volts(v.Min), volts(v.Max), volts(low), volts(high))
	}
	if need, ok := r.Fact(pin, "i_supply_need"); ok {
		c.Judged++
		from := c.rails[net]
		if a := value(r, pin, "i_supply_need", 0); from.limit != 0 && from.limit < a { // 0 is unknown, see supplies
			c.Fault("E-BUDGET", at, "the supply must be able to deliver %s (%s), but %s gives at most %s", amps(a), source(r, need.Cite), from.source, amps(from.limit))
		}
	}
}

// unknown says what is missing to know the voltage of a net.
func (c *checker) unknown(net int) string {
	name := c.name(c.origin(net))
	return fmt.Sprintf("if %s comes from outside, say supply(%q, { ... }), otherwise something has to feed it", name, name)
}

// regulators checks that enough voltage is left for them to regulate.
func (c *checker) regulators() {
	for _, g := range Regulators(c.design) {
		comp := &c.design.Comps[g.Comp]
		in := c.Volts[g.InNet]
		drop, ok := comp.Record.Fact(g.Out, "v_dropout_max")
		switch {
		case !in.live():
			c.Add(verdict.Gap, "E-DROPOUT", comp.Ref, "headroom and heat cannot be judged, because nobody knows the voltage of %s: %s", c.name(g.InNet), c.unknown(g.InNet))
			continue
		case !ok:
			c.Add(verdict.Gap, "E-DROPOUT", comp.Ref, "nobody knows how much headroom this regulator needs: the record lacks part.v_dropout_max")
			continue
		}
		c.Judged++
		// The worst case is an output at the top of its tolerance.
		room := in.Min - g.Volts*(1+g.Tolerance)
		if room < g.Dropout {
			c.Fault("E-DROPOUT", comp.Ref, "the input can fall to %s, which leaves %s above the output. The regulator needs %s (%s)", volts(in.Min), volts(room), volts(g.Dropout), source(comp.Record, drop.Cite))
		} else {
			c.Add(verdict.Note, "E-DROPOUT", comp.Ref, "%s of headroom at the lowest input, %s are needed", volts(room), volts(g.Dropout))
		}
	}
}

// closeToLimit is how near a part may get to its highest temperature without a
// warning, in °C: the cooling of a datasheet is that of a large board.
const closeToLimit = 15

// temperatures checks how hot the parts get.
func (c *checker) temperatures() {
	for i, comp := range c.design.Comps {
		if comp.Record == nil {
			continue
		}
		if most, ok := comp.Record.Fact(nil, "t_a_max"); ok {
			c.Judged++
			if c.design.Ambient > most.Value {
				c.Fault("E-HEAT", comp.Ref, "the board is meant for %s around it, this part for up to %s (%s)", celsius(c.design.Ambient), celsius(most.Value), source(comp.Record, most.Cite))
			}
		}
		cooling, known := comp.Record.Fact(nil, "theta_ja")
		limit, ok := comp.Record.Fact(nil, "t_j_max")
		if !known || !ok {
			if comp.Kind == "ldo" {
				c.Add(verdict.Gap, "E-HEAT", comp.Ref, "nobody knows how hot this regulator gets: the record lacks part.theta_ja or part.t_j_max")
			}
			continue
		}
		if c.Watts[i] == 0 {
			continue
		}
		c.Judged++
		inside := c.design.Ambient + c.Watts[i]*cooling.Value
		level, end := verdict.Note, ""
		switch {
		case inside > limit.Value:
			level, end = verdict.Fault, ". Lower the current or the input voltage, or take a part that cools better"
		case inside > limit.Value-closeToLimit:
			level, end = verdict.Warning, ". That is close"
		}
		c.Add(level, "E-HEAT", comp.Ref, "%s of heat bring the inside to %s at %s around it, %s are allowed (%s)%s", watts(c.Watts[i]), celsius(inside), celsius(c.design.Ambient), celsius(limit.Value), source(comp.Record, cooling.Cite), end)
	}
}
