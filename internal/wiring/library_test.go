package wiring

import (
	"context"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/handlers"
	"github.com/NeoLabs-Systems/neoagent/internal/artifacts"
	"github.com/NeoLabs-Systems/neoagent/internal/library"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
)

// What a run writes on a computer is in the library once the run is over, and
// can be opened from there.
func TestLibraryKnowsWhatARunWrote(t *testing.T) {
	app := assemble(t)
	ctx := t.Context()
	if _, err := app.db.W.ExecContext(ctx, `INSERT INTO users (id, username, password) VALUES (1, 'u', 'x');
		INSERT INTO agents (id, user_id, slug, display_name) VALUES ('main', 1, 'main', 'Main');
		INSERT INTO agent_runs (id, user_id, agent_id, title) VALUES ('r', 1, 'main', 'Write a report')`); err != nil {
		t.Fatal(err)
	}
	run := traceRun(app.library)(ctx, &handlers.Run{UserID: 1, AgentID: "main", RunID: "r"}, runtime.ProviderCloud)
	if got := artifacts.OriginFrom(run); got != (artifacts.Origin{AgentID: "main", RunID: "r", Device: "cloud"}) {
		t.Fatalf("origin %+v", got)
	}
	files := computerWorkspace(app.computer.Manager, nil)
	if _, err := files.Do(ctx, 1, "PUT", "/workspace/files/content", map[string]any{"path": "out/report.md", "content": "# Report"}, "cloud"); err != nil {
		t.Fatal(err)
	}
	app.library.RunEnded("r")
	var item library.Item
	for deadline := time.Now().Add(10 * time.Second); item.ID == ""; time.Sleep(20 * time.Millisecond) {
		page, err := app.library.List(ctx, library.Query{UserID: 1, Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) > 0 {
			item = page.Items[0]
		} else if time.Now().After(deadline) {
			t.Fatalf("nothing in the library; computers %+v", page.Computers)
		}
	}
	if item.Device != "cloud" || item.Path != "out/report.md" || item.Size != 8 || item.RunID != "r" {
		t.Fatalf("%+v", item)
	}
	computers := libraryComputers{m: app.computer.Manager, devices: app.computer.Devices, files: files}
	if content, err := computers.Read(ctx, 1, item.Device, item.Path); err != nil || string(content) != "# Report" {
		t.Fatalf("%q, %v", content, err)
	}
	if folder, err := computers.Folder(ctx, 1, item.Device, "out"); err != nil || len(folder) != 1 || folder[0].Path != "out/report.md" || folder[0].Changed.IsZero() {
		t.Fatalf("folder %+v, %v", folder, err)
	}
	if folder, err := computers.Folder(ctx, 1, item.Device, "."); err != nil || len(folder) != 1 || !folder[0].Folder {
		t.Fatalf("workspace %+v, %v", folder, err)
	}
	// A run that was given no computer uses the usual one; one that is away stays
	// the one that was meant.
	for target, want := range map[string]string{"": "cloud", "cloud": "cloud", "local:mac": "local:mac"} {
		if got := computers.Meant(ctx, 1, target); got != want {
			t.Errorf("%q means %q", target, got)
		}
	}
	// A device that is not connected is asked for nothing.
	if _, err := computers.Read(context.Background(), 1, "local:mac", "x"); err != library.ErrNotOn {
		t.Fatalf("read from a computer that is away: %v", err)
	}
}
