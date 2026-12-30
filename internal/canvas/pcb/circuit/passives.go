package circuit

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// resistorWatts is what a resistor of a size takes.
var resistorWatts = map[string]float64{"0402": 0.063, "0603": 0.1, "0805": 0.125, "1206": 0.25, "1210": 0.25}

const (
	heatShare  = 0.6 // of its rating that a resistor may use
	voltsSpare = 1.2 // times what it sees that a capacitor has to take
	voltsGood  = 1.9 // times above which a ceramic one keeps most of its value
	voltsMind  = 1e-6
)

// passives checks resistors and capacitors.
func (c *checker) passives() {
	for i, comp := range c.design.Comps {
		if !comp.Two() {
			continue
		}
		a, b := c.net(i, "1"), c.net(i, "2")
		if a == board.NoNet || b == board.NoNet {
			continue
		}
		c.Judged++
		switch {
		case a == b:
			c.Fault("E-SHORTED", comp.Ref, "both ends are on the net %s", c.name(a))
		case comp.Kind == board.Capacitor:
			c.stressed(&comp, c.across(a, b))
		case !math.IsNaN(c.through(i)):
			if most := resistorWatts[comp.Package]; c.Watts[i] > most*heatShare {
				c.Fault("E-RPOWER", comp.Ref, "it can turn %s into heat, the size %s takes %s and should get at most 60 %% of that. Take a larger size or another value", watts(c.Watts[i]), comp.Package, watts(most))
			}
		}
	}
}

// stressed checks the voltage at a capacitor.
func (c *checker) stressed(comp *board.Comp, sees float64) {
	switch {
	case comp.Volts == 0:
		c.Add(verdict.Gap, "E-CAPV", comp.Ref, "it sees up to %s, and nobody knows what it takes. Say so in its options, such as { volts: 16 }", volts(sees))
	case comp.Volts < sees*voltsSpare:
		c.Fault("E-CAPV", comp.Ref, "it takes %s and sees up to %s. Take one for at least %s, twice the voltage is better", volts(comp.Volts), volts(sees), volts(sees*voltsSpare))
	case comp.Volts < sees*voltsGood && comp.Value >= voltsMind:
		c.Add(verdict.Warning, "E-CAPV", comp.Ref, "it takes %s and sees up to %s: a ceramic capacitor loses much of its value above half of its rating", volts(comp.Volts), volts(sees))
	}
}

// lamp is an LED with the resistor that sets its current.
type lamp struct {
	comp     int
	resistor int     // board.NoComp without one
	amps     float64 // NaN if it cannot be told
	drop     float64 // the voltage at the LED
	level    verdict.Level
	text     string
}

// lights reports on the LEDs.
func (c *checker) lights() {
	for _, l := range c.lamps {
		c.Judged++
		c.Add(l.level, "E-LED", c.design.Comps[l.comp].Ref, "%s", l.text)
	}
}

// lamp finds out how much current an LED gets.
func (s *Study) lamp(comp int) lamp {
	record := s.design.Comps[comp].Record
	out := lamp{comp: comp, resistor: board.NoComp, amps: math.NaN()}
	say := func(level verdict.Level, words ...string) lamp {
		out.level, out.text = level, strings.Join(words, "")
		return out
	}
	anode, cathode := s.pole(comp, "a", "+"), s.pole(comp, "k", "c", "-")
	if anode == board.NoNet || cathode == board.NoNet {
		return say(verdict.Gap, "its current cannot be judged: the pins must be called A and K or C as in the datasheet, and both must be connected")
	}
	if anode == s.design.Ground() || s.Volts[cathode].live() {
		return say(verdict.Fault, "it is the wrong way round: the anode has to be on the positive side")
	}
	far, atAnode := s.limiter(&out, anode, cathode)
	if out.resistor == board.NoComp {
		return say(verdict.Fault, "it has no series resistor, so nothing limits its current")
	}
	// Both ends of LED and resistor have to be known: 0 V at one of them says nothing.
	ends := [2]int{anode, far}
	if atAnode {
		ends = [2]int{far, cathode}
	}
	var top float64
	for _, net := range ends {
		v, ok := s.driven(net)
		if !ok {
			return say(verdict.Gap, "its current cannot be judged: nobody knows the voltage of the net ", s.name(net), ". Say supply(...) for it, or drive it from a pin of a chip")
		}
		top = max(top, v)
	}
	limit := value(record, nil, "i_f_max", 0)
	if math.IsNaN(limit) {
		return say(verdict.Gap, "its current cannot be judged: the record lacks part.i_f_max")
	}
	out.drop = or(value(record, nil, "v_f_min", 0), or(value(record, nil, "v_f_typ", 0), 0))
	value0 := s.design.Comps[out.resistor].Value
	out.amps = max(0, top-out.drop) / max(value0, 1e-3)
	text := "it gets up to " + amps(out.amps) + " through " + ohms(value0) + " from " + volts(top) + ", " + amps(limit) + " are allowed"
	switch most := value(record, nil, "v_f_max", 0); {
	case out.amps > limit:
		return say(verdict.Fault, text, ". At least ", ohms((top-out.drop)/limit), " are needed")
	case most > top:
		return say(verdict.Warning, text, ". It may stay dark: it can need ", volts(most))
	}
	return say(verdict.Note, text)
}

// pole is the net of the pin whose name starts with one of these.
func (s *Study) pole(comp int, starts ...string) int {
	for _, p := range s.design.Comps[comp].Record.Pins {
		if slices.ContainsFunc(starts, func(w string) bool { return strings.HasPrefix(strings.ToLower(p.Name), w) }) {
			return s.net(comp, p.Number)
		}
	}
	return board.NoNet
}

// limiter finds the smallest resistor in series with an LED, the net behind it, and
// whether it is at the anode.
func (s *Study) limiter(l *lamp, anode, cathode int) (far int, atAnode bool) {
	far = board.NoNet
	for i, c := range s.design.Comps {
		if c.Kind != board.Resistor || l.resistor != board.NoComp && c.Value >= s.design.Comps[l.resistor].Value {
			continue
		}
		for _, pin := range []string{"1", "2"} {
			near, other := s.net(i, pin), s.other(board.Pin{Comp: i, Number: pin})
			if (near == anode || near == cathode) && other != board.NoNet && other != anode && other != cathode {
				l.resistor, far, atAnode = i, other, near == anode
			}
		}
	}
	return far, atAnode
}

// driven is the highest voltage of a net that is a supply or driven by a chip.
func (s *Study) driven(net int) (float64, bool) {
	if v := s.Volts[net]; v.Known {
		return v.Max, true
	}
	var top float64
	var ok bool
	for _, p := range s.design.Nets[net].Pins {
		if pin := s.design.Comps[p.Comp].Pin(p.Number); pin != nil {
			if v := s.supplied(p.Comp, pin); v.Known {
				top, ok = max(top, v.Max), true
			}
		}
	}
	return top, ok
}
