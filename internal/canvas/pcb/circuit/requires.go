package circuit

import (
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// required checks what the datasheets ask for around their parts.
func (c *checker) required() {
	for i, comp := range c.design.Comps {
		if comp.Record == nil {
			continue
		}
		for j := range comp.Record.Requires {
			need := &comp.Record.Requires[j]
			pins := comp.Record.Named(need.Pin)
			nets := c.nets(i, need.Pin)
			if len(pins) == 0 {
				continue
			}
			first := board.Pin{Comp: i, Number: pins[0].Number}
			missing := ""
			switch {
			case len(nets) > 0:
				missing = c.missing(i, need, nets)
			case need.What == "float" || !c.excused(first):
				continue // right, or found by connections already
			default:
				missing = "nc says that this pin stays open, but it is needed"
			}
			c.Judged++
			if missing != "" {
				c.Fault("E-REQUIRED", c.design.Label(first), "%s. The %s says %q", missing, source(comp.Record, need.Cite), clip(need.Cite))
			}
		}
	}
}

// excused says whether nc keeps connections from reporting an open pin.
func (c *checker) excused(pin board.Pin) bool {
	kind := c.design.Comps[pin.Comp].Type(pin.Number)
	return kind != parts.PowerIn && kind != parts.Ground && slices.ContainsFunc(c.design.Unused, func(u board.Unused) bool { return u.Pin == pin })
}

// ends are the nets at the other end of a requirement: those of the pins it names,
// or the net of that name if the part has no such pin. A capacitor goes to ground
// where the record names no end.
func (c *checker) ends(comp int, need *parts.Requirement) (nets []int, problem string) {
	if need.To == "" {
		switch ground := c.design.Ground(); need.What {
		case "tie", "resistor":
			return nil, fmt.Sprintf("the record asks for a %s here, but does not say to which pin", need.What)
		case "capacitor", "pulldown":
			if ground == board.NoNet {
				return nil, fmt.Sprintf("a %s to ground is needed, but the board has no ground", need.What)
			}
			return []int{ground}, ""
		}
		return nil, ""
	}
	pins := c.design.Comps[comp].Record.Named(need.To)
	if net, ok := c.design.Net(need.To); len(pins) == 0 && ok {
		return []int{net}, ""
	}
	nets = c.nets(comp, need.To)
	switch {
	case len(pins) == 0:
		problem = fmt.Sprintf("a %s to %s is needed, but the part has no such pin and the board no such net", need.What, need.To)
	case len(nets) == 0 && c.excused(board.Pin{Comp: comp, Number: pins[0].Number}):
		problem = fmt.Sprintf("a %s to %s is needed, but nc says that %s stays open", need.What, need.To, need.To)
	}
	return nets, problem
}

// clip is the beginning of a quote, or what can be seen in a picture.
func clip(s parts.Source) string {
	text := []rune(s.Quote)
	if len(text) == 0 {
		text = []rune(s.Image)
	}
	if len(text) > 90 {
		return string(text[:90]) + "…"
	}
	return string(text)
}

// missing says what is wrong about a requirement of a pin on these nets, nothing if
// it is met.
func (c *checker) missing(comp int, need *parts.Requirement, nets []int) string {
	to, problem := c.ends(comp, need)
	if problem != "" || need.To != "" && len(to) == 0 {
		return problem // without one, connections finds the open pin
	}
	switch need.What {
	case "capacitor":
		if slices.Contains(to, nets[0]) {
			return fmt.Sprintf("a capacitor is needed at this pin, but both of its ends would be on the net %s", c.name(nets[0]))
		}
		return c.capacitor(comp, need, nets, to)
	case "resistor", "pullup", "pulldown":
		return c.resistor(need, nets, to)
	case "tie":
		if !slices.ContainsFunc(nets, func(n int) bool { return slices.Contains(to, n) }) {
			return fmt.Sprintf("this pin must be tied to %s", need.To)
		}
	case "not_floating":
		if !slices.ContainsFunc(nets, func(n int) bool { return c.held(n, comp) }) {
			return "this pin must not float: tie it to a supply, or give it a resistor or a driver"
		}
	case "float":
		return "this pin must stay open"
	}
	return ""
}

// held says whether something besides the part itself decides the level of a net.
func (c *checker) held(net, comp int) bool {
	return c.Volts[net].Known || slices.ContainsFunc(c.design.Nets[net].Pins, func(p board.Pin) bool {
		other := &c.design.Comps[p.Comp]
		t := other.Type(p.Number)
		return p.Comp != comp && (other.Kind == board.Resistor || other.Kind == board.Header || t == parts.Output || t == parts.Both)
	})
}

// capacitor looks for a capacitor. A part that asks for several at one pin needs
// that many, the largest for the largest.
func (c *checker) capacitor(comp int, need *parts.Requirement, nets, to []int) string {
	least, _ := units.Value(need.Min, units.Farad)
	rank := 0
	mine := true
	for j := range c.design.Comps[comp].Record.Requires {
		other := &c.design.Comps[comp].Record.Requires[j]
		if other == need {
			mine = false // equal ones that follow come after it
		} else if other.What == need.What && other.Pin == need.Pin && other.To == need.To {
			if v, _ := units.Value(other.Min, units.Farad); v > least || v == least && mine {
				rank++
			}
		}
	}
	var have []float64
	var sum float64
	for _, i := range c.between(board.Capacitor, nets, func(n int) bool { return slices.Contains(to, n) }) {
		have = append(have, c.design.Comps[i].Value)
		sum += c.design.Comps[i].Value
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(have)))
	where := fmt.Sprintf("between the nets %s and %s", c.name(nets[0]), c.name(to[0]))
	switch most, limited := units.Value(need.Max, units.Farad); {
	case rank >= len(have) && need.Min == "":
		return "a capacitor is needed " + where
	case rank >= len(have):
		return fmt.Sprintf("a capacitor of at least %s is needed %s", need.Min, where)
	case have[rank] < least*0.99:
		return fmt.Sprintf("the capacitor %s has %s, at least %s are needed", where, units.Brief(have[rank], units.Farad), need.Min)
	case limited && sum > most*1.01:
		return fmt.Sprintf("the capacitors %s add up to %s, at most %s are allowed", where, units.Brief(sum, units.Farad), need.Max)
	}
	return ""
}

