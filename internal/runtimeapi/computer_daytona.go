package runtimeapi

import (
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/sessionx"

	"github.com/NeoLabs-Systems/neoagent/internal/daytona"
)

// The Daytona sandbox: the user connects their own Daytona account with an
// API key; NeoAgent makes one sandbox in it on first use.

func (c *ComputerAPI) daytonaRoutes(route func(string, handler)) {
	route("GET /api/computer/daytona", c.daytonaGet)
	route("PUT /api/computer/daytona", c.daytonaPut)
	route("POST /api/computer/daytona/test", c.daytonaTest)
	route("DELETE /api/computer/daytona", c.daytonaDelete)
}

// daytonaConnection reads {apiKey, apiUrl, region, snapshot}.
func daytonaConnection(r *http.Request) daytona.Connection {
	b := body(r)
	return daytona.Connection{
		APIKey:   strings.TrimSpace(jsString(b["apiKey"])),
		APIURL:   strings.TrimSpace(jsString(b["apiUrl"])),
		Target:   strings.TrimSpace(jsString(b["region"])),
		Snapshot: strings.TrimSpace(jsString(b["snapshot"])),
	}
}

func (c *ComputerAPI) daytonaGet(r *http.Request, user int64, _ *sessionx.Session) (any, error) {
	return c.cfg.Manager.DaytonaConnection(r.Context(), key(user)), nil
}

func (c *ComputerAPI) daytonaTest(r *http.Request, _ int64, _ *sessionx.Session) (any, error) {
	return c.cfg.Manager.TestDaytona(r.Context(), daytonaConnection(r))
}

func (c *ComputerAPI) daytonaPut(r *http.Request, user int64, _ *sessionx.Session) (any, error) {
	return c.cfg.Manager.ConnectDaytona(r.Context(), key(user), daytonaConnection(r))
}

// daytonaDelete forgets the account; ?deleteSandbox=true also deletes the
// sandbox and its files in Daytona.
func (c *ComputerAPI) daytonaDelete(r *http.Request, user int64, _ *sessionx.Session) (any, error) {
	remove := r.URL.Query().Get("deleteSandbox") == "true"
	if err := c.cfg.Manager.DisconnectDaytona(r.Context(), key(user), remove); err != nil {
		return nil, err
	}
	return c.cfg.Manager.DaytonaConnection(r.Context(), key(user)), nil
}
