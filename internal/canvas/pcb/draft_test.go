package pcb

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/source"
)

// TestDraftsPlaceWhatIsDescribed writes a board line by line; the record of its part
// comes last.
func TestDraftsPlaceWhatIsDescribed(t *testing.T) {
	t.Parallel()
	files := ownPart(t)
	lines := strings.SplitAfter(small, "\n")
	var before int
	longest := time.Duration(0)
	see := func(files canvas.Files) int {
		started := time.Now()
		r, err := module.Build(t.Context(), canvas.Source{Files: files, Draft: true})
		longest = max(longest, time.Since(started))
		if err != nil {
			if _, mistake := err.(*canvas.SourceError); !mistake {
				t.Fatal(err)
			}
			return 0
		}
		raw, err := json.Marshal(r.Scene)
		if err != nil {
			t.Fatal(err)
		}
		var scene struct {
			Board      struct{ Width float64 }
			Components []struct{ Ref string }
			Reports    []any
		}
		if err := json.Unmarshal(raw, &scene); err != nil || scene.Board.Width <= 0 || scene.Reports == nil || len(scene.Reports) > 0 || len(r.Findings) > 0 {
			t.Fatalf("a draft shows %s", raw)
		}
		return len(scene.Components)
	}
	for i := range lines {
		now := see(canvas.Files{source.Main: strings.Join(lines[:i+1], "")})
		if now < before {
			t.Errorf("after line %d there are %d components, before there were %d", i+1, now, before)
		}
		before = now
	}
	if before != 4 {
		t.Errorf("without its record the board shows %d components, want 4", before)
	}
	if all := see(files); all != 5 {
		t.Errorf("with everything written the board shows %d components, want 5", all)
	}
	t.Logf("the slowest draft took %v", longest)
}
