package pcbtest

import (
	"embed"
	"encoding/json"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
)

// The layouts of the example boards are stored, since making them takes seconds, and
// minutes under the race detector. After a change to the examples or the engine
//
//	go test ./internal/canvas/pcb/pcbtest -update
//
// makes them again.
//
//go:embed testdata/*.json
var layouts embed.FS

// Laid is the finished layout of an example board, for a test to do with as it likes.
func Laid(d *board.Design) *board.Layout {
	raw, err := layouts.ReadFile("testdata/" + d.Name + ".json")
	if err != nil {
		panic("pcbtest: " + err.Error())
	}
	var l board.Layout
	if err := json.Unmarshal(raw, &l); err != nil {
		panic("pcbtest: " + err.Error())
	}
	return &l
}
