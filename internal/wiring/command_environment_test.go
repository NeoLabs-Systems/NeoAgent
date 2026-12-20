package wiring

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/handlers"
	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
)

// A command's variables (the credentials it was given) reach a paired device.
func TestCommandVariablesReachAPairedDevice(t *testing.T) {
	_, reg, mgr := setupMultiDeviceTest(t)
	got := make(chan map[string]any, 1)
	tr := &fakeDeviceTransport{open: true, handler: func(cmd string, p map[string]any) (any, error) {
		if cmd == desktop.CmdExecute {
			got <- p
		}
		return map[string]any{"stdout": "", "exitCode": 0}, nil
	}}
	conn, _, err := reg.Register(context.Background(), 1, "", tr, desktop.Hello{
		DeviceID: "laptop", ActivationID: "a", Label: "Laptop", Hostname: "laptop", Platform: "macos", CompanionEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	tr.mu.Lock()
	tr.conn = conn
	tr.mu.Unlock()
	if _, err := (toolRuntime{m: mgr}).ExecuteCommand(context.Background(), 1, "deploy", handlers.CommandOptions{
		DeviceTarget: "local:laptop", Env: map[string]string{"API_TOKEN": "s3cret"},
	}); err != nil {
		t.Fatal(err)
	}
	env, _ := (<-got)["env"].(map[string]any)
	if env["API_TOKEN"] != "s3cret" {
		t.Fatalf("device got env %v", env)
	}
}

// Only the cloud computer can reach this server as its guest host; anywhere
// else git must keep its own GitHub remotes.
func TestGuestHostAddressIsOnlyForTheCloudComputer(t *testing.T) {
	db, reg, _ := setupMultiDeviceTest(t)
	dir := t.TempDir()
	vm := runtime.NewDockerManager(runtime.DockerOptions{Dirs: runtime.Dirs{DataDir: dir, RuntimeHome: dir}})
	backend := runtime.NewVMBackend(runtime.BackendOptions{Manager: vm, IdleTimeout: -1})
	mgr := runtime.NewManager(runtime.ManagerOptions{Backend: backend, Local: &runtime.LocalBackend{Registry: reg}, DB: db})
	t.Cleanup(mgr.Shutdown)
	connectTestDevice(t, reg, 1, "laptop", "Laptop", "macos", false)
	rt := toolRuntime{m: mgr}
	if got := rt.GuestHostAddress(1, "cloud"); got != "host.docker.internal" {
		t.Fatalf("cloud %q", got)
	}
	if got := rt.GuestHostAddress(1, "local:laptop"); got != "" {
		t.Fatalf("paired device %q", got)
	}
	if _, err := mgr.SetComputerProvider(context.Background(), "1", "local:laptop"); err != nil {
		t.Fatal(err)
	}
	if got := rt.GuestHostAddress(1, ""); got != "" {
		t.Fatalf("paired device as default %q", got)
	}
}
