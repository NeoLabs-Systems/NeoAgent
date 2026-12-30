package circuit_test

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// open lists the findings that keep a board from being made.
func open(r *verdict.Report) []string {
	var out []string
	for _, f := range r.Findings {
		if f.Level == verdict.Fault || f.Level == verdict.Gap {
			out = append(out, fmt.Sprintf("%s %s: %s", f.Rule, f.At, f.Text))
		}
	}
	return out
}

func TestExamplesPass(t *testing.T) {
	t.Parallel()
	for _, name := range []string{pcbtest.Small, pcbtest.Large} {
		r := circuit.Analyse(pcbtest.Example(t, name)).Check()
		if found := open(r); len(found) > 0 || r.Verdict() != "passed" {
			t.Errorf("%s is %s: %s", name, r.Verdict(), strings.Join(found, "\n"))
		}
		for _, f := range r.Findings {
			t.Logf("%s %s %s: %s", f.Level, f.Rule, f.At, f.Text)
		}
	}
}

func TestVoltsAndAmps(t *testing.T) {
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Large)
	s := circuit.Analyse(d)
	at := func(name string) (circuit.Range, float64) {
		n, ok := d.Net(name)
		if !ok {
			t.Fatalf("there is no net %s", name)
		}
		return s.Volts[n], s.Amps[n]
	}
	near := func(what string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.005 {
			t.Errorf("%s is %.4f, want %.4f", what, got, want)
		}
	}
	// 345 mA for the module, 20 mA at the header, and the pull-ups.
	v, a := at("3V3")
	near("the current of 3V3", a, 0.345+0.02+2*3.35/4700+4*3.35/10000)
	near("the lowest 3V3", v.Min, 3.3*0.985)
	near("the highest 3V3", v.Max, 3.3*1.015)
	// The same current goes through 1 Ω.
	v, through := at("VIN")
	near("the current of VIN", through, a)
	near("the lowest VIN", v.Min, 4.4-a)
	near("the highest VIN", v.Max, 5.5)
	if v, a := at("GND"); !v.Known || v.Max != 0 || a != 0 {
		t.Errorf("ground is %+v with %v A", v, a)
	}
	if v, a := at("SDA"); v.Known || a != 0 {
		t.Errorf("SDA is %+v with %v A", v, a)
	}
	regulator, _ := d.Comp("U1")
	near("the heat of the regulator", s.Watts[regulator], (5.5-3.3*0.985)*a)
	resistor, _ := d.Comp("R9")
	near("the heat of the resistor", s.Watts[resistor], a*a)
}

