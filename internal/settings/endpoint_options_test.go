package settings_test

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/settings"
)

// A custom endpoint PUT changes its API mode and context window only when the
// request names them, and refuses a context window out of range.
func TestCustomEndpointOptionsUpdateOnlyWhatIsSent(t *testing.T) {
	s := newStack(t, nil)
	put := func(body string) reply {
		return s.call(t, "PUT", "/api/settings/byok/openai-compatible", 1, body, nil)
	}
	endpoint := func() settings.ProviderStatus {
		var agentID string
		if err := s.db.W.QueryRow(`SELECT agent_id FROM agent_settings WHERE user_id = 1 AND key = 'ai_provider_configs'`).Scan(&agentID); err != nil {
			t.Fatal(err)
		}
		statuses, err := s.api.Store.ProviderStatuses(context.Background(), 1, agentID)
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range statuses {
			if st.ID == "openai-compatible" {
				return st
			}
		}
		t.Fatal("no custom endpoint")
		return settings.ProviderStatus{}
	}
	if r := put(`{"apiKey":"k","baseUrl":"https://8.8.8.8/v1","apiMode":"anthropic","contextWindow":32768}`); r.status != 200 {
		t.Fatalf("%d %s", r.status, r.raw)
	}
	if r := put(`{"apiKey":"k2","baseUrl":"https://8.8.8.8/v1"}`); r.status != 200 {
		t.Fatalf("%d %s", r.status, r.raw)
	}
	if st := endpoint(); st.APIMode != "anthropic" || st.ContextWindow != 32768 {
		t.Fatalf("options after a PUT without them: %q %d", st.APIMode, st.ContextWindow)
	}
	for _, bad := range []string{`512`, `1500.5`, `"big"`, `20000000`} {
		if r := put(`{"apiKey":"k","baseUrl":"https://8.8.8.8/v1","contextWindow":` + bad + `}`); r.status != 400 {
			t.Errorf("contextWindow %s answered %d", bad, r.status)
		}
	}
	if r := put(`{"apiKey":"k","baseUrl":"https://8.8.8.8/v1","contextWindow":null}`); r.status != 200 {
		t.Fatalf("%d %s", r.status, r.raw)
	}
	if st := endpoint(); st.APIMode != "anthropic" || st.ContextWindow != 0 {
		t.Fatalf("options after clearing the window: %q %d", st.APIMode, st.ContextWindow)
	}
}
