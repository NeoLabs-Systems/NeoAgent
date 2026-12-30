// Package situations tries a design out: it works out what the supplies do when the
// board is plugged in, starts, works at its limits, jumps to full load, and when one
// part breaks.
package situations

import (
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// Run puts a design through all situations. The curves are there to be looked at,
// the report judges them.
func Run(d *board.Design, s *circuit.Study) (*verdict.Report, []Curve) {
	t := &trial{bench: newBench(d, s), Report: verdict.Report{Stage: "situations"}}
	if len(t.live) == 0 {
		t.Add(verdict.Gap, "S-SUPPLY", d.Name, "nothing can be tried out, because no net has a known voltage. Say where the board gets its power: supply(net, { min, nom, max, amps, why })")
		return &t.Report, nil
	}
	t.corners()
	t.plug()
	t.start()
	t.jump()
	t.short()
	t.broken()
	return &t.Report, t.curves
}

// trial collects what happens.
type trial struct {
	*bench
	verdict.Report
	curves []Curve
	weak   []int // nets that are too low under full load already
}

func (t *trial) name(net int) string { return t.Nets[net].Name }

func volts(v float64) string { return units.Brief(v, units.Volt) }

// The steps of the slower situations: 10 ms are enough for every supply to settle.
const (
	settleStep  = 5e-5
	settleSteps = 200
	slowRise    = 1e-4 // s, so that nothing rings
)

// settled is the board after its supply has been there for a while.
func (t *trial) settled(c setup) (*state, *wave) {
	c.rise = slowRise
	n := t.network(c)
	s := n.dark()
	return s, n.run(s, settleStep, settleSteps)
}

// rounding is by how much a limit may be missed because the values are worked out in
// steps.
const rounding = 0.005

// corners looks at every supply at the lowest, middle and highest input, without and
// with full load.
func (t *trial) corners() {
	type worst struct {
		volts float64
		where string
	}
	lowest, highest := map[int]worst{}, map[int]worst{}
	for _, in := range []struct {
		share float64
		name  string
	}{{0, "lowest"}, {0.5, "middle"}, {1, "highest"}} {
		for _, out := range []struct {
			share float64
			name  string
		}{{0, "no load"}, {1, "full load"}} {
			_, w := t.settled(setup{supply: in.share, drawn: out.share, loads: out.share, broken: board.NoComp})
			for _, net := range t.live {
				t.Judged++
				v := worst{w.last()[t.nodes[net]], "the " + in.name + " supply and " + out.name}
				if old, ok := lowest[net]; !ok || v.volts < old.volts {
					lowest[net] = v
				}
				if old, ok := highest[net]; !ok || v.volts > old.volts {
					highest[net] = v
				}
			}
		}
	}
	for _, net := range t.live {
		if l, ok := t.limit(net, "v_min"); ok && lowest[net].volts < l.volts-rounding {
			t.weak = append(t.weak, net)
			t.Fault("S-CORNER", t.name(net), "with %s it falls to %s, and %s needs %s", lowest[net].where, volts(lowest[net].volts), l.pin, volts(l.volts))
		}
		if l, ok := t.limit(net, "v_max"); ok && highest[net].volts > l.volts+rounding {
			t.Fault("S-CORNER", t.name(net), "with %s it rises to %s, and %s works with up to %s", highest[net].where, volts(highest[net].volts), l.pin, volts(l.volts))
		}
	}
}

// plug connects the board to a cable that is under voltage already. The cable and
// the ceramic capacitors swing.
func (t *trial) plug() {
	n := t.network(setup{supply: 1, cable: true, broken: board.NoComp})
	w := n.run(n.dark(), 2e-8, 5000)
	for _, net := range t.live {
		t.Judged++
		t.curves = append(t.curves, t.curve("plugging in", net, w, "", "v_abs_max"))
		peak := w.highest(t.nodes[net])
		if l, ok := t.limit(net, "v_abs_max"); ok && peak > l.volts {
			t.Add(verdict.Warning, "S-HOTPLUG", t.name(net), "when the cable is plugged in it can swing up to %s, and %s is damaged above %s. A resistor of about 1 Ω in series or a surge clamp helps. Taken for the cable: 1 uH and 0.2 Ω", volts(peak), l.pin, volts(l.volts))
		}
	}
}

// reacts is how long a regulator takes to notice that more is drawn. Until then only
// the capacitors deliver.
const reacts = 1e-5

// jump lets all parts go from nothing to everything they can draw at once.
func (t *trial) jump() {
	idle, busy := setup{loads: 1, broken: board.NoComp}, setup{loads: 1, drawn: 1, broken: board.NoComp}
	s, _ := t.settled(idle)
	s.time = 0
	w := t.network(idle).run(s, 1e-6, 10)
	before := w.last()
	n := t.network(busy)
	for i := range n.regulators {
		n.regulators[i].held = true
	}
	w.then(n.run(s, reacts/50, 50))
	w.then(t.network(busy).run(s, 1e-6, 90))
	for _, r := range circuit.Regulators(t.Design) {
		net := r.OutNet
		more := t.drawn(net)
		if !t.study.Volts[net].Known || more < 1e-3 {
			continue
		}
		t.Judged++
		t.curves = append(t.curves, t.curve("load step", net, w, "v_min", "v_max"))
		dip := before[t.nodes[net]] - w.lowest(t.nodes[net])
		low := t.study.Volts[net].Min - dip
		if l, ok := t.limit(net, "v_min"); ok && low < l.volts && !slices.Contains(t.weak, net) {
			t.Add(verdict.Warning, "S-STEP", t.name(net), "when the parts suddenly draw %s more it can dip by %s to %s, and %s needs %s. More capacitance at this net helps. Taken for the regulator: it reacts after 10 us", units.Brief(more, units.Ampere), volts(dip), volts(max(0, low)), l.pin, volts(l.volts))
		}
	}
}

// drawn is what the parts at a net can take together.
func (t *trial) drawn(net int) float64 {
	var sum float64
	for _, w := range circuit.Draws(t.Design) {
		if w.Net == net {
			sum += w.Amps
		}
	}
	return sum
}

// short puts a wire from each regulated supply to ground and takes it away again.
// It is only shown: broken judges what a short circuit does to the other parts.
func (t *trial) short() {
	normal := setup{supply: 0.5, drawn: 0.3, loads: 0.3, broken: board.NoComp}
	for _, r := range circuit.Regulators(t.Design) {
		if !t.study.Volts[r.OutNet].Known || t.nodes[r.OutNet] == 0 {
			continue
		}
		s, _ := t.settled(normal)
		s.time = 0
		w := t.network(normal).run(s, 1e-5, 20)
		n := t.network(normal)
		n.resistors = append(n.resistors, resistor{t.nodes[r.OutNet], 0, shortOhms})
		w.then(n.run(s, 2e-6, 250))
		w.then(t.network(normal).run(s, 2e-6, 400))
		t.curves = append(t.curves, t.curve("short circuit", r.OutNet, w, "v_min", "v_max"))
	}
}

// broken lets each resistor and capacitor fail, open and shorted. The board need not
// work then, but one broken part must not take others with it.
func (t *trial) broken() {
	type guard struct {
		net int
		limit
	}
	// What is too high with all parts in order is a fault of its own.
	_, whole := t.settled(setup{supply: 1, broken: board.NoComp})
	var guards []guard
	for net, node := range t.nodes {
		if l, ok := t.limit(net, "v_abs_max"); ok && whole.last()[node] <= l.volts {
			guards = append(guards, guard{net, l})
		}
	}
	for i, comp := range t.Comps {
		if comp.Kind != board.Resistor && comp.Kind != board.Capacitor {
			continue
		}
		for _, shorted := range []bool{false, true} {
			t.Judged++
			_, w := t.settled(setup{supply: 1, broken: i, shorted: shorted})
			var harm []string
			for _, g := range guards {
				if v := w.last()[t.nodes[g.net]]; v > g.volts+rounding {
					harm = append(harm, g.pin+" sees "+volts(v)+" and is damaged above "+volts(g.volts))
				}
			}
			if len(harm) > 0 {
				how := "breaks open"
				if shorted {
					how = "is shorted"
				}
				t.Add(verdict.Warning, "S-FAULT", comp.Ref, "if this one part %s, it damages others: %s", how, strings.Join(harm, ", "))
			}
		}
	}
}
