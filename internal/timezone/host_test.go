package timezone

import "testing"

func TestHostPrefersTZ(t *testing.T) {
	for tz, want := range map[string]string{"europe/vienna": "Europe/Vienna", ":America/New_York": "America/New_York"} {
		t.Setenv("TZ", tz)
		if got := Host(); got != want {
			t.Errorf("TZ=%s: %s, want %s", tz, got, want)
		}
	}
}
