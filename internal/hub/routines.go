package hub

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/NeoLabs-Systems/neoagent/internal/jsrules"
	"github.com/NeoLabs-Systems/neoagent/internal/skills"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks"
)

// maxRoutines bounds the routines one plugin installs.
const maxRoutines = 50

// Routines installs the routines plugins bring (tasks.Runtime).
type Routines interface {
	PlanRoutines(ctx context.Context, userID int64, agentID string, routines []json.RawMessage) ([]tasks.RoutinePlan, error)
	SyncRoutines(ctx context.Context, userID int64, agentID string, owned []int64, routines []json.RawMessage) ([]int64, []tasks.RoutinePlan, error)
	RemoveRoutines(ctx context.Context, userID int64, ids []int64) error
	ExistingRoutines(ctx context.Context, userID int64, ids []int64) ([]int64, error)
	ExportRoutines(ctx context.Context, userID int64, agentID string) ([]json.RawMessage, error)
}

func manifestRoutines(m *Manifest) []json.RawMessage {
	if m == nil {
		return nil
	}
	return m.Routines
}

// planRoutines is what installing a staged package's routines would do.
func (s *Service) planRoutines(ctx context.Context, st *staged) ([]tasks.RoutinePlan, error) {
	list := manifestRoutines(st.manifest)
	if len(list) == 0 {
		return []tasks.RoutinePlan{}, nil
	}
	return s.routines.PlanRoutines(ctx, st.userID, st.agentID, list)
}

// syncRoutines installs a plugin's routines over the ones p installed before
// and notes those it could not install.
func (s *Service) syncRoutines(ctx context.Context, p *Package, m *Manifest) ([]int64, []skills.SkipNote, error) {
	list := manifestRoutines(m)
	if len(list) == 0 && len(p.Routines) == 0 {
		return []int64{}, nil, nil
	}
	kept, plans, err := s.routines.SyncRoutines(ctx, p.UserID, p.AgentID, p.Routines, list)
	if err != nil {
		return nil, nil, err
	}
	var notes []skills.SkipNote
	for _, plan := range plans {
		switch plan.Status {
		case tasks.PlanInstalled, tasks.PlanKept:
		case tasks.PlanNeedsAccount:
			notes = append(notes, skills.SkipNote{Name: plan.Name, Reason: "Connect " + plan.ProviderKey + " first, then install the package again"})
		case tasks.PlanExists:
			notes = append(notes, skills.SkipNote{Name: plan.Name, Reason: "You already have a routine with this name"})
		default:
			notes = append(notes, skills.SkipNote{Name: plan.Name, Reason: plan.Reason})
		}
	}
	return kept, notes, nil
}

// exportName is the plugin an exported setup becomes; importing an export
// again replaces the setup imported before.
const exportName = "neoagent-setup"

// Export writes the agent's routines and the person's own skills (not the
// ones a package or skills.sh brought) as a plugin archive that the hub
// installs anywhere.
func (s *Service) Export(ctx context.Context, userID int64, agentID string) ([]byte, error) {
	routines, err := s.routines.ExportRoutines(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err == nil {
			_, err = w.Write(data)
		}
		return err
	}
	skillCount := 0
	for _, sk := range s.runner.GetAll(userID) {
		if sk.OwnerType != "user" || jsrules.String(jsrules.OrDefault(sk.Metadata.Value("library"), "")) != "" ||
			jsrules.String(jsrules.OrDefault(sk.Metadata.Value("skills_sh_id"), "")) != "" {
			continue
		}
		for _, f := range skills.BundleFiles(sk) {
			if err := write("skills/"+f.Path, f.Data); err != nil {
				return nil, err
			}
		}
		skillCount++
	}
	if skillCount == 0 && len(routines) == 0 {
		return nil, &Error{Status: http.StatusNotFound, Code: "nothing_to_export", Message: "There are no routines or skills of your own to export."}
	}
	manifest, err := json.MarshalIndent(Manifest{Name: exportName, Title: "NeoAgent setup", MCP: []ManifestMCP{}, Routines: routines}, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := write(ManifestFile, manifest); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
