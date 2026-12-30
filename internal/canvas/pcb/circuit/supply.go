package circuit

import (
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
)

// Regulator is a linear regulator that is connected at both ends.
type Regulator struct {
	Comp          int
	In, Out       *parts.Pin
	InNet, OutNet int
	// Volts is the output, Tolerance how far it can be off as a share of it.
	Volts, Tolerance float64
	Dropout          float64 // at full load
	Quiescent        float64 // its own consumption
	MaxAmps          float64
}

// Without a tolerance in the datasheet a regulator is taken to be off by this much.
const usualTolerance = 0.03

// Regulators lists those of a design.
func Regulators(d *board.Design) []Regulator {
	var out []Regulator
	for i, c := range d.Comps {
		if c.Kind != "ldo" {
			continue
		}
		r := Regulator{Comp: i, InNet: board.NoNet, OutNet: board.NoNet}
		for j := range c.Record.Pins {
			p := &c.Record.Pins[j]
			switch net := d.NetOf(board.Pin{Comp: i, Number: p.Number}); {
			case p.Type == parts.PowerIn && r.In == nil:
				r.In, r.InNet = p, net
			case p.Type == parts.PowerOut && r.Out == nil:
				r.Out, r.OutNet = p, net
			}
		}
		if r.InNet == board.NoNet || r.OutNet == board.NoNet {
			continue
		}
		v, ok := c.Record.Value(r.Out, "v_out_nom", 0)
		if !ok {
			continue
		}
		r.Volts = v
		r.Tolerance = or(math.Abs(value(c.Record, r.Out, "v_out_tol", 0))/100, usualTolerance)
		r.Dropout = or(value(c.Record, r.Out, "v_dropout_max", 0), 0)
		r.Quiescent = or(value(c.Record, r.Out, "i_q", 0), 0)
		r.MaxAmps = or(value(c.Record, r.Out, "i_out_max", 0), 0)
		out = append(out, r)
	}
	return out
}

// Draw is the current a part takes from one of its supplies. Several pins of the
// same supply on the same net count once.
type Draw struct {
	Comp int
	Pin  *parts.Pin
	Net  int
	Amps float64
	// Known is false where the record does not say how much it is.
	Known bool
}

// Draws lists what all parts take. Regulators are none of them: they only hand on.
func Draws(d *board.Design) []Draw {
	var out []Draw
	for i, c := range d.Comps {
		if c.Record == nil || c.Kind == "ldo" {
			continue
		}
		for j := range c.Record.Pins {
			p := &c.Record.Pins[j]
			net := d.NetOf(board.Pin{Comp: i, Number: p.Number})
			if p.Type != parts.PowerIn || net == board.NoNet || slices.ContainsFunc(out, func(o Draw) bool {
				return o.Comp == i && o.Net == net && domain(o.Pin) == domain(p)
			}) {
				continue
			}
			a, known := c.Record.Value(p, "i_supply_max", 0)
			out = append(out, Draw{i, p, net, a, known})
		}
	}
	return out
}

func domain(p *parts.Pin) string {
	if p.Domain != "" {
		return p.Domain
	}
	return p.Name
}

// rail is a net with a known voltage, and where it comes from.
type rail struct {
	Range
	source string
	limit  float64 // the current the source can deliver, 0 if nobody knows
	from   int     // the rail it is made of, board.NoNet for one from outside
	// feed is the series resistor it comes through, board.NoComp for none.
	feed int
}

// feedOhms is the largest resistor that is taken for one that damps a supply, and
// not for the pull-up of a signal.
const feedOhms = 10

