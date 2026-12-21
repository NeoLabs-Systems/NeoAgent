// Package hub installs skill packages and plugins: from the registry, a git
// repository, skills.sh, a library shipped in the binary or an uploaded zip.
// Every install is fetched, scanned and shown to the person first (Inspect),
// and only what was scanned is installed (Install). Installed packages keep
// their source, so they can be updated; an update whose scan finds more than
// the installed version's is held for the person to look at.
package hub

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
	"github.com/NeoLabs-Systems/neoagent/internal/installscan"
	"github.com/NeoLabs-Systems/neoagent/internal/skills"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks"
	"github.com/NeoLabs-Systems/neoagent/registry"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

const (
	stageTTL         = 15 * time.Minute
	checkInterval    = time.Hour
	autoUpdatePeriod = 6 * time.Hour
)

// Catalog is the registry.
type Catalog interface {
	Index(ctx context.Context) registry.Index
}

// MCPServers adds and removes the servers plugins bring (mcpserver.Manager).
type MCPServers interface {
	AddServer(ctx context.Context, userID int64, agentID, name, endpoint string, config map[string]any) (int64, error)
	ServerURLs(ctx context.Context, userID int64, ids []int64) (map[int64]string, error)
	SetServerEnabled(ctx context.Context, id int64, enabled bool) error
	RemoveServer(ctx context.Context, id int64) error
}

// Config wires the service.
type Config struct {
	DB       *dbx.DB
	Runner   *skills.Runner
	Fetcher  *Fetcher
	Catalog  Catalog
	MCP      MCPServers
	Routines Routines
	Log      *slog.Logger
	Now      func() time.Time
}

// Service installs and updates packages.
type Service struct {
	store    store
	runner   *skills.Runner
	fetcher  *Fetcher
	catalog  Catalog
	mcp      MCPServers
	routines Routines
	log      *slog.Logger
	now      func() time.Time

	mu     sync.Mutex
	staged map[string]*staged
}

// New builds the service.
func New(cfg Config) *Service {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	return &Service{store: store{cfg.DB}, runner: cfg.Runner, fetcher: cfg.Fetcher, catalog: cfg.Catalog, mcp: cfg.MCP,
		routines: cfg.Routines, log: cfg.Log, now: cfg.Now, staged: map[string]*staged{}}
}

// staged is a fetched, scanned package waiting for the person's yes.
type staged struct {
	userID   int64
	agentID  string
	src      Source
	pkg      Package // what installing it would record
	files    []installscan.File
	manifest *Manifest
	found    []skills.BuiltinSkill
	expires  time.Time
}

// Inspection is what the person sees before installing.
type Inspection struct {
	Token       string                `json:"token"`
	Package     Package               `json:"package"`
	Skills      []skills.BuiltinSkill `json:"skills"`
	MCP         []ManifestMCP         `json:"mcp"`
	Routines    []tasks.RoutinePlan   `json:"routines"`
	HasSettings bool                  `json:"hasSettings"`
	// Replaces is the installed package this one would replace.
	Replaces string `json:"replaces,omitempty"`
}

// InspectRequest names what to inspect: a source, or an uploaded archive.
type InspectRequest struct {
	Source   string
	Archive  []byte
	Filename string
}

// Inspect fetches and scans a package without installing anything.
func (s *Service) Inspect(ctx context.Context, userID int64, agentID string, req InspectRequest) (Inspection, error) {
	var st *staged
	var err error
	if req.Archive != nil {
		st, err = s.prepareUpload(req.Archive, req.Filename)
	} else {
		st, err = s.prepareSource(ctx, req.Source)
	}
	if err != nil {
		return Inspection{}, err
	}
	st.userID, st.agentID, st.expires = userID, agentID, s.now().Add(stageTTL)
	token, err := randomToken()
	if err != nil {
		return Inspection{}, err
	}
	s.mu.Lock()
	s.sweepLocked()
	s.staged[token] = st
	s.mu.Unlock()

	out := Inspection{Token: token, Package: st.pkg, Skills: st.found, MCP: []ManifestMCP{}}
	if out.Routines, err = s.planRoutines(ctx, st); err != nil {
		return Inspection{}, err
	}
	if st.manifest != nil {
		out.MCP = st.manifest.MCP
		out.HasSettings = st.manifest.Settings != nil
	}
	if existing, found, err := s.store.bySlug(ctx, userID, st.pkg.Slug); err != nil {
		return Inspection{}, err
	} else if found {
		out.Replaces = existing.ID
	}
	return out, nil
}

