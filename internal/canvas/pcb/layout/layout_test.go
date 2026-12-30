package layout

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/circuit"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/drc"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// quick is enough to find some layout, if not the smallest.
var quick = effort{starts: 6, steps: 20000, perGap: 2, rounds: 45}

func lay(t *testing.T, d *board.Design) (*board.Layout, *verdict.Report) {
	t.Helper()
	study := circuit.Analyse(d)
	l, err := search(t.Context(), d, study, quick)
	if err != nil {
		t.Fatal(err)
	}
	return l, drc.Check(d, l, study, ink.Draw(d, l))
}

func TestExamplesCanBeLaid(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	for _, name := range []string{pcbtest.Small, pcbtest.Large} {
		if _, r := lay(t, pcbtest.Example(t, name)); r.Open() > 0 {
			t.Errorf("%s is not finished: %+v", name, r.Findings)
		}
	}
}

func TestSameDesignSameLayout(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Small)
	first, _ := lay(t, d)
	second, _ := lay(t, pcbtest.Example(t, pcbtest.Small))
	if !reflect.DeepEqual(first, second) {
		t.Error("two runs gave two layouts")
	}
}

func TestGivenSizeIsKept(t *testing.T) {
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Small)
	d.Width, d.Height = 40, 30
	l, r := lay(t, d)
	if l.Outline.W != 40 || l.Outline.H != 30 {
		t.Errorf("the board became %v x %v mm", l.Outline.W, l.Outline.H)
	}
	if r.Open() > 0 {
		t.Errorf("open: %+v", r.Findings)
	}
}

// A board that is too small comes back as good as it gets, and the check says so.
func TestTooSmallIsReported(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Small)
	d.Width, d.Height = 12, 12
	if _, r := lay(t, d); r.Count(verdict.Fault) == 0 {
		t.Error("no fault on a board that cannot work")
	}
}

func TestStopsWhenAsked(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	d := pcbtest.Example(t, pcbtest.Small)
	if _, err := Make(ctx, d, circuit.Analyse(d)); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}
