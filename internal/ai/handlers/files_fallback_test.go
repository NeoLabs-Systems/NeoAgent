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

type failingDeviceResolver struct{ err error }

func (f failingDeviceResolver) ResolveDeviceArg(context.Context, int64, string, string, string) (string, *DeviceInfo, error) {
	return "", nil, f.err
}

type fakeArtifactStore struct {
	byID   map[string]string
	byPath map[string]string
}

func (f fakeArtifactStore) CreateBuffer(context.Context, int64, NewArtifact) (StoredArtifact, error) {
	return StoredArtifact{}, errors.New("not implemented")
}
func (f fakeArtifactStore) ReadText(context.Context, int64, any, any, any, any) (any, error) {
	return nil, errors.New("not implemented")
}
func (f fakeArtifactStore) StoragePath(_ context.Context, _ int64, id string) (string, int64, bool, error) {
	p, ok := f.byID[id]
	return p, 0, ok, nil
}
func (f fakeArtifactStore) ByStoragePath(_ context.Context, _ int64, ref string) (string, bool, error) {
	p, ok := f.byPath[ref]
	return p, ok, nil
}

func newAttachmentFallbackEnv(t *testing.T, deviceErr, wsErr error) (*Backend, string, string) {
	t.Helper()
	wsRoot := t.TempDir()
	wm, err := workspace.New(wsRoot, false)
	if err != nil {
		t.Fatal(err)
	}
	userRoot, err := wm.Root("1")
	if err != nil {
		t.Fatal(err)
	}
	inboxRel := filepath.Join("inbox", "1734000000000_report.csv")
	inboxFull := filepath.Join(userRoot, inboxRel)
	if err := os.MkdirAll(filepath.Dir(inboxFull), 0o700); err != nil {
		t.Fatal(err)
	}
	csvBody := "name,amount\nalice,42\nbob,17\n"
	if err := os.WriteFile(inboxFull, []byte(csvBody), 0o600); err != nil {
		t.Fatal(err)
	}

	artifactDir := t.TempDir()
	artifactFile := filepath.Join(artifactDir, "inbound.csv")
	if err := os.WriteFile(artifactFile, []byte(csvBody), 0o600); err != nil {
		t.Fatal(err)
	}
	artifactID := "123e4567-e89b-42d3-a456-426614174000"

	cw := &ComputerWorkspace{
		Request: func(context.Context, int64, string, string, any, string) (dyn.Map, error) {
			return nil, wsErr
		},
		Resolve: func(userID int64, p, label string) (string, error) {
			return wm.ResolvePath("1", p, label)
		},
	}

	reg, err := tools.NewRegistry(noEnv{})
	if err != nil {
		t.Fatal(err)
	}
	deps := Deps{
		Tools:     reg,
		Workspace: cw,
		Artifacts: fakeArtifactStore{
			byID:   map[string]string{artifactID: artifactFile},
			byPath: map[string]string{artifactFile: artifactFile},
		},
	}
	if deviceErr != nil {
		deps.Devices = failingDeviceResolver{err: deviceErr}
	}
	return New(deps), inboxRel, artifactID
}

func TestReadFileFallsBackToServerStorageWhenDeviceOffline(t *testing.T) {
	offlineErr := errors.New("MacBook is offline.")
	b, inboxRel, artifactID := newAttachmentFallbackEnv(t, offlineErr, nil)
	run := &Run{UserID: 1, DeviceTarget: "local:mac-1"}

	// Staged inbox attachment succeeds even though the assigned device is offline.
	res, err := b.ExecuteFor(context.Background(), run, "read_file", dyn.Map{"path": inboxRel}, "s1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m, ok := res.(dyn.Map)
	if !ok || !strings.Contains(dyn.Str(m["content"]), "alice,42") || m["source"] != "server-storage" {
		t.Fatalf("unexpected result: %#v", res)
	}

	// Direct artifact URL also succeeds when the device is offline.
	res, err = b.ExecuteFor(context.Background(), run, "read_file", dyn.Map{"path": "/api/artifacts/" + artifactID + "/content"}, "s2")
	if err != nil {
		t.Fatalf("artifact URL read failed: %v", err)
	}
	m, ok = res.(dyn.Map)
	if !ok || !strings.Contains(dyn.Str(m["content"]), "bob,17") || m["source"] != "server-storage" {
		t.Fatalf("unexpected artifact result: %#v", res)
	}

	// Non-staged file that only exists on the offline device preserves the offline error.
	_, err = b.ExecuteFor(context.Background(), run, "read_file", dyn.Map{"path": "src/main.go"}, "s3")
	if err == nil || !strings.Contains(err.Error(), "MacBook is offline") {
		t.Fatalf("expected offline error for non-staged file, got: %v", err)
	}
}

func TestReadFileFallsBackWhenCloudVMUnavailable(t *testing.T) {
	vmErr := errors.New("QEMU has no usable hardware accelerator or TCG compatibility accelerator.")
	b, inboxRel, _ := newAttachmentFallbackEnv(t, nil, vmErr)
	run := &Run{UserID: 1, DeviceTarget: "cloud"}

	// Staged inbox attachment succeeds even when the cloud VM cannot start.
	res, err := b.ExecuteFor(context.Background(), run, "read_file", dyn.Map{"path": inboxRel}, "s1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m, ok := res.(dyn.Map)
	if !ok || !strings.Contains(dyn.Str(m["content"]), "alice,42") || m["source"] != "server-storage" {
		t.Fatalf("unexpected result: %#v", res)
	}

	// Non-staged file preserves the cloud VM startup error instead of claiming file missing.
	res, err = b.ExecuteFor(context.Background(), run, "read_file", dyn.Map{"path": "project/missing.csv"}, "s2")
	if err != nil {
		t.Fatalf("unexpected top-level error: %v", err)
	}
	m, ok = res.(dyn.Map)
	if !ok || !strings.Contains(dyn.Str(m["error"]), "QEMU has no usable hardware accelerator") {
		t.Fatalf("expected cloud VM error preserved, got: %#v", res)
	}
}

func TestReadFilesFallsBackWhenDeviceOffline(t *testing.T) {
	offlineErr := errors.New("MacBook is offline.")
	b, inboxRel, _ := newAttachmentFallbackEnv(t, offlineErr, nil)
	run := &Run{UserID: 1, DeviceTarget: "local:mac-1"}

	res, err := b.ExecuteFor(context.Background(), run, "read_files", dyn.Map{"paths": []any{inboxRel}}, "s1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m := asMap(res)
	if m["success"] != true {
		t.Fatalf("expected success, got %#v", res)
	}
	items := dyn.List(m["results"])
	if len(items) != 1 || !strings.Contains(dyn.Str(asMap(items[0])["content"]), "alice,42") {
		t.Fatalf("unexpected read_files results: %#v", res)
	}
}

func TestCommandFailureMarksPreExecutionError(t *testing.T) {
	out, err := commandFailure(context.Background(), "cloud", errors.New("QEMU has no usable hardware accelerator or TCG compatibility accelerator."))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	m := asMap(out)
	if m["commandStarted"] != false || m["target"] != "cloud" || m["exitCode"] != nil {
		t.Fatalf("unexpected pre-execution failure payload: %#v", m)
	}
	if !strings.Contains(dyn.Str(m["error"]), "QEMU has no usable hardware accelerator") {
		t.Fatalf("missing error message: %#v", m)
	}
}
