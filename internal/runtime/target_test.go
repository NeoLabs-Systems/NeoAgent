package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"

	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

func TestParseTargetTableAndRoundTrip(t *testing.T) {
	cases := []struct {
		in      string
		want    Target
		wantStr string
		wantErr bool
	}{
		{in: "", want: Target{}, wantStr: ""},
		{in: "   ", want: Target{}, wantStr: ""},
		{in: "cloud", want: Target{Provider: ProviderCloud}, wantStr: "cloud"},
		{in: "CLOUD", want: Target{Provider: ProviderCloud}, wantStr: "cloud"},
		{in: " local ", want: Target{Provider: ProviderLocal}, wantStr: "local"},
		{in: "LOCAL", want: Target{Provider: ProviderLocal}, wantStr: "local"},
		{in: "local:mac-1", want: Target{Provider: ProviderLocal, DeviceID: "mac-1"}, wantStr: "local:mac-1"},
		{in: "LOCAL:MacBook-Pro_1", want: Target{Provider: ProviderLocal, DeviceID: "MacBook-Pro_1"}, wantStr: "local:MacBook-Pro_1"},
		{in: "local:cli-host.local", want: Target{Provider: ProviderLocal, DeviceID: "cli-host.local"}, wantStr: "local:cli-host.local"},
		{in: "local:", wantErr: true},
		{in: "local:   ", wantErr: true},
		{in: "local:bad id", wantErr: true},
		{in: "cloud:vm-1", wantErr: true},
		{in: "remote", wantErr: true},
	}
	for _, tc := range cases {
		got, err := ParseTarget(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseTarget(%q) = %+v, want error", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseTarget(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseTarget(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
		if got.String() != tc.wantStr {
			t.Errorf("Target.String() = %q, want %q", got.String(), tc.wantStr)
		}
		rt, err := ParseTarget(got.String())
		if err != nil || rt != got {
			t.Errorf("round-trip ParseTarget(%q) = %+v, %v; want %+v", got.String(), rt, err, got)
		}
	}
}

// fakeCompanionTransport is an in-memory desktop.Transport for concurrency tests.
type fakeCompanionTransport struct {
	mu      sync.Mutex
	open    bool
	conn    *desktop.Connection
	handler func(cmd string, payload map[string]any) (any, error)
}

func (f *fakeCompanionTransport) Open() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.open
}

func (f *fakeCompanionTransport) Close(string) {
	f.mu.Lock()
	f.open = false
	f.mu.Unlock()
}

func (f *fakeCompanionTransport) Ping() error { return nil }

func (f *fakeCompanionTransport) Send(data []byte) error {
	var m struct {
		Type    string         `json:"type"`
		ID      string         `json:"id"`
		Command string         `json:"command"`
		Payload map[string]any `json:"payload"`
	}
	if json.Unmarshal(data, &m) != nil || m.Type != "command" {
		return nil
	}
	go func() {
		payload, err := f.handler(m.Command, m.Payload)
		var reply map[string]any
		if err != nil {
			reply = map[string]any{"type": "result", "id": m.ID, "ok": false, "error": err.Error()}
		} else {
			if payload == nil {
				payload = map[string]any{}
			}
			reply = map[string]any{"type": "result", "id": m.ID, "ok": true, "payload": payload}
		}
		f.mu.Lock()
		c, open := f.conn, f.open
		f.mu.Unlock()
		if open && c != nil {
			raw, _ := json.Marshal(reply)
			c.HandleMessage(raw)
		}
	}()
	return nil
}

func newTestDesktopDB(t *testing.T) *dbx.DB {
	t.Helper()
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "neoagent.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'u', 'x')`); err != nil {
		t.Fatal(err)
	}
	return db
}

