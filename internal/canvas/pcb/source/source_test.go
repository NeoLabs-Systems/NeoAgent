package source_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/source"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

func TestReadExample(t *testing.T) {
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Large)
	if d.Name != "esp32-sensor" || d.Color != "black" || d.Corner != 1.5 || d.Width != 0 {
		t.Errorf("the board is %q, %s, corner %v, width %v", d.Name, d.Color, d.Corner, d.Width)
	}
	if len(d.Comps) != 22 {
		t.Errorf("there are %d components, want 22", len(d.Comps))
	}
	ground := d.Ground()
	if ground == board.NoNet || d.Nets[ground].Name != "GND" {
		t.Fatalf("ground is net %d", ground)
	}
	module, _ := d.Comp("U2")
	if net := d.NetOf(board.Pin{Comp: module, Number: "14"}); d.Nets[net].Name != "USB_DP" {
		t.Errorf("pin 14 of the module is on %s", d.Nets[net].Name)
	}
	if e := d.Edges[module]; e.Side != board.Up || !e.Center || e.Over != 6 || e.At >= 0 {
		t.Errorf("the module is at %+v", e)
	}
	if len(d.Unused) != 4 || len(d.Near) != 3 || len(d.Away) != 2 || len(d.Pairs) != 1 {
		t.Errorf("unused %v, near %v, away %v, pairs %v", d.Unused, d.Near, d.Away, d.Pairs)
	}
	resistor, _ := d.Comp("R6")
	if c := d.Comps[resistor]; c.Value != 4700 || c.Amount() != "4.7 kΩ" || c.Package != "0603" {
		t.Errorf("R6 is %+v", c)
	}
}

func TestMistakes(t *testing.T) {
	t.Parallel()
	reader := source.New(kernel.New(), "- `res(name, value, net, net)` is a resistor.\n")
	for _, c := range []struct{ name, code, message, where string }{
		{"no board", `res("R1", "1k", "A", "B")`, "the board has no name", ""},
		{"nothing on it", `board("x")`, "no components", ""},
		{"value", "board('x')\nres('R1', 'much', 'A', 'B')", `cannot read the value "much"`, "board.js:2"},
		{"two of a name", "board('x')\nres('R1', '1k', 'A', 'B')\nres('R1', '1k', 'A', 'B')", "two components named R1", "board.js:3:1"},
		{"unknown part", "board('x')\npart('U1', 'nosuch', {})", `there is no part "nosuch"`, "board.js:2"},
		{"unknown pin", "board('x')\npart('U1', 'tmp102', { VCC: 'A' })", `U1 has no pin "VCC"`, "board.js:2"},
		{"two nets", "board('x')\nres('R1', '1k', 'A', 'B')\nnet('C', 'R1.1')", "R1.1 is on the net A and on the net C", "board.js:3"},
		{"unknown net", "board('x')\nres('R1', '1k', 'A', 'B')\nwidth('Z', 1)", `no net "Z"`, "board.js:3"},
		{"unknown component", "board('x')\nres('R1', '1k', 'A', 'B')\nedge('J1', 'left')", `no component "J1"`, "board.js:3"},
		{"no reason", "board('x')\nres('R1', '1k', 'A', 'B')\nnc('R1.1', 'no')", "a real reason", "board.js:3:1"},
		{"option", "board('x')\nres('R1', '1k', 'A', 'B', { package: '0603' })", `no option "package"`, "board.js:2:1"},
		{"turn", "board('x')\nres('R1', '1k', 'A', 'B')\nfix('R1', { x: 1, y: 1, turn: 45 })", "multiple of 90", "board.js:3:1"},
		{"corner", "board('x', { width: 2 })\nres('R1', '1k', 'A', 'B')", "corner radius of 1.5 mm does not fit", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := reader.Read(t.Context(), canvas.Source{Files: canvas.Files{source.Main: c.code}})
			var wrong *canvas.SourceError
			if !errors.As(err, &wrong) {
				t.Fatalf("got %v", err)
			}
			if !strings.Contains(wrong.Message, c.message) || wrong.Where != c.where {
				t.Errorf("got %q at %q", wrong.Message, wrong.Where)
			}
		})
	}
}

func TestOwnPart(t *testing.T) {
	t.Parallel()
	files := canvas.Files{"mine.part.json": `{"mpn": "X1", "manufacturer": "Y", "kind": "other", "bogus": 1}`}
	if _, err := source.Part(files, "mine"); err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("an unknown word in a record gives %v", err)
	}
}
