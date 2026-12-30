package wiring

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/admin"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neoagent/internal/cloudsec"
	"github.com/NeoLabs-Systems/neoagent/internal/settings"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
	"github.com/NeoLabs-Systems/neolabs-go/llm/providers"
	"github.com/NeoLabs-Systems/neolabs-go/llm/transport"
	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
	"github.com/NeoLabs-Systems/neolabs-go/ssrf"
)

var publicModelHTTP = ssrf.NewClient(ssrf.Options{Timeout: time.Hour})
var trustedModelHTTP = ssrf.NewClient(ssrf.Options{Timeout: time.Hour, AllowPrivate: true})

func modelHTTP(trusted bool) *http.Client {
	if trusted || cloudsec.AllowPrivate() {
		return trustedModelHTTP
	}
	return publicModelHTTP
}

type providerRuntime struct {
	status   settings.ProviderStatus
	provider llm.Provider
	cacheKey [32]byte
}

func resolveProvider(st settings.ProviderStatus) (llm.ProviderDefinition, string, string, bool) {
	def, ok := llm.ProviderDefinitionFor(st.ID)
	if !ok {
		return def, "", "", false
	}
	key := strings.TrimSpace(st.APIKey)
	if key == "" && def.EnvKey != "" {
		key = strings.TrimSpace(os.Getenv(def.EnvKey))
	}
	baseURL := ""
	if def.SupportsBaseURL {
		if st.IsBYOK {
			baseURL = st.BaseURL
		}
		if baseURL == "" && def.BaseURLEnvKey != "" {
			baseURL = strings.TrimSpace(os.Getenv(def.BaseURLEnvKey))
		}
		if baseURL == "" {
			baseURL = def.DefaultBaseURL
		}
	}
	return def, key, baseURL, true
}
func runtimeProvider(st settings.ProviderStatus) (providerRuntime, bool) {
	def, key, baseURL, ok := resolveProvider(st)
	if !ok || st.ID == "neorouter" {
		return providerRuntime{}, false
	}
	if (def.SupportsAPIKey && key == "") || (def.RequiresBaseURL && baseURL == "") {
		return providerRuntime{}, false
	}
	cfg := transport.Config{APIKey: key, BaseURL: baseURL, HTTPClient: modelHTTP(!st.IsBYOK)}
	var p llm.Provider
	var err error
	if st.ID == customEndpointID {
		p, err = endpointProvider(st.APIMode, cfg)
	} else {
		p, err = providers.New(st.ID, providers.Config{Config: cfg})
	}
	if err != nil {
		return providerRuntime{}, false
	}
	p = withContextWindow(p, st.ContextWindow)
	keyHash := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d", st.ID, key, baseURL, st.APIMode, st.ContextWindow)))
	return providerRuntime{status: st, provider: p, cacheKey: keyHash}, true
}

// maxHeldListAge is how old a model list may be and still start a run.
const maxHeldListAge = 24 * time.Hour

// catalogCache holds the model lists the providers answered with.
type catalogCache struct {
	mu    sync.Mutex
	lists map[string]*modelList
}

type modelList struct {
	models     []llm.CatalogModel
	loaded     time.Time
	refreshing bool
}

// list is the model list under key: the one in memory while it is younger than
// ttl, else what load answers. With held, an older list is used at once and
// reported as stale while load replaces it in the background; when that fails
// the list is dropped, so the next caller waits and learns of the failure.
func (c *catalogCache) list(ctx context.Context, key string, ttl time.Duration, held bool, load func(context.Context) ([]llm.CatalogModel, error)) (models []llm.CatalogModel, stale bool, err error) {
	if c == nil {
		models, err = load(ctx)
		return models, false, err
	}
	c.mu.Lock()
	if l := c.lists[key]; l != nil {
		age := time.Since(l.loaded)
		stale = age >= ttl
		if !stale || (held && age < maxHeldListAge) {
			if stale && !l.refreshing {
				l.refreshing = true
				go c.refresh(context.WithoutCancel(ctx), key, l, load)
			}
			c.mu.Unlock()
			return slices.Clone(l.models), stale, nil
		}
	}
	c.mu.Unlock()
	if models, err = load(ctx); err != nil {
		return nil, false, err
	}
	c.put(key, models)
	return models, false, nil
}