// prepareSource resolves a registry id or a pasted source and fetches it.
func (s *Service) prepareSource(ctx context.Context, raw string) (*staged, error) {
	idx := s.catalog.Index(ctx)
	var entry registry.Package
	listed := false
	if id, ok := strings.CutPrefix(strings.TrimSpace(raw), "registry:"); ok {
		if entry, listed = idx.Package(id); !listed {
			return nil, &Error{Status: http.StatusNotFound, Message: "no package " + id + " in the registry"}
		}
		raw = entry.Source
	}
	src, err := ParseSource(raw)
	if err != nil {
		return nil, err
	}
	if !listed {
		for _, p := range idx.Packages {
			if other, err := ParseSource(p.Source); err == nil && other.String() == src.String() {
				entry, listed = p, true
			}
		}
	}
	return s.prepare(ctx, src, entry, listed)
}

func (s *Service) prepare(ctx context.Context, src Source, entry registry.Package, listed bool) (*staged, error) {
	b, err := s.fetcher.Fetch(ctx, src)
	if err != nil {
		return nil, err
	}
	st, err := assemble(src, b)
	if err != nil {
		return nil, err
	}
	switch {
	case listed:
		st.pkg.RegistryID, st.pkg.Tier = entry.ID, entry.Tier
		if st.manifest == nil {
			st.pkg.Name, st.pkg.Description = entry.Name, entry.Description
			st.pkg.Slug = skills.NormalizeName(entry.ID)
		}
	case src.Kind == kindBuiltin:
		st.pkg.Tier = "official"
	}
	return st, nil
}

func (s *Service) prepareUpload(archive []byte, filename string) (*staged, error) {
	files, err := skills.ReadZip(archive)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSuffix(path.Base(filename), path.Ext(filename))
	return assemble(Source{Kind: kindUpload, ID: name}, bundle{files: files, revision: contentRevision(files)})
}

// assemble reads a fetched bundle into what installing it would record.
func assemble(src Source, b bundle) (*staged, error) {
	manifest, rest, err := readManifest(b.files)
	if err != nil {
		return nil, err
	}
	found := skills.SkillsIn(rest)
	if len(found) == 0 && (manifest == nil || len(manifest.MCP)+len(manifest.Routines) == 0) {
		return nil, &Error{Status: http.StatusUnprocessableEntity, Code: "nothing_to_install",
			Message: "Nothing to install: the package needs folders with a SKILL.md, or a " + ManifestFile + " with servers or routines."}
	}
	report := skills.ScanFiles(b.files)
	p := Package{Kind: "skills", Source: src.String(), Tier: "community", Revision: b.revision, LatestRevision: b.revision,
		Skills: []string{}, MCP: []int64{}, Routines: []int64{}, Scan: report, Enabled: true}
	switch {
	case manifest != nil:
		p.Kind, p.Slug, p.Description = "plugin", skills.NormalizeName(manifest.Name), manifest.Description
		p.Name = firstOf(manifest.Title, manifest.Name)
		p.Settings = manifest.Settings
		for _, m := range manifest.MCP {
			if u, err := urlHost(m.URL); err == nil {
				if !slices.Contains(report.Hosts, u) {
					report.Hosts = append(report.Hosts, u)
				}
			}
		}
		p.Scan = report
	case src.Kind == kindBuiltin:
		p.Slug, p.Name, p.Description = src.ID, firstOf(b.title, src.ID), b.description
	case len(found) == 1:
		p.Slug, p.Name, p.Description = found[0].Name, found[0].Name, found[0].Description
	default:
		base := src.ID
		if src.Kind == kindGit {
			base = path.Base(src.Repo)
			if src.Subpath != "" {
				base = path.Base(src.Subpath)
			}
		}
		p.Slug, p.Name = skills.NormalizeName(base), base
	}
	if p.Slug == "" {
		p.Slug = "skill-package"
	}
	return &staged{src: src, pkg: p, files: rest, manifest: manifest, found: found}, nil
}