// resistor looks for a resistor. A pull-up may go to any supply; whether the pin
// takes that voltage is checked with the signal levels.
func (c *checker) resistor(need *parts.Requirement, nets, to []int) string {
	up := need.What == "pullup"
	if up && slices.ContainsFunc(nets, func(n int) bool { return c.Volts[n].live() }) {
		return "" // tied to the supply itself
	}
	what, where := "resistor", "a supply"
	switch need.What {
	case "pullup":
		what = "pull-up resistor"
	case "pulldown":
		what = "pull-down resistor"
	}
	if !up {
		where = c.name(to[0])
	}
	value := math.Inf(1)
	for _, i := range c.between(board.Resistor, nets, func(n int) bool { return slices.Contains(to, n) || up && c.Volts[n].live() }) {
		value = min(value, c.design.Comps[i].Value)
	}
	least, _ := units.Value(need.Min, units.Ohm)
	most, limited := units.Value(need.Max, units.Ohm)
	switch {
	case math.IsInf(value, 1):
		return fmt.Sprintf("a %s is needed from the net %s to %s%s", what, c.name(nets[0]), where, size(need))
	case value < least*0.99:
		return fmt.Sprintf("the %s has %s, at least %s are needed", what, ohms(value), need.Min)
	case limited && value > most*1.01:
		return fmt.Sprintf("the %s has %s, at most %s are allowed", what, ohms(value), need.Max)
	}
	return ""
}

// size says which values a requirement allows.
func size(need *parts.Requirement) string {
	switch {
	case need.Min != "" && need.Min == need.Max:
		return ", " + need.Min
	case need.Min != "" && need.Max != "":
		return ", " + need.Min + " to " + need.Max
	case need.Min != "":
		return ", at least " + need.Min
	case need.Max != "":
		return ", at most " + need.Max
	}
	return ""
}
