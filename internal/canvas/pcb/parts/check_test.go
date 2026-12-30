package parts

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// changed is a copy of a library part that a test can spoil.
func changed(t *testing.T, id string, spoil func(*Record)) *Record {
	t.Helper()
	text, err := json.Marshal(Library()[id])
	if err != nil {
		t.Fatal(err)
	}
	r, err := Parse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	spoil(r)
	return r
}

func setFact(key string, value float64, unit string) func(*Record) {
	return func(r *Record) {
		f := r.Facts[key]
		f.Value, f.Unit = value, unit
		r.Facts[key] = f
	}
}

func TestCheckFindsWhatCannotBe(t *testing.T) {
	t.Parallel()
	mirror := func(r *Record) {
		rows := r.Package.Rows
		slices.Reverse(rows.Left)
		slices.Reverse(rows.Right)
		rows.Left, rows.Right = rows.Right, rows.Left
	}
	for _, c := range []struct {
		name  string
		id    string
		spoil func(*Record)
		level verdict.Level
		want  string // rule, place and a piece of the text
	}{
		{"pin twice", "tmp102", func(r *Record) { r.Pins[1].Number = r.Pins[0].Number }, verdict.Fault, "P-PIN x:1 listed twice"},
		{"no pins", "tmp102", func(r *Record) { r.Pins = nil }, verdict.Gap, "P-PIN x:pins has no pins"},
		{"unknown quantity", "tmp102", func(r *Record) { r.Facts["V+.volts"] = Fact{Unit: "V"} }, verdict.Fault, `P-FACT x:V+.volts no quantity "volts"`},
		{"unknown pin", "tmp102", func(r *Record) { r.Facts["VCC.v_min"] = Fact{Unit: "V"} }, verdict.Fault, "P-FACT x:VCC.v_min neither a pin nor a domain"},
		{"key without a pin", "tmp102", func(r *Record) { r.Facts["v_min"] = Fact{Unit: "V"} }, verdict.Fault, "P-FACT x:v_min PIN.quantity"},
		{"wrong unit", "tmp102", setFact("V+.v_max", 3.6, "mA"), verdict.Fault, `P-FACT x:V+.v_max unit "mA" does not fit`},
		{"limits crossed", "tmp102", setFact("V+.v_max", 1000, "mV"), verdict.Fault, "P-ORDER x:V+.v_min is above v_max"},
		{"more out than in", "tlv75533dbv", setFact("OUT.v_out_nom", 12, "V"), verdict.Fault, "P-ORDER x:OUT.v_out_nom cannot give 12 V"},
		{"a missing fact", "tmp102", func(r *Record) { delete(r.Facts, "V+.v_max") }, verdict.Gap, "P-GAP x:V+.v_max missing: highest recommended"},
		{"capacitor at no pin", "tmp102", func(r *Record) { r.Requires[0].Pin = "VCC" }, verdict.Fault, "P-REQ x:requires.capacitor.VCC no pin VCC"},
		{"unreadable value", "tlv75533dbv", func(r *Record) { r.Requires[0].Min = "some" }, verdict.Fault, `P-REQ x:requires. cannot read the value "some"`},
		{"nothing about capacitors", "tmp102", func(r *Record) { r.Requires = nil }, verdict.Gap, "P-REQ x:V+.capacitor names no capacitor"},
		{"gap declared away", "tmp102", func(r *Record) { r.NotGiven = map[string]Source{"V+.v_min": {}} }, verdict.Fault, "P-NONE x:V+.v_min has to be closed"},
		{"given and not given", "tmp102", func(r *Record) { r.NotGiven = map[string]Source{"V+.v_abs_max": {}} }, verdict.Fault, "P-NONE x:V+.v_abs_max but the record has a value"},
		{"dimension without a value", "tmp102", func(r *Record) { r.Package.Dims["X"] = Dim{} }, verdict.Fault, "P-DIM x:X has no value"},
		{"dimension upside down", "tmp102", func(r *Record) { low, high := 2.0, 1.0; r.Package.Dims["X"] = Dim{Min: &low, Max: &high} }, verdict.Fault, "P-DIM x:X out of order"},
		{"sum that does not hold", "tmp102", func(r *Record) { r.Package.Checks = []string{"D = 4*e"} }, verdict.Fault, "P-CHECK x:package.checks does not hold"},
		{"sum with a typed length", "tmp102", func(r *Record) { r.Package.Checks = []string{"D = e + 1.1"} }, verdict.Fault, "P-CHECK x:package.checks proves nothing"},
		{"sum of itself", "tmp102", func(r *Record) { r.Package.Checks = []string{"D = D"} }, verdict.Fault, "P-CHECK x:package.checks stands on both sides"},
		{"typed pitch", "tmp102", func(r *Record) { r.Package.Rows.Pitch = "0.5" }, verdict.Fault, "P-FOOTPRINT x:package typed in"},
		{"pin without a pad", "tmp102", func(r *Record) { r.Pins = append(r.Pins, Pin{Number: "7", Name: "NC", Type: "nc"}) }, verdict.Fault, "P-FOOTPRINT x:7 has no pad"},
		{"pad without a pin", "tmp102", func(r *Record) { r.Pins = r.Pins[:5] }, verdict.Fault, "P-FOOTPRINT x:6 has no pin"},
		{"mirrored", "tmp102", mirror, verdict.Fault, "P-MIRROR x:package clockwise"},
		{"mirrored on purpose", "tmp102", func(r *Record) { mirror(r); r.Package.Numbering = &Source{} }, verdict.Look, "P-MIRROR x:package unusual way"},
		{"wrong outline", "tmp102", func(r *Record) { r.Package.Standard = "SOIC-8" }, verdict.Fault, "P-STD x:package SOIC-8 has 8 pins"},
		{"unknown outline", "tmp102", func(r *Record) { r.Package.Standard = "ODD-6" }, verdict.Warning, "P-STD x:package ODD-6 is not known here"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var report verdict.Report
			changed(t, c.id, c.spoil).Check("x", &report)
			rule, rest, _ := strings.Cut(c.want, " ")
			place, text, _ := strings.Cut(rest, " ")
			if !slices.ContainsFunc(report.Findings, func(f verdict.Finding) bool {
				return f.Level == c.level && f.Rule == rule && strings.HasPrefix(f.At, place) && strings.Contains(f.Text, text)
			}) {
				t.Errorf("want %s %s, got %+v", c.level, c.want, report.Findings)
			}
		})
	}
}

// A dimension off by a tenth of a millimetre shows where the body and the land
// pattern, or a sum, are there to compare it with.
func TestMisreadPitchIsFound(t *testing.T) {
	t.Parallel()
	for id := range Library() {
		if Library()[id].Package.Standard == "" || Library()[id].Package.Rows == nil {
			continue
		}
		var report verdict.Report
		changed(t, id, func(r *Record) {
			d := r.Package.Dims[r.Package.Rows.Pitch]
			for _, v := range []*float64{d.Min, d.Nom, d.Max} {
				if v != nil {
					*v += 0.1
				}
			}
		}).Check(id, &report)
		if report.Verdict() != "failed" {
			t.Errorf("%s with a wrong pitch is %s", id, report.Verdict())
		}
	}
}

func TestUnproven(t *testing.T) {
	t.Parallel()
	r := changed(t, "tmp102", func(r *Record) {})
	if left := r.Package.Unproven(); left != nil {
		t.Errorf("land pattern and body agree, but %v are unproven", left)
	}
	r.Package.IPC = nil
	if left := r.Package.Unproven(); len(left) != len(r.Package.Dims) {
		t.Errorf("nothing confirms the dimensions, but only %v are unproven", left)
	}
}