func (c *catalogCache) refresh(ctx context.Context, key string, old *modelList, load func(context.Context) ([]llm.CatalogModel, error)) {
	models, err := load(ctx)
	if err == nil {
		c.put(key, models)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lists[key] == old {
		delete(c.lists, key)
	}
}

func (c *catalogCache) put(key string, models []llm.CatalogModel) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lists == nil {
		c.lists = map[string]*modelList{}
	}
	for k, l := range c.lists {
		if time.Since(l.loaded) >= maxHeldListAge {
			delete(c.lists, k)
		}
	}
	c.lists[key] = &modelList{models: slices.Clone(models), loaded: time.Now()}
}

// discover runs the independent provider catalogs concurrently, preserving the
// provider order returned by the settings store. It also reports configured
// providers whose catalog endpoints failed, classified by cause, and whether a
// list it used is past its time.
func (c settingsCatalogAdapter) discover(ctx context.Context, userID int64, agentID string, decisions bool) ([]map[string]any, []aimodels.ProviderFailure, bool) {
	var statuses []settings.ProviderStatus
	if c.serverOnly {
		for _, d := range llm.ProviderDefinitions {
			statuses = append(statuses, settings.ProviderStatus{ID: d.ID, SupportsAPIKey: d.SupportsAPIKey, SupportsBaseURL: d.SupportsBaseURL, RequiresBaseURL: d.RequiresBaseURL, DefaultBaseURL: d.DefaultBaseURL})
		}
	} else {
		var err error
		statuses, err = c.store.ProviderStatuses(ctx, userID, agentID)
		if err != nil {
			return nil, nil, false
		}
	}
	results := make([][]map[string]any, len(statuses))
	failed := make([]*aimodels.ProviderFailure, len(statuses))
	var anyStale atomic.Bool
	var wg sync.WaitGroup
	for i, st := range statuses {
		rt, ok := runtimeProvider(st)
		if !ok {
			continue
		}
		if decisions {
			if _, ok := rt.provider.(llm.Decider); !ok {
				continue
			}
		}
		wg.Add(1)
		go func(i int, rt providerRuntime) {
			defer wg.Done()
			def, _ := llm.ProviderDefinitionFor(rt.status.ID)
			ttl := 5 * time.Minute
			if rt.status.ID == "ollama" {
				ttl = 30 * time.Second
			}
			found, stale, err := c.cache.list(ctx, fmt.Sprintf("%x:%t", rt.cacheKey, decisions), ttl, c.held, func(ctx context.Context) ([]llm.CatalogModel, error) {
				return loadProviderList(ctx, rt, decisions)
			})
			if err != nil {
				if ctx.Err() == nil {
					label := def.Label
					if label == "" {
						label = rt.status.ID
					}
					failed[i] = &aimodels.ProviderFailure{Provider: label, Kind: aimodels.ClassifyProviderError(err)}
				}
				return
			}
			if stale {
				anyStale.Store(true)
			}
			seen := map[string]bool{}
			for _, model := range found {
				id := strings.TrimSpace(model.ID)
				if id == "" || seen[id] {
					continue
				}
				seen[id] = true
				name := model.Name
				if name == "" {
					name = id
				}
				label := fmt.Sprintf("%s (%s)", name, def.Label)
				var createdAt, supportsTools any
				facts := llm.ReadCatalogFacts(model.Raw)
				if facts.CreatedAtMs != nil {
					createdAt = float64(*facts.CreatedAtMs)
				} else if model.Created > 0 {
					createdAt = float64(model.Created * 1000)
				}
				if model.SupportsTools != nil {
					supportsTools = *model.SupportsTools
				} else if facts.SupportsTools != nil {
					supportsTools = *facts.SupportsTools
				}
				row := map[string]any{"id": def.ID + "::" + id, "modelId": id, "label": label, "provider": def.ID,
					"createdAt": createdAt, "supportsTools": supportsTools, "priceTier": model.PriceTier, "available": true,
					"isByok": rt.status.IsBYOK, "byokLabel": rt.status.Label, "adminGranted": false}
				if facts.SupportsVision != nil {
					row["vision"] = *facts.SupportsVision
				}
				results[i] = append(results[i], row)
			}
		}(i, rt)
	}
	wg.Wait()
	var out []map[string]any
	for _, list := range results {
		out = append(out, list...)
	}
	var failures []aimodels.ProviderFailure
	for _, f := range failed {
		if f != nil {
			failures = append(failures, *f)
		}
	}
	return out, failures, anyStale.Load()
}

