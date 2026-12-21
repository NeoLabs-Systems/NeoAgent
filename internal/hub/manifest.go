package hub

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
	"github.com/NeoLabs-Systems/neoagent/internal/installscan"
	"github.com/NeoLabs-Systems/neoagent/internal/mcpserver"
)

// ManifestFile at a package's root makes it a plugin. A plugin bundles
// skills (folders with a SKILL.md, anywhere in the package), remote MCP
// servers, routines (portable tasks.Runtime routines, installed switched off)
// and, optionally, a settings panel: an A2UI createSurface message the app
// renders, whose answers the plugin's skills receive.
const ManifestFile = "neoagent-plugin.json"

// Manifest is a plugin's neoagent-plugin.json.
type Manifest struct {
	Name        string            `json:"name"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	MCP         []ManifestMCP     `json:"mcp"`
	Routines    []json.RawMessage `json:"routines,omitempty"`
	Settings    *Settings         `json:"settings,omitempty"`
}

// ManifestMCP is a remote MCP server a plugin adds.
type ManifestMCP struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Transport string `json:"transport"`
	Auth      string `json:"auth"`
}

// Settings is a plugin's settings panel.
type Settings struct {
	// Surface is the A2UI v1.0 createSurface message the app renders.
	Surface json.RawMessage `json:"surface"`
	// Defaults are the values before the user saves any.
	Defaults map[string]any `json:"defaults,omitempty"`
}

func invalidManifest(msg string) error {
	return &Error{Status: http.StatusUnprocessableEntity, Message: ManifestFile + ": " + msg}
}

// readManifest splits a bundle into its manifest (nil for a plain skills
// package) and the rest of its files.
func readManifest(files []installscan.File) (*Manifest, []installscan.File, error) {
	var rest []installscan.File
	var raw []byte
	for _, f := range files {
		if f.Path == ManifestFile {
			raw = f.Data
			continue
		}
		rest = append(rest, f)
	}
	if raw == nil {
		return nil, files, nil
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, nil, invalidManifest("not valid JSON")
	}
	if strings.TrimSpace(m.Name) == "" {
		return nil, nil, invalidManifest("name is required")
	}
	for i, s := range m.MCP {
		clean, err := mcpserver.ValidateEndpoint(s.URL)
		if err != nil || !strings.HasPrefix(clean, "https://") {
			return nil, nil, invalidManifest("mcp server " + s.Name + " needs an https URL")
		}
		m.MCP[i].URL = clean
		if s.Transport != "sse" {
			m.MCP[i].Transport = "streamable-http"
		}
		if s.Auth != "oauth" && s.Auth != "bearer" {
			m.MCP[i].Auth = "none"
		}
		if strings.TrimSpace(s.Name) == "" {
			m.MCP[i].Name = m.Name
		}
	}
	if len(m.Routines) > maxRoutines {
		return nil, nil, invalidManifest(fmt.Sprintf("a plugin installs at most %d routines", maxRoutines))
	}
	if m.Settings != nil {
		surface, err := a2ui.ParseSurface(m.Settings.Surface)
		if err != nil {
			return nil, nil, invalidManifest("settings.surface must be an A2UI createSurface message")
		}
		if err := surface.Validate(a2ui.DefaultLimits); err != nil {
			return nil, nil, invalidManifest("settings.surface: " + err.Error())
		}
	}
	return &m, rest, nil
}

// serverConfig is how a manifest's server is stored.
func (s ManifestMCP) serverConfig() map[string]any {
	return map[string]any{"transport": s.Transport, "auth": map[string]any{"type": s.Auth}}
}
