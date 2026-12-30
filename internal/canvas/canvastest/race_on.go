//go:build race

package canvastest

import "testing"

func SkipUnderRace(t *testing.T) {
	t.Helper()
	t.Skip("only computes; runs without the race detector")
}