// The faults an author could build into the Wi-Fi sensor, each with the rules that
// have to find it: its own and those of its consequences.
var faults = []struct {
	name  string
	swaps []string
	rules string
}{
	{"wrong CC resistor", []string{`res("R1", "5.1k"`, `res("R1", "10k"`}, "E-USBC"},
	{"CC resistor missing", []string{`res("R1", "5.1k", "CC1", "GND")`, `testpoint("R1", "CC1")`}, "E-USBC"},
	{"CC pins joined", []string{`CC2: "CC2"`, `CC2: "CC1"`, `"CC2", "GND"`, `"CC1", "GND"`}, "E-USBC"},
	{"one side of the plug forgotten", []string{`Dp2: "USB_DP", `, "", `nc("J1.SBU1"`, `nc("J1.Dp2", "the module has only one"); nc("J1.SBU1"`}, "E-USBC"},
	{"too much capacitance at the plug", []string{`cap("C2", "10uF", "3V3"`, `cap("C9", "22uF", "VBUS", "GND", { volts: 16 }); cap("C2", "10uF", "3V3"`}, "E-USBC"},
	{"regulator output on its input", []string{`OUT: "3V3" });`, `OUT: "VBUS" });`}, "E-DRIVE E-REQUIRED E-SUPPLY"},
	{"chip on 5 V", []string{`"V+": "3V3"`, `"V+": "VBUS"`}, "E-ABSMAX E-LEVEL E-REQUIRED E-SUPPLY"},
	{"module ground forgotten", []string{`"3V3": "3V3", GND: "GND", EN`, `"3V3": "3V3", EN`}, "E-OPEN"},
	{"supply pin on ground", []string{`"V+": "3V3"`, `"V+": "GND"`}, "E-GND E-REQUIRED"},
	{"ground pin on a supply", []string{`"V+": "3V3", GND: "GND"`, `"V+": "3V3", GND: "3V3"`}, "E-GND E-REQUIRED"},
	{"pin silently left open", []string{`nc("U2.IO7", "spare input/output, not needed here");`, ""}, "E-OPEN"},
	{"supply pin left open on purpose", []string{`"V+": "3V3", `, "", `nc("U2.IO7"`, `nc("U3.V+", "saves a track on the board"); nc("U2.IO7"`}, "E-OPEN"},
	{"pin connected and declared open", []string{`nc("U2.IO7"`, `nc("U2.IO6", "it is not needed here"); nc("U2.IO7"`}, "E-OPEN"},
	{"enable not pulled up", []string{`res("R3", "10k", "3V3", "EN");`, ""}, "E-REQUIRED"},
	{"boot pin floating", []string{`res("R4", "10k", "3V3", "IO2");`, "", `IO2: "IO2", `, "", `nc("U2.IO7"`, `nc("U2.IO2", "nobody needs it"); nc("U2.IO7"`}, "E-REQUIRED"},
	{"boot pin with a resistor to nowhere", []string{`res("R4", "10k", "3V3", "IO2");`, `res("R4", "10k", "IO3", "IO2");`}, "E-REQUIRED"},
	{"pull-up missing", []string{`res("R7", "4.7k", "3V3", "SDA");`, ""}, "E-LEVEL E-REQUIRED"},
	{"pull-up to ground", []string{`res("R7", "4.7k", "3V3", "SDA")`, `res("R7", "4.7k", "GND", "SDA")`}, "E-LEVEL E-REQUIRED"},
	{"pull-up too weak", []string{`res("R7", "4.7k"`, `res("R7", "470k"`}, "E-I2C"},
	{"pull-up too strong", []string{`res("R7", "4.7k"`, `res("R7", "100"`}, "E-I2C E-RPOWER"},
	{"pull-up to 5 V", []string{`res("R7", "4.7k", "3V3", "SDA")`, `res("R7", "4.7k", "VBUS", "SDA")`}, "E-LEVEL"},
	{"input capacitor missing", []string{`cap("C1", "4.7uF", "VIN", "GND", { volts: 25, size: "0805" });`, ""}, "E-REQUIRED"},
	{"input capacitor too small", []string{`cap("C1", "4.7uF"`, `cap("C1", "4.7nF"`}, "E-REQUIRED"},
	{"capacitor for too little voltage", []string{`"VIN", "GND", { volts: 25`, `"VIN", "GND", { volts: 4`}, "E-CAPV"},
	{"capacitor without a voltage", []string{`"VIN", "GND", { volts: 25, size: "0805" }`, `"VIN", "GND", { size: "0805" }`}, "E-CAPV"},
	{"both ends on one net", []string{`cap("C6", "100nF", "3V3", "GND"`, `cap("C6", "100nF", "3V3", "3V3"`}, "E-SHORTED"},
	{"load above the limit of the regulator", []string{`load("3V3", { amps: 0.02`, `load("3V3", { amps: 0.4`}, "E-BUDGET E-HEAT E-RPOWER"},
	{"supply too high", []string{`max: 5.5, amps`, `max: 9, amps`}, "E-ABSMAX E-HEAT E-SUPPLY"},
	{"supply too low", []string{`min: 4.4`, `min: 3.6`}, "E-DROPOUT E-SUPPLY"},
	{"supply cannot deliver", []string{`amps: 0.5, why: "USB`, `amps: 0.1, why: "USB`}, "E-BUDGET"},
	{"supply not declared", []string{`supply("VBUS"`, `0 && supply("VBUS"`}, "E-DROPOUT E-SUPPLY"},
	{"supply on ground", []string{`supply("VBUS"`, `supply("GND"`}, "E-DROPOUT E-SUPPLY"},
	{"net name misspelled", []string{`SDA: "SDA", ALERT: "ALERT" });`, `SDA: "SDA", ALERT: "ALRT" });`}, "E-PULLUP E-REQUIRED E-SINGLE"},
	{"two regulators at one net", []string{`cap("C1"`, `part("U9", "tlv75533dyd", { IN: "VIN", EN: "VIN", GND: "GND", "Thermal pad": "GND", OUT: "3V3" }); cap("C1"`}, "E-DRIVE"},
	{"series resistor too large", []string{`res("R9", "1", "VBUS"`, `res("R9", "8.2", "VBUS"`}, "E-DROPOUT E-LEVEL E-RPOWER E-SUPPLY"},
	{"series resistor too small a part", []string{`{ size: "1206" }`, `{ size: "0402" }`}, "E-RPOWER"},
	{"too hot around it", []string{`ambient: 40`, `ambient: 70`}, "E-HEAT"},
	{"nothing at an input", []string{`EN: "VIN", GND`, `EN: "U1_EN", GND`, `header("J2"`, `testpoint("TP1", "U1_EN"); header("J2"`}, "E-FLOAT"},
}

