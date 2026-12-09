package mcpserver

import (
	"encoding/json"
	"net/http"

	"github.com/NeoLabs-Systems/neoagent/registry"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

// catalogEntry is a registry app as the agent in scope sees it.
type catalogEntry struct {
	registry.MCP
	// ServerID is the agent's server connected to this app, if any.
	ServerID *int64 `json:"serverId"`
	// Suggested marks apps in the categories the agent already uses.
	Suggested bool `json:"suggested"`
}

// catalogView answers GET /api/mcp/catalog: the registry's apps with the
// agent's connections marked.
func (a *API) catalogView(w http.ResponseWriter, r *http.Request, userID int64, b body) {
	rows, ok := a.agentRows(w, r, userID, b)
	if !ok {
		return
	}
	byURL := make(map[string]int64, len(rows))
	for _, row := range rows {
		byURL[row.Command] = row.ID
	}
	apps := a.catalog.Index(r.Context()).MCP
	entries := make([]catalogEntry, len(apps))
	used := map[string]bool{}
	for i, app := range apps {
		entries[i].MCP = app
		if id, found := byURL[canonical(app.URL)]; found {
			entries[i].ServerID = &id
			used[app.Category] = true
		}
	}
	for i := range entries {
		entries[i].Suggested = entries[i].ServerID == nil && used[entries[i].Category]
	}
	httpx.WriteJSON(w, 200, map[string]any{"entries": entries})
}

// parse answers POST /api/mcp/parse {text}: the servers a pasted snippet
// names, with apps the catalog knows named and signed in its way.
func (a *API) parse(w http.ResponseWriter, r *http.Request, _ int64, b body) {
	var text string
	if json.Unmarshal(b["text"], &text) != nil {
		httpx.Error(w, 400, "text is required")
		return
	}
	result := ParsePaste(text)
	known := map[string]registry.MCP{}
	for _, app := range a.catalog.Index(r.Context()).MCP {
		known[canonical(app.URL)] = app
	}
	for i, s := range result.Servers {
		app, found := known[s.URL]
		if !found {
			continue
		}
		result.Servers[i].Name = app.Name
		if s.Auth == "none" && app.Auth == "oauth" {
			result.Servers[i].Auth = "oauth"
		}
		if s.Auth == "none" && app.Auth == "bearer" {
			result.Servers[i].Auth, result.Servers[i].NeedsToken = "bearer", true
		}
	}
	httpx.WriteJSON(w, 200, result)
}

// setTools answers PUT /api/mcp/{id}/tools {disabled}: the tools switch off
// at once, for the next agent turn, without reconnecting the server.
func (a *API) setTools(w http.ResponseWriter, r *http.Request, userID int64, b body) {
	server, ok := a.owned(w, r, userID)
	if !ok {
		return
	}
	var disabled []string
	if json.Unmarshal(b["disabled"], &disabled) != nil {
		httpx.Error(w, 400, "disabled must be a list of tool names")
		return
	}
	if disabled == nil {
		disabled = []string{}
	}
	if err := a.store.SetDisabledTools(r.Context(), server.ID, disabled); err != nil {
		a.fail(w, 500, err)
		return
	}
	a.mgr.SetDisabledTools(server.ID, disabled)
	httpx.WriteJSON(w, 200, map[string]any{"disabledTools": disabled})
}

// agentRows lists the servers of the agent a request is scoped to.
func (a *API) agentRows(w http.ResponseWriter, r *http.Request, userID int64, b body) ([]Row, bool) {
	agentID, err := a.agentFor(r, userID, b)
	if err != nil {
		a.fail(w, 500, err)
		return nil, false
	}
	legacy, err := a.agents.IsMain(r.Context(), userID, agentID)
	if err != nil {
		a.fail(w, 500, err)
		return nil, false
	}
	rows, err := a.store.ForAgent(r.Context(), userID, agentID, legacy)
	if err != nil {
		a.fail(w, 500, err)
		return nil, false
	}
	return rows, true
}

// canonical is a URL the way servers are stored, so catalog and stored URLs
// compare equal.
func canonical(raw string) string {
	if clean, err := ValidateEndpoint(raw); err == nil {
		return clean
	}
	return raw
}
