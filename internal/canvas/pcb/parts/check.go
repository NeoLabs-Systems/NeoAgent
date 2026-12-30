package parts

import (
	"maps"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// check looks at a record without its datasheet.
type check struct {
	*Record
	*verdict.Report
	id string
}

// Check reports what is wrong with a record in itself: names that fit nothing,
// values that contradict each other, pads that cannot be, and what is missing.
// Whether its numbers are true, only the datasheet can say. id is what the record is
// called.
func (r *Record) Check(id string, out *verdict.Report) {
	c := &check{r, out, id}
	c.pins()
	c.facts()
	c.order()
	c.requirements()
	c.notGiven()
	c.capacitors()
	c.pkg()
	for _, key := range r.Missing() {
		_, quantity, _ := SplitFact(key)
		c.Add(verdict.Gap, "P-GAP", c.at(key), "missing: %s", Quantities[quantity].Meaning)
	}
}

// at is a place in the record.
func (c *check) at(place string) string { return c.id + ":" + place }

// SplitFact takes the name of a fact apart, "IN.v_max" into the pin or domain it is
// about and the quantity.
func SplitFact(key string) (scope, quantity string, ok bool) {
	at := strings.LastIndexByte(key, '.')
	if at <= 0 {
		return "", "", false
	}
	return key[:at], key[at+1:], true
}

// has says whether a name is that of a pin or a domain.
func (r *Record) has(scope string) bool {
	return slices.ContainsFunc(r.Pins, func(p Pin) bool { return p.Name == scope || p.Number == scope || p.Domain == scope })
}

func (c *check) pins() {
	if len(c.Pins) == 0 {
		c.Add(verdict.Gap, "P-PIN", c.at("pins"), "the record has no pins; list all of them, a thermal pad too")
	}
	seen := map[string]bool{}
	for _, p := range c.Pins {
		c.Judged++
		if seen[p.Number] {
			c.Fault("P-PIN", c.at(p.Number), "pin %s is listed twice", p.Number)
		}
		seen[p.Number] = true
	}
}

// Fits says whether a unit is one for the quantity of a name. Logic levels can be a
// share of the supply.
func Fits(quantity string, u units.Unit) bool {
	return u.Of == Quantities[quantity].Of || u.Of == units.SupplyRatio && slices.Contains([]string{"vih_min", "vil_max", "voh_min", "vol_max"}, quantity)
}

func (c *check) facts() {
	for _, key := range slices.Sorted(maps.Keys(c.Facts)) {
		c.Judged++
		f := c.Facts[key]
		scope, name, ok := SplitFact(key)
		_, known := Quantities[name]
		unit, readable := units.ParseUnit(f.Unit)
		switch {
		case !ok:
			c.Fault("P-FACT", c.at(key), "a fact is named PIN.quantity or part.quantity")
		case !known:
			c.Fault("P-FACT", c.at(key), "there is no quantity %q; use %s", name, strings.Join(slices.Sorted(maps.Keys(Quantities)), ", "))
		case scope != "part" && !c.has(scope):
			c.Fault("P-FACT", c.at(key), "%q is neither a pin nor a domain of this part", scope)
		case !readable || !Fits(name, unit):
			c.Fault("P-FACT", c.at(key), "the unit %q does not fit %s", f.Unit, name)
		}
	}
}

// order compares facts that have to lie on one side of each other.
func (c *check) order() {
	for _, pair := range [][2]string{{"v_min", "v_max"}, {"v_max", "v_abs_max"}, {"vil_max", "vih_min"}, {"v_f_min", "v_f_max"}} {
		for _, key := range slices.Sorted(maps.Keys(c.Facts)) {
			scope, name, _ := SplitFact(key)
			low, high := c.Facts[key], c.Facts[scope+"."+pair[1]]
			a, _ := units.ParseUnit(low.Unit)
			b, ok := units.ParseUnit(high.Unit)
			if name == pair[0] && ok && a.Of == b.Of && low.Value*a.Scale > high.Value*b.Scale {
				c.Fault("P-ORDER", c.at(key), "%s (%v %s) is above %s (%v %s)", pair[0], low.Value, low.Unit, pair[1], high.Value, high.Unit)
			}
		}
	}
	if c.Kind != "ldo" {
		return
	}
	in := slices.IndexFunc(c.Pins, func(p Pin) bool { return p.Type == PowerIn })
	for i := range c.Pins {
		if p := &c.Pins[i]; in >= 0 && p.Type == PowerOut {
			top, known := c.Value(&c.Pins[in], "v_max", 0)
			if out, ok := c.Value(p, "v_out_nom", 0); ok && known && out >= top {
				c.Fault("P-ORDER", c.at(p.Name+".v_out_nom"), "a linear regulator cannot give %v V from at most %v V", out, top)
			}
		}
	}
}

// Size reads the limit of a requirement in base units; an empty one is none.
func (q Requirement) Size(limit string) (value float64, ok bool) {
	of := units.Ohm
	if q.What == "capacitor" {
		of = units.Farad
	}
	return units.Value(limit, of)
}

func (c *check) requirements() {
	for _, q := range c.Requires {
		c.Judged++
		at := c.at("requires." + q.What + "." + q.Pin)
		if len(c.Named(q.Pin)) == 0 {
			c.Fault("P-REQ", at, "there is no pin %s", q.Pin)
		}
		for _, limit := range []string{q.Min, q.Max} {
			if _, ok := q.Size(limit); limit != "" && !ok {
				c.Fault("P-REQ", at, "cannot read the value %q; write it as \"4.7kΩ\" or \"100nF\"", limit)
			}
		}
	}
}

func (c *check) notGiven() {
	for _, key := range slices.Sorted(maps.Keys(c.NotGiven)) {
		c.Judged++
		scope, what, _ := SplitFact(key)
		_, given := c.Facts[key]
		switch {
		case what != "v_abs_max" && what != "capacitor":
			c.Fault("P-NONE", c.at(key), "only PIN.v_abs_max and PIN.capacitor can be not given; every other gap has to be closed")
		case !c.has(scope):
			c.Fault("P-NONE", c.at(key), "%q is neither a pin nor a domain of this part", scope)
		case given:
			c.Fault("P-NONE", c.at(key), "this is declared as not given, but the record has a value")
		}
	}
}

// capacitors asks for what a chip needs at its supply. A record without a word about
// it nearly always means a chapter nobody read.
func (c *check) capacitors() {
	if !slices.Contains([]string{"ldo", "module", "ic", "sensor"}, c.Kind) {
		return
	}
	seen := map[string]bool{}
	for _, p := range c.Pins {
		supply := p.Name
		if p.Domain != "" {
			supply = p.Domain
		}
		if p.Type != PowerIn && (p.Type != PowerOut || c.Kind != "ldo") || seen[supply] {
			continue
		}
		seen[supply] = true
		named := slices.ContainsFunc(c.Requires, func(q Requirement) bool {
			return q.What == "capacitor" && slices.ContainsFunc(c.Named(q.Pin), func(o Pin) bool {
				return o.Name == p.Name || p.Domain != "" && o.Domain == p.Domain
			})
		})
		if _, none := c.NotGiven[supply+".capacitor"]; !named && !none {
			c.Add(verdict.Gap, "P-REQ", c.at(supply+".capacitor"), "the record names no capacitor for this pin: put what the datasheet asks for into requires, or the place that shows that it asks for none into not_given")
		}
	}
}
