package settings_test

import (
	"context"
	"sync"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/agentscope"
	"github.com/NeoLabs-Systems/neoagent/internal/settings"
)

// Keys are saved from the settings page and from a finished provider sign-in,
// through different stores.
func TestProviderKeysSavedAtTheSameTimeAreAllKept(t *testing.T) {
	s := newStack(t, nil)
	ctx := context.Background()
	agent, err := agentscope.Resolver{DB: s.db}.Resolve(ctx, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	stores := []*settings.Store{
		settings.New(settings.Config{DB: s.db, Box: s.box}).Store,
		settings.New(settings.Config{DB: s.db, Box: s.box}).Store,
	}
	ids := []string{"openai", "anthropic", "google", "grok"}
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			label := "label-" + id
			if err := stores[i%2].SetProviderSecret(ctx, 1, agent, id, "key-"+id); err != nil {
				t.Error(err)
			}
			if err := stores[i%2].SetProviderConfigByID(ctx, 1, agent, id, nil, &label); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	for _, id := range ids {
		key, _, label, _, err := stores[0].ProviderCredential(ctx, 1, agent, id)
		if err != nil || key != "key-"+id || label != "label-"+id {
			t.Errorf("%s: key %q, label %q, error %v", id, key, label, err)
		}
	}
}