func TestFaultsAreCaught(t *testing.T) {
	t.Parallel()
	for _, c := range faults {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			found := open(circuit.Analyse(pcbtest.Example(t, pcbtest.Large, c.swaps...)).Check())
			var rules []string
			for _, f := range found {
				if rule, _, _ := strings.Cut(f, " "); !slices.Contains(rules, rule) {
					rules = append(rules, rule)
				}
			}
			slices.Sort(rules)
			if got := strings.Join(rules, " "); got != c.rules {
				t.Errorf("got %s, want %s:\n%s", got, c.rules, strings.Join(found, "\n"))
			}
		})
	}
}

// The same for the climate sensor, whose parts ask for other things.
func TestRequirements(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		swaps []string
		want  string
	}{
		{"too much capacitance", []string{`cap("C2", "4.7uF"`, `cap("C2", "47uF"`}, "E-REQUIRED U1.3(VOUT): the capacitors between the nets 3V3 and GND add up to 47.1 uF, at most 22uF are allowed"},
		{"tied to the wrong net", []string{`RESET: "3V3"`, `RESET: "SDA"`}, "E-REQUIRED U2.6(RESET): this pin must be tied to VDD"},
		{"connected but meant to float", []string{`nc("U2.9", "datasheet`, `net("GND", "U2.9"); 0 && nc("U2.9", "datasheet`}, "E-REQUIRED U2.9(Thermal Pad): this pin must stay open"},
		{"left floating", []string{`ADDR: "GND"`, `ADDR: "FREE"`, `header("J2"`, `testpoint("TP1", "FREE"); header("J2"`}, "E-REQUIRED U2.2(ADDR): this pin must not float"},
		{"two parts, one of them open", []string{`VDD: "3V3", GND: "GND", SDA`, `VDD: "3V3", SDA`}, "E-OPEN U2.8(GND): the pin is not connected"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			found := strings.Join(open(circuit.Analyse(pcbtest.Example(t, pcbtest.Small, c.swaps...)).Check()), "\n")
			if !strings.Contains(found, c.want) {
				t.Errorf("got:\n%s", found)
			}
		})
	}
}

