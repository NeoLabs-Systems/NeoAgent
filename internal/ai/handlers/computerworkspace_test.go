package handlers

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guest"
)

// computerOnDisk is a ComputerWorkspace talking to a real guest agent.
func computerOnDisk(t *testing.T) (*ComputerWorkspace, string) {
	t.Helper()
	home := t.TempDir()
	root := filepath.Join(home, "workspace")
	server, err := guest.New(guest.Config{Token: "t", HomeDir: home, RuntimeHome: filepath.Join(home, ".neoagent"), WorkspaceRoot: root, MinFreeDiskBytes: 1})
	if err != nil {
		t.Fatal(err)
	}
	web := httptest.NewServer(server.Handler())
	t.Cleanup(web.Close)
	client := runtime.NewGuestClient(web.URL, "t", nil)
	return &ComputerWorkspace{Request: func(ctx context.Context, _ int64, method, path string, body any, _ string) (dyn.Map, error) {
		answer, err := client.Request(ctx, method, path, body, runtime.RequestOptions{})
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(answer)
		if err != nil {
			return nil, err
		}
		out := dyn.Map{}
		return out, json.Unmarshal(raw, &out)
	}}, root
}

func TestComputerFileChangesKeepTheWholeFile(t *testing.T) {
	ws, root := computerOnDisk(t)
	ctx := context.Background()
	call := func(args dyn.Map) FileRequest { return FileRequest{UserID: 1, Args: args} }
	onDisk := func(name string) string {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	// Appending to a missing file creates it.
	if r, err := ws.WriteFile(ctx, call(dyn.Map{"path": "log.txt", "content": "first\n", "mode": "append"})); err != nil || r["success"] != true {
		t.Fatal(r, err)
	}
	long := "head\n" + strings.Repeat("0123456789\n", 5000) + "tail\n"
	if _, err := ws.WriteFile(ctx, call(dyn.Map{"path": "long.txt", "content": long})); err != nil {
		t.Fatal(err)
	}
	if r, err := ws.EditFile(ctx, call(dyn.Map{"path": "long.txt", "edits": []any{dyn.Map{"oldText": "head", "newText": "HEAD"}}})); err != nil || r["success"] != true {
		t.Fatal(r, err)
	}
	r, err := ws.ReplaceFileRange(ctx, call(dyn.Map{"path": "long.txt", "start_line": 2.0, "end_line": 2.0, "content": "two"}))
	if err != nil || r["success"] != true || r["totalLines"] != 5002 || r["replacedLines"] != 1 {
		t.Fatal(r, err)
	}
	if got, want := onDisk("long.txt"), strings.Replace(strings.Replace(long, "head", "HEAD", 1), "0123456789", "two", 1); got != want {
		t.Fatalf("file has %d bytes, want %d", len(got), len(want))
	}

	// Refusals leave the file alone.
	binary := []byte{'a', 0xff, '\n'}
	if err := os.WriteFile(filepath.Join(root, "blob"), binary, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]func() (dyn.Map, error){
		"binary edit": func() (dyn.Map, error) {
			return ws.EditFile(ctx, call(dyn.Map{"path": "blob", "edits": []any{dyn.Map{"oldText": "a", "newText": "b"}}}))
		},
		"binary append": func() (dyn.Map, error) {
			return ws.WriteFile(ctx, call(dyn.Map{"path": "blob", "content": "x", "mode": "append"}))
		},
		"write over content without a mode": func() (dyn.Map, error) {
			return ws.WriteFile(ctx, call(dyn.Map{"path": "log.txt", "content": "second\n"}))
		},
		"range without content": func() (dyn.Map, error) {
			return ws.ReplaceFileRange(ctx, call(dyn.Map{"path": "log.txt", "start_line": 1.0}))
		},
		"range past the end": func() (dyn.Map, error) {
			return ws.ReplaceFileRange(ctx, call(dyn.Map{"path": "log.txt", "start_line": 1.0, "end_line": 4.0, "content": "x"}))
		},
	} {
		if r, err := got(); err != nil || r["success"] != false || r["error"] == nil {
			t.Errorf("%s: %v %v", name, r, err)
		}
	}
	if onDisk("blob") != string(binary) || onDisk("log.txt") != "first\n" {
		t.Fatalf("a refused change was written: %q %q", onDisk("blob"), onDisk("log.txt"))
	}
	for _, name := range []string{"log.txt", "blob"} {
		if r, err := ws.WriteFile(ctx, call(dyn.Map{"path": name, "content": "new\n", "mode": "write"})); err != nil || r["success"] != true || r["byteSize"] != 4 || onDisk(name) != "new\n" {
			t.Fatalf("replacing %s: %v %v", name, r, err)
		}
	}
}
