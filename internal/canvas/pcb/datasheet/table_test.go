package datasheet

import (
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
)

func TestTitles(t *testing.T) {
	t.Parallel()
	for row, want := range map[string]title{
		"7.1 Absolute Maximum Ratings(1)":                     damageTitle,
		"MAXIMUM RATINGS (TA = 25°C)":                         damageTitle,
		"Recommended Operating Conditions":                    otherTitle,
		"DC Characteristics (VDD = 3.3 V)":                    otherTitle,
		"Thermal resistance, junction to ambient | 480 | K/W": noTitle,
		"7.1 Absolute Maximum Ratings . . . . . 5":            noTitle,
		"Stresses beyond Absolute Maximum Ratings":            noTitle,
		"Supply voltage | 5.5 | V":                            noTitle,
	} {
		if got := titleOf(row); got != want {
			t.Errorf("%q is %d, want %d", row, got, want)
		}
	}
}

// drawn is a part with four pins in a drawing, for two packages above their captions.
func drawn(tb testing.TB, over bool) *Document {
	s := (&pcbtest.PDF{}).Page()
	caption := 200.0
	if over {
		caption = 90
	}
	for i, names := range [][4]string{{"SCL", "GND", "ALERT", "VDD"}, {"GND", "SCL", "VDD", "ALERT"}} {
		x := 60 + 260*float64(i)
		s.Put(x, 120, names[0]).Put(x+40, 120, "1").Put(x+80, 120, "4").Put(x+100, 120, names[3])
		s.Put(x, 150, names[1]).Put(x+40, 150, "2").Put(x+80, 150, "3").Put(x+100, 150, names[2])
	}
	s.Put(80, caption, "Figure 1. DRL Package").Put(340, caption, "Figure 2. DBV Package")
	return open(tb, s.Bytes())
}

func TestPinsInADrawing(t *testing.T) {
	t.Parallel()
	pins := func(caption string, names ...string) *parts.Record {
		r := &parts.Record{PinSource: parts.PinSource{Pages: []int{1}, Mode: "drawing", Caption: caption}}
		for i, name := range names {
			r.Pins = append(r.Pins, parts.Pin{Number: string(rune('1' + i)), Name: name})
		}
		return r
	}
	for _, over := range []bool{false, true} {
		d := drawn(t, over)
		for _, c := range []struct {
			name  string
			r     *parts.Record
			wrong string
		}{
			{"the right package", pins("DRL Package", "SCL", "GND", "ALERT", "VDD"), ""},
			{"the other package", pins("DBV Package", "GND", "SCL", "VDD", "ALERT"), ""},
			{"pins of the other package", pins("DBV Package", "SCL", "GND", "ALERT", "VDD"), "SCL"},
			{"a caption that is not there", pins("DGK Package", "SCL", "GND", "ALERT", "VDD"), `the caption "DGK Package" is not on page 1`},
			{"a name that is not there", pins("DRL Package", "SCL", "GND", "INT", "VDD"), "does not show the name INT with the number 3"},
		} {
			got := d.provePins(c.r)
			if c.wrong == "" && len(got) > 0 || c.wrong != "" && !slices.ContainsFunc(got, func(m struct{ at, text string }) bool { return strings.Contains(m.text, c.wrong) }) {
				t.Errorf("%s: %v", c.name, got)
			}
		}
	}
}

func TestPinCells(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		text, number string
		want         bool
	}{{"4", "4", true}, {"4,9", "9", true}, {"4-7", "6", true}, {"4-7", "8", false}, {"14", "4", false}, {"B12", "B12", true}} {
		if got := (cell{text: c.text}).has(c.number); got != c.want {
			t.Errorf("%q has %s: %v", c.text, c.number, got)
		}
	}
	for _, c := range []struct {
		text, name string
		want       bool
	}{{"SDA", "SDA", true}, {"SDA(1)", "SDA", true}, {"TXD/IO1", "IO1", true}, {"IO12", "IO1", false}, {"VDDIO", "VDD", false}} {
		if got := named(c.text, c.name); got != c.want {
			t.Errorf("%q names %s: %v", c.text, c.name, got)
		}
	}
}
