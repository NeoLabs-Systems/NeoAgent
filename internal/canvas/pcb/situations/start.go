package situations

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// gate is a pin that holds a chip back until its supply is good.
type gate struct {
	at          string
	net, supply int
	opens       float64 // the voltage at the pin that lets the chip start
	good        float64 // the supply it needs by then
}

// start switches the supply on slowly. A chip must not start before its supply is
// good.
func (t *trial) start() {
	gates := t.gates()
	shown := slices.Clone(t.live)
	for _, g := range gates {
		if !slices.Contains(shown, g.net) {
			shown = append(shown, g.net)
		}
	}
	for _, in := range []struct {
		share float64
		name  string
	}{{0, "lowest"}, {1, "highest"}} {
		n := t.network(setup{supply: in.share, rise: 1e-3, drawn: 0.3, loads: 0.3, broken: board.NoComp})
		w := n.run(n.dark(), 1e-5, 6000)
		// What is wrong with one supply need not be said again for the other one.
		gates = slices.DeleteFunc(gates, func(g gate) bool { return !t.waits(g, w, in.name) })
		if in.share == 0 {
			for _, net := range shown {
				t.curves = append(t.curves, t.curve("start-up", net, w, "v_min", "v_max"))
			}
		}
	}
}

// gateNames are words in the names of pins that hold a chip back.
var gateNames = []string{"EN", "RST", "RESET"}

func (t *trial) gates() []gate {
	var out []gate
	for i, comp := range t.Comps {
		if comp.Record == nil || comp.Kind == "ldo" {
			continue
		}
		for j := range comp.Record.Pins {
			p := &comp.Record.Pins[j]
			pin := board.Pin{Comp: i, Number: p.Number}
			net := t.NetOf(pin)
			if p.Type != parts.Input || net == board.NoNet || !slices.ContainsFunc(gateNames, func(word string) bool { return strings.Contains(strings.ToUpper(p.Name), word) }) {
				continue
			}
			power := supplyOf(comp.Record, p)
			if power == nil || tied(comp.Record, p) {
				continue
			}
			supply := t.NetOf(board.Pin{Comp: i, Number: power.Number})
			if supply == board.NoNet || !t.study.Volts[supply].Known {
				continue // the circuit stage says so already
			}
			good, ok := comp.Record.Value(power, "v_min", 0)
			opens, also := comp.Record.Value(p, "vih_min", t.study.Volts[supply].Nom)
			if !ok || !also {
				t.Add(verdict.Gap, "S-START", t.Label(pin), "nobody knows whether the chip waits for its supply: v_min of %s or vih_min of this pin is missing in the record", power.Name)
				continue
			}
			out = append(out, gate{t.Label(pin), net, supply, opens, good})
		}
	}
	return out
}

// supplyOf is the supply pin that an input belongs to.
func supplyOf(r *parts.Record, input *parts.Pin) *parts.Pin {
	var first *parts.Pin
	for i := range r.Pins {
		p := &r.Pins[i]
		switch {
		case p.Type != parts.PowerIn:
		case input.Domain != "" && (p.Name == input.Domain || p.Domain == input.Domain):
			return p
		case first == nil:
			first = p
		}
	}
	return first
}

// tied says whether the datasheet itself wants a pin at a fixed net. The chip then
// looks after its start alone.
func tied(r *parts.Record, p *parts.Pin) bool {
	return slices.ContainsFunc(r.Requires, func(q parts.Requirement) bool { return q.What == "tie" && q.Pin == p.Name })
}

// waits judges one start.
func (t *trial) waits(g gate, w *wave, supply string) bool {
	t.Judged++
	reaches := func(net int, volts float64) float64 {
		for i, v := range w.volts {
			if v[t.nodes[net]] >= volts {
				return w.time[i]
			}
		}
		return math.Inf(1)
	}
	ready, starts := reaches(g.supply, g.good), reaches(g.net, g.opens)
	switch {
	case math.IsInf(ready, 1) || math.IsInf(starts, 1):
		t.Fault("S-START", g.at, "with the %s supply the chip never starts: this pin has to reach %s, and %s has to reach %s", supply, volts(g.opens), t.name(g.supply), volts(g.good))
	case starts < ready:
		t.Fault("S-START", g.at, "with the %s supply the chip starts %s before %s is good. A resistor to the supply and a capacitor to ground make this pin wait, such as 10 kΩ and 1 uF", supply, units.Brief(ready-starts, units.Second), t.name(g.supply))
	default:
		return true
	}
	return false
}
