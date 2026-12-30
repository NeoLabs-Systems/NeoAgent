package board

import (
	"fmt"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// Close is a wish for two pins to stand close to each other.
type Close struct {
	A, B Pin
	MM   float64
	Why  string
}

// Closeness lists what has to stand close: the capacitors every datasheet asks for,
// and what the author said with near.
func (d *Design) Closeness() []Close {
	var out []Close
	var taken []int
	ground := d.Ground()
	for i, c := range d.Comps {
		if c.Record == nil {
			continue
		}
		for _, q := range c.Record.Requires {
			if q.What != "capacitor" {
				continue
			}
			pin, net := Pin{}, NoNet
			for _, p := range c.Record.Named(q.Pin) {
				if net == NoNet {
					pin = Pin{i, p.Number}
					net = d.NetOf(pin)
				}
			}
			least, _ := units.Value(q.Min, units.Farad)
			cap := d.capacitor(i, net, ground, least, taken)
			if cap < 0 {
				continue // the circuit check says that it is missing
			}
			taken = append(taken, cap)
			mm := q.Within
			if mm == 0 {
				mm = 6
				if d.Comps[cap].Value <= 1.1e-6 {
					mm = 3 // the small ones only work close by
				}
			}
			out = append(out, Close{A: d.pinOn(cap, net), B: pin, MM: mm, Why: fmt.Sprintf("datasheet page %d", q.Cite.Page)})
		}
	}
	for _, n := range d.Near {
		out = append(out, Close{A: d.pinOn(n.Comp, d.NetOf(n.To)), B: n.To, MM: n.MM, Why: "near in the source"})
	}
	return out
}

// capacitor finds the one that belongs to a part: of those between the net and
// ground that are large enough, the one written closest to it, best behind it.
func (d *Design) capacitor(part, net, ground int, least float64, taken []int) int {
	best, bestRank, bestValue := -1, 0, 0.0
	for k, c := range d.Comps {
		if c.Kind != Capacitor || c.Value < 0.99*least || slices.Contains(taken, k) {
			continue
		}
		a, b := d.NetOf(Pin{k, "1"}), d.NetOf(Pin{k, "2"})
		if net == NoNet || !(a == net && b == ground || b == net && a == ground) {
			continue
		}
		rank := 2 * (k - part)
		if k < part {
			rank = 2*(part-k) + 1
		}
		if best < 0 || rank < bestRank || rank == bestRank && c.Value < bestValue {
			best, bestRank, bestValue = k, rank, c.Value
		}
	}
	return best
}

// pinOn is the pin of a component on a net, or its first one.
func (d *Design) pinOn(comp, net int) Pin {
	pins := d.Comps[comp].Pins()
	for _, n := range pins {
		if net != NoNet && d.NetOf(Pin{comp, n}) == net {
			return Pin{comp, n}
		}
	}
	if len(pins) == 0 {
		return Pin{Comp: comp}
	}
	return Pin{comp, pins[0]}
}
