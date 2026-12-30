package circuit

import (
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// connections checks that nothing is left open or joined by mistake.
func (c *checker) connections() {
	for i := range c.design.Comps {
		comp := &c.design.Comps[i]
		for _, number := range comp.Pins() {
			c.Judged++
			c.open(board.Pin{Comp: i, Number: number})
		}
		for _, pad := range comp.Footprint.Pads {
			pins := pad.Pins()
			for _, other := range pins[1:] {
				if c.net(i, other) != c.net(i, pins[0]) {
					c.Fault("E-JOINED", comp.Ref+"."+pad.Number, "these pins share one pad, but they are on different nets")
					break
				}
			}
		}
	}
	for i := range c.design.Nets {
		c.Judged++
		c.joined(i)
	}
}

// open checks a pin that is on no net, or that should be on none.
func (c *checker) open(pin board.Pin) {
	d, label := c.design, c.design.Label(pin)
	comp := &d.Comps[pin.Comp]
	net := d.NetOf(pin)
	at := slices.IndexFunc(d.Unused, func(u board.Unused) bool { return u.Pin == pin })
	kind := comp.Type(pin.Number)
	switch {
	case net != board.NoNet && at >= 0:
		c.Fault("E-OPEN", label, "nc says that this pin stays open, but it is on the net %s", c.name(net))
	case net != board.NoNet:
	case at >= 0:
		if asked := floats(comp, pin.Number); asked != nil {
			c.Add(verdict.Note, "E-OPEN", label, "left open as the %s asks", source(comp.Record, asked.Cite))
		} else if kind == parts.Ground || kind == parts.PowerIn {
			c.Fault("E-OPEN", label, "a supply pin must not be left open")
		}
	case kind == parts.NoConnect:
		c.Add(verdict.Note, "E-OPEN", label, "left open, the datasheet calls it not connected")
	case comp.Kind == board.Header:
		c.Add(verdict.Note, "E-OPEN", label, "left open")
	default:
		c.Fault("E-OPEN", label, "the pin is not connected. Connect it, or say why it stays open: nc(\"%s.%s\", \"...\")", comp.Ref, pin.Number)
	}
}

// floats is the requirement that a pin stays open, nil if there is none.
func floats(comp *board.Comp, number string) *parts.Requirement {
	if comp.Record == nil {
		return nil
	}
	for i := range comp.Record.Requires {
		q := &comp.Record.Requires[i]
		if q.What == "float" && slices.ContainsFunc(comp.Record.Named(q.Pin), func(p parts.Pin) bool { return p.Number == number }) {
			return q
		}
	}
	return nil
}

// joined checks what a net brings together.
func (c *checker) joined(net int) {
	d, name := c.design, c.name(net)
	pins := d.Nets[net].Pins
	if len(pins) < 2 {
		only := "nothing"
		if len(pins) == 1 {
			only = "only " + d.Label(pins[0])
		}
		c.Fault("E-SINGLE", name, "this net connects %s. Is its name misspelled somewhere?", only)
	}
	var drivers, outputs []string
	for _, p := range pins {
		comp := &d.Comps[p.Comp]
		kind := comp.Type(p.Number)
		switch {
		case kind == parts.PowerOut && comp.Kind != "connector" && !slices.Contains(drivers, comp.Ref):
			drivers = append(drivers, comp.Ref)
		case kind == parts.Output:
			outputs = append(outputs, d.Label(p))
		}
		switch isGround := net == d.Ground(); {
		case kind == parts.Ground && !isGround:
			c.Fault("E-GND", d.Label(p), "this ground pin is on the net %s", name)
		case isGround && (kind == parts.PowerIn || kind == parts.PowerOut || kind == parts.Output):
			c.Fault("E-GND", d.Label(p), "this pin is tied to ground, but it is not a ground pin")
		}
	}
	if len(drivers) > 1 {
		c.Fault("E-DRIVE", name, "several regulators drive this net: %s", strings.Join(drivers, ", "))
	}
	if len(drivers) > 0 && slices.ContainsFunc(d.Supplies, func(p board.Supply) bool { return p.Net == net }) {
		c.Fault("E-DRIVE", name, "%s drives this net, and supply says that it comes from outside", drivers[0])
	}
	if len(outputs) > 1 {
		c.Fault("E-DRIVE", name, "several outputs drive this net: %s", strings.Join(outputs, ", "))
	}
	if len(outputs) > 0 && c.Volts[net].live() {
		c.Fault("E-DRIVE", name, "the output %s is tied to a supply", outputs[0])
	}
}
