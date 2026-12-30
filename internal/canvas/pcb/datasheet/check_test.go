package datasheet

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

func faults(r *verdict.Report) []string {
	var out []string
	for _, f := range r.Findings {
		if f.Level == verdict.Fault || f.Level == verdict.Gap {
			out = append(out, fmt.Sprintf("%s %s %s: %s", f.Level, f.Rule, f.At, f.Text))
		}
	}
	return out
}

func TestTrueRecordPasses(t *testing.T) {
	t.Parallel()
	report := Check("nl755", record(t), open(t, pcbtest.Datasheet()))
	if report.Verdict() != "passed" || report.Judged < 30 {
		t.Errorf("%s after %d checks: %s", report.Verdict(), report.Judged, strings.Join(faults(report), "\n"))
	}
	for _, f := range report.Findings {
		if f.Level != verdict.Note {
			t.Errorf("%s %s %s: %s", f.Level, f.Rule, f.At, f.Text)
		}
	}
}

func TestInventedValuesAreCaught(t *testing.T) {
	t.Parallel()
	d := open(t, pcbtest.Datasheet())
	caught := func(what string, r *parts.Record) {
		if len(faults(Check("nl755", r, d))) == 0 {
			t.Errorf("%s was not caught", what)
		}
	}
	for key := range record(t).Facts {
		for _, factor := range []float64{1.1, 0.5, 10, 1000} {
			r := record(t)
			f := r.Facts[key]
			f.Value *= factor
			r.Facts[key] = f
			caught(fmt.Sprintf("%s times %v", key, factor), r)
		}
		r := record(t)
		f := r.Facts[key]
		f.Cite.Page++
		r.Facts[key] = f
		caught(key+" from the next page", r)
		r = record(t)
		f = r.Facts[key]
		f.Cite.Quote = fmt.Sprintf("%s %v %s", key, f.Value, f.Unit)
		r.Facts[key] = f
		caught(key+" with a quote from memory", r)
	}
	for name := range record(t).Package.Dims {
		r := record(t)
		for _, v := range []*float64{r.Package.Dims[name].Min, r.Package.Dims[name].Nom, r.Package.Dims[name].Max} {
			if v != nil {
				*v += 0.1
			}
		}
		caught(name+" plus 0.1 mm", r)
	}
}

func TestSwappedPinsAreCaught(t *testing.T) {
	t.Parallel()
	d := open(t, pcbtest.Datasheet())
	n := len(record(t).Pins)
	for i := range n {
		for j := range i {
			r := record(t)
			r.Pins[i].Name, r.Pins[j].Name = r.Pins[j].Name, r.Pins[i].Name
			if report := Check("nl755", r, d); !slices.ContainsFunc(report.Findings, func(f verdict.Finding) bool { return f.Rule == "P-PINOUT" && f.Level == verdict.Fault }) {
				t.Errorf("pins %s and %s swapped: %v", r.Pins[i].Number, r.Pins[j].Number, faults(report))
			}
		}
	}
}

// Mistakes a model makes with a real datasheet, and what it has to be told.
func TestTypicalMistakes(t *testing.T) {
	t.Parallel()
	d := open(t, pcbtest.Datasheet())
	const operating, damage = `"quote": "VIN Input voltage 1.45 5.5 V"`, `"quote": "VIN Supply voltage –0.3 6.5 V"`
	for _, c := range []struct {
		name  string
		swaps []string
		want  string
	}{
		{"damage limit as operating voltage", []string{`"IN.v_max": {"value": 5.5, "unit": "V", "cite": {"page": 3, ` + operating, `"IN.v_max": {"value": 6.5, "unit": "V", "cite": {"page": 3, ` + damage}, "never operating values"},
		{"operating voltage as damage limit", []string{`"value": 6.5, "unit": "V", "cite": {"page": 3, ` + damage, `"value": 5.5, "unit": "V", "cite": {"page": 3, ` + operating}, "not to the absolute maximum ratings"},
		{"minimum as maximum", []string{`"IN.v_max": {"value": 5.5`, `"IN.v_max": {"value": 1.45`}, "stands in the column min, but this needs the one for max"},
		{"typical as guaranteed", []string{`"value": 215`, `"value": 150`}, "stands in the column typ"},
		{"row for another output voltage", []string{`"value": 215`, `"value": 310`, `3.3V ≤ VOUT < 5.0V 150 215 mV`, `1.8V ≤ VOUT < 3.3V 190 310 mV`}, `this row holds for "VOUT < 3.3V", this part gives 3.3 V`},
		{"value of another package", []string{`"value": 231.1`, `"value": 92.5`}, `does not stand below the heading "DBV"`},
		{"package not named", []string{`, "column": "DBV"}}`, `}}`}, "name the heading above the right one in column"},
		{"unknown heading", []string{`"column": "DBV"}}`, `"column": "DRV"}}`}, `the heading "DRV" is not above the value`},
		{"unit lost", []string{`"value": 500, "unit": "mA"`, `"value": 500, "unit": "A"`}, "is not in the quoted text"},
		{"quote without its unit", []string{`IOUT Output current 0 500 mA`, `Output current`}, "the numbers there are: none"},
		{"code of another version", []string{`"value": 3.3, "unit": "V", "cite": {"page": 5, "quote": "33 = 3.3V"`, `"value": 3.3, "unit": "V", "cite": {"page": 5, "quote": "18 = 1.8V"`}, `explains the code "18"`},
		{"code that is not in the order code", []string{`"value": 3.3, "unit": "V", "cite": {"page": 5, "quote": "33 = 3.3V", "code": "33"`, `"value": 1.8, "unit": "V", "cite": {"page": 5, "quote": "18 = 1.8V", "code": "18"`}, `does not contain "18"`},
		{"pins of another package", []string{`"column": "DBV"},`, `"column": "DYD"},`}, "column DYD"},
		{"no package for the pins", []string{`"mode": "table", "column": "DBV"`, `"mode": "table"`}, "one column of numbers for each package"},
		{"wrong datasheet", []string{`"NL75533PDBVR"`, `"XY10033PDBVR"`}, "the wrong document or the wrong code"},
		{"label of another table", []string{`"quote": "IOUT Output current 0 500 mA"`, `"quote": "0 500 mA", "label": "Storage temperature"`}, "is not in the same table"},
		{"picture without a word", []string{`"quote": "1.9"`, `"image": "seen"`}, "image needs a sentence"},
		{"size of a capacitor", []string{`"min": "2.2uF"`, `"min": "1uF"`}, "1 uF is not in the quoted text"},
		{"no such page", []string{`{"page": 6, "quote": "1.9"}`, `{"page": 60, "quote": "1.9"}`}, "there is no page 60: the datasheet has 6"},
		{"no unit on the drawing", []string{`"quote": "All linear dimensions are in millimeters"`, `"quote": "NOTES"`}, "does not say that the drawing is in mm"},
		{"a limit denied", []string{`"IN.v_abs_max": {"value": 6.5, "unit": "V", "cite": {"page": 3, ` + damage + `}},`, ``, `"requires": [`, `"not_given": {"IN.v_abs_max": {"page": 3, "quote": "Absolute Maximum Ratings"}}, "requires": [`}, "the datasheet does give a limit on page 3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			report := Check("nl755", record(t, c.swaps...), d)
			if got := faults(report); !slices.ContainsFunc(got, func(f string) bool { return strings.Contains(f, c.want) }) {
				t.Errorf("wanted %q, got:\n%s", c.want, strings.Join(got, "\n"))
			}
		})
	}
}

