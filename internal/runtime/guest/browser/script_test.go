package browser

import (
	"encoding/json"
	"os"
	"testing"
)

// TestMatchesNode replays the Node helpers recorded in testdata.
func TestMatchesNode(t *testing.T) {
	raw, err := os.ReadFile("testdata/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		WaitUntil map[string]string `json:"waitUntil"`
		Isolated  [][2]string       `json:"isolated"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	for in, want := range v.WaitUntil {
		if got := NormalizeWaitUntil(in); got != want {
			t.Errorf("waitUntil %q: %q want %q", in, got, want)
		}
	}
	for _, pair := range v.Isolated {
		if got := isolatedExpression(pair[0]); got != pair[1] {
			t.Errorf("isolated %q: %q want %q", pair[0], got, pair[1])
		}
	}
}

func TestReferrerMode(t *testing.T) {
	for in, want := range map[string]string{"direct": "direct", " Current ": "current", "google": "direct", "": "direct"} {
		if got := NormalizeReferrerMode(in); got != want {
			t.Errorf("%q: %q want %q", in, got, want)
		}
	}
}
