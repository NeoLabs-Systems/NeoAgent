// Package parts knows what boards are made of: bought parts, each with a record of
// what its datasheet says, and the plain ones that need none. Pads are computed from
// the dimensions of a record, never typed.
package parts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// Record is what is known about a part. Every number has the place in the datasheet
// it comes from.
type Record struct {
	MPN          string `json:"mpn"` // the exact order code
	Manufacturer string `json:"manufacturer"`
	Kind         string `json:"kind"`
	Description  string `json:"description,omitempty"`
	// Datasheet is the PDF of the manufacturer: a file of the user, or, for the
	// parts of the library, its public address.
	Datasheet string `json:"datasheet"`
	// Checksum is the SHA-256 of the datasheet a part of the library was proven with.
	Checksum string `json:"datasheet_sha256,omitempty"`
	// Ordering shows how the order code is built, if it is not printed as a whole.
	Ordering  *Source   `json:"ordering,omitempty"`
	Package   Package   `json:"package"`
	PinSource PinSource `json:"pin_source"`
	Pins      []Pin     `json:"pins"`
	// Facts are named "PIN.quantity" or "part.quantity", such as "IN.v_max".
	Facts map[string]Fact `json:"facts,omitempty"`
	// Requires is what the datasheet asks for around the part.
	Requires []Requirement `json:"requires,omitempty"`
	// NotGiven is what the datasheet does not say, with the place that shows it:
	// "VDD.v_abs_max", or "VDD.capacitor" where it asks for none.
	NotGiven map[string]Source `json:"not_given,omitempty"`
	// Supply are order numbers of suppliers, such as "lcsc". Nothing checks them.
	Supply map[string]string `json:"supply,omitempty"`
}

// Source is a place in a datasheet. Quote is the text there, word for word.
type Source struct {
	Page  int    `json:"page"`
	Quote string `json:"quote,omitempty"`
	// Label is a heading or row title in the same table, where the quote alone does
	// not say what the number means.
	Label string `json:"label,omitempty"`
	// Column is the heading above the right number, where a row has several.
	Column string `json:"column,omitempty"`
	// Code is the piece of the order code that stands for the value.
	Code string `json:"code,omitempty"`
	// Image says what can be seen, where the page has the value only as a picture.
	Image string `json:"image,omitempty"`
}

// PinSource says where the pins are listed. Mode is "table", "drawing" or "image".
type PinSource struct {
	Pages   []int  `json:"pages"`
	Mode    string `json:"mode"`
	Column  string `json:"column,omitempty"`  // heading of the numbers, if there are several
	Caption string `json:"caption,omitempty"` // of the right one of several drawings
	Image   string `json:"image,omitempty"`
}

// Pin is a connection of a part. Domain is the supply its limits and levels go by.
type Pin struct {
	Number string  `json:"n"`
	Name   string  `json:"name"`
	Type   PinType `json:"type"`
	Domain string  `json:"domain,omitempty"`
}

// PinType is what a pin does.
type PinType string

// The types of pins.
const (
	Ground    PinType = "ground"
	PowerIn   PinType = "power_in"
	PowerOut  PinType = "power_out"
	Input     PinType = "input"
	Output    PinType = "output"
	Both      PinType = "bidir"
	OpenDrain PinType = "open_drain"
	Analog    PinType = "analog"
	Passive   PinType = "passive"
	NoConnect PinType = "nc"
)

// PinTypes are all types of pins.
var PinTypes = []PinType{Ground, PowerIn, PowerOut, Input, Output, Both, OpenDrain, Analog, Passive, NoConnect}

// Kinds are the kinds of parts with a record.
var Kinds = []string{"ldo", "module", "ic", "sensor", "connector", "esd", "led", "diode", "mosfet", "crystal", "switch", "other"}

// Fact is a value from the datasheet.
type Fact struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
	Cite  Source  `json:"cite"`
	Cond  string  `json:"cond,omitempty"` // the condition it holds for
}

// Requirement is a part or a connection the datasheet asks for. What is one of
// Requirements; To is the other end or the rail.
type Requirement struct {
	What string `json:"what"`
	Pin  string `json:"pin"`
	To   string `json:"to,omitempty"`
	Min  string `json:"min,omitempty"`
	Max  string `json:"max,omitempty"`
	// Within is how close it has to be, in mm, if the datasheet gives a number.
	Within float64 `json:"within_mm,omitempty"`
	Cite   Source  `json:"cite"`
}

// Requirements are the things a datasheet can ask for.
var Requirements = []string{"capacitor", "resistor", "pullup", "pulldown", "tie", "not_floating", "float"}

