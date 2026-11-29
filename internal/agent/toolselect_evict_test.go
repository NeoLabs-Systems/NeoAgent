package agent

import (
	"slices"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
)

func TestActivatingAtTheCapKeepsTheShell(t *testing.T) {
	registry, err := tools.NewRegistry(registryEnv{})
	if err != nil {
		t.Fatal(err)
	}
	sel := selector{registry}
	all := registry.Definitions()
	has := func(list []tools.Definition, name string) bool {
		return slices.ContainsFunc(list, func(d tools.Definition) bool { return d.Name == name })
	}
	// A full list with the shell first in line for eviction.
	shell := slices.IndexFunc(all, func(d tools.Definition) bool { return d.Name == "execute_command" })
	current := sel.ensureRequired([]tools.Definition{all[shell]}, all, false)
	slices.SortStableFunc(current, func(a, b tools.Definition) int {
		if a.Name == "execute_command" {
			return -1
		}
		return 0
	})
	var spare []string
	for _, d := range all {
		if len(current) < maxTools && !has(current, d.Name) {
			current = append(current, d)
		} else if !has(current, d.Name) && d.Family == "" {
			spare = append(spare, d.Name)
		}
	}
	got := sel.activate(current, all, spare[:1], false)
	if !has(got.Tools, "execute_command") || !has(got.Tools, spare[0]) || len(got.Evicted) != 1 {
		t.Fatalf("evicted %v, activated %v", got.Evicted, got.Activated)
	}
}
