package units

import "testing"

func TestValue(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		text string
		of   Dimension
		want float64
	}{
		{"100nF", Farad, 100e-9}, {"22 µF", Farad, 22e-6}, {"4k7", Ohm, 4700}, {"5.1k", Ohm, 5100}, {"0R1", Ohm, 0.1}, {"10", Ohm, 10}, {"1M", Ohm, 1e6},
		{"10 kΩ", Ohm, 1e4}, {"2.2uH", Henry, 2.2e-6}, {"500 mA", Ampere, 0.5},
	} {
		if got, ok := Value(c.text, c.of); !ok || !Close(got, c.want) {
			t.Errorf("Value(%q) = %v, %v, want %v", c.text, got, ok, c.want)
		}
	}
	for _, wrong := range []string{"", "abc", "10nH", "k7", "4k7k"} {
		if got, ok := Value(wrong, Ohm); ok {
			t.Errorf("Value(%q) = %v, want none", wrong, got)
		}
	}
}

func TestWrite(t *testing.T) {
	t.Parallel()
	for v, want := range map[float64]string{4700: "4.7 kΩ", 0.1: "100 mΩ", 1e6: "1 MΩ", 0: "0 Ω", 1000: "1 kΩ", -0.02: "-20 mΩ"} {
		if got := Write(v, "Ω"); got != want {
			t.Errorf("Write(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestNumbers(t *testing.T) {
	t.Parallel()
	got := Numbers("TLV755 input 1.45 to 5.5 V, –40°C 1,000 mA, R10 = .5")
	want := []Number{{1.45, Unit{}}, {5.5, Unit{Volt, 1}}, {-40, Unit{Celsius, 1}}, {1000, Unit{Ampere, 1e-3}}, {0.5, Unit{}}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("number %d is %v, want %v", i, got[i], want[i])
		}
	}
}

func TestPlain(t *testing.T) {
	t.Parallel()
	if a, b := Plain("VIN  Input − 10 µF × 2"), Plain("vin input-10uFx2"); a != b {
		t.Errorf("%q and %q should be the same", a, b)
	}
}
