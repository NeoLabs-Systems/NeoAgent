//go:build !race

// Package canvastest helps to test kinds of canvas.
package canvastest

import "testing"

// SkipUnderRace is for tests that only compute. The race detector makes them ten times
// slower and has nothing to find in them, so CI runs the canvas once more without it.
func SkipUnderRace(*testing.T) {}
