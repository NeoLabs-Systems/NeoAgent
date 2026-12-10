package ai

import (
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

func TestLoopRetriesComeFromSettings(t *testing.T) {
	def := BuildLoopPolicy(nil, nil)
	if def.OutputRetries != DefaultOutputRetries || def.StuckAfterTurns != DefaultStuckAfterTurns || def.MaxStuckNotes != DefaultMaxStuckNotes {
		t.Fatalf("defaults: %+v", def)
	}
	set := BuildLoopPolicy(dyn.Map{"max_output_retries": "4", "stuck_after_turns": float64(3), "max_stuck_notes": float64(0)}, nil)
	if set.OutputRetries != 4 || set.StuckAfterTurns != 3 || set.MaxStuckNotes != 0 {
		t.Fatalf("settings ignored: %+v", set)
	}
	// A run's own options win, and values are held to sane bounds.
	run := BuildLoopPolicy(dyn.Map{"max_output_retries": float64(4)}, dyn.Map{"maxOutputRetries": float64(1000), "stuckAfterTurns": float64(0)})
	if run.OutputRetries != maxAllowedOutputRetries || run.StuckAfterTurns != 1 {
		t.Fatalf("options or bounds ignored: %+v", run)
	}
}
