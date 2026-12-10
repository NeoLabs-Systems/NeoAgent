package wiring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/pairing"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
	"github.com/NeoLabs-Systems/neolabs-go/wsclient"

	"github.com/NeoLabs-Systems/neoagent/internal/companion"
	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/runtimeapi"
)

// A machine added with a code connects with its device token, runs commands
// and files through the shared handler, and stops for good once removed.
func TestRemoteDeviceConnectsWithACodeAndStopsWhenRemoved(t *testing.T) {
	ctx := context.Background()
	db, reg, mgr := setupMultiDeviceTest(t)
	sdb, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "sessions.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer sdb.Close()
	store, _ := sessionx.NewStore(ctx, sdb.W)
	sessions, _ := sessionx.NewManager(store, sessionx.Options{Name: "neoagent.sid", Secrets: []string{"test"}})

	tokens := &desktop.Tokens{Store: store}
	var srv *httptest.Server
	api := runtimeapi.NewComputer(runtimeapi.ComputerConfig{Manager: mgr, Devices: reg, Pairing: runtimeapi.PairingConfig{
		Store:   &pairing.Store{DB: db, Scheme: "neoagent", Purpose: "computer"},
		Tokens:  tokens,
		BaseURL: func(*http.Request) string { return srv.URL },
	}})
	gateway := desktop.NewGateway(reg, nil)
	gateway.Tokens = tokens
	defer gateway.Close()
	mux := http.NewServeMux()
	api.Routes(mux)
	gateway.Routes(mux)
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		sessionx.FromContext(r.Context()).Set("userId", int64(1))
	})
	srv = httptest.NewServer(sessions.Middleware(mux))
	defer srv.Close()

	res, err := http.Get(srv.URL + "/login")
	if err != nil {
		t.Fatal(err)
	}
	cookies := res.Cookies()
	res.Body.Close()
	call := func(method, path string, body any) (int, map[string]any) {
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, srv.URL+path, bytes.NewReader(raw))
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

	status, started := call(http.MethodPost, "/api/computer/devices/pairing", nil)
	code, _ := started["code"].(string)
	if status != 200 || code == "" || started["command"] != "neoagent connect "+srv.URL+" "+code {
		t.Fatalf("start pairing: %d %v", status, started)
	}

	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "note.txt"), []byte("hello from the box"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := companion.Pair(ctx, srv.URL, code, "build-box", workspace)
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	if _, err := companion.Pair(ctx, srv.URL, code, "again", workspace); err == nil {
		t.Fatal("a code must work once")
	}
	if status, st := call(http.MethodGet, "/api/computer/devices/pairing/"+code, nil); status != 200 || st["status"] != "used" {
		t.Fatalf("pairing status: %d %v", status, st)
	}

	// The token speaks for its own device only.
	stray, err := wsclient.Dial(ctx, srv.URL+desktop.WebSocketPath, wsclient.Options{Header: http.Header{"Authorization": {"Bearer " + cfg.Token}}})
	if err != nil {
		t.Fatal(err)
	}
	_ = stray.WriteJSON(ctx, map[string]any{"type": "hello", "device": map[string]any{"deviceId": "remote-someoneelse", "activationId": "x", "companionEnabled": true}})
	if _, reply, _ := stray.Read(ctx); !strings.Contains(string(reply), "another device") {
		t.Fatalf("mismatched hello: %s", reply)
	}
	stray.CloseNow()

	connected := make(chan struct{}, 1)
	done := make(chan error, 1)
	runCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := &companion.Client{Config: cfg, OnConnected: func() { connected <- struct{}{} }}
	go func() { done <- client.Run(runCtx) }()
	select {
	case <-connected:
	case err := <-done:
		t.Fatalf("client stopped: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("client did not connect")
	}

	if status, list := call(http.MethodGet, "/api/computer/devices", nil); status != 200 || !strings.Contains(mustJSON(list), `"build-box"`) {
		t.Fatalf("device list: %d %v", status, list)
	}
	out, err := reg.Dispatch(ctx, 1, cfg.DeviceID, desktop.CmdExecute, map[string]any{"command": "echo remote-ok"}, 10*time.Second)
	if err != nil || !strings.Contains(mustJSON(out), "remote-ok") {
		t.Fatalf("execute: %v %v", out, err)
	}
	out, err = reg.Dispatch(ctx, 1, cfg.DeviceID, desktop.CmdReadFile, map[string]any{"path": "note.txt"}, 10*time.Second)
	if err != nil || !strings.Contains(mustJSON(out), "hello from the box") {
		t.Fatalf("read file: %v %v", out, err)
	}
	if _, err := reg.Dispatch(ctx, 1, cfg.DeviceID, desktop.CmdCaptureFrame, nil, 10*time.Second); err == nil || !strings.Contains(err.Error(), "cannot show or control a screen") {
		t.Fatalf("capture on a screenless device: %v", err)
	}
	if status, paused := call(http.MethodPost, "/api/computer/devices/"+cfg.DeviceID+"/pause", map[string]any{"paused": true}); status != 200 || paused["paused"] != true {
		t.Fatalf("pause: %d %v", status, paused)
	}

	if status, removed := call(http.MethodDelete, "/api/computer/devices/"+cfg.DeviceID, nil); status != 200 || removed["revoked"] != true {
		t.Fatalf("remove: %d %v", status, removed)
	}
	select {
	case err := <-done:
		if !errors.Is(err, companion.ErrRemoved) {
			t.Fatalf("client after removal: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("client kept running after removal")
	}
	if _, ok := tokens.Resolve(ctx, cfg.Token); ok {
		t.Fatal("removing the device must end its token")
	}
}

func mustJSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