// Parse reads a record. It complains about words it does not know, since a
// misspelled one would go unnoticed.
func Parse(text string) (*Record, error) {
	var r Record
	in := json.NewDecoder(bytes.NewReader([]byte(text)))
	in.DisallowUnknownFields()
	if err := in.Decode(&r); err != nil {
		return nil, err
	}
	switch {
	case r.MPN == "":
		return nil, fmt.Errorf("mpn is missing: the exact order code of the part")
	case !slices.Contains(Kinds, r.Kind):
		return nil, fmt.Errorf("kind %q is unknown: use %s", r.Kind, strings.Join(Kinds, ", "))
	}
	for _, p := range r.Pins {
		if !slices.Contains(PinTypes, p.Type) {
			return nil, fmt.Errorf("type %q of pin %s is unknown: use %s", p.Type, p.Number, list(PinTypes))
		}
	}
	for _, q := range r.Requires {
		if !slices.Contains(Requirements, q.What) {
			return nil, fmt.Errorf("requires %q is unknown: use %s", q.What, strings.Join(Requirements, ", "))
		}
	}
	return &r, nil
}

func list[T ~string](words []T) string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = string(w)
	}
	return strings.Join(out, ", ")
}

// Pin finds a pin by its number.
func (r *Record) Pin(number string) *Pin {
	for i := range r.Pins {
		if r.Pins[i].Number == number {
			return &r.Pins[i]
		}
	}
	return nil
}

// Named lists the pins with a name, or the one with that number.
func (r *Record) Named(name string) []Pin {
	var out []Pin
	for _, p := range r.Pins {
		if p.Name == name {
			out = append(out, p)
		}
	}
	if p := r.Pin(name); out == nil && p != nil {
		out = []Pin{*p}
	}
	return out
}

// scopes are the names a fact about a pin can go by, the closest first.
func (p *Pin) scopes() []string {
	out := []string{p.Name, p.Number}
	if p.Domain != "" {
		out = append(out, p.Domain)
	}
	return out
}

// Fact looks a quantity up for a pin: under its own name, then its domain, then the
// whole part. pin may be nil.
func (r *Record) Fact(pin *Pin, quantity string) (Fact, bool) {
	if pin != nil {
		for _, scope := range pin.scopes() {
			if f, ok := r.Facts[scope+"."+quantity]; ok {
				return f, true
			}
		}
		if quantity == "v_abs_max" { // where there is no damage limit, the highest operating voltage is one
			for _, scope := range pin.scopes() {
				if _, ok := r.NotGiven[scope+"."+quantity]; ok {
					return r.Fact(pin, "v_max")
				}
			}
		}
	}
	f, ok := r.Facts["part."+quantity]
	return f, ok
}

// Value is a fact in base units. A share of a supply is taken of the voltage given;
// with 0 for an unknown one there is no value.
func (r *Record) Value(pin *Pin, quantity string, supply float64) (float64, bool) {
	f, ok := r.Fact(pin, quantity)
	if !ok {
		return 0, false
	}
	u, ok := units.ParseUnit(f.Unit)
	if u.Of == units.SupplyRatio {
		return f.Value * supply, ok && supply != 0
	}
	return f.Value * u.Scale, ok
}

// Missing lists the facts a board needs from this kind of part and the record lacks.
func (r *Record) Missing() []string {
	var out []string
	need := func(scope, quantity string) {
		key := scope + "." + quantity
		at := slices.IndexFunc(r.Pins, func(p Pin) bool { return p.Name == scope || p.Domain == scope })
		var pin *Pin
		if at >= 0 {
			pin = &r.Pins[at]
		}
		_, known := r.Fact(pin, quantity)
		_, none := r.NotGiven[key]
		if !known && !none && !slices.Contains(out, key) {
			out = append(out, key)
		}
	}
	for _, p := range r.Pins {
		scope := p.Name
		if p.Domain != "" {
			scope = p.Domain
		}
		switch p.Type {
		case PowerIn:
			for _, q := range []string{"v_min", "v_max", "v_abs_max"} {
				need(scope, q)
			}
			if r.Kind != "ldo" {
				need(scope, "i_supply_max")
			}
		case PowerOut:
			if r.Kind == "ldo" {
				need(p.Name, "v_out_nom")
				need(p.Name, "i_out_max")
			}
		case Input, Both:
			if p.Domain != "" {
				need(scope, "vih_min")
				need(scope, "vil_max")
			}
		}
	}
	switch r.Kind {
	case "ldo":
		need("part", "v_dropout_max")
		need("part", "theta_ja")
		need("part", "t_j_max")
	case "led", "diode":
		need("part", "v_f_max")
		need("part", "i_f_max")
	}
	return out
}
