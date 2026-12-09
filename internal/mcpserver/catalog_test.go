package mcpserver

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/registry"
)

type fixedCatalog registry.Index

func (c fixedCatalog) Index(context.Context) registry.Index { return registry.Index(c) }

func TestSwitchedOffToolsLeaveTheAgentAtOnce(t *testing.T) {
	e := newEnv(t, nil)
	backend := httptest.NewServer(mcpBackend())
	defer backend.Close()
	defer e.mgr.Stop(1)
	if code, out := e.do(t, "1", "POST", "/api/mcp", `{"name":"Echo","command":"`+backend.URL+`","config":{"transport":"streamable-http"}}`); code != 201 {
		t.Fatalf("create: %d %s", code, out)
	}
	if code, out := e.do(t, "1", "POST", "/api/mcp/1/start", ""); code != 200 {
		t.Fatalf("start: %d %s", code, out)
	}
	if got := e.mgr.AllTools(1, ""); len(got) != 1 {
		t.Fatalf("tools before = %v", got)
	}

	if code, out := e.do(t, "1", "PUT", "/api/mcp/1/tools", `{"disabled":["echo"]}`); code != 200 || !strings.Contains(out, `"echo"`) {
		t.Fatalf("set tools: %d %s", code, out)
	}
	if got := e.mgr.AllTools(1, ""); len(got) != 0 {
		t.Fatalf("switched-off tool still offered: %v", got)
	}
	if _, found, err := e.mgr.CallToolByName("mcp_echo_echo", nil, 1, ""); !found || err == nil {
		t.Fatalf("switched-off tool ran: found=%v err=%v", found, err)
	}
	_, out := e.do(t, "1", "GET", "/api/mcp/1/tools", "")
	if !strings.Contains(out, `"enabled":false`) {
		t.Fatalf("tool list does not mark it off: %s", out)
	}
	_, list := e.do(t, "1", "GET", "/api/mcp", "")
	if !strings.Contains(list, `"disabledTools":["echo"]`) {
		t.Fatalf("server list = %s", list)
	}

	// A restart keeps the choice.
	e.do(t, "1", "POST", "/api/mcp/1/stop", "")
	e.do(t, "1", "POST", "/api/mcp/1/start", "")
	if got := e.mgr.AllTools(1, ""); len(got) != 0 {
		t.Fatalf("restart forgot the switched-off tool: %v", got)
	}
}

func TestCatalogMarksConnectedAppsAndSuggestsTheirCategory(t *testing.T) {
	e := newEnv(t, nil)
	e.api.catalog = fixedCatalog{Version: 1, MCP: []registry.MCP{
		{ID: "linear", Name: "Linear", Category: "engineering", URL: "https://mcp.linear.app/mcp", Transport: "streamable-http", Auth: "oauth"},
		{ID: "sentry", Name: "Sentry", Category: "engineering", URL: "https://mcp.sentry.dev/mcp", Transport: "streamable-http", Auth: "oauth"},
		{ID: "notion", Name: "Notion", Category: "productivity", URL: "https://mcp.notion.com/mcp", Transport: "streamable-http", Auth: "oauth"},
	}}
	e.do(t, "1", "POST", "/api/mcp", `{"name":"Linear","command":"https://mcp.linear.app/mcp"}`)
	_, out := e.do(t, "1", "GET", "/api/mcp/catalog", "")
	var got struct{ Entries []catalogEntry }
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.Entries[0].ServerID == nil || got.Entries[0].Suggested {
		t.Fatalf("linear = %+v", got.Entries[0])
	}
	if !got.Entries[1].Suggested || got.Entries[2].Suggested {
		t.Fatalf("suggestions = %v %v", got.Entries[1].Suggested, got.Entries[2].Suggested)
	}

	_, parsed := e.do(t, "1", "POST", "/api/mcp/parse", `{"text":"https://mcp.sentry.dev/mcp"}`)
	if !strings.Contains(parsed, `"name":"Sentry"`) || !strings.Contains(parsed, `"auth":"oauth"`) {
		t.Fatalf("parse did not use the catalog: %s", parsed)
	}
}
