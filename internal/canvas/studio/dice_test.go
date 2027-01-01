package studio

import "testing"

func TestDiceSpreadEvenly(t *testing.T) {
	// Sixteen paths of a pixel, and one path each of sixteen pixels side by side, have
	// one number in every sixteenth, for every question.
	for question := range 12 {
		var paths, pixels [16]int
		for i := range 16 {
			one, other := newDice(37, 11, i, 16), newDice(8+i%4, 20+i/4, 0, 1)
			var x, y float32
			for range question + 1 {
				x, _ = one.pair()
				_, y = other.pair()
			}
			paths[int(x*16)]++
			pixels[int(y*16)]++
		}
		for i := range 16 {
			if paths[i] != 1 || pixels[i] != 1 {
				t.Fatalf("question %d: the paths fall on %v, the pixels on %v", question, paths, pixels)
			}
		}
	}
}
