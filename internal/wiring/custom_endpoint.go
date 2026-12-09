package wiring

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
	"github.com/NeoLabs-Systems/neolabs-go/llm/anthropic"
	"github.com/NeoLabs-Systems/neolabs-go/llm/codex"
	"github.com/NeoLabs-Systems/neolabs-go/llm/openaichat"
	"github.com/NeoLabs-Systems/neolabs-go/llm/transport"
	"github.com/NeoLabs-Systems/neolabs-go/publicerr"

	"github.com/NeoLabs-Systems/neoagent/internal/settings"
)

// The custom endpoint is a server the user runs or rents that speaks one of
// three wire protocols. Its API mode picks the client; a context window
// override replaces what the client would assume.

const customEndpointID = "openai-compatible"

// endpointProvider is the custom endpoint's client for its API mode. Auto
// speaks Chat Completions, which nearly every self-hosted server offers.
func endpointProvider(mode string, cfg transport.Config) (llm.Provider, error) {
	switch settings.NormalizeAPIMode(mode) {
	case settings.APIModeResponses:
		// The Responses client treats OpenAI's own address as the ChatGPT
		// backend; that account belongs to the OpenAI provider.
		if u, err := url.Parse(cfg.BaseURL); err == nil && strings.EqualFold(u.Hostname(), "api.openai.com") {
			return nil, errors.New("For api.openai.com, use the OpenAI provider instead of a custom endpoint.")
		}
		return codex.New(codex.Config{Config: cfg}), nil
	case settings.APIModeAnthropic:
		// The Anthropic client adds /v1 itself.
		cfg.BaseURL = strings.TrimSuffix(strings.TrimRight(cfg.BaseURL, "/"), "/v1")
		return anthropic.New(cfg), nil
	}
	return openaichat.NewCompatible(cfg), nil
}

// withContextWindow overrides the context window every model of p reports;
// zero leaves p as it is.
func withContextWindow(p llm.Provider, window int) llm.Provider {
	if window <= 0 {
		return p
	}
	return windowed{Provider: p, window: window}
}

// windowed is a provider with a fixed context window. It passes on the
// optional abilities the catalog and image reading look for.
type windowed struct {
	llm.Provider
	window int
}

func (w windowed) ContextWindow(string) int { return w.window }

func (w windowed) Catalog(ctx context.Context) ([]llm.CatalogModel, error) {
	var out []llm.CatalogModel
	if c, ok := w.Provider.(llm.Cataloger); ok {
		models, err := c.Catalog(ctx)
		if err != nil {
			return nil, err
		}
		out = models
	} else {
		models, err := w.Provider.Models(ctx)
		if err != nil {
			return nil, err
		}
		out = plainCatalog(models)
	}
	for i := range out {
		out[i].ContextWindow = w.window
	}
	return out, nil
}

func (w windowed) AnalyzeImage(ctx context.Context, req llm.ImageRequest) (string, error) {
	if a, ok := w.Provider.(llm.ImageAnalyzer); ok {
		return a.AnalyzeImage(ctx, req)
	}
	return "", errors.New("This endpoint cannot read images.")
}

// detectAPIMode lists models the Chat Completions way, then the Anthropic
// way, and says which one the endpoint answered. Responses servers also list
// models the OpenAI way, so they read as chat; the user picks Responses.
func detectAPIMode(ctx context.Context, cfg transport.Config) (string, []llm.Model, error) {
	chat, _ := endpointProvider(settings.APIModeChat, cfg)
	models, chatErr := chat.Models(ctx)
	if chatErr == nil {
		return settings.APIModeChat, models, nil
	}
	messages, _ := endpointProvider(settings.APIModeAnthropic, cfg)
	if models, err := messages.Models(ctx); err == nil {
		return settings.APIModeAnthropic, models, nil
	}
	return "", nil, chatErr
}

// maxListedModels bounds the model ids a connection test sends back.
const maxListedModels = 200

// testCustomEndpoint checks the custom endpoint: it lists the models in the
// requested API mode (or finds the mode), and answers how long that took
// and which models are there.
func (c settingsCatalogAdapter) testCustomEndpoint(ctx context.Context, userID int64, agentID string, body map[string]any, cfg transport.Config) (any, error) {
	mode, given := body["apiMode"].(string)
	if !given {
		if statuses, err := c.store.ProviderStatuses(ctx, userID, agentID); err == nil {
			for _, st := range statuses {
				if st.ID == customEndpointID {
					mode = st.APIMode
				}
			}
		}
	}
	mode = settings.NormalizeAPIMode(mode)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	started := time.Now()
	var models []llm.Model
	var err error
	if mode == settings.APIModeAuto {
		mode, models, err = detectAPIMode(ctx, cfg)
	} else {
		var p llm.Provider
		if p, err = endpointProvider(mode, cfg); err == nil {
			models, err = p.Models(ctx)
		}
	}
	if err != nil {
		return map[string]any{"success": true, "ok": false, "error": publicerr.Sanitize(err.Error(), cfg.APIKey, "")}, nil
	}
	ids := make([]string, 0, len(models))
	for _, m := range models {
		if id := strings.TrimSpace(m.ID); id != "" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	message := "Connected, but no models were returned."
	if len(ids) > 0 {
		message = fmt.Sprintf("Connected — found %d model(s).", len(ids))
	}
	return map[string]any{"success": true, "ok": true, "message": message, "apiMode": mode,
		"latencyMs": time.Since(started).Milliseconds(), "models": ids[:min(len(ids), maxListedModels)]}, nil
}
