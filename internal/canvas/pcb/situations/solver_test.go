package situations

import (
	"math"
	"testing"
)

func near(t *testing.T, what string, got, want, off float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > off {
		t.Errorf("%s is %.4f, want %.4f", what, got, want)
	}
}

// A capacitor behind a resistor follows 1 - exp(-t/RC).
func TestResistorAndCapacitor(t *testing.T) {
	t.Parallel()
	n := &network{nodes: 3, sources: []source{{1, 1, 0}}, resistors: []resistor{{1, 2, 1000}}, capacitors: []capacitor{{2, 0, 1e-6, 0}}}
	w := n.run(n.dark(), 1e-6, 3000)
	for _, after := range []int{500, 1000, 3000} {
		near(t, "the voltage", w.volts[after][2], 1-math.Exp(-float64(after)/1000), 1e-3)
	}
	near(t, "the time", w.time[3000], 3e-3, 1e-9)
}

// The resistor inside a capacitor counts like one in front of it.
func TestResistorInside(t *testing.T) {
	t.Parallel()
	run := func(outside, inside float64) *wave {
		n := &network{
			nodes: 4, sources: []source{{1, 5, 0}}, inductors: []inductor{{1, 2, 1e-6}},
			resistors: []resistor{{2, 3, outside}}, capacitors: []capacitor{{3, 0, 4e-6, inside}},
		}
		return n.run(n.dark(), 1e-8, 2000)
	}
	near(t, "the charge", run(0.1, 0.1).highest(2), run(0.2, 1e-9).highest(2), 1e-3)
}

// A coil, a resistor and a capacitor swing. The first peak and the time between two
// of them are known.
func TestSwinging(t *testing.T) {
	t.Parallel()
	const ohms, henries, farads = 0.2, 1e-6, 4e-6
	n := &network{
		nodes: 4, sources: []source{{1, 5, 0}}, inductors: []inductor{{1, 2, henries}},
		resistors: []resistor{{2, 3, ohms}}, capacitors: []capacitor{{3, 0, farads, 0}},
	}
	w := n.run(n.dark(), 1e-8, 4000)
	damping := ohms / 2 * math.Sqrt(farads/henries)
	near(t, "the first peak", w.highest(3), 5*(1+math.Exp(-math.Pi*damping/math.Sqrt(1-damping*damping))), 0.03)
	peak := 0
	for i, v := range w.volts {
		if v[3] > w.volts[peak][3] {
			peak = i
		}
	}
	near(t, "the time of the peak in us", w.time[peak]*1e6, math.Pi*math.Sqrt(henries*farads)/math.Sqrt(1-damping*damping)*1e6, 0.05)
}

func TestRegulator(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name                string
		volts, amps, enable float64
		want, off           float64
	}{
		{"regulates", 5, 0.3, 0, 3.3, 0.01},
		{"input too low", 3.3, 0.3, 0, 3.15, 0.01},
		{"too much load", 5, 1, 0, 0.3, 0.2},
		{"not enabled", 5, 0, 6, 0, 0.01},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			n := &network{
				nodes: 3, sources: []source{{1, c.volts, 0}}, capacitors: []capacitor{{2, 0, 1e-6, 0}}, loads: []load{{2, c.amps, 0.5}},
				regulators: []regulator{{in: 1, out: 2, enable: 1, enabled: c.enable, volts: 3.3, ohms: 0.5, limit: 0.6, soft: 1e-5}},
			}
			s := n.dark()
			near(t, "the output", n.run(s, 1e-6, 3000).last()[2], c.want, c.off)
			if s.amps[0] > 0.6+1e-6 {
				t.Errorf("it delivers %v A, more than its limit", s.amps[0])
			}
		})
	}
}

// While a regulator has not noticed a load, the capacitor alone delivers: it falls
// by I·t/C, and then comes back.
func TestRegulatorReacts(t *testing.T) {
	t.Parallel()
	n := &network{
		nodes: 3, sources: []source{{1, 5, 0}}, capacitors: []capacitor{{2, 0, 1e-5, 0}}, loads: []load{{2, 0, 0.5}},
		regulators: []regulator{{in: 1, out: 2, enable: 1, volts: 3.3, ohms: 0.5, limit: 0.6, soft: 1e-5}},
	}
	s := n.dark()
	n.run(s, 1e-6, 1000)
	n.loads[0].amps, n.regulators[0].held = 0.3, true
	near(t, "the dip", n.run(s, 1e-7, 100).last()[2], 3.3-0.3*1e-5/1e-5, 0.01)
	n.regulators[0].held = false
	near(t, "the output afterwards", n.run(s, 1e-6, 100).last()[2], 3.3, 0.01)
}

func TestFactors(t *testing.T) {
	t.Parallel()
	// The first pivot is zero, so rows have to change places.
	f := factorise([][]float64{{0, 2, 1}, {1, 1, 0}, {2, 0, 3}})
	x := []float64{7, 3, 11}
	f.solve(x)
	for i, want := range []float64{1, 2, 3} {
		near(t, "the answer", x[i], want, 1e-12)
	}
}
