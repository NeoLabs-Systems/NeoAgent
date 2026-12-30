package look

import (
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
)

// example is a finished example board.
func example(t *testing.T, name string) Board {
	t.Helper()
	d := pcbtest.Example(t, name)
	l := pcbtest.Laid(d)
	return Board{Design: d, Layout: l, Ink: ink.Draw(d, l)}
}

// onBoth runs a test with both example boards.
func onBoth(t *testing.T, test func(t *testing.T, b Board)) {
	t.Parallel()
	for _, name := range []string{pcbtest.Small, pcbtest.Large} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			test(t, example(t, name))
		})
	}
}
