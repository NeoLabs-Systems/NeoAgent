package circuit

import (
	"math"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// What the USB-C specification asks of a device.
const (
	usbOhms   = 5100
	usbSpread = 510
	usbFarads = 10e-6
)

// usb checks a USB-C connector, which is told by its CC pins.
func (c *checker) usb(comp int) {
	conn := &c.design.Comps[comp]
	if conn.Kind != "connector" || len(conn.Record.Named("CC1")) == 0 || len(conn.Record.Named("CC2")) == 0 {
		return
	}
	// first is the first pin with a name, and its net.
	first := func(name string) (int, string) {
		if pins := conn.Record.Named(name); len(pins) > 0 {
			pin := board.Pin{Comp: comp, Number: pins[0].Number}
			return c.design.NetOf(pin), c.design.Label(pin)
		}
		return board.NoNet, ""
	}
	c.Judged += 2
	one, _ := first("CC1")
	two, _ := first("CC2")
	if one != board.NoNet && one == two {
		c.Fault("E-USBC", conn.Ref, "CC1 and CC2 are joined, and some chargers then deliver no power. Each needs a resistor of 5.1 kΩ of its own")
	}
	for _, name := range []string{"CC1", "CC2"} {
		net, label := first(name)
		if net == board.NoNet || slices.ContainsFunc(c.design.Nets[net].Pins, func(p board.Pin) bool {
			other := &c.design.Comps[p.Comp]
			return other.Kind == board.Resistor && math.Abs(other.Value-usbOhms) <= usbSpread && c.other(p) == c.design.Ground() || p.Comp != comp && other.Record != nil
		}) {
			continue
		}
		c.Fault("E-USBC", label, "a USB-C device needs 5.1 kΩ from this pin to ground, otherwise the charger gives no power")
	}
	for _, twins := range [][2]string{{"Dp1", "Dp2"}, {"Dn1", "Dn2"}} {
		a, label := first(twins[0])
		if b, _ := first(twins[1]); a != board.NoNet && a != b {
			c.Fault("E-USBC", label, "%s and %s have to be joined, otherwise USB works only with the plug one way up", twins[0], twins[1])
		}
	}
	if power, _ := first("VBUS"); power != board.NoNet {
		c.Judged++
		var sum float64
		for _, i := range c.between(board.Capacitor, []int{power}, func(int) bool { return true }) {
			sum += c.design.Comps[i].Value
		}
		if sum > usbFarads*1.01 {
			c.Fault("E-USBC", conn.Ref, "%s sit directly on VBUS, USB allows 10 uF. Put them behind a series resistor or the regulator", units.Brief(sum, units.Farad))
		}
	}
}
