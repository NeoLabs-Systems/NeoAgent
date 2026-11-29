package manager

import (
	"os"
	"testing"
)

// TestMain switches usage statistics off for every binary these tests build
// and start: those processes are not under go test themselves, so the
// telemetry SDK cannot tell they are tests and would report as a release.
func TestMain(m *testing.M) {
	os.Setenv("ANALYTICS_ENABLED", "false")
	os.Exit(m.Run())
}
