package situations

import (
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
)

// What is taken for granted where no datasheet says it.
const (
	cableHenries = 1e-6 // a USB cable of about one metre
	cableOhms    = 0.2
	sourceOhms   = 0.01
	seriesOhms   = 5e-3 // inside a ceramic capacitor
	shortOhms    = 0.05
	spareLimit   = 1.3  // a regulator limits its current this far above what it promises
	softStart    = 3e-4 // s
	usualAmps    = 0.5  // of a regulator
	usualDropout = 0.3  // V at that current
	enableVolts  = 1.0  // that switches a regulator on, at least
	kneeShare    = 0.8  // of its lowest supply below which a part no longer draws a constant current
	kneeVolts    = 1.0  // the same for a part that nobody knows
)

// bench is a design ready to be tried out.
type bench struct {
	*board.Design
	study *circuit.Study
	nodes []int // by net
	count int   // of these nodes, with ground
	live  []int // the nets that are supplies, without ground
}

func newBench(d *board.Design, s *circuit.Study) *bench {
	b := &bench{Design: d, study: s, nodes: make([]int, len(d.Nets)), count: 1}
	var order []int
	for n := range d.Nets {
		if n == d.Ground() {
			continue
		}
		order = append(order, n)
		if s.Volts[n].Known {
			b.live = append(b.live, n)
		}
	}
	// The solver is much faster when the nets that everything hangs on come last.
	slices.SortStableFunc(order, func(x, y int) int { return len(d.Nets[x].Pins) - len(d.Nets[y].Pins) })
	for _, n := range order {
		b.nodes[n] = b.count
		b.count++
	}
	return b
}

// setup is what a design is put through.
type setup struct {
	supply  float64 // 0 for the lowest, 1 for the highest
	rise    float64 // seconds the supply takes
	cable   bool    // it is plugged in under voltage
	drawn   float64 // share of what the parts can draw
	loads   float64 // share of the declared loads
	broken  int     // a resistor or capacitor, board.NoComp for none
	shorted bool    // it conducts, otherwise it is gone
}

// network makes a circuit of the design. Two setups with the same broken part have
// the same capacitors and regulators, so one can go on where the other one stopped.
func (b *bench) network(c setup) *network {
	n := &network{nodes: b.count}
	for _, p := range b.Supplies {
		volts := p.Min + (p.Max-p.Min)*c.supply
		from, ohms := n.node(), sourceOhms
		n.sources = append(n.sources, source{from, volts, c.rise})
		if c.cable {
			far := n.node()
			n.inductors = append(n.inductors, inductor{from, far, cableHenries})
			from, ohms = far, cableOhms
		}
		n.resistors = append(n.resistors, resistor{from, b.nodes[p.Net], ohms})
	}
	for i := range b.Comps {
		if comp := &b.Comps[i]; comp.Kind == board.Resistor || comp.Kind == board.Capacitor {
			b.passive(n, i, c)
		}
	}
	for _, r := range circuit.Regulators(b.Design) {
		n.regulators = append(n.regulators, b.regulator(r))
	}
	for _, w := range circuit.Draws(b.Design) {
		if w.Known {
			knee := kneeVolts
			if v, ok := b.Comps[w.Comp].Record.Value(w.Pin, "v_min", 0); ok {
				knee = v * kneeShare
			}
			n.loads = append(n.loads, load{b.nodes[w.Net], w.Amps * c.drawn, knee})
		}
	}
	for _, l := range b.Loads {
		n.loads = append(n.loads, load{b.nodes[l.Net], l.Amps * c.loads, kneeVolts})
	}
	return n
}

func (b *bench) passive(n *network, i int, c setup) {
	comp := &b.Comps[i]
	one, two := b.NetOf(board.Pin{Comp: i, Number: "1"}), b.NetOf(board.Pin{Comp: i, Number: "2"})
	if one == board.NoNet || two == board.NoNet {
		return
	}
	from, to := b.nodes[one], b.nodes[two]
	switch {
	case i == c.broken && c.shorted:
		n.resistors = append(n.resistors, resistor{from, to, shortOhms})
	case i == c.broken:
	case comp.Kind == board.Resistor:
		n.resistors = append(n.resistors, resistor{from, to, comp.Value})
	default:
		farads := effective(comp, max(b.study.Volts[one].Nom, b.study.Volts[two].Nom))
		n.capacitors = append(n.capacitors, capacitor{from, to, farads, seriesOhms})
	}
}

// effective is what is left of a ceramic capacitor under voltage: half of it at half
// of its rating.
func effective(c *board.Comp, volts float64) float64 {
	if c.Volts == 0 {
		return c.Value
	}
	return c.Value / (1 + math.Pow(volts/(c.Volts/2), 2))
}

func (b *bench) regulator(r circuit.Regulator) regulator {
	most, dropout := r.MaxAmps, r.Dropout
	if most == 0 {
		most = usualAmps
	}
	if dropout == 0 {
		dropout = usualDropout
	}
	out := regulator{
		in: b.nodes[r.InNet], out: b.nodes[r.OutNet], enable: b.nodes[r.InNet], enabled: enableVolts,
		volts: r.Volts, ohms: dropout / most, limit: most * spareLimit, soft: softStart,
	}
	record := b.Comps[r.Comp].Record
	for i := range record.Pins {
		p := &record.Pins[i]
		if !strings.HasPrefix(strings.ToUpper(p.Name), "EN") {
			continue
		}
		if net := b.NetOf(board.Pin{Comp: r.Comp, Number: p.Number}); net != board.NoNet {
			out.enable = b.nodes[net]
		}
		if v, ok := record.Value(p, "vih_min", 0); ok {
			out.enabled = max(v, enableVolts)
		}
	}
	return out
}

// limit is a voltage from a datasheet, and the pin it is for.
type limit struct {
	volts float64
	pin   string
}

// limit is the strictest one that the parts at a net have: v_min and v_max for a
// supply to work with, v_abs_max for anything to survive.
func (b *bench) limit(net int, quantity string) (limit, bool) {
	var out limit
	var found bool
	for _, p := range b.Nets[net].Pins {
		comp := &b.Comps[p.Comp]
		pin := comp.Pin(p.Number)
		if pin == nil {
			continue
		}
		switch pin.Type {
		case parts.PowerIn:
		case parts.PowerOut, parts.Ground:
			continue
		default:
			if quantity != "v_abs_max" {
				continue // of a signal, not of a supply
			}
		}
		v, ok := comp.Record.Value(pin, quantity, 0)
		if ok && (!found || (quantity == "v_min") == (v > out.volts)) {
			out, found = limit{v, b.Label(p)}, true
		}
	}
	return out, found
}
