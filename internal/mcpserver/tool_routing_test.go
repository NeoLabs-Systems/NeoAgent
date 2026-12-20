package mcpserver

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/mcp"
)

type namedSession struct {
	fakeSession
	server, tool string
}

func (s *namedSession) Tools(context.Context) ([]map[string]any, error) {
	return []map[string]any{{"name": s.tool}}, nil
}

func (s *namedSession) Call(_ context.Context, tool string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"server": s.server, "tool": tool}, nil
}

// "GitHub" and "GitHub Work" both prefix mcp_github_work_list, and either may
// be the one that has the tool.
func TestToolNamesReachTheServerThatHasThem(t *testing.T) {
	servers := map[string]*namedSession{
		"http://a.example/mcp": {server: "GitHub", tool: "work_search"},
		"http://b.example/mcp": {server: "GitHub Work", tool: "list"},
	}
	e := newEnv(t, func(c *ManagerConfig) {
		c.Connect = func(_ context.Context, cfg mcp.Config) (Session, error) { return servers[cfg.Endpoint], nil }
	})
	for url, s := range servers {
		id, err := e.store.Insert(context.Background(), 1, "", s.server, url, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.mgr.Start(context.Background(), id, url, s.server, 1, ""); err != nil {
			t.Fatal(err)
		}
	}
	// Map order decides a wrong answer, so ask more than once.
	for range 50 {
		for name, want := range map[string][2]string{
			"mcp_github_work_list":   {"GitHub Work", "list"},
			"mcp_github_work_search": {"GitHub", "work_search"},
		} {
			res, found, err := e.mgr.CallToolByName(name, nil, 1, "")
			if !found || err != nil || res["server"] != want[0] || res["tool"] != want[1] {
				t.Fatalf("%s reached %v (found %v, %v), want %v", name, res, found, err, want)
			}
		}
	}
}