// Install installs a staged package. A package whose scan found a high-risk
// finding installs only with accept set: the person confirmed the report.
func (s *Service) Install(ctx context.Context, userID int64, token string, accept bool) (Package, []skills.SkipNote, error) {
	s.mu.Lock()
	st := s.staged[token]
	if st != nil && (st.userID != userID || s.now().After(st.expires)) {
		st = nil
	}
	if st != nil && (accept || st.pkg.Scan.Risk != installscan.High) {
		delete(s.staged, token)
	}
	s.mu.Unlock()
	if st == nil {
		return Package{}, nil, &Error{Status: http.StatusGone, Code: "expired", Message: "This review expired. Check the package again."}
	}
	if !accept && st.pkg.Scan.Risk == installscan.High {
		return Package{}, nil, &Error{Status: http.StatusConflict, Code: "confirmation_required", Message: "The scan found high-risk code; confirm to install anyway."}
	}
	p, found, err := s.store.bySlug(ctx, userID, st.pkg.Slug)
	if err != nil {
		return Package{}, nil, err
	}
	if !found {
		p = Package{UserID: userID, AgentID: st.agentID, Enabled: true, Slug: st.pkg.Slug}
	}
	skipped, err := s.commit(ctx, &p, st)
	return p, skipped, err
}

// commit installs a staged package over p and saves it.
func (s *Service) commit(ctx context.Context, p *Package, st *staged) ([]skills.SkipNote, error) {
	skipped := []skills.SkipNote{}
	// A skill adopted from before the hub (a skills.sh install) is not tagged
	// with its package, so reinstalling would skip it as someone else's: it
	// goes first.
	for _, name := range p.Skills {
		if sk, ok := s.runner.GetSkill(name, p.UserID); ok && sk.Metadata.Value("library") != p.Slug {
			if _, err := s.runner.Delete(ctx, p.UserID, name); err != nil {
				return nil, err
			}
		}
	}
	installed := []string{}
	if len(st.found) > 0 {
		res, err := s.runner.InstallBundle(ctx, p.UserID, st.files, p.Slug)
		if err != nil {
			return nil, err
		}
		installed, skipped = res.Installed, res.Skipped
	} else {
		s.deleteSkills(ctx, p)
	}
	servers, err := s.syncServers(ctx, p, st.manifest)
	if err != nil {
		return nil, err
	}
	routines, notes, err := s.syncRoutines(ctx, p, st.manifest)
	if err != nil {
		return nil, err
	}
	skipped = append(skipped, notes...)
	values := p.Values
	if values == nil && st.pkg.Settings != nil && st.pkg.Settings.Defaults != nil {
		values = st.pkg.Settings.Defaults
	}
	enabled, auto, agent := p.Enabled, p.AutoUpdate, p.AgentID
	*p = Package{
		ID: p.ID, UserID: p.UserID, AgentID: agent, Slug: p.Slug, Kind: st.pkg.Kind, Name: st.pkg.Name,
		Description: st.pkg.Description, Source: st.pkg.Source, RegistryID: st.pkg.RegistryID, Tier: st.pkg.Tier,
		Revision: st.pkg.Revision, LatestRevision: st.pkg.Revision, Skills: installed, MCP: servers, Routines: routines,
		Settings: st.pkg.Settings, Values: values, Scan: st.pkg.Scan, Enabled: true, AutoUpdate: auto,
		CheckedAt: s.stamp(),
	}
	if !enabled {
		if err := s.applyEnabled(ctx, p, false); err != nil {
			return nil, err
		}
	}
	return skipped, s.store.save(ctx, p)
}

