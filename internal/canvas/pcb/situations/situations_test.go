package situations_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/situations"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

func run(d *board.Design) (*verdict.Report, []situations.Curve) {
	return situations.Run(d, circuit.Analyse(d))
}

func TestExamplesPass(t *testing.T) {
	t.Parallel()
	for _, name := range []string{pcbtest.Small, pcbtest.Large} {
		if r, _ := run(pcbtest.Example(t, name)); r.Verdict() != "passed" || len(r.Findings) > 0 {
			t.Errorf("%s is %s: %+v", name, r.Verdict(), r.Findings)
		}
	}
}

func TestFaultsAreCaught(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		swaps []string
		// want is every finding: its rule, where it is, and some of its words.
		want []string
	}{
		{"nothing holds the chip back", []string{`cap("C5", "1uF", "EN", "GND", { volts: 10 });`, ""}, []string{"S-START U2.2(EN)|before 3V3 is good"}},
		{"chip held back for ever", []string{`res("R3", "10k", "3V3", "EN")`, `res("R3", "10k", "GND", "EN")`}, []string{"S-START U2.2(EN)|never starts"}},
		{"supply too low", []string{"min: 4.4", "min: 2.9"}, []string{"S-CORNER 3V3|the lowest supply and full load it falls to", "S-START U2.2(EN)|with the lowest supply the chip never starts"}},
		{"supply too high", []string{"max: 5.5, amps", "max: 7, amps"}, []string{"S-CORNER VIN|it rises to 7 V", "S-HOTPLUG VIN|damaged above 6 V"}},
		{"nothing damps the cable", []string{`res("R9", "1", "VBUS"`, `res("R9", "0.01", "VBUS"`}, []string{"S-HOTPLUG VIN|damaged above 6 V"}},
		{"too little capacitance", []string{`cap("C2", "10uF"`, `cap("C2", "1uF"`}, []string{"S-STEP 3V3|suddenly draw 345 mA more"}},
		{"regulator overloaded", []string{`load("3V3", { amps: 0.02`, `load("3V3", { amps: 0.6`}, []string{"S-CORNER 3V3|full load it falls to"}},
		{
			"divider that protects a pin alone", []string{`header("J3"`, `res("R20", "10k", "VBUS", "IO0"); res("R21", "10k", "IO0", "GND"); header("J3"`},
			[]string{"S-FAULT R20|is shorted, it damages others: U2.18(IO0) sees 5.5 V", "S-FAULT R21|breaks open, it damages others: U2.18(IO0) sees 5.5 V"},
		},
		{"no supply", []string{`supply("VBUS"`, `0 && supply("VBUS"`}, []string{"S-SUPPLY esp32-sensor|no net has a known voltage"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, _ := run(pcbtest.Example(t, pcbtest.Large, c.swaps...))
			var got []string
			for i, f := range r.Findings {
				got = append(got, f.Rule+" "+f.At+"|"+f.Text)
				if i < len(c.want) {
					place, words, _ := strings.Cut(c.want[i], "|")
					if f.Rule+" "+f.At != place || !strings.Contains(f.Text, words) {
						t.Errorf("finding %d is not %q", i+1, c.want[i])
					}
				}
			}
			if t.Logf("%s", strings.Join(got, "\n")); len(got) != len(c.want) {
				t.Errorf("got %d findings, want %d", len(got), len(c.want))
			}
		})
	}
}

// The facts of a chip decide whether its start can be judged and whether it has to be.
func TestFactsOfTheStart(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, board, chip, fact string
		change                  func(parts.Fact) (parts.Fact, bool)
		want                    []verdict.Level
	}{
		{"nobody knows when it starts", pcbtest.Large, "U2", "3V3.vih_min", func(f parts.Fact) (parts.Fact, bool) { return f, false }, []verdict.Level{verdict.Gap}},
		{"the datasheet ties the pin to the supply", pcbtest.Small, "U2", "VDD.v_min", func(f parts.Fact) (parts.Fact, bool) { f.Value = 3; return f, true }, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			d := pcbtest.Example(t, c.board)
			chip, _ := d.Comp(c.chip)
			record := *d.Comps[chip].Record
			record.Facts = maps.Clone(record.Facts)
			fact, ok := record.Facts[c.fact]
			if !ok {
				t.Fatalf("%s has no fact %s: %v", c.chip, c.fact, slices.Sorted(maps.Keys(record.Facts)))
			}
			if fact, ok = c.change(fact); ok {
				record.Facts[c.fact] = fact
			} else {
				delete(record.Facts, c.fact)
			}
			d.Comps[chip].Record = &record
			r, _ := run(d)
			var got []verdict.Level
			for _, f := range r.Findings {
				if f.Rule == "S-START" {
					got = append(got, f.Level)
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %+v", r.Findings)
			}
		})
	}
}

func TestCurves(t *testing.T) {
	t.Parallel()
	_, curves := run(pcbtest.Example(t, pcbtest.Large))
	var names []string
	at := map[string]situations.Curve{}
	for _, c := range curves {
		name := c.Name + " " + c.Net
		names, at[name] = append(names, name), c
		if len(c.T) != len(c.V) || len(c.T) < 100 || len(c.T) > 300 || !slices.IsSorted(c.T) {
			t.Errorf("%s has %d times and %d values", name, len(c.T), len(c.V))
		}
	}
	if want := []string{
		"plugging in VBUS", "plugging in VIN", "plugging in 3V3", "start-up VBUS", "start-up VIN", "start-up 3V3", "start-up EN", "load step 3V3", "short circuit 3V3",
	}; !slices.Equal(names, want) {
		t.Errorf("got %q", names)
	}
	// The peak has to survive thinning out, and the limits come from the datasheets.
	if c := at["plugging in VIN"]; slices.Max(c.V) < 5.3 || c.High != 6 || c.Low != 0 {
		t.Errorf("plugging in goes up to %v V, allowed is %v to %v", slices.Max(c.V), c.Low, c.High)
	}
	if c := at["load step 3V3"]; slices.Min(c.V) > 3.1 || c.V[len(c.V)-1] < 3.25 || c.Low != 3 || c.High != 3.6 {
		t.Errorf("the load step goes down to %v V and ends at %v V, allowed is %v to %v", slices.Min(c.V), c.V[len(c.V)-1], c.Low, c.High)
	}
	if c := at["short circuit 3V3"]; slices.Min(c.V) > 0.1 || c.V[len(c.V)-1] < 3.25 {
		t.Errorf("the short circuit goes down to %v V and ends at %v V", slices.Min(c.V), c.V[len(c.V)-1])
	}
}