// What no program can prove is handed to a person by name.
func TestPicturesGoToAPerson(t *testing.T) {
	t.Parallel()
	r := record(t,
		`{"value": 125, "unit": "°C", "cite": {"page": 3, "quote": "TJ Junction temperature -40 125 °C"}}`, `{"value": 126, "unit": "°C", "cite": {"page": 3, "image": "curve in the upper right, ends at 126"}}`,
		`"pages": [2], "mode": "table", "column": "DBV"`, `"pages": [2], "mode": "image", "image": "top view with pin 1 at the left"`,
		`"land": {"cx": "C", "len": "PL", "wid": "PW"},`, ``)
	report := Check("nl755", r, open(t, pcbtest.Datasheet()))
	if report.Verdict() != "passed" {
		t.Fatal(strings.Join(faults(report), "\n"))
	}
	var looks []string
	for _, f := range report.Findings {
		if f.Level == verdict.Look {
			looks = append(looks, f.At+": "+f.Text)
		}
	}
	all := strings.Join(looks, "\n")
	for _, want := range []string{"nl755:part.t_j_max: 126 °C was read from a picture", "nl755:pins: the pins were read from a picture", "nothing confirms the dimensions C, D, E, H, L, PL, PW, b"} {
		if !strings.Contains(all, want) {
			t.Errorf("%q is missing in:\n%s", want, all)
		}
	}
}

func TestWithoutTheDatasheet(t *testing.T) {
	t.Parallel()
	if report := Check("nl755", record(t), nil); report.Verdict() != "incomplete" {
		t.Errorf("a record nobody can prove is %s", report.Verdict())
	}
	for id, r := range parts.Library() {
		if report := Check(id, r, nil); report.Verdict() != "passed" {
			t.Errorf("%s is %s: %s", id, report.Verdict(), strings.Join(faults(report), "\n"))
		}
	}
	copied := *parts.Library()["tmp102"]
	if report := Check("tmp102", &copied, nil); report.Verdict() == "passed" {
		t.Error("a changed copy counts as proven")
	}
}

func TestMissing(t *testing.T) {
	t.Parallel()
	r := record(t)
	delete(r.Facts, "IN.v_abs_max")
	delete(r.Facts, "part.theta_ja")
	gaps := Missing(r, open(t, pcbtest.Datasheet()))
	want := map[string]string{"IN.v_abs_max": "VIN | Supply voltage | -0.3 | 6.5 | V", "part.theta_ja": "Junction-to-ambient thermal resistance | 231.1 | 92.5 | °C/W"}
	if len(gaps) != len(want) {
		t.Fatalf("got %v", gaps)
	}
	for _, gap := range gaps {
		if !slices.ContainsFunc(gap.Rows, func(h Hit) bool { return strings.Contains(h.Text, want[gap.Fact]) }) || len(gap.Rows) > likely {
			t.Errorf("%s most likely stands in %v", gap.Fact, gap.Rows)
		}
	}
}

// Every fact a record can lack has words to look for it with.
func TestMissingFactsHaveWords(t *testing.T) {
	t.Parallel()
	pins := []parts.Pin{{Number: "1", Name: "IN", Type: parts.PowerIn}, {Number: "2", Name: "OUT", Type: parts.PowerOut}, {Number: "3", Name: "SDA", Type: parts.Both, Domain: "IN"}}
	found := map[string]bool{}
	for _, kind := range parts.Kinds {
		for _, key := range (&parts.Record{Kind: kind, Pins: pins}).Missing() {
			_, name, _ := parts.SplitFact(key)
			found[name] = true
		}
	}
	if got, want := slices.Sorted(maps.Keys(found)), slices.Sorted(maps.Keys(printed)); !slices.Equal(got, want) {
		t.Errorf("records can lack %v, there are words for %v", got, want)
	}
}