// syncServers keeps the plugin's servers that are still in its manifest (and
// their sign-ins), adds new ones and removes the rest.
func (s *Service) syncServers(ctx context.Context, p *Package, m *Manifest) ([]int64, error) {
	current, err := s.mcp.ServerURLs(ctx, p.UserID, p.MCP)
	if err != nil {
		return nil, err
	}
	byURL := map[string]int64{}
	for id, u := range current {
		byURL[u] = id
	}
	kept := []int64{}
	if m != nil {
		for _, server := range m.MCP {
			if id, ok := byURL[server.URL]; ok {
				kept = append(kept, id)
				delete(byURL, server.URL)
				continue
			}
			id, err := s.mcp.AddServer(ctx, p.UserID, p.AgentID, server.Name, server.URL, server.serverConfig())
			if err != nil {
				return nil, err
			}
			kept = append(kept, id)
		}
	}
	for _, id := range byURL {
		if err := s.mcp.RemoveServer(ctx, id); err != nil {
			return nil, err
		}
	}
	return kept, nil
}

// UpdateResult is what updating one package answers.
type UpdateResult struct {
	// Status is current, updated or held.
	Status  string            `json:"status"`
	Package Package           `json:"package"`
	Skipped []skills.SkipNote `json:"skipped,omitempty"`
	Error   string            `json:"error,omitempty"`
}

// Update fetches the package's source again. A new revision whose scan is
// worse than the installed one is held unless accept is set.
func (s *Service) Update(ctx context.Context, userID int64, id string, accept bool) (UpdateResult, error) {
	p, err := s.store.get(ctx, userID, id)
	if err != nil {
		return UpdateResult{}, err
	}
	src, err := ParseSource(p.Source)
	if err != nil || !src.Updatable() || p.Source == "" {
		return UpdateResult{}, badRequest("this package was uploaded and has no source to update from")
	}
	entry, listed := s.catalog.Index(ctx).Package(p.RegistryID)
	st, err := s.prepare(ctx, src, entry, listed)
	if err != nil {
		return UpdateResult{}, err
	}
	if st.pkg.Revision == p.Revision && p.Held == nil && !accept {
		p.LatestRevision, p.CheckedAt = st.pkg.Revision, s.stamp()
		return UpdateResult{Status: "current", Package: p}, s.store.save(ctx, &p)
	}
	st.userID = userID
	if !accept && worse(st.pkg.Scan, p.Scan) {
		p.Held = &Held{Revision: st.pkg.Revision, Scan: st.pkg.Scan}
		p.LatestRevision, p.CheckedAt = st.pkg.Revision, s.stamp()
		return UpdateResult{Status: "held", Package: p}, s.store.save(ctx, &p)
	}
	skipped, err := s.commit(ctx, &p, st)
	return UpdateResult{Status: "updated", Package: p, Skipped: skipped}, err
}

// worse reports whether a new scan flags something the installed version's
// did not: a higher risk, or a medium or high rule it did not trip.
func worse(next, installed installscan.Report) bool {
	if installscan.Worse(next.Risk, installed.Risk) {
		return true
	}
	seen := map[string]bool{}
	for _, f := range installed.Findings {
		seen[f.Code] = true
	}
	for _, f := range next.Findings {
		if f.Severity != installscan.Low && !seen[f.Code] {
			return true
		}
	}
	return false
}

