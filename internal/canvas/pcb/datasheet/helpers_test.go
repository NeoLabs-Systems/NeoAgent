package datasheet

import (
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
)

// shared is the reader of all tests, since starting one takes a while.
var shared = New()

// record is the record of the regulator, with pairs of texts swapped to build in a
// mistake.
func record(tb testing.TB, swaps ...string) *parts.Record {
	tb.Helper()
	r, err := parts.Parse(pcbtest.Record(tb, swaps...))
	if err != nil {
		tb.Fatal(err)
	}
	return r
}

func open(tb testing.TB, pdf []byte) *Document {
	tb.Helper()
	d, err := shared.Open(tb.Context(), pdf)
	if err != nil {
		tb.Fatal(err)
	}
	return d
}
