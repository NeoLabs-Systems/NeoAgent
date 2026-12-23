package agent

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// A run starts with the tools its agent keeps using, so asking for the same
// kind of thing again does not cost a turn to turn them on.
func TestRunsStartWithTheToolsTheAgentUsesOften(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Done."}, llm.Event{Content: "Done."}, llm.Event{Content: "Done."})
	used := func(prefix, agentID, source string, runs int, toolNames ...string) {
		for i := range runs {
			id := fmt.Sprintf("%s-%d", prefix, i)
			if _, err := st.db.W.Exec(`INSERT INTO agent_runs (id, user_id, agent_id, status, trigger_type, trigger_source) VALUES (?, 1, ?, 'completed', 'user', ?)`, id, agentID, source); err != nil {
				t.Fatal(err)
			}
			for n, name := range toolNames {
				if _, err := st.db.W.Exec(`INSERT INTO agent_steps (id, run_id, step_index, type, status, tool_name) VALUES (?, ?, ?, 'tool', 'completed', ?)`, fmt.Sprintf("%s-%d", id, n), id, n, name); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if _, err := st.db.W.Exec(`INSERT INTO agents (id, user_id, slug, display_name) VALUES ('other', 1, 'other', 'Other')`); err != nil {
		t.Fatal(err)
	}
	used("often", "main-agent", "web", 3, "read_health_data", "memory_save")
	used("rare", "main-agent", "web", 2, "android_tap")
	used("elsewhere", "other", "web", 5, "desktop_click")
	used("channel", "main-agent", "messaging", 5, "generate_table")

	run := func(id string) []string {
		var active []string
		if _, err := st.engine.Run(context.Background(), 1, "Hi", Options{RunID: id, TriggerSource: "web"}); err != nil {
			t.Fatal(err)
		}
		st.provider.mu.Lock()
		defer st.provider.mu.Unlock()
		for _, tool := range st.provider.offered {
			active = append(active, tool.Name)
		}
		return active
	}
	active := run("run-1")
	if !slices.Contains(active, "read_health_data") {
		t.Errorf("a tool used often is not active: %v", active)
	}
	for _, name := range []string{"android_tap", "desktop_click", "generate_table"} {
		if slices.Contains(active, name) {
			t.Errorf("%s is active without being used often here", name)
		}
	}
	if again := run("run-2"); !slices.Equal(active, again) {
		t.Errorf("the tool list changed between equal requests:\n%v\n%v", active, again)
	}
}

// A search hit brings its whole family along. On a live server that filled the
// cap with browser tools nobody had asked for, and the frequent ones never fit.
func TestFrequentToolsComeBeforeTheRelativesOfAHit(t *testing.T) {
	registry, err := tools.NewRegistry(registryEnv{})
	if err != nil {
		t.Fatal(err)
	}
	all := registry.Definitions()
	frequent := []string{"list_skills", "read_health_data", "generate_table", "android_tap"}
	recent := []string{"desktop_click", "desktop_type"}
	chosen, _ := selector{registry}.selectCandidates(all, "", recent, nil, frequent, []Retrieved{{Name: "browser_navigate", Similarity: 0.6}})
	active := names(chosen)
	if len(active) != maxTools {
		t.Fatalf("%d tools leave the cap of %d untested: %v", len(active), maxTools, active)
	}
	for _, name := range append(frequent, "browser_navigate") {
		if !slices.Contains(active, name) {
			t.Errorf("%s is missing: %v", name, active)
		}
	}
}

// The time changes with every request, so it closes the system messages: what
// comes before it can be reused from the provider's prompt cache.
func TestTheTimeFollowsWhatStaysTheSame(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Done."})
	if _, err := st.engine.Run(context.Background(), 1, "Hi", Options{RunID: "run-1", TriggerSource: "web"}); err != nil {
		t.Fatal(err)
	}
	st.provider.mu.Lock()
	defer st.provider.mu.Unlock()
	var leading []string
	for _, m := range st.provider.seen[0] {
		if m.Role != "system" {
			break
		}
		text, _ := m.Content.(string)
		leading = append(leading, text)
	}
	for i, text := range leading {
		if got, want := strings.Contains(text, "Current server clock: "), i == len(leading)-1; got != want {
			t.Errorf("system message %d of %d has the time: %v\n%.200s", i+1, len(leading), got, text)
		}
	}
}