// Check looks up the latest revision of every updatable package not checked
// within the hour. It downloads nothing.
func (s *Service) Check(ctx context.Context, userID int64) ([]Package, error) {
	list, err := s.Installed(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		p := &list[i]
		src, err := ParseSource(p.Source)
		if p.Source == "" || err != nil || !s.due(p.CheckedAt) {
			continue
		}
		rev, err := s.fetcher.Resolve(ctx, src)
		if err != nil {
			s.log.Info("hub update check failed", "package", p.Slug, "error", err)
			continue
		}
		p.LatestRevision, p.CheckedAt = rev, s.stamp()
		if err := s.store.save(ctx, p); err != nil {
			return nil, err
		}
	}
	return list, nil
}

func (s *Service) due(checkedAt string) bool {
	t, err := time.Parse(time.RFC3339, checkedAt)
	return err != nil || s.now().Sub(t) >= checkInterval
}

func (s *Service) stamp() string { return s.now().UTC().Format(time.RFC3339) }

// UpdateAll updates every package with a known newer revision. Updates whose
// scan got worse are held, never applied.
func (s *Service) UpdateAll(ctx context.Context, userID int64) ([]UpdateResult, error) {
	list, err := s.Check(ctx, userID)
	if err != nil {
		return nil, err
	}
	results := []UpdateResult{}
	for _, p := range list {
		if !p.UpdateAvailable() || p.Held != nil {
			continue
		}
		res, err := s.Update(ctx, userID, p.ID, false)
		if err != nil {
			res = UpdateResult{Status: "failed", Package: p, Error: err.Error()}
		}
		results = append(results, res)
	}
	return results, nil
}

// RunAutoUpdates updates the packages that have auto-update on, every six
// hours until ctx ends.
func (s *Service) RunAutoUpdates(ctx context.Context) {
	ticker := time.NewTicker(autoUpdatePeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.autoUpdate(ctx)
		}
	}
}

func (s *Service) autoUpdate(ctx context.Context) {
	list, err := s.store.autoUpdating(ctx)
	if err != nil {
		s.log.Error("hub auto-update failed", "error", err)
		return
	}
	for _, p := range list {
		if p.Held != nil {
			continue
		}
		res, err := s.Update(ctx, p.UserID, p.ID, false)
		if err != nil {
			s.log.Warn("hub auto-update failed", "package", p.Slug, "error", err)
			continue
		}
		if res.Status != "current" {
			s.log.Info("hub auto-update", "package", p.Slug, "status", res.Status)
		}
	}
}

// Patch changes a package's switches; nil leaves one as it is.
type Patch struct {
	Enabled    *bool
	AutoUpdate *bool
}

// SetSwitches switches a package on or off and its auto-update.
func (s *Service) SetSwitches(ctx context.Context, userID int64, id string, patch Patch) (Package, error) {
	p, err := s.store.get(ctx, userID, id)
	if err != nil {
		return Package{}, err
	}
	if patch.Enabled != nil && *patch.Enabled != p.Enabled {
		if err := s.applyEnabled(ctx, &p, *patch.Enabled); err != nil {
			return Package{}, err
		}
	}
	if patch.AutoUpdate != nil {
		p.AutoUpdate = *patch.AutoUpdate && p.Source != ""
	}
	return p, s.store.save(ctx, &p)
}

func (s *Service) applyEnabled(ctx context.Context, p *Package, enabled bool) error {
	for _, name := range p.Skills {
		if _, err := s.runner.SetEnabled(ctx, p.UserID, name, enabled); err != nil {
			// A skill the person deleted on their own is no reason to fail.
			if _, exists := s.runner.GetSkill(name, p.UserID); exists {
				return err
			}
		}
	}
	for _, id := range p.MCP {
		if err := s.mcp.SetServerEnabled(ctx, id, enabled); err != nil {
			return err
		}
	}
	p.Enabled = enabled
	return nil
}

