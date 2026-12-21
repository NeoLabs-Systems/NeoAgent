package hub

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"

	"github.com/NeoLabs-Systems/neoagent/internal/installscan"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Package is an installed hub package (one hub_packages row).
type Package struct {
	ID             string             `json:"id"`
	UserID         int64              `json:"-"`
	AgentID        string             `json:"agentId,omitempty"`
	Slug           string             `json:"slug"`
	Kind           string             `json:"kind"`
	Name           string             `json:"name"`
	Description    string             `json:"description"`
	Source         string             `json:"source"`
	RegistryID     string             `json:"registryId,omitempty"`
	Tier           string             `json:"tier"`
	Revision       string             `json:"revision"`
	LatestRevision string             `json:"latestRevision,omitempty"`
	Skills         []string           `json:"skills"`
	MCP            []int64            `json:"mcpServers"`
	Routines       []int64            `json:"routines"`
	Settings       *Settings          `json:"-"`
	Values         map[string]any     `json:"-"`
	Scan           installscan.Report `json:"scan"`
	Held           *Held              `json:"held,omitempty"`
	Enabled        bool               `json:"enabled"`
	AutoUpdate     bool               `json:"autoUpdate"`
	CheckedAt      string             `json:"checkedAt,omitempty"`
	InstalledAt    string             `json:"installedAt"`
	UpdatedAt      string             `json:"updatedAt"`
}

// Held is an update that was not applied because its scan found more than
// the installed version's.
type Held struct {
	Revision string             `json:"revision"`
	Scan     installscan.Report `json:"scan"`
}

// UpdateAvailable reports whether a newer revision is known.
func (p Package) UpdateAvailable() bool {
	return p.LatestRevision != "" && p.LatestRevision != p.Revision
}

type store struct{ db *dbx.DB }

const columns = `id, user_id, agent_id, slug, kind, name, description, source, registry_id, tier, revision, latest_revision,
	skills_json, mcp_json, routines_json, settings_surface, settings_json, scan_json, held_json, enabled, auto_update, checked_at, installed_at, updated_at`

type scanner interface{ Scan(...any) error }

func scanPackage(row scanner) (Package, error) {
	var p Package
	var agent, checked sql.NullString
	var skillsJSON, mcpJSON, routinesJSON, settingsJSON, valuesJSON, scanJSON, heldJSON string
	var enabled, auto int
	err := row.Scan(&p.ID, &p.UserID, &agent, &p.Slug, &p.Kind, &p.Name, &p.Description, &p.Source, &p.RegistryID, &p.Tier,
		&p.Revision, &p.LatestRevision, &skillsJSON, &mcpJSON, &routinesJSON, &settingsJSON, &valuesJSON, &scanJSON, &heldJSON,
		&enabled, &auto, &checked, &p.InstalledAt, &p.UpdatedAt)
	if err != nil {
		return Package{}, err
	}
	p.AgentID, p.CheckedAt = agent.String, checked.String
	p.Enabled, p.AutoUpdate = enabled != 0, auto != 0
	p.Skills, p.MCP, p.Routines = []string{}, []int64{}, []int64{}
	_ = json.Unmarshal([]byte(skillsJSON), &p.Skills)
	_ = json.Unmarshal([]byte(mcpJSON), &p.MCP)
	_ = json.Unmarshal([]byte(routinesJSON), &p.Routines)
	_ = json.Unmarshal([]byte(valuesJSON), &p.Values)
	_ = json.Unmarshal([]byte(scanJSON), &p.Scan)
	if p.Scan.Risk == "" {
		p.Scan = installscan.Report{Risk: installscan.None, Findings: []installscan.Finding{}, Hosts: []string{}}
	}
	if settingsJSON != "" {
		p.Settings = &Settings{}
		_ = json.Unmarshal([]byte(settingsJSON), p.Settings)
	}
	if heldJSON != "" {
		p.Held = &Held{}
		_ = json.Unmarshal([]byte(heldJSON), p.Held)
	}
	return p, nil
}

func (s store) list(ctx context.Context, where string, args ...any) ([]Package, error) {
	rows, err := s.db.W.QueryContext(ctx, `SELECT `+columns+` FROM hub_packages `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Package{}
	for rows.Next() {
		p, err := scanPackage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s store) forUser(ctx context.Context, userID int64) ([]Package, error) {
	return s.list(ctx, `WHERE user_id = ? ORDER BY name COLLATE NOCASE`, userID)
}

func (s store) autoUpdating(ctx context.Context) ([]Package, error) {
	return s.list(ctx, `WHERE auto_update = 1 AND enabled = 1 AND source != ''`)
}

func (s store) get(ctx context.Context, userID int64, id string) (Package, error) {
	list, err := s.list(ctx, `WHERE user_id = ? AND id = ?`, userID, id)
	if err != nil {
		return Package{}, err
	}
	if len(list) == 0 {
		return Package{}, &Error{Status: 404, Message: "package not found"}
	}
	return list[0], nil
}

func (s store) bySlug(ctx context.Context, userID int64, slug string) (Package, bool, error) {
	list, err := s.list(ctx, `WHERE user_id = ? AND slug = ?`, userID, slug)
	if err != nil || len(list) == 0 {
		return Package{}, false, err
	}
	return list[0], true, nil
}

func encode(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

// save inserts the package or rewrites the row with its id.
func (s store) save(ctx context.Context, p *Package) error {
	if p.ID == "" {
		id, err := newID()
		if err != nil {
			return err
		}
		p.ID = id
	}
	settings := ""
	if p.Settings != nil {
		settings = encode(p.Settings)
	}
	values := "{}"
	if p.Values != nil {
		values = encode(p.Values)
	}
	held := ""
	if p.Held != nil {
		held = encode(p.Held)
	}
	var agent any
	if p.AgentID != "" {
		agent = p.AgentID
	}
	_, err := s.db.W.ExecContext(ctx, `INSERT INTO hub_packages (id, user_id, agent_id, slug, kind, name, description, source, registry_id, tier,
			revision, latest_revision, skills_json, mcp_json, routines_json, settings_surface, settings_json, scan_json, held_json, enabled, auto_update, checked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET agent_id = excluded.agent_id, slug = excluded.slug, kind = excluded.kind, name = excluded.name,
			description = excluded.description, source = excluded.source, registry_id = excluded.registry_id, tier = excluded.tier,
			revision = excluded.revision, latest_revision = excluded.latest_revision, skills_json = excluded.skills_json,
			mcp_json = excluded.mcp_json, routines_json = excluded.routines_json, settings_surface = excluded.settings_surface, settings_json = excluded.settings_json,
			scan_json = excluded.scan_json, held_json = excluded.held_json, enabled = excluded.enabled,
			auto_update = excluded.auto_update, checked_at = excluded.checked_at, updated_at = datetime('now')`,
		p.ID, p.UserID, agent, p.Slug, p.Kind, p.Name, p.Description, p.Source, p.RegistryID, p.Tier,
		p.Revision, p.LatestRevision, encode(p.Skills), encode(p.MCP), encode(p.Routines), settings, values, encode(p.Scan), held,
		boolInt(p.Enabled), boolInt(p.AutoUpdate), nullable(p.CheckedAt))
	return err
}

func (s store) remove(ctx context.Context, userID int64, id string) error {
	_, err := s.db.W.ExecContext(ctx, `DELETE FROM hub_packages WHERE user_id = ? AND id = ?`, userID, id)
	return err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func newID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
