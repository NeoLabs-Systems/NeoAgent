package pcbtest

import (
	"encoding/json"
	"flag"
	"os"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/drc"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/layout"
)

var update = flag.Bool("update", false, "lay the example boards out again")

func TestStoredLayoutsFitTheirBoards(t *testing.T) {
	for _, name := range []string{Small, Large} {
		d := Example(t, name)
		study := circuit.Analyse(d)
		if *update {
			l, err := layout.Make(t.Context(), d, study)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(l)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile("testdata/"+name+".json", append(raw, '\n'), 0o644); err != nil {
				t.Fatal(err)
			}
			continue // it is compiled in with the next run
		}
		l := Laid(d)
		if r := drc.Check(d, l, study, ink.Draw(d, l)); r.Open() > 0 {
			t.Errorf("%s: %+v; make the layouts again with -update", name, r.Findings)
		}
	}
}