// Remove uninstalls a package: its skills, its servers and its record.
func (s *Service) Remove(ctx context.Context, userID int64, id string) error {
	p, err := s.store.get(ctx, userID, id)
	if err != nil {
		return err
	}
	s.deleteSkills(ctx, &p)
	for _, server := range p.MCP {
		if err := s.mcp.RemoveServer(ctx, server); err != nil {
			return err
		}
	}
	if len(p.Routines) > 0 {
		if err := s.routines.RemoveRoutines(ctx, userID, p.Routines); err != nil {
			return err
		}
	}
	return s.store.remove(ctx, userID, id)
}

// deleteSkills removes the package's skills; one the person already deleted
// is not an error.
func (s *Service) deleteSkills(ctx context.Context, p *Package) {
	for _, name := range p.Skills {
		if _, ok := s.runner.GetSkill(name, p.UserID); ok {
			if _, err := s.runner.Delete(ctx, p.UserID, name); err != nil {
				s.log.Warn("removing a package skill failed", "skill", name, "error", err)
			}
		}
	}
	p.Skills = []string{}
}

// SettingsView is a plugin's settings panel, as a createSurface message whose
// data model already holds the saved values, and those values.
type SettingsView struct {
	Surface map[string]any `json:"surface"`
	Values  map[string]any `json:"values"`
}

func settingsView(p Package) (SettingsView, error) {
	values := map[string]any{}
	if p.Settings.Defaults != nil {
		for k, v := range p.Settings.Defaults {
			values[k] = v
		}
	}
	for k, v := range p.Values {
		values[k] = v
	}
	surface, err := a2ui.ParseSurface(p.Settings.Surface)
	if err != nil {
		return SettingsView{}, err
	}
	surface.DataModel, surface.SendDataModel = values, true
	return SettingsView{Surface: surface.CreateMessage(), Values: values}, nil
}

// Settings answers a plugin's settings panel.
func (s *Service) Settings(ctx context.Context, userID int64, id string) (SettingsView, error) {
	p, err := s.store.get(ctx, userID, id)
	if err != nil {
		return SettingsView{}, err
	}
	if p.Settings == nil {
		return SettingsView{}, &Error{Status: http.StatusNotFound, Message: "this package has no settings"}
	}
	return settingsView(p)
}

// SaveSettings stores the values of a plugin's settings panel.
func (s *Service) SaveSettings(ctx context.Context, userID int64, id string, values map[string]any) (SettingsView, error) {
	p, err := s.store.get(ctx, userID, id)
	if err != nil {
		return SettingsView{}, err
	}
	if p.Settings == nil {
		return SettingsView{}, &Error{Status: http.StatusNotFound, Message: "this package has no settings"}
	}
	if raw, _ := json.Marshal(values); len(raw) > 64<<10 {
		return SettingsView{}, &Error{Status: http.StatusRequestEntityTooLarge, Message: "settings are limited to 64 KB"}
	}
	p.Values = values
	if err := s.store.save(ctx, &p); err != nil {
		return SettingsView{}, err
	}
	return settingsView(p)
}

// SkillNotes is what an agent reading a skill learns about the plugin that
// installed it: the settings the person saved. It is empty for anything else.
func (s *Service) SkillNotes(ctx context.Context, userID int64, library string) string {
	if library == "" {
		return ""
	}
	p, found, err := s.store.bySlug(ctx, userID, library)
	if err != nil || !found || p.Settings == nil || len(p.Values) == 0 {
		return ""
	}
	raw, err := json.MarshalIndent(p.Values, "", "  ")
	if err != nil {
		return ""
	}
	return fmt.Sprintf("\n\n## Plugin settings\nThe user configured the %s plugin with these values; use them where this skill needs them:\n```json\n%s\n```", p.Name, raw)
}

func (s *Service) sweepLocked() {
	now := s.now()
	for token, st := range s.staged {
		if now.After(st.expires) {
			delete(s.staged, token)
		}
	}
}

func randomToken() (string, error) {
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func firstOf(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