func registerFakeCompanion(t *testing.T, r *desktop.Registry, userID int64, deviceID, label string, handler func(string, map[string]any) (any, error)) (*fakeCompanionTransport, *desktop.Connection) {
	t.Helper()
	tr := &fakeCompanionTransport{open: true, handler: handler}
	conn, _, err := r.Register(context.Background(), userID, "", tr, desktop.Hello{
		DeviceID:         deviceID,
		ActivationID:     "act-" + deviceID,
		Label:            label,
		Hostname:         deviceID,
		Platform:         "darwin",
		CompanionEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	tr.mu.Lock()
	tr.conn = conn
	tr.mu.Unlock()
	return tr, conn
}

func TestMultiDeviceConcurrentDispatchAndIndependentLeases(t *testing.T) {
	ctx := context.Background()
	db := newTestDesktopDB(t)
	reg := desktop.NewRegistry(desktop.Options{DB: db, Heartbeat: time.Hour})
	t.Cleanup(reg.CloseAll)

	m := NewManager(ManagerOptions{
		Local: &LocalBackend{Registry: reg},
		DB:    db,
	})
	defer m.Shutdown()

	registerFakeCompanion(t, reg, 1, "laptop", "MacBook Pro", func(cmd string, p map[string]any) (any, error) {
		time.Sleep(25 * time.Millisecond)
		return map[string]any{"stdout": "from-laptop:" + p["command"].(string), "exitCode": 0}, nil
	})
	registerFakeCompanion(t, reg, 1, "desktop", "Linux Tower", func(cmd string, p map[string]any) (any, error) {
		time.Sleep(25 * time.Millisecond)
		return map[string]any{"stdout": "from-desktop:" + p["command"].(string), "exitCode": 0}, nil
	})

	// Agent holds lease on laptop; user can independently hold lease on desktop.
	if _, err := m.AcquireControl("1", "agent", "run-1", "local:laptop"); err != nil {
		t.Fatalf("acquire laptop: %v", err)
	}
	if _, err := m.AcquireControl("1", "user", "session:u1", "local:desktop"); err != nil {
		t.Fatalf("acquire desktop should not conflict with laptop: %v", err)
	}
	if l := m.ControlLease("1", "local:laptop"); l == nil || l.OwnerType != "agent" {
		t.Fatalf("laptop lease: %+v", l)
	}
	if l := m.ControlLease("1", "local:desktop"); l == nil || l.OwnerType != "user" {
		t.Fatalf("desktop lease: %+v", l)
	}

	// Dispatch concurrently to both devices.
	var wg sync.WaitGroup
	var outA, outB string
	var errA, errB error
	wg.Add(2)
	go func() {
		defer wg.Done()
		res, err := m.ExecuteCommand(ctx, "1", "uname", "local:laptop", ExecOptions{})
		errA = err
		if res != nil {
			outA = res.String("stdout")
		}
	}()
	go func() {
		defer wg.Done()
		res, err := m.ExecuteCommand(ctx, "1", "hostname", "local:desktop", ExecOptions{})
		errB = err
		if res != nil {
			outB = res.String("stdout")
		}
	}()
	wg.Wait()
	if errA != nil || outA != "from-laptop:uname" {
		t.Fatalf("laptop dispatch: out=%q err=%v", outA, errA)
	}
	if errB != nil || outB != "from-desktop:hostname" {
		t.Fatalf("desktop dispatch: out=%q err=%v", outB, errB)
	}

	// ReleaseControl(key, "", "") releases ALL leases for the user.
	if !m.ReleaseControl("1", "", "") {
		t.Fatal("expected ReleaseControl to release leases")
	}
	if len(m.ActiveLeases("1")) != 0 {
		t.Fatalf("expected all leases cleared, got %+v", m.ActiveLeases("1"))
	}
}

func TestReconnectAndRevokeMidCommand(t *testing.T) {
	ctx := context.Background()
	db := newTestDesktopDB(t)
	reg := desktop.NewRegistry(desktop.Options{DB: db, Heartbeat: time.Hour})
	t.Cleanup(reg.CloseAll)

	m := NewManager(ManagerOptions{Local: &LocalBackend{Registry: reg}, DB: db})
	defer m.Shutdown()

	// 1. Reconnect mid-command: old connection fails its in-flight command, new connection succeeds.
	started := make(chan struct{})
	block := make(chan struct{})
	registerFakeCompanion(t, reg, 1, "mac", "MacBook", func(cmd string, p map[string]any) (any, error) {
		close(started)
		<-block
		return map[string]any{"stdout": "stale"}, nil
	})
	errCh := make(chan error, 1)
	go func() {
		_, err := m.ExecuteCommand(ctx, "1", "slow", "local:mac", ExecOptions{})
		errCh <- err
	}()
	<-started
	// Reconnect replaces the old connection.
	registerFakeCompanion(t, reg, 1, "mac", "MacBook", func(cmd string, p map[string]any) (any, error) {
		return map[string]any{"stdout": "reconnected-ok", "exitCode": 0}, nil
	})
	close(block)
	if err := <-errCh; err == nil {
		t.Fatal("expected in-flight command on replaced connection to fail")
	}
	res, err := m.ExecuteCommand(ctx, "1", "fast", "local:mac", ExecOptions{})
	if err != nil || res.String("stdout") != "reconnected-ok" {
		t.Fatalf("post-reconnect command: res=%v err=%v", res, err)
	}

	// 2. Revoke mid-command: in-flight fails immediately and subsequent calls return DEVICE_REVOKED.
	started2 := make(chan struct{})
	block2 := make(chan struct{})
	registerFakeCompanion(t, reg, 1, "mac", "MacBook", func(cmd string, p map[string]any) (any, error) {
		close(started2)
		<-block2
		return map[string]any{"stdout": "never"}, nil
	})
	errCh2 := make(chan error, 1)
	go func() {
		_, err := m.ExecuteCommand(ctx, "1", "slow2", "local:mac", ExecOptions{})
		errCh2 <- err
	}()
	<-started2
	if err := reg.Revoke(ctx, 1, "mac"); err != nil {
		t.Fatal(err)
	}
	close(block2)
	if err := <-errCh2; err == nil {
		t.Fatal("expected in-flight command on revoked device to fail")
	}
	_, err = m.ExecuteCommand(ctx, "1", "after-revoke", "local:mac", ExecOptions{})
	var de *desktop.Error
	if !errors.As(err, &de) || de.Code != "DEVICE_REVOKED" {
		t.Fatalf("expected DEVICE_REVOKED, got %v", err)
	}
}

func TestHostCompanionDoesNotTouchSelectedDeviceWhileDesktopAppOnline(t *testing.T) {
	ctx := context.Background()
	db := newTestDesktopDB(t)
	reg := desktop.NewRegistry(desktop.Options{DB: db, Heartbeat: time.Hour})
	t.Cleanup(reg.CloseAll)

	// User has desktop app online and selected.
	registerFakeCompanion(t, reg, 1, "mac-app", "Neo's Mac", func(cmd string, p map[string]any) (any, error) {
		return map[string]any{"stdout": "from-desktop-app", "exitCode": 0}, nil
	})
	if err := reg.SetSelectedDeviceID(ctx, 1, "mac-app"); err != nil {
		t.Fatal(err)
	}

	ws, err := workspace.New(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	host := &LocalBackend{Registry: reg, Host: &desktop.HostCompanion{Registry: reg, Workspaces: ws}}
	m := NewManager(ManagerOptions{Host: host, Local: &LocalBackend{Registry: reg}, DB: db})
	defer m.Shutdown()

	// Running on cloud (host companion) executes on cli-<host> without changing selected_desktop_device_id.
	res, err := m.ExecuteCommand(ctx, "1", "echo from-host-cli", "cloud", ExecOptions{Cwd: WorkspaceDir})
	if err != nil || !strings.Contains(res.String("stdout"), "from-host-cli") {
		t.Fatalf("host exec: res=%v err=%v", res, err)
	}
	if got := reg.SelectedDeviceID(ctx, 1); got != "mac-app" {
		t.Fatalf("selected_desktop_device_id was modified: got %q, want %q", got, "mac-app")
	}

	// Desktop app still works independently.
	res2, err := m.ExecuteCommand(ctx, "1", "echo hi", "local:mac-app", ExecOptions{})
	if err != nil || res2.String("stdout") != "from-desktop-app" {
		t.Fatalf("desktop app exec: res=%v err=%v", res2, err)
	}
}

// Stopping the default computer leaves control of the others where it is.
func TestStopReleasesOnlyTheStoppedComputer(t *testing.T) {
	db := newTestDesktopDB(t)
	reg := desktop.NewRegistry(desktop.Options{DB: db, Heartbeat: time.Hour})
	t.Cleanup(reg.CloseAll)
	b := NewVMBackend(BackendOptions{Manager: newFakeVM(t), Artifacts: &memArtifacts{}, IdleTimeout: -1})
	t.Cleanup(b.Shutdown)
	m := NewManager(ManagerOptions{Backend: b, Local: &LocalBackend{Registry: reg}, DB: db})
	registerFakeCompanion(t, reg, 1, "laptop", "MacBook Pro", func(string, map[string]any) (any, error) { return nil, nil })
	for _, target := range []string{"cloud", "local:laptop"} {
		if _, err := m.AcquireControl("1", "agent", "run-1", target); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.Stop(context.Background(), "1", ""); err != nil {
		t.Fatal(err)
	}
	if m.ControlLease("1", "cloud") != nil {
		t.Error("the stopped computer is still controlled")
	}
	if m.ControlLease("1", "local:laptop") == nil {
		t.Error("stopping the cloud computer released the laptop")
	}
}

// A failed settings read is not remembered as a choice of the cloud computer.
func TestDefaultTargetAfterAFailedRead(t *testing.T) {
	db := newTestDesktopDB(t)
	reg := desktop.NewRegistry(desktop.Options{DB: db, Heartbeat: time.Hour})
	t.Cleanup(reg.CloseAll)
	m := NewManager(ManagerOptions{Local: &LocalBackend{Registry: reg}, DB: db})
	exec := func(query string) {
		t.Helper()
		if _, err := db.W.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO user_settings (user_id, key, value) VALUES (1, 'computer_provider', 'local')`)
	exec(`ALTER TABLE user_settings RENAME TO user_settings_away`)
	m.DefaultTarget("1")
	exec(`ALTER TABLE user_settings_away RENAME TO user_settings`)
	if got := m.DefaultTarget("1").String(); got != "local" {
		t.Errorf("default computer is %s once the settings can be read", got)
	}
	// No stored choice is an answer, and is remembered.
	m.DefaultTarget("2")
	if m.modes["2"] != "cloud" {
		t.Errorf("cached default without a stored choice: %q", m.modes["2"])
	}
}
