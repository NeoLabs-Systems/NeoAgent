package wiring

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/schema"
)

type anyEnv struct{}

func (anyEnv) HostTerminal() bool               { return false }
func (anyEnv) WebSharingEnabled(int64) bool     { return true }
func (anyEnv) RemoteAgentsConnected(int64) bool { return true }

// TestAgentLearnsEveryKindOfCanvas checks for each module that the tools name
// it and its formats, that its guide reaches the agent whole, and that the page
// finds its viewer.
func TestAgentLearnsEveryKindOfCanvas(t *testing.T) {
	db, err := dbx.Open(t.Context(), filepath.Join(t.TempDir(), "canvas.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(t.Context(), db.W); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'owner', 'x')`); err != nil {
		t.Fatal(err)
	}
	registry, err := tools.NewRegistry(anyEnv{})
	if err != nil {
		t.Fatal(err)
	}
	described := map[string]string{}
	for _, def := range registry.Definitions() {
		described[def.Name] = def.Description + dyn.Stringify(def.Parameters)
	}
	modules := canvasModules(canvasImages{}, nil)
	service := newCanvases(db, nil, modules)
	agent := &canvas.AgentTools{Service: service}
	shaper, policy := &ai.Shaper{Tools: registry}, ai.BuildLoopPolicy(dyn.Map{}, dyn.Map{})
	for _, module := range modules {
		info := module.Info()
		if !strings.Contains(described["canvas_open"], info.Kind+" for ") {
			t.Errorf("canvas_open does not say what %s is for", info.Kind)
		}
		for _, e := range info.Exports {
			if !strings.Contains(described["canvas_export"], e.Format) {
				t.Errorf("canvas_export does not name %s of %s", e.Format, info.Kind)
			}
		}
		answer, err := agent.Open(t.Context(), canvas.Caller{Owner: canvas.Owner{UserID: 1}}, canvas.OpenRequest{Kind: info.Kind})
		if err != nil {
			t.Fatal(err)
		}
		limits := policy.ResolveToolResultLimits(registry.Meta("canvas_open", nil))
		shown := shaper.CompactToolResult("canvas_open", nil, dyn.Map{"guide": answer.Guide, "note": answer.Note, "id": answer.ID},
			ai.ResultOptions{SoftLimit: limits.Soft, HardLimit: limits.Hard})
		seen, _ := dyn.Parse(shown)
		if got := dyn.Str(dyn.Get(seen, "guide")); got != info.Guide || len(info.Guide) < 500 {
			t.Errorf("the guide of %s arrives with %d of %d characters", info.Kind, len(got), len(info.Guide))
		}
		if _, err := fs.Stat(module.Viewer(), "viewer.js"); err != nil {
			t.Errorf("%s: %v", info.Kind, err)
		}
	}
}

func TestDesignsShowOnlyPicturesOfTheirOwner(t *testing.T) {
	f := newMediaFixture(t)
	images := canvasImages{f.files}
	kept, err := images.Keep(t.Context(), 1, f.workspaceFileUnderRoot)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f.workspaceFile); err != nil {
		t.Fatal(err)
	}
	if content, err := images.Read(t.Context(), 1, kept); err != nil || string(content) != "report" {
		t.Errorf("the copy holds %q: %v", content, err)
	}
	if again, err := images.Keep(t.Context(), 1, kept); err != nil || again != kept {
		t.Errorf("a copy was copied: %q, %v", again, err)
	}
	for name, reference := range f.refused() {
		if _, err := images.Read(t.Context(), 1, reference); err == nil {
			t.Errorf("%s was read", name)
		}
	}
}
