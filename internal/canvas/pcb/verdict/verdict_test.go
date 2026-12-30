package verdict

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestVerdict(t *testing.T) {
	t.Parallel()
	for want, r := range map[string]*Report{
		"not run":    {},
		"passed":     {Judged: 3, Findings: []Finding{{Level: Warning}, {Level: Look}}},
		"incomplete": {Judged: 3, Findings: []Finding{{Level: Gap}}},
		"failed":     {Judged: 3, Findings: []Finding{{Level: Gap}, {Level: Fault}}},
	} {
		raw, err := json.Marshal(r)
		if err != nil || !strings.Contains(string(raw), `"verdict":"`+want+`"`) {
			t.Errorf("%s: %s, %v", want, raw, err)
		}
	}
	accepted := &Report{Judged: 1, Findings: []Finding{{Level: Fault, Waived: "the maker says so"}}}
	if accepted.Verdict() != "passed" || accepted.Open() != 0 {
		t.Errorf("a fault with a reason still counts: %s", accepted.Verdict())
	}
}
