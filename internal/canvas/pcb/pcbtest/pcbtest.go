// Package pcbtest gives the tests of the board packages boards to work with.
package pcbtest

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/source"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

var shared = kernel.New()

// The example boards: a climate sensor with eleven components, and a Wi-Fi sensor with
// twenty-two.
const (
	Small = "climate-breakout"
	Large = "esp32-sensor"
)

// Example is the design of an example board. swaps are pairs of texts, the first of
// which is replaced by the second in the source: that is how a test builds in a
// fault.
func Example(tb testing.TB, name string, swaps ...string) *board.Design {
	tb.Helper()
	code, err := source.Examples.ReadFile("examples/" + name + ".js")
	if err != nil {
		tb.Fatal(err)
	}
	text := string(code)
	for i := 0; i < len(swaps); i += 2 {
		if !strings.Contains(text, swaps[i]) {
			tb.Fatalf("%s has no %q to replace", name, swaps[i])
		}
		text = strings.Replace(text, swaps[i], swaps[i+1], 1)
	}
	return Read(tb, text)
}

// Read is the design a source describes.
func Read(tb testing.TB, code string) *board.Design {
	tb.Helper()
	b, err := source.New(shared, "").Read(tb.Context(), canvas.Source{Files: canvas.Files{source.Main: code}})
	if err != nil {
		tb.Fatal(err)
	}
	return b.Design
}