// loadProviderList asks a provider for its models.
func loadProviderList(ctx context.Context, rt providerRuntime, decisions bool) ([]llm.CatalogModel, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	found, err := listCatalog(ctx, rt.provider, decisions)
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	// OpenRouter's own listing is the reference catalog's source, so what it
	// states about its models is recorded there too.
	if rt.status.ID == "openrouter" {
		raw := make([]any, 0, len(found))
		for _, m := range found {
			if m.Raw != nil {
				raw = append(raw, m.Raw)
			}
		}
		modelReference.Record(raw)
	}
	return found, nil
}

// routerModels are the models of typ a NeoRouter connection may use, those
// keep accepts. They change whenever its owner changes something there, so a
// held list is always replaced behind the caller.
func (c settingsCatalogAdapter) routerModels(ctx context.Context, conn *neorouter.Connection, typ string, keep func(neorouter.Model) bool) ([]llm.CatalogModel, bool, error) {
	key := fmt.Sprintf("neorouter:%x:%s", sha256.Sum256([]byte(conn.APIBase+"\x00"+conn.APIKey)), typ)
	return c.cache.list(ctx, key, 0, c.held, func(ctx context.Context) ([]llm.CatalogModel, error) {
		found, err := c.nr.ListModels(ctx, conn, typ)
		if err != nil {
			return nil, err
		}
		out := make([]llm.CatalogModel, 0, len(found))
		for _, m := range found {
			if m.ID == "" || !keep(m) {
				continue
			}
			tier, _ := m.Raw["priceTier"].(string)
			out = append(out, llm.CatalogModel{Model: llm.Model{ID: m.ID}, PriceTier: tier})
		}
		return out, nil
	})
}

func (c settingsCatalogAdapter) applyVisibility(ctx context.Context, userID int64, models []map[string]any, decisions bool) {
	disabled := map[string]bool{}
	for _, id := range strings.Split(os.Getenv("NEOAGENT_DISABLED_MODELS"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			disabled[id] = true
		}
	}
	granted := map[string]bool{}
	if !decisions && !c.serverOnly && len(disabled) > 0 {
		ids, err := (&admin.Store{DB: c.store.DB}).UserModelGrants(ctx, userID)
		if err == nil {
			for _, id := range ids {
				granted[id] = true
			}
		}
	}
	for _, model := range models {
		id, _ := model["id"].(string)
		raw, _ := model["modelId"].(string)
		blocked := disabled[id] || disabled[raw]
		grant := !decisions && blocked && (granted[id] || granted[raw])
		if blocked && !grant {
			model["available"] = false
		}
		if !decisions {
			model["adminGranted"] = grant
		}
	}
}

func (c settingsCatalogAdapter) routerForRole(ctx context.Context, userID int64, agentID, role string) *neorouter.Connection {
	if c.nr == nil {
		return nil
	}
	if c.serverOnly {
		conn := c.nr.ServerConnection()
		if conn.HasRole(role) {
			return conn
		}
		return nil
	}
	conn, err := c.nr.ForRole(ctx, userID, agentID, role)
	if err != nil {
		return nil
	}
	return conn
}

// listCatalog lists a provider's chat or decision models with what the vendor
// stated about them, where the provider exposes that.
func listCatalog(ctx context.Context, p llm.Provider, decisions bool) ([]llm.CatalogModel, error) {
	if decisions {
		if c, ok := p.(llm.DecisionCataloger); ok {
			return c.DecisionCatalog(ctx)
		}
		models, err := p.(llm.Decider).DecisionModels(ctx)
		return plainCatalog(models), err
	}
	if c, ok := p.(llm.Cataloger); ok {
		return c.Catalog(ctx)
	}
	models, err := p.Models(ctx)
	return plainCatalog(models), err
}

func plainCatalog(models []llm.Model) []llm.CatalogModel {
	out := make([]llm.CatalogModel, len(models))
	for i, m := range models {
		out[i] = llm.CatalogModel{Model: m}
	}
	return out
}

// providerTraits answers the model-failure rules from the provider definitions:
// an aggregator's billing failure stops only its paid models, and its rate
// limits stop only the model that hit them.
type providerTraits struct{}

func (providerTraits) IsAggregator(providerID string) bool {
	def, ok := llm.ProviderDefinitionFor(strings.ToLower(strings.TrimSpace(providerID)))
	return ok && def.Aggregator
}