// supply follows the supplies from outside through regulators and series resistors.
// Each rail has one source, so they form trees.
func (s *Study) supply() {
	d := s.design
	s.rails = make([]rail, len(d.Nets))
	ground := d.Ground()
	if ground != board.NoNet {
		s.rails[ground] = rail{Range: Range{Known: true}, source: "ground", limit: math.Inf(1), from: board.NoNet, feed: board.NoComp}
	}
	for _, p := range d.Supplies {
		if p.Net == ground {
			continue // a fault, see supplies
		}
		s.rails[p.Net] = rail{Range: Range{p.Min, p.Nom, p.Max, true}, source: "the supply from outside", limit: p.Amps, from: board.NoNet, feed: board.NoComp}
	}
	regulators := Regulators(d)
	for grown := true; grown; {
		grown = false
		add := func(net int, r rail) {
			if !s.rails[net].Known && s.rails[r.from].live() {
				s.rails[net], grown = r, true
			}
		}
		for _, r := range regulators {
			in := s.rails[r.InNet]
			add(r.OutNet, rail{Range{0, min(r.Volts, in.Nom-r.Dropout), r.Volts * (1 + r.Tolerance), true}, d.Comps[r.Comp].Ref, r.MaxAmps, r.InNet, board.NoComp})
		}
		for i, c := range d.Comps {
			if c.Kind != board.Resistor || c.Value > feedOhms {
				continue
			}
			for _, pin := range []string{"1", "2"} {
				to := s.net(i, pin)
				from := s.other(board.Pin{Comp: i, Number: pin})
				if from != board.NoNet && to != board.NoNet && s.feeds(to) {
					in := s.rails[from]
					add(to, rail{Range{0, in.Nom, in.Max, true}, s.name(from) + " through " + c.Ref, in.limit, from, i})
				}
			}
		}
	}
	// How far a voltage falls depends on the current, and the current a little on how
	// far it falls. A few rounds settle that.
	for range 4 {
		s.currents(regulators)
		s.lowest(regulators)
	}
}

// feeds says whether anything takes its supply from a net.
func (s *Study) feeds(net int) bool {
	return slices.ContainsFunc(s.design.Loads, func(l board.Load) bool { return l.Net == net }) || slices.ContainsFunc(s.design.Nets[net].Pins, func(p board.Pin) bool {
		return s.design.Comps[p.Comp].Type(p.Number) == parts.PowerIn
	})
}

// powers says whether a net is a supply, even one with an unknown voltage.
func (s *Study) powers(net int) bool {
	return s.Volts[net].Known || s.feeds(net) || slices.ContainsFunc(s.design.Nets[net].Pins, func(p board.Pin) bool {
		return s.design.Comps[p.Comp].Type(p.Number) == parts.PowerOut
	})
}

// origin follows a supply with an unknown voltage back to where it enters the board.
func (s *Study) origin(net int) int {
	for range s.design.Nets { // regulators in a ring have no beginning
		from := s.feeder(net)
		if from == board.NoNet {
			break
		}
		net = from
	}
	return net
}

// feeder is the net a supply is made of: through a regulator, or through a small
// resistor from a connector.
func (s *Study) feeder(net int) int {
	for _, r := range Regulators(s.design) {
		if r.OutNet == net && r.InNet != net {
			return r.InNet
		}
	}
	for _, p := range s.design.Nets[net].Pins {
		c := &s.design.Comps[p.Comp]
		from := s.other(p)
		if c.Kind == board.Resistor && c.Value <= feedOhms && from != board.NoNet && from != net && s.outside(from) {
			return from
		}
	}
	return board.NoNet
}

// outside says whether a net leaves the board.
func (s *Study) outside(net int) bool {
	return slices.ContainsFunc(s.design.Nets[net].Pins, func(p board.Pin) bool {
		k := s.design.Comps[p.Comp].Kind
		return k == board.Header || k == "connector"
	})
}

// currents adds up what each rail carries.
func (s *Study) currents(regulators []Regulator) {
	d := s.design
	direct := make([]float64, len(d.Nets))
	for _, l := range d.Loads {
		direct[l.Net] += l.Amps
	}
	for _, w := range Draws(d) {
		direct[w.Net] += w.Amps
	}
	for i, c := range d.Comps {
		a, b := s.net(i, "1"), s.net(i, "2")
		if c.Kind != board.Resistor || a == board.NoNet || b == board.NoNet || s.feedOf(i) != board.NoNet {
			continue
		}
		for _, ends := range [][2]int{{a, b}, {b, a}} {
			// A signal can be at 0 V.
			if high, low := s.rails[ends[0]], s.rails[ends[1]].Min; high.live() && high.Max > low {
				direct[ends[0]] += (high.Max - low) / max(c.Value, 1e-3)
			}
		}
	}
	var total func(net int) float64
	total = func(net int) float64 {
		sum := direct[net]
		for n, r := range s.rails {
			if r.Known && r.from == net {
				sum += total(n)
			}
		}
		for _, r := range regulators {
			if r.InNet == net {
				sum += r.Quiescent
			}
		}
		return sum
	}
	for n := range d.Nets {
		s.Amps[n] = 0
		if s.rails[n].live() {
			s.Amps[n] = total(n)
		}
	}
}