func TestOneCapacitorPerRequirement(t *testing.T) {
	t.Parallel()
	const board = `board("x"); supply("3V3", { min: 3.2, nom: 3.3, max: 3.4, amps: 1, why: "a laboratory supply" });
part("U1", "esp32c3", { "3V3": "3V3", GND: "GND", EN: "EN" }); res("R1", "10k", "3V3", "EN"); cap("C1", "1uF", "EN", "GND", { volts: 10 });
cap("C2", "10uF", "3V3", "GND", { volts: 10 });`
	find := func(code string) string {
		return strings.Join(open(circuit.Analyse(pcbtest.Read(t, code)).Check()), "\n")
	}
	const missing = "E-REQUIRED U1.1(3V3): a capacitor of at least 0.1uF is needed between the nets 3V3 and GND"
	if found := find(board); !strings.Contains(found, missing) {
		t.Errorf("one capacitor is taken for two:\n%s", found)
	}
	if found := find(board + `cap("C3", "100nF", "3V3", "GND", { volts: 10 });`); strings.Contains(found, "a capacitor") {
		t.Errorf("two are not enough:\n%s", found)
	}
}

func TestLEDs(t *testing.T) {
	t.Parallel()
	const start = `board("x"); supply("V", { min: 4.5, nom: 5, max: 5.5, amps: 0.5, why: "a laboratory supply" }); testpoint("TP1", "GND");`
	for _, c := range []struct {
		name, code string
		level      verdict.Level
		text       string
	}{
		{"right", `part("D1", "vlmt3100", { A: "X", C: "GND" }); res("R1", "1k", "V", "X");`, verdict.Note, "up to 3.8 mA through 1 kΩ from 5.5 V"},
		{"resistor at the cathode", `part("D1", "vlmt3100", { A: "V", C: "X" }); res("R1", "1k", "X", "GND");`, verdict.Note, "up to 3.8 mA"},
		{"reversed", `part("D1", "vlmt3100", { C: "X", A: "GND" }); res("R1", "1k", "V", "X");`, verdict.Fault, "wrong way round"},
		{"no resistor", `part("D1", "vlmt3100", { A: "V", C: "GND" });`, verdict.Fault, "no series resistor"},
		{"too much current", `part("D1", "vlmt3100", { A: "X", C: "GND" }); res("R1", "100", "V", "X");`, verdict.Fault, "up to 38 mA through 100 Ω from 5.5 V, 7 mA are allowed. At least 542.9 Ω are needed"},
		{"resistor beside it", `part("D1", "vlmt3100", { A: "V", C: "GND" }); res("R1", "1k", "V", "GND");`, verdict.Fault, "no series resistor"},
		{"nobody drives it", `part("D1", "vlmt3100", { A: "X", C: "GND" }); res("R1", "1k", "Y", "X"); testpoint("TP2", "Y"); testpoint("TP3", "V");`, verdict.Gap, "nobody knows the voltage of the net Y"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := circuit.Analyse(pcbtest.Read(t, start+c.code)).Check()
			i := slices.IndexFunc(r.Findings, func(f verdict.Finding) bool { return f.Rule == "E-LED" })
			if i < 0 {
				t.Fatal("the LED is not judged")
			}
			if f := r.Findings[i]; f.Level != c.level || !strings.Contains(f.Text, c.text) {
				t.Errorf("got %s: %s", f.Level, f.Text)
			}
		})
	}
}

func TestSupplyOverBarePins(t *testing.T) {
	t.Parallel()
	r := circuit.Analyse(pcbtest.Example(t, pcbtest.Small)).Check()
	if !slices.ContainsFunc(r.Findings, func(f verdict.Finding) bool {
		return f.Rule == "E-REVERSE" && f.Level == verdict.Warning && f.At == "J1.1"
	}) {
		t.Error("nobody warns that 5 V can be wired the wrong way round")
	}
}

func TestRingOfRegulators(t *testing.T) {
	t.Parallel()
	found := open(circuit.Analyse(pcbtest.Read(t, `board("x");
part("U1", "tlv75533dyd", { IN: "A", EN: "A", GND: "GND", "Thermal pad": "GND", OUT: "B" });
part("U2", "tlv75533dyd", { IN: "B", EN: "B", GND: "GND", "Thermal pad": "GND", OUT: "A" });`)).Check())
	if !strings.Contains(strings.Join(found, "\n"), "E-SUPPLY U1.1(IN): nobody knows the voltage of A") {
		t.Errorf("got:\n%s", strings.Join(found, "\n"))
	}
}

