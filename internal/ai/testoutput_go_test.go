package ai

import (
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

func TestGoReportCountsAndUnits(t *testing.T) {
	for _, tc := range []struct {
		name, stdout, stderr string
		none                 bool
		passed, failed       int
		passUnit, failUnit   string
		summary              string
	}{
		{name: "verbose excludes package total", stdout: "=== RUN   TestOne\n--- PASS: TestOne (0.00s)\nPASS\nok  example/pkg 0.001s\n", passed: 1, passUnit: "tests", failUnit: "packages", summary: "0 packages failed, 1 named test passed"},
		{name: "filter matched no tests", stdout: "ok  example/pkg 0.001s [no tests to run]\n", none: true},
		{name: "cached filter matched no tests", stdout: "ok  example/pkg (cached) [no tests to run]\n", none: true},
		{name: "package owns no test files", stdout: "?   example/pkg [no test files]\n", none: true},
		{name: "quiet package evidence", stdout: "ok   example/pkg 0.001s\nok   example/other (cached)\nok   example/none 0.001s [no tests to run]\n", passed: 2, passUnit: "packages", failUnit: "packages", summary: "0 packages failed, 2 packages passed"},
		{name: "quiet pass plus named failure", stdout: "ok   example/pkg 0.001s\n--- FAIL: TestBad (0.00s)\n    a_test.go:12: expected value\nFAIL    example/bad 0.001s\n", passed: 1, failed: 1, passUnit: "packages", failUnit: "tests", summary: "1 named test failed, 1 package passed"},
		{name: "failed build is still a failure", stderr: "FAIL    example/build [build failed]\n", failed: 1, passUnit: "packages", failUnit: "packages", summary: "1 package failed, 0 packages passed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadTestReport(tc.stdout, tc.stderr)
			if tc.none {
				if got != nil {
					t.Fatalf("expected no verdict: %s", dyn.Stringify(got))
				}
				return
			}
			if got == nil || got.Get("runner") != "go test" || got.Get("passed") != tc.passed || got.Get("failed") != tc.failed ||
				got.Get("passedUnit") != tc.passUnit || got.Get("failedUnit") != tc.failUnit || got.Get("summary") != tc.summary {
				t.Fatalf("got %s; want passed=%d (%s), failed=%d (%s)", dyn.Stringify(got), tc.passed, tc.passUnit, tc.failed, tc.failUnit)
			}
		})
	}
}
