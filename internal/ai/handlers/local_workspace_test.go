package handlers

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

type spyRuntime struct {
	Runtime
	acquired int
	executed int
}

func (s *spyRuntime) AcquireControl(int64, string, string, string) error {
	s.acquired++
	return nil
}

func (s *spyRuntime) ExecuteCommand(context.Context, int64, string, CommandOptions) (dyn.Map, error) {
	s.executed++
	return nil, errors.New("should not execute command")
}

func TestLocalWorkspaceFileToolsSkipCloudVMDownload(t *testing.T) {
	wsRoot := t.TempDir()
	wm, err := workspace.New(wsRoot, false)
	if err != nil {
		t.Fatal(err)
	}
	userRoot, err := wm.Root("1")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(userRoot, "hello.txt"), []byte("hello local workspace\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	vmCalls := 0
	cw := &ComputerWorkspace{
		Request: func(context.Context, int64, string, string, any, string) (dyn.Map, error) {
			vmCalls++
			return nil, errors.New("The cloud computer runtime could not be downloaded: HTTP 502")
		},
		Resolve:  func(_ int64, p, label string) (string, error) { return wm.ResolvePath("1", p, label) },
		Local:    wm,
		UseLocal: func(int64, string) bool { return true },
	}
	reg, err := tools.NewRegistry(noEnv{})
	if err != nil {
		t.Fatal(err)
	}
	rt := &spyRuntime{}
	b := New(Deps{Tools: reg, Workspace: cw, Runtime: rt})
	run := &Run{UserID: 1, DeviceTarget: "cloud"}

	// list_directory runs locally without calling VM or acquiring control.
	res, err := b.ExecuteFor(context.Background(), run, "list_directory", dyn.Map{"path": "."}, "s1")
	if err != nil {
		t.Fatalf("list_directory failed: %v", err)
	}
	m := asMap(res)
	if dyn.Truthy(m["error"]) || len(dyn.List(m["entries"])) == 0 {
		t.Fatalf("unexpected list_directory result: %#v", res)
	}

	// write_file (.py) skips VM and skips syntax-check ExecuteCommand.
	res, err = b.ExecuteFor(context.Background(), run, "write_file", dyn.Map{"path": "app.py", "content": "print('hi')\n"}, "s2")
	if err != nil {
		t.Fatalf("write_file failed: %v", err)
	}
	if dyn.Truthy(asMap(res)["error"]) {
		t.Fatalf("write_file error: %#v", res)
	}

	// search_files uses local workspace instead of workspaceShell.
	res, err = b.ExecuteFor(context.Background(), run, "search_files", dyn.Map{"query": "hello local"}, "s3")
	if err != nil {
		t.Fatalf("search_files failed: %v", err)
	}
	if dyn.Truthy(asMap(res)["error"]) || len(dyn.List(asMap(res)["matches"])) == 0 {
		t.Fatalf("unexpected search_files result: %#v", res)
	}

	if vmCalls != 0 || rt.acquired != 0 || rt.executed != 0 {
		t.Fatalf("expected zero VM calls/leases/commands, got vmCalls=%d acquired=%d executed=%d", vmCalls, rt.acquired, rt.executed)
	}

	// Fallback when UseLocal is false but Request returns HTTP 502 download error.
	cw.UseLocal = func(int64, string) bool { return false }
	res, err = b.ExecuteFor(context.Background(), run, "list_directory", dyn.Map{"path": "."}, "s4")
	if err != nil {
		t.Fatalf("fallback list_directory failed: %v", err)
	}
	if m := asMap(res); dyn.Truthy(m["error"]) || !strings.Contains(dyn.String(m["entries"]), "hello.txt") {
		// Entries is a list; just verify no error and non-empty.
		if dyn.Truthy(m["error"]) || len(dyn.List(m["entries"])) == 0 {
			t.Fatalf("unexpected fallback list_directory result: %#v", res)
		}
	}
}
