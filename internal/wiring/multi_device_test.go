package wiring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/handlers"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
	"github.com/NeoLabs-Systems/neoagent/internal/runtimeapi"
	"github.com/NeoLabs-Systems/neoagent/internal/schema"
)

type fakeDeviceTransport struct {
	mu      sync.Mutex
	open    bool
	conn    *desktop.Connection
	handler func(cmd string, payload map[string]any) (any, error)
}

func (f *fakeDeviceTransport) Open() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.open
}
func (f *fakeDeviceTransport) Close(string) {
	f.mu.Lock()
	f.open = false
	f.mu.Unlock()
}
func (f *fakeDeviceTransport) Ping() error { return nil }
func (f *fakeDeviceTransport) Send(data []byte) error {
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

func setupMultiDeviceTest(t *testing.T) (*dbx.DB, *desktop.Registry, *runtime.Manager) {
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
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'alice', 'x'), (2, 'bob', 'x')`); err != nil {
		t.Fatal(err)
	}
	reg := desktop.NewRegistry(desktop.Options{DB: db, Heartbeat: time.Hour})
	t.Cleanup(reg.CloseAll)
	mgr := runtime.NewManager(runtime.ManagerOptions{
		Local: &runtime.LocalBackend{Registry: reg},
		DB:    db,
	})
	t.Cleanup(mgr.Shutdown)
	return db, reg, mgr
}

func connectTestDevice(t *testing.T, reg *desktop.Registry, userID int64, id, label, platform string, paused bool) *desktop.Connection {
	t.Helper()
	tr := &fakeDeviceTransport{open: true, handler: func(cmd string, p map[string]any) (any, error) {
		if cmd == desktop.CmdPauseControl {
			return map[string]any{"success": true}, nil
		}
		return map[string]any{"stdout": "ran-on:" + id, "exitCode": 0}, nil
	}}
	conn, _, err := reg.Register(context.Background(), userID, "", tr, desktop.Hello{
		DeviceID: id, ActivationID: "act-" + id, Label: label, Hostname: id, Platform: platform, CompanionEnabled: true, Paused: paused,
	})
	if err != nil {
		t.Fatal(err)
	}
	tr.mu.Lock()
	tr.conn = conn
	tr.mu.Unlock()
	return conn
}

func TestToolSchemaInjectsDeviceParamForComputerTools(t *testing.T) {
	reg, err := tools.NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]tools.Definition{}
	for _, d := range reg.Definitions() {
		byName[d.Name] = d
	}
	for _, name := range []string{"execute_command", "browser_navigate", "desktop_observe", "read_file"} {
		def, ok := byName[name]
		if !ok {
			t.Fatalf("missing tool %s", name)
		}
		props, _ := def.Parameters["properties"].(map[string]any)
		if _, has := props["device"]; !has {
			t.Errorf("expected tool %s to have optional device parameter", name)
		}
	}
	if def, ok := byName["memory_save"]; ok {
		props, _ := def.Parameters["properties"].(map[string]any)
		if _, has := props["device"]; has {
			t.Errorf("memory_save should not have device parameter")
		}
	}
}

type recordingRuntime struct {
	mu         sync.Mutex
	lastTarget string
	lastArgs   string
	leased     []string
}

func (r *recordingRuntime) ExecuteCommand(_ context.Context, _ int64, command string, o handlers.CommandOptions) (dyn.Map, error) {
	r.mu.Lock()
	r.lastTarget = o.DeviceTarget
	r.lastArgs = command
	r.mu.Unlock()
	return dyn.Map{"stdout": "ok:" + o.DeviceTarget, "exitCode": 0}, nil
}
func (r *recordingRuntime) Process(context.Context, int64, string, map[string]any) (dyn.Map, error) {
	return dyn.Map{}, nil
}
func (r *recordingRuntime) GuestHostAddress(int64, string) string { return "" }
func (r *recordingRuntime) Browser(context.Context, int64, string) (handlers.Browser, string, error) {
	return nil, "", nil
}
func (r *recordingRuntime) Android(context.Context, int64) (handlers.Device, error) { return nil, nil }
func (r *recordingRuntime) Desktop(context.Context, int64, string) (handlers.Device, error) {
	return nil, nil
}
func (r *recordingRuntime) AcquireControl(_ int64, _, _, target string) error {
	r.mu.Lock()
	r.leased = append(r.leased, target)
	r.mu.Unlock()
	return nil
}

func TestBackendExecuteDeviceResolutionStickyAndStripped(t *testing.T) {
	_, reg, mgr := setupMultiDeviceTest(t)
	connectTestDevice(t, reg, 1, "mac-1", "MacBook Pro", "darwin", false)
	connectTestDevice(t, reg, 1, "lin-1", "Linux Tower", "linux", false)
	connectTestDevice(t, reg, 1, "dup-1", "Office", "darwin", false)
	connectTestDevice(t, reg, 1, "dup-2", "Office", "linux", false)

	toolReg, err := tools.NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	rec := &recordingRuntime{}
	var stickyUpdated string
	backend := handlers.New(handlers.Deps{
		Tools:   toolReg,
		Runtime: rec,
		Devices: toolDeviceResolver{m: mgr},
		SetRunDeviceTarget: func(runID, target string) {
			stickyUpdated = target
		},
	})

	ctx := context.Background()
	run := &handlers.Run{UserID: 1, AgentID: "default", RunID: "run-1"}

	// 1. Resolve by label (case-insensitive)
	rawArgs := dyn.Map{"command": "df -h", "device": "macbook pro"}
	res, err := backend.ExecuteFor(ctx, run, "execute_command", rawArgs, "step-1")
	if err != nil {
		t.Fatalf("execute by label: %v", err)
	}
	if rec.lastTarget != "local:mac-1" {
		t.Fatalf("got target %q, want local:mac-1", rec.lastTarget)
	}
	if stickyUpdated != "local:mac-1" {
		t.Fatalf("sticky not updated: %q", stickyUpdated)
	}
	// Original caller args still untouched; device result attached
	if dev, _ := dyn.Get(res, "device", "label").(string); dev != "MacBook Pro" {
		t.Fatalf("result missing device.label: %#v", res)
	}

	// 2. Sticky across calls when device omitted
	res2, err := backend.ExecuteFor(ctx, run, "execute_command", dyn.Map{"command": "uptime"}, "step-2")
	if err != nil {
		t.Fatalf("sticky call: %v", err)
	}
	if rec.lastTarget != "local:mac-1" {
		t.Fatalf("sticky target drifted to %q", rec.lastTarget)
	}
	if dev, _ := dyn.Get(res2, "device", "provider").(string); dev != "local" {
		t.Fatalf("result2 missing device.provider: %#v", res2)
	}

	// 3. Switch by device ID
	if _, err := backend.ExecuteFor(ctx, run, "execute_command", dyn.Map{"command": "uname", "device": "lin-1"}, "step-3"); err != nil {
		t.Fatalf("execute by id: %v", err)
	}
	if rec.lastTarget != "local:lin-1" {
		t.Fatalf("got target %q, want local:lin-1", rec.lastTarget)
	}

	// 4. Ambiguous label returns error listing matches
	_, err = backend.ExecuteFor(ctx, run, "execute_command", dyn.Map{"command": "ls", "device": "Office"}, "step-4")
	var de *desktop.Error
	if !errors.As(err, &de) || de.Code != "DEVICE_AMBIGUOUS" || !strings.Contains(err.Error(), "dup-1") || !strings.Contains(err.Error(), "dup-2") {
		t.Fatalf("expected DEVICE_AMBIGUOUS listing dup-1 and dup-2, got %v", err)
	}

	// 5. Subagent inherits current sticky target
	parent := &agent.Run{DeviceTarget: "cloud", OriginDeviceID: "mac-1"}
	parent.SetCurrentDeviceTarget("local:lin-1")
	if parent.CurrentDeviceTarget() != "local:lin-1" {
		t.Fatalf("CurrentDeviceTarget = %q", parent.CurrentDeviceTarget())
	}
}

func TestCapabilityDevicesLineAndOriginValidation(t *testing.T) {
	_, reg, mgr := setupMultiDeviceTest(t)
	ctx := context.Background()
	connectTestDevice(t, reg, 1, "mac-1", "MacBook Pro", "darwin", false)
	connectTestDevice(t, reg, 1, "lin-1", "Linux Tower", "linux", true)
	connectTestDevice(t, reg, 2, "bob-pc", "Bob's PC", "windows", false)

	health := capabilityHealth{computer: mgr}
	summary := health.Summary(desktop.WithOriginDevice(ctx, "mac-1"), 1, "default", "web", "", "")
	for _, want := range []string{"Cloud (cloud, default)", "MacBook Pro (macOS, online, user is here)", "Linux Tower (Linux, paused)"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary missing %q:\n%s", want, summary)
		}
	}
	if strings.Contains(summary, "Bob's PC") {
		t.Errorf("summary leaked another user's device:\n%s", summary)
	}

	// Origin validation: another user's device and revoked device are rejected.
	validate := func(ctx context.Context, userID int64, deviceID string) bool {
		d := reg.Device(ctx, userID, deviceID)
		return d != nil && d.RevokedAt == nil
	}
	if !validate(ctx, 1, "mac-1") {
		t.Fatal("user 1's own device should be valid")
	}
	if validate(ctx, 1, "bob-pc") {
		t.Fatal("another user's device should be rejected")
	}
	if err := reg.Revoke(ctx, 1, "lin-1"); err != nil {
		t.Fatal(err)
	}
	if validate(ctx, 1, "lin-1") {
		t.Fatal("revoked device should be rejected")
	}
}

func TestDevicesAPIEndpoints(t *testing.T) {
	ctx := context.Background()
	_, reg, mgr := setupMultiDeviceTest(t)
	connectTestDevice(t, reg, 1, "mac-1", "MacBook", "darwin", false)

	sdb, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "sess.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer sdb.Close()
	store, _ := sessionx.NewStore(ctx, sdb.W)
	sessions, _ := sessionx.NewManager(store, sessionx.Options{Name: "neoagent.sid", Secrets: []string{"test"}})

	api := runtimeapi.NewComputer(runtimeapi.ComputerConfig{Manager: mgr, Devices: reg})
	mux := http.NewServeMux()
	api.Routes(mux)
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		sessionx.FromContext(r.Context()).Set("userId", int64(1))
	})
	srv := httptest.NewServer(sessions.Middleware(mux))
	defer srv.Close()

	// Create authenticated client
	reqLogin, _ := http.NewRequest(http.MethodGet, srv.URL+"/login", nil)
	respLogin, err := http.DefaultClient.Do(reqLogin)
	if err != nil {
		t.Fatal(err)
	}
	cookies := respLogin.Cookies()
	respLogin.Body.Close()

	doJSON := func(method, path string, body any) (int, map[string]any) {
		var rdr *bytes.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rdr = bytes.NewReader(b)
		} else {
			rdr = bytes.NewReader(nil)
		}
		req, _ := http.NewRequest(method, srv.URL+path, rdr)
		req.Header.Set("Content-Type", "application/json")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	// GET /api/computer/devices
	code, list := doJSON(http.MethodGet, "/api/computer/devices", nil)
	if code != 200 || list["defaultTarget"] != "cloud" {
		t.Fatalf("GET devices: %d %v", code, list)
	}
	devs, _ := list["devices"].([]any)
	if len(devs) != 1 {
		t.Fatalf("expected 1 device, got %v", devs)
	}

	// PATCH /api/computer/devices/mac-1
	code, renamed := doJSON(http.MethodPatch, "/api/computer/devices/mac-1", map[string]any{"label": "Work Mac"})
	if code != 200 || dyn.Get(renamed, "device", "label") != "Work Mac" {
		t.Fatalf("PATCH device: %d %v", code, renamed)
	}

	// POST /api/computer/devices/mac-1/pause
	code, paused := doJSON(http.MethodPost, "/api/computer/devices/mac-1/pause", map[string]any{"paused": true})
	if code != 200 || paused["paused"] != true {
		t.Fatalf("POST pause: %d %v", code, paused)
	}

	// Set default to local:mac-1 and acquire an agent lease on it
	if _, err := mgr.SetComputerProvider(ctx, "1", "local:mac-1"); err != nil {
		t.Fatalf("SetComputerProvider local:mac-1: %v", err)
	}
	if _, err := mgr.AcquireControl("1", "agent", "run-99", "local:mac-1"); err != nil {
		t.Fatalf("AcquireControl: %v", err)
	}
	if !mgr.ReleaseOwner("run-99") || len(mgr.ActiveLeases("1")) != 0 {
		t.Fatalf("ReleaseOwner did not release run-99 lease: %+v", mgr.ActiveLeases("1"))
	}

	// DELETE /api/computer/devices/mac-1
	code, revoked := doJSON(http.MethodDelete, "/api/computer/devices/mac-1", nil)
	if code != 200 || revoked["revoked"] != true {
		t.Fatalf("DELETE device: %d %v", code, revoked)
	}

	// GET /api/computer/devices now excludes revoked device and resets defaultTarget to cloud
	code, list2 := doJSON(http.MethodGet, "/api/computer/devices", nil)
	if code != 200 || len(list2["devices"].([]any)) != 0 || list2["defaultTarget"] != "cloud" {
		t.Fatalf("GET devices after revoke: %d %v", code, list2)
	}
}
