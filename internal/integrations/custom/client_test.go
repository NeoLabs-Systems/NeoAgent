package custom

import (
	"fmt"
	"strings"
	"testing"
)

// The token is named even when a long profile comes before it.
func TestMissingTokenNamesTheLikelyPlaceFirst(t *testing.T) {
	profile := map[string]any{}
	for i := range 60 {
		profile[fmt.Sprintf("a%02d", i)] = "private"
	}
	profile["home_poi"] = "private"
	answer := map[string]any{"profile": profile, "session": map[string]any{"access_token": "private"}, "zone": "private"}

	got := memberPaths(answer, "accessToken")
	if !strings.HasPrefix(got, "session.access_token, zone, profile.a00") || !strings.HasSuffix(got, " and 33 more") || strings.Contains(got, "private") {
		t.Errorf("token: %s", got)
	}
	if got := memberPaths(answer, "data.poi"); !strings.HasPrefix(got, "profile.home_poi, session.access_token, zone") {
		t.Errorf("poi: %s", got)
	}
}
