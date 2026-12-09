package email

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/replaytest"
)

// TestSetupRoutesServeWhatTheProviderHas: email has no setup to clear (its
// accounts go by disconnecting), which must not hide the setup it can read,
// such as the presets the mailbox dialogs offer.
func TestSetupRoutesServeWhatTheProviderHas(t *testing.T) {
	s, _ := replaytest.Stack(t, func(svc *integrations.Services) []integrations.Provider {
		return []integrations.Provider{New(svc)}
	})
	if r := s.Call(t, "GET", "/api/integrations/email/config", 1, "", nil); r.Status != 200 ||
		!strings.HasPrefix(r.Raw, `{"config":{"presets":[`) {
		t.Fatalf("config: %d %s", r.Status, r.Raw)
	}
	if r := s.Call(t, "DELETE", "/api/integrations/email/config", 1, "", nil); r.Status != 404 {
		t.Fatalf("clear: %d %s", r.Status, r.Raw)
	}
}