// lowest works out how far each rail can fall.
func (s *Study) lowest(regulators []Regulator) {
	var fall func(net int) float64
	fall = func(net int) float64 {
		r := &s.rails[net]
		if r.from == board.NoNet {
			return r.Min
		}
		in := fall(r.from)
		if r.feed != board.NoComp {
			r.Min = max(0, in-s.Amps[net]*s.design.Comps[r.feed].Value)
			return r.Min
		}
		for _, g := range regulators {
			if g.OutNet == net && g.InNet == r.from {
				r.Min = max(0, min(g.Volts*(1-g.Tolerance), in-g.Dropout))
			}
		}
		return r.Min
	}
	for n, r := range s.rails {
		if r.live() {
			fall(n)
		}
	}
}

// feedOf is the rail that comes through a resistor, board.NoNet if it feeds none.
func (s *Study) feedOf(resistor int) int {
	return slices.IndexFunc(s.rails, func(r rail) bool { return r.Known && r.from != board.NoNet && r.feed == resistor })
}

// through is the current of a resistor, NaN where it cannot be told: between two
// signals, where the chip that drives them sets it.
func (s *Study) through(resistor int) float64 {
	c := &s.design.Comps[resistor]
	if net := s.feedOf(resistor); net != board.NoNet {
		return s.Amps[net]
	}
	for _, l := range s.lamps {
		if l.resistor == resistor && !math.IsNaN(l.amps) {
			return l.amps
		}
	}
	a, b := s.net(resistor, "1"), s.net(resistor, "2")
	if a == board.NoNet || b == board.NoNet || !s.Volts[a].Known && !s.Volts[b].Known {
		return math.NaN()
	}
	return s.across(a, b) / max(c.Value, 1e-3)
}

// highest is the voltage a net can reach: that of its supply, or of the supplies it
// is pulled to or driven from.
func (s *Study) highest(net int) float64 {
	if s.Volts[net].Known {
		return s.Volts[net].Max
	}
	var top float64
	for _, p := range s.design.Nets[net].Pins {
		c := &s.design.Comps[p.Comp]
		if c.Kind == board.Resistor {
			if o := s.other(p); o != board.NoNet {
				top = max(top, s.Volts[o].Max)
			}
		}
		if t := c.Type(p.Number); c.Record == nil || t == parts.Passive || t == parts.Ground {
			continue
		}
		for _, q := range c.Record.Pins {
			if n := s.net(p.Comp, q.Number); q.Type == parts.PowerIn && n != board.NoNet {
				top = max(top, s.Volts[n].Max)
			}
		}
	}
	return top
}

// across is the highest voltage between two nets. A signal can be low while the
// other one is high.
func (s *Study) across(a, b int) float64 {
	x, y := s.highest(a), s.highest(b)
	if s.Volts[a].Known && s.Volts[b].Known {
		return math.Abs(x - y)
	}
	return max(x, y)
}

// heat works out what each component turns into heat.
func (s *Study) heat() {
	for _, r := range Regulators(s.design) {
		if in := s.Volts[r.InNet]; in.live() {
			s.Watts[r.Comp] = max(0, in.Max-r.Volts*(1-r.Tolerance))*s.Amps[r.OutNet] + in.Max*r.Quiescent
		}
	}
	for _, w := range Draws(s.design) {
		s.Watts[w.Comp] += s.Volts[w.Net].Max * w.Amps
	}
	for i, c := range s.design.Comps {
		if c.Kind == board.Resistor {
			if a := s.through(i); !math.IsNaN(a) {
				s.Watts[i] = a * a * c.Value
			}
		}
	}
	for _, l := range s.lamps {
		if !math.IsNaN(l.amps) {
			s.Watts[l.comp] = l.amps * l.drop
		}
	}
}
