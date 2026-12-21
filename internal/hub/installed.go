package hub

import (
	"context"
	"net/url"
	"sort"

	"github.com/NeoLabs-Systems/neoagent/internal/installscan"
	"github.com/NeoLabs-Systems/neoagent/internal/jsrules"
	"github.com/NeoLabs-Systems/neoagent/registry"
)

// Installed lists the person's packages. Skills installed before the hub
// existed (uploaded or built-in libraries, skills.sh skills) are adopted as
// packages here, so the app shows one kind of entry for all of them, and
// skills deleted one by one are dropped from their package.
func (s *Service) Installed(ctx context.Context, userID int64) ([]Package, error) {
	list, err := s.store.forUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	existing := map[string]bool{}
	for _, sk := range s.runner.GetAll(userID) {
		if sk.OwnerType == "user" {
			existing[sk.Name] = true
		}
	}
	owned := map[string]bool{}
	out := []Package{}
	for _, p := range list {
		kept := []string{}
		for _, name := range p.Skills {
			if existing[name] {
				kept = append(kept, name)
				owned[name] = true
			}
		}
		routines := p.Routines
		if len(routines) > 0 {
			if routines, err = s.routines.ExistingRoutines(ctx, userID, p.Routines); err != nil {
				return nil, err
			}
		}
		if len(kept) == 0 && len(p.MCP) == 0 && len(routines) == 0 {
			if err := s.store.remove(ctx, userID, p.ID); err != nil {
				return nil, err
			}
			continue
		}
		if len(kept) != len(p.Skills) || len(routines) != len(p.Routines) {
			p.Skills, p.Routines = kept, routines
			if err := s.store.save(ctx, &p); err != nil {
				return nil, err
			}
		}
		out = append(out, p)
	}
	adopted, err := s.adopt(ctx, userID, owned)
	if err != nil {
		return nil, err
	}
	out = append(out, adopted...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// adopt records skills that no package owns yet but that came from somewhere
// a package can: a library, or skills.sh.
func (s *Service) adopt(ctx context.Context, userID int64, owned map[string]bool) ([]Package, error) {
	libraries := map[string][]string{}
	var order []string
	var singles []Package
	for _, sk := range s.runner.GetAll(userID) {
		if sk.OwnerType != "user" || owned[sk.Name] {
			continue
		}
		if lib := jsrules.String(jsrules.OrDefault(sk.Metadata.Value("library"), "")); lib != "" {
			if _, seen := libraries[lib]; !seen {
				order = append(order, lib)
			}
			libraries[lib] = append(libraries[lib], sk.Name)
			continue
		}
		if id := jsrules.String(jsrules.OrDefault(sk.Metadata.Value("skills_sh_id"), "")); id != "" {
			src, err := ParseSource("skills.sh:" + id)
			if err != nil {
				continue
			}
			singles = append(singles, Package{UserID: userID, Slug: sk.Name, Kind: "skills", Name: sk.Name, Description: sk.Description,
				Source: src.String(), Tier: "community", Skills: []string{sk.Name}, Enabled: sk.Enabled()})
		}
	}
	var out []Package
	for _, lib := range order {
		p := Package{UserID: userID, Slug: lib, Kind: "skills", Name: lib, Tier: "community", Skills: libraries[lib], Enabled: true}
		if files, builtin, err := s.runner.BuiltinFiles(lib); err == nil && len(files) > 0 {
			p.Source, p.Tier, p.Name, p.Description, p.Revision = "builtin:"+lib, "official", builtin.Title, builtin.Description, builtin.Revision
		}
		out = append(out, p)
	}
	out = append(out, singles...)
	for i := range out {
		out[i].MCP = []int64{}
		out[i].Scan = installscan.Report{Risk: installscan.None, Findings: []installscan.Finding{}, Hosts: []string{}}
		if err := s.store.save(ctx, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// CatalogEntry is a registry package with the person's install marked.
type CatalogEntry struct {
	registry.Package
	InstalledID string `json:"installedId,omitempty"`
}

// Catalog lists the registry's packages, each marked with the person's
// install of it, matched by registry id or by source.
func (s *Service) Catalog(ctx context.Context, userID int64) ([]CatalogEntry, error) {
	installed, err := s.store.forUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	byRegistry, bySource := map[string]string{}, map[string]string{}
	for _, p := range installed {
		byRegistry[p.RegistryID] = p.ID
		bySource[p.Source] = p.ID
	}
	packages := s.catalog.Index(ctx).Packages
	out := make([]CatalogEntry, len(packages))
	for i, p := range packages {
		out[i].Package = p
		out[i].InstalledID = byRegistry[p.ID]
		if out[i].InstalledID == "" {
			if src, err := ParseSource(p.Source); err == nil {
				out[i].InstalledID = bySource[src.String()]
			}
		}
	}
	return out, nil
}

func urlHost(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	return u.Hostname(), nil
}
