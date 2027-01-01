package render

import (
	"math"
	"testing"
)

// A rounded edge must not make the flat face beside it look bent, however narrow the
// triangles at its edge are.
func TestFlatFacesStayFlatBesideRoundOnes(t *testing.T) {
	const corners = 48
	b := Body{Points: []Vec{{0, 0, 10}}}
	for _, ring := range [][2]float64{{49, 10}, {50, 10}, {51, 9.8}} { // radius and height
		for i := range corners {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / corners)
			b.Points = append(b.Points, Vec{ring[0] * cos, ring[0] * sin, ring[1]})
		}
	}
	for i := range corners {
		i, next := uint32(i), uint32(i+1)%corners
		b.Triangles = append(b.Triangles, 0, 1+i, 1+next)
		for ring := range uint32(2) {
			in, out := 1+ring*corners, 1+(ring+1)*corners
			b.Triangles = append(b.Triangles, in+i, out+i, out+next, in+i, out+next, in+next)
		}
	}
	for i, n := range b.Normals() {
		if flat := i/3%5 < 3; flat && n[2] < 1-1e-5 {
			t.Fatalf("corner %d of the flat face points to %v", i, n)
		}
	}
}
