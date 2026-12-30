package parts

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

func TestLibrary(t *testing.T) {
	t.Parallel()
	if len(Library()) != 10 {
		t.Fatalf("the library has %d parts", len(Library()))
	}
	for id, r := range Library() {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			if gaps := r.Missing(); len(gaps) > 0 {
				t.Errorf("facts are missing: %v", gaps)
			}
			if !strings.HasPrefix(r.Datasheet, "https://") || len(r.Checksum) != 64 {
				t.Errorf("the datasheet is %q with checksum %q", r.Datasheet, r.Checksum)
			}
			f, err := r.Package.Footprint()
			if err != nil {
				t.Fatal(err)
			}
			padded := map[string]bool{}
			for _, p := range f.Pads {
				for _, n := range p.Pins() {
					padded[n] = true
				}
			}
			for _, p := range r.Pins {
				if !padded[p.Number] {
					t.Errorf("pin %s has no pad", p.Number)
				}
			}
			for key, fact := range r.Facts {
				_, name, _ := strings.Cut(key, ".")
				if at := strings.LastIndex(key, "."); at >= 0 {
					name = key[at+1:]
				}
				q, ok := Quantities[name]
				u, known := units.ParseUnit(fact.Unit)
				if !ok || !known || u.Of != q.Of && u.Of != units.SupplyRatio {
					t.Errorf("%s = %v %s fits no quantity", key, fact.Value, fact.Unit)
				}
			}
		})
	}
}

func TestLandAndBodyAgree(t *testing.T) {
	t.Parallel()
	for id, r := range Library() {
		w := &work{dims: r.Package.Dims}
		land, computed := r.Package.landPads(w), r.Package.ipcPads(w)
		if w.err != nil {
			t.Errorf("%s: %v", id, w.err)
		}
		if land == nil || computed == nil {
			continue
		}
		for i := range land {
			if d := land[i].At.To(computed[i].At); d > 0.35 {
				t.Errorf("%s: pad %s is %.2f mm off", id, land[i].Number, d)
			}
		}
	}
}

func TestExpressions(t *testing.T) {
	t.Parallel()
	low, high := 2.0, 4.0
	dims := map[string]Dim{"A": {Min: &low, Max: &high}, "e": {Nom: &low}}
	for text, want := range map[string]float64{"A": 3, "A.min + A.max": 6, "-(A - e)/2": -0.5, "1.5*e": 3, "0": 0} {
		e, err := read(text)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := e.value(dims); err != nil || got != want {
			t.Errorf("%s = %v, %v, want %v", text, got, err, want)
		}
	}
	for text, typed := range map[string]bool{"4*e": false, "A/2 + 1.5*e": false, "0": false, "1.27": true, "A + 0.1": true, "1.3*e": true, "2*3*e": true, "-A/2": false, "(A - e)*0.5": false} {
		e, err := read(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := e.typed(); got != typed {
			t.Errorf("%s: a typed length %v, want %v", text, got, typed)
		}
	}
	for _, bad := range []string{"A +", "B", "A % 2", "f(A)", "A.mid", "1/0"} {
		e, err := read(bad)
		if err == nil {
			_, err = e.value(dims)
		}
		if err == nil {
			t.Errorf("%q should be a mistake", bad)
		}
	}
}

func TestRowsRunCounterClockwise(t *testing.T) {
	t.Parallel()
	var p Package
	if err := json.Unmarshal([]byte(`{"dims": {"C": {"nom": 6}, "L": {"nom": 1}, "W": {"nom": 0.4}, "e": {"nom": 1}}, "body": ["C", "C"],
		"rows": {"left": ["1", "2"], "bottom": ["3", "4"], "right": ["5", "6"], "top": ["7", null], "pitch": "e"}, "land": {"cx": "C", "cy": "C", "len": "L", "wid": "W"}}`), &p); err != nil {
		t.Fatal(err)
	}
	f, err := p.Footprint()
	if err != nil {
		t.Fatal(err)
	}
	last := math.Inf(-1)
	for _, pad := range f.Pads {
		angle := math.Mod(math.Atan2(pad.At[1], pad.At[0])+math.Pi, 2*math.Pi) // from the left, where pin 1 is
		if pad.At[1] > 0 && pad.At[0] < 0 && math.Abs(pad.At[0]) > pad.At[1] {
			angle -= 2 * math.Pi
		}
		if angle <= last {
			t.Errorf("pad %s at %v is out of order", pad.Number, pad.At)
		}
		last = angle
	}
	if b := f.Pads[2]; b.W != 0.4 || b.H != 1 || b.At[1] != -3 {
		t.Errorf("the first pad at the bottom is %+v", b)
	}
}
