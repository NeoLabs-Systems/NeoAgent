package voice

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
)

func TestStatusHeartbeatDoesNotRequireNewProgress(t *testing.T) {
	m := Manager{cfg: ManagerConfig{Render: prompts.Render}}
	render := m.texts().StatusUpdate
	facts := "- Build the report, running for 120 seconds, latest step: waiting for the export"
	got := render(60, facts)
	if !strings.HasSuffix(got, "\n"+facts) || !strings.Contains(got, "60 seconds") {
		t.Fatalf("heartbeat lost its supplied timing or evidence: %q", got)
	}
	if !strings.Contains(got, "say that there is no new progress yet") || strings.Contains(got, "say something new") {
		t.Fatalf("heartbeat should allow unchanged progress instead of asking for novelty: %q", got)
	}
}
