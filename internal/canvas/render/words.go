package render

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// The words that views and renders share, as agents write them. null is the same as
// leaving a word out.

// Angle is where a camera stands: degrees around the model, 0 in front of it and 90 to
// the right, and above the ground.
type Angle struct{ Around, Above float64 }

// Sides are the usual angles by name.
var Sides = map[string]Angle{
	"front": {0, 0}, "right": {90, 0}, "back": {180, 0}, "left": {270, 0}, "top": {0, 90}, "bottom": {0, -90},
	"iso": {35, 30}, "iso-back": {215, 30}, "iso-below": {35, -30},
}

func (a Angle) String() string {
	for name, side := range Sides {
		if side == a {
			return name
		}
	}
	return Number(a.Around) + "° right, " + Number(a.Above) + "° up"
}

// UnmarshalJSON reads the name of a side, or [degrees around, degrees above].
func (a *Angle) UnmarshalJSON(raw []byte) error {
	var name string
	if json.Unmarshal(raw, &name) == nil {
		if side, known := Sides[name]; known {
			*a = side
			return nil
		}
	}
	var at []float64
	if json.Unmarshal(raw, &at) == nil && len(at) == 2 && math.Abs(at[1]) <= 90 {
		*a = Angle{at[0], at[1]}
		return nil
	}
	return fmt.Errorf("there is no side %s: use %s, or [degrees around to the right of the front, degrees up from -90 to 90]", raw, strings.Join(slices.Sorted(maps.Keys(Sides)), ", "))
}

// Names are one name, or a list of them.
type Names []string

// UnmarshalJSON reads them.
func (n *Names) UnmarshalJSON(raw []byte) error {
	var one string
	if string(raw) != "null" && json.Unmarshal(raw, &one) == nil {
		*n = Names{one}
		return nil
	}
	return json.Unmarshal(raw, (*[]string)(n))
}

// Spot is what to look at: parts and groups by their names, or a point of the model.
type Spot struct {
	Names Names
	Point *Vec
}

// UnmarshalJSON reads names, or [x, y, z].
func (s *Spot) UnmarshalJSON(raw []byte) error {
	var at []float64
	if json.Unmarshal(raw, &at) != nil || len(at) == 0 {
		return json.Unmarshal(raw, &s.Names)
	}
	if len(at) != 3 {
		return fmt.Errorf("a point is [x, y, z] in millimetres, not %s", raw)
	}
	s.Point = (*Vec)(at)
	return nil
}
