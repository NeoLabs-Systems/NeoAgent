package wiring

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
	"github.com/NeoLabs-Systems/neolabs-go/llm/transport"
)

func TestCustomEndpointModes(t *testing.T) {
	cfg := transport.Config{APIKey: "k", BaseURL: "https://models.example/v1"}
	for mode, want := range map[string]string{"": "openai-compatible", "chat": "openai-compatible", "anthropic": "anthropic"} {
		p, err := endpointProvider(mode, cfg)
		if err != nil || p.Name() != want {
			t.Errorf("mode %q: got %v, %v; want %s", mode, p, err, want)
		}
	}
	if _, err := endpointProvider("responses", cfg); err != nil {
		t.Errorf("responses: %v", err)
	}
	if _, err := endpointProvider("responses", transport.Config{BaseURL: "https://api.openai.com/v1"}); err == nil {
		t.Error("responses on api.openai.com should send the user to the OpenAI provider")
	}

	p, _ := endpointProvider("chat", cfg)
	if got := withContextWindow(p, 32768).ContextWindow("any"); got != 32768 {
		t.Errorf("override window = %d", got)
	}
	if withContextWindow(p, 0) != p {
		t.Error("zero override should leave the provider alone")
	}
	if _, ok := withContextWindow(p, 32768).(llm.Cataloger); !ok {
		t.Error("windowed provider lost its catalog")
	}
}

// An endpoint that only answers the Anthropic way is detected as such.
func TestDetectAPIModeFindsAnthropic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("anthropic-version") == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"claude-local","display_name":"Local"}],"has_more":false}`))
	}))
	defer srv.Close()
	mode, models, err := detectAPIMode(context.Background(), transport.Config{APIKey: "k", BaseURL: srv.URL + "/v1", HTTPClient: srv.Client()})
	if err != nil || mode != "anthropic" || len(models) != 1 || models[0].ID != "claude-local" {
		t.Fatalf("got %q %v %v", mode, models, err)
	}
}
