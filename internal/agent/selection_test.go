package agent

import (
	"context"
	"errors"
	"testing"

	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
)

// heldModels answers with held until it is asked for a fresh catalog.
type heldModels struct {
	fakeModels
	held, current []string
	stale         bool
	err           error
	freshCalls    int
}

func (m *heldModels) Catalog(_ context.Context, _ int64, _ string, fresh bool) ([]aimodels.Model, bool, error) {
	names, stale := m.held, m.stale
	if fresh {
		m.freshCalls++
		names, stale = m.current, false
		if m.err != nil {
			return nil, false, m.err
		}
	}
	var out []aimodels.Model
	for _, name := range names {
		out = append(out, aimodels.Model{ID: "fake::" + name, ModelID: name, Provider: "fake", Available: true, Purpose: "general", ProviderStatus: "configured"})
	}
	return out, stale, nil
}

func TestSelectModelAsksAgainOnlyForAModelItMisses(t *testing.T) {
	down := errors.New("down")
	for _, tc := range []struct {
		name, override, want string
		models               heldModels
		freshCalls           int
		fallback             bool
		err                  error
	}{
		{name: "known model from an old list", override: "fake::a", want: "fake::a",
			models: heldModels{held: []string{"a"}, current: []string{"a", "b"}, stale: true}},
		{name: "automatic choice from an old list", want: "fake::a",
			models: heldModels{held: []string{"a"}, current: []string{"a"}, stale: true}},
		{name: "new model missing from an old list", override: "fake::b", want: "fake::b", freshCalls: 1,
			models: heldModels{held: []string{"a"}, current: []string{"a", "b"}, stale: true}},
		{name: "model missing from a new list too", override: "fake::gone", want: "fake::a", freshCalls: 1, fallback: true,
			models: heldModels{held: []string{"a"}, current: []string{"a"}, stale: true}},
		{name: "model missing from an up-to-date list", override: "fake::gone", want: "fake::a", fallback: true,
			models: heldModels{held: []string{"a"}, current: []string{"a"}}},
		{name: "old list without any model", want: "fake::a", freshCalls: 1,
			models: heldModels{current: []string{"a"}, stale: true}},
		{name: "providers fail when asked again", override: "fake::b", freshCalls: 1, err: down,
			models: heldModels{held: []string{"a"}, stale: true, err: down}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := newStack(t)
			models := tc.models
			models.fakeModels = fakeModels{st.provider}
			st.engine.deps.Models = &models
			fellBack := false
			got, err := st.engine.selectModel(context.Background(), 1, "main-agent", false, tc.override, aimodels.Hint{}, func(string) { fellBack = true })
			if !errors.Is(err, tc.err) || got.SelectionID != tc.want {
				t.Fatalf("selected %q (%v), want %q (%v)", got.SelectionID, err, tc.want, tc.err)
			}
			if models.freshCalls != tc.freshCalls || fellBack != tc.fallback {
				t.Fatalf("asked again %d times, fell back %v; want %d, %v", models.freshCalls, fellBack, tc.freshCalls, tc.fallback)
			}
		})
	}
}