// What a record says, or fails to say, decides what can be judged.
func TestRecords(t *testing.T) {
	t.Parallel()
	forget := func(key string) func(*parts.Record) {
		return func(r *parts.Record) { delete(r.Facts, key) }
	}
	ask := func(q parts.Requirement) func(*parts.Record) {
		return func(r *parts.Record) { r.Requires = []parts.Requirement{q} }
	}
	for _, c := range []struct {
		name, part string
		change     func(*parts.Record)
		want       string
	}{
		{"unknown consumption", "U3", forget("V+.i_supply_max"), "E-CURRENT U3.5(V+): nobody knows how much current"},
		{"unknown limit of a regulator", "U1", forget("OUT.i_out_max"), "E-BUDGET 3V3: everything on this net can take 367.8 mA, but nobody knows how much U1 can deliver"},
		{"capacitor at a pin that nc leaves open", "U2", ask(parts.Requirement{What: "capacitor", Pin: "IO7", To: "GND", Min: "1uF"}), "E-REQUIRED U2.6(IO7): nc says that this pin stays open, but it is needed"},
		{"other end left open by nc", "U2", ask(parts.Requirement{What: "resistor", Pin: "IO0", To: "IO7"}), "E-REQUIRED U2.18(IO0): a resistor to IO7 is needed, but nc says that IO7 stays open"},
		{"capacitor without an end", "U2", ask(parts.Requirement{What: "capacitor", Pin: "IO0", Min: "1uF"}), "E-REQUIRED U2.18(IO0): a capacitor of at least 1uF is needed between the nets IO0 and GND"},
		{"tie without an end", "U2", ask(parts.Requirement{What: "tie", Pin: "IO0"}), "E-REQUIRED U2.18(IO0): the record asks for a tie here, but does not say to which pin"},
		{"end that is a net", "U2", ask(parts.Requirement{What: "pulldown", Pin: "IO0", To: "VIN"}), "E-REQUIRED U2.18(IO0): a pull-down resistor is needed from the net IO0 to VIN"},
		{"end that nobody knows", "U2", ask(parts.Requirement{What: "tie", Pin: "IO0", To: "VQ"}), "E-REQUIRED U2.18(IO0): a tie to VQ is needed, but the part has no such pin and the board no such net"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			d := pcbtest.Example(t, pcbtest.Large)
			i, _ := d.Comp(c.part)
			record := *d.Comps[i].Record
			record.Facts = maps.Clone(record.Facts)
			c.change(&record)
			d.Comps[i].Record = &record
			found := open(circuit.Analyse(d).Check())
			if len(found) != 1 || !strings.HasPrefix(found[0], c.want) {
				t.Errorf("got:\n%s", strings.Join(found, "\n"))
			}
		})
	}
}

// The USB connector has pads that two of its pins share.
func TestSharedPad(t *testing.T) {
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Large, `VBUS: "VBUS", CC1`, `A4: "VBUS", A9: "VBUS", B4: "VBUS", B9: "OTHER", CC1`)
	if found := strings.Join(open(circuit.Analyse(d).Check()), "\n"); !strings.Contains(found, "E-JOINED J1.") {
		t.Errorf("got:\n%s", found)
	}
}

func TestProtectionIsKnownToBlock(t *testing.T) {
	for limit, want := range map[string]bool{"5.5": true, "5.25": false} {
		d := pcbtest.Example(t, pcbtest.Large, "max: 5.5", "max: "+limit)
		found := slices.ContainsFunc(circuit.Analyse(d).Check().Findings, func(f verdict.Finding) bool {
			return f.Level == verdict.Warning && f.Rule == "E-ABSMAX" && strings.HasPrefix(f.At, "D1.")
		})
		if found != want {
			t.Errorf("VBUS up to %s V: warned %v", limit, found)
		}
	}
}
