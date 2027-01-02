package wiring

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
)

type anyEnv struct{}

func (anyEnv) HostTerminal() bool               { return false }
func (anyEnv) WebSharingEnabled(int64) bool     { return true }
func (anyEnv) RemoteAgentsConnected(int64) bool { return true }

// TestAgentLearnsEveryKindOfCanvas checks for each module that the tools name
// it and its formats, and that its guide reaches the agent whole.
func TestAgentLearnsEveryKindOfCanvas(t *testing.T) {
	db := schematest.Open(t, filepath.Join(t.TempDir(), "canvas.db"))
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
	modules := canvasModules(canvasFiles{}, nil)
	service := newCanvases(db, canvasFiles{}, nil, &engineLink{}, modules)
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
	}
}

var loads = regexp.MustCompile(`(?:from|import) "([^"]+)"|new URL\("([^"]+)"`)

// TestEveryFileOfTheCanvasPageIsServed follows the scripts of the page and of all
// viewers. They import each other's files, which nothing notices before a browser does.
func TestEveryFileOfTheCanvasPageIsServed(t *testing.T) {
	todo := []string{"/canvas-app/page/app.js", "/canvas-app/page/style.css"}
	modules := canvasModules(canvasFiles{}, nil)
	for _, module := range modules {
		todo = append(todo, "/canvas-app/"+module.Info().Kind+"/viewer.js")
	}
	mux := http.NewServeMux()
	(&canvas.API{Service: newCanvases(nil, canvasFiles{}, nil, nil, modules)}).Routes(mux)
	for seen := map[string]bool{}; len(todo) > 0; {
		file := todo[0]
		if todo = todo[1:]; seen[file] {
			continue
		}
		seen[file] = true
		answer := httptest.NewRecorder()
		mux.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, file, nil))
		if answer.Code != http.StatusOK {
			t.Errorf("%s: %d", file, answer.Code)
			continue
		}
		for _, found := range loads.FindAllStringSubmatch(answer.Body.String(), -1) {
			todo = append(todo, path.Join(path.Dir(file), found[1]+found[2]))
		}
	}
}

func TestDesignsShowOnlyPicturesOfTheirOwner(t *testing.T) {
	f := newMediaFixture(t)
	images := canvasFiles{f.files}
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
	file, err := images.Open(t.Context(), 1, kept)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if content, err := io.ReadAll(file); err != nil || string(content) != "report" {
		t.Errorf("opened, the copy holds %q: %v", content, err)
	}
	if again, err := images.Keep(t.Context(), 1, kept); err != nil || again != kept {
		t.Errorf("a copy was copied: %q, %v", again, err)
	}
	for name, reference := range f.refused() {
		if _, err := images.Read(t.Context(), 1, reference); err == nil {
			t.Errorf("%s was read", name)
		}
		if _, err := images.Open(t.Context(), 1, reference); err == nil {
			t.Errorf("%s was opened", name)
		}
	}
}
