package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/secretbox"

	"github.com/NeoLabs-Systems/neoagent/internal/daytona"
)

// fakeDaytona is Daytona's API and toolbox over a real folder: commands run
// with sh in it, files are files.
type fakeDaytona struct {
	t       *testing.T
	home    string
	srv     *httptest.Server
	mu      sync.Mutex
	state   string
	created int
	deleted int
	cmds    map[string]*fakeCmd
	// When set, creating a sandbox reports on creating and then waits for
	// release.
	creating, release chan struct{}
}

type fakeCmd struct {
	mu   sync.Mutex
	out  bytes.Buffer
	exit *int
	in   io.WriteCloser
}

func (c *fakeCmd) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.out.Write(p)
}

func newFakeDaytona(t *testing.T) *fakeDaytona {
	f := &fakeDaytona{t: t, home: t.TempDir(), cmds: map[string]*fakeCmd{}}
	mux := http.NewServeMux()
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer good-key" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"statusCode":401,"message":"Unauthorized"}`))
				return
			}
			h(w, r)
		}
	}
	answer := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	sandbox := func() map[string]any {
		return map[string]any{"id": "sb1", "state": f.state, "cpu": 1, "memory": 1, "disk": 3, "target": "eu", "toolboxProxyUrl": f.srv.URL + "/toolbox"}
	}
	mux.HandleFunc("GET /api/sandbox", auth(func(w http.ResponseWriter, r *http.Request) { answer(w, map[string]any{"items": []any{}}) }))
	mux.HandleFunc("POST /api/sandbox", auth(func(w http.ResponseWriter, r *http.Request) {
		if f.release != nil {
			f.creating <- struct{}{}
			<-f.release
		}
		f.mu.Lock()
		f.created++
		f.state = daytona.StateStarted
		f.mu.Unlock()
		answer(w, sandbox())
	}))
	mux.HandleFunc("GET /api/sandbox/sb1", auth(func(w http.ResponseWriter, r *http.Request) { answer(w, sandbox()) }))
	mux.HandleFunc("POST /api/sandbox/sb1/start", auth(func(w http.ResponseWriter, r *http.Request) { f.state = daytona.StateStarted }))
	mux.HandleFunc("POST /api/sandbox/sb1/stop", auth(func(w http.ResponseWriter, r *http.Request) { f.state = daytona.StateStopped }))
	mux.HandleFunc("DELETE /api/sandbox/sb1", auth(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.deleted++
		f.state = "destroyed"
		f.mu.Unlock()
	}))
	mux.HandleFunc("POST /toolbox/sb1/process/execute", auth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Command string            `json:"command"`
			Cwd     string            `json:"cwd"`
			Envs    map[string]string `json:"envs"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		out, code := f.run(req.Command, req.Cwd, req.Envs)
		answer(w, map[string]any{"exitCode": code, "result": out})
	}))
	mux.HandleFunc("GET /toolbox/sb1/files", auth(func(w http.ResponseWriter, r *http.Request) {
		entries, err := os.ReadDir(r.URL.Query().Get("path"))
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var out []map[string]any
		for _, e := range entries {
			info, _ := e.Info()
			out = append(out, map[string]any{"name": e.Name(), "isDir": e.IsDir(), "size": info.Size(), "modTime": info.ModTime().Format(time.RFC3339)})
		}
		answer(w, out)
	}))
	mux.HandleFunc("GET /toolbox/sb1/files/download", auth(func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(r.URL.Query().Get("path"))
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(data)
	}))
	mux.HandleFunc("POST /toolbox/sb1/files/upload", auth(func(w http.ResponseWriter, r *http.Request) {
		file, _, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		data, _ := io.ReadAll(file)
		target := r.URL.Query().Get("path")
		_ = os.MkdirAll(filepath.Dir(target), 0o755)
		_ = os.WriteFile(target, data, 0o644)
	}))
	mux.HandleFunc("POST /toolbox/sb1/process/session", auth(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusCreated) }))
	mux.HandleFunc("POST /toolbox/sb1/process/session/{session}/exec", auth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Command string `json:"command"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		c := &fakeCmd{}
		cmd := exec.Command("sh", "-c", req.Command)
		cmd.Env = append(os.Environ(), "HOME="+f.home)
		cmd.Stdout, cmd.Stderr = c, c
		c.in, _ = cmd.StdinPipe()
		if err := cmd.Start(); err != nil {
			t.Error(err)
		}
		go func() {
			_ = cmd.Wait()
			code := cmd.ProcessState.ExitCode()
			c.mu.Lock()
			c.exit = &code
			c.mu.Unlock()
		}()
		id := r.PathValue("session")
		f.mu.Lock()
		f.cmds[id] = c
		f.mu.Unlock()
		answer(w, map[string]any{"cmdId": id})
	}))
	cmd := func(r *http.Request) *fakeCmd { f.mu.Lock(); defer f.mu.Unlock(); return f.cmds[r.PathValue("cmd")] }
	mux.HandleFunc("GET /toolbox/sb1/process/session/{session}/command/{cmd}", auth(func(w http.ResponseWriter, r *http.Request) {
		c := cmd(r)
		c.mu.Lock()
		defer c.mu.Unlock()
		answer(w, map[string]any{"exitCode": c.exit})
	}))
	mux.HandleFunc("GET /toolbox/sb1/process/session/{session}/command/{cmd}/logs", auth(func(w http.ResponseWriter, r *http.Request) {
		c := cmd(r)
		c.mu.Lock()
		defer c.mu.Unlock()
		_, _ = w.Write(c.out.Bytes())
	}))
	mux.HandleFunc("POST /toolbox/sb1/process/session/{session}/command/{cmd}/input", auth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Data string `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		_, _ = io.WriteString(cmd(r).in, req.Data)
	}))
	mux.HandleFunc("DELETE /toolbox/sb1/process/session/{session}", auth(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		c := f.cmds[r.PathValue("session")]
		f.mu.Unlock()
		if c != nil {
			_ = c.in.Close()
		}
	}))
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeDaytona) run(command, cwd string, env map[string]string) (string, int) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "HOME="+f.home)
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, _ := cmd.CombinedOutput()
	return string(out), cmd.ProcessState.ExitCode()
}

func newDaytonaManager(t *testing.T) (*Manager, *fakeDaytona) {
	t.Helper()
	fake := newFakeDaytona(t)
	box, err := secretbox.New("enc:v1:", "test")
	if err != nil {
		t.Fatal(err)
	}
	db := newTestDesktopDB(t)
	m := NewManager(ManagerOptions{DB: db, Daytona: &DaytonaBackend{Store: &daytona.Store{DB: db, Box: box}, HTTP: fake.srv.Client()}})
	t.Cleanup(m.Shutdown)
	return m, fake
}

func TestDaytonaConnectRejectsABadKey(t *testing.T) {
	m, fake := newDaytonaManager(t)
	ctx := context.Background()
	_, err := m.ConnectDaytona(ctx, "1", daytona.Connection{APIKey: "bad", APIURL: fake.srv.URL + "/api"})
	if err == nil || !strings.Contains(err.Error(), "API key") {
		t.Fatalf("bad key connected: %v", err)
	}
	if m.DaytonaConnected(ctx, "1") {
		t.Fatal("a rejected key was stored")
	}
}

func TestDaytonaSandboxRunsCommandsFilesAndProcesses(t *testing.T) {
	m, fake := newDaytonaManager(t)
	ctx := context.Background()
	conn, err := m.ConnectDaytona(ctx, "1", daytona.Connection{APIKey: "good-key", APIURL: fake.srv.URL + "/api"})
	if err != nil {
		t.Fatal(err)
	}
	if conn.String("keyHint") != "-key" || conn.Bool("connected") != true {
		t.Fatalf("connection = %v", conn.Map())
	}
	if _, err := m.SetComputerProvider(ctx, "1", ProviderDaytona); err != nil {
		t.Fatal(err)
	}
	if got := m.DefaultTarget("1").String(); got != ProviderDaytona {
		t.Fatalf("default = %q", got)
	}

	// The first command makes the sandbox; the workspace is ~/workspace.
	res, err := m.ExecuteCLICommand(ctx, "1", "pwd && echo $GREETING", "", ExecOptions{Cwd: WorkspaceDir, Env: map[string]string{"GREETING": "hi"}})
	if err != nil {
		t.Fatal(err)
	}
	ws := filepath.Join(fake.home, "workspace")
	if out := res.String("stdout"); !strings.Contains(out, "workspace") || !strings.Contains(out, "hi") || res.Float("exitCode") != 0 || res.String("backend") != "daytona-sandbox" {
		t.Fatalf("exec = %v", res.Map())
	}
	stdin := "piped"
	if res, _ := m.ExecuteCommand(ctx, "1", "cat", "", ExecOptions{StdinInput: &stdin}); res.String("stdout") != "piped" {
		t.Fatalf("stdin = %v", res.Map())
	}
	if fake.created != 1 {
		t.Fatalf("created %d sandboxes", fake.created)
	}

	// Files go through the guest's workspace routes.
	if _, err := m.RequestComputer(ctx, "1", http.MethodPut, "/workspace/files/content", map[string]any{"path": "src/app.txt", "content": "alpha\nneedle here\n"}, "", RequestOptions{}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(ws, "src", "app.txt")); !strings.Contains(string(data), "needle") {
		t.Fatalf("file = %q", data)
	}
	read, err := m.RequestComputer(ctx, "1", http.MethodGet, "/workspace/files/content?path="+WorkspaceDir+"/src/app.txt", nil, "", RequestOptions{})
	if err != nil || read.String("content") != "alpha\nneedle here\n" || read.String("path") != "src/app.txt" {
		t.Fatalf("read = %v, %v", read, err)
	}
	list, err := m.RequestComputer(ctx, "1", http.MethodGet, "/workspace/files?path=.", nil, "", RequestOptions{})
	if err != nil || !strings.Contains(mustJSON(t, list), `"path":"src","type":"directory"`) {
		t.Fatalf("list = %v, %v", mustJSON(t, list), err)
	}
	found, err := m.RequestComputer(ctx, "1", http.MethodPost, "/workspace/search", map[string]any{"query": "needle"}, "", RequestOptions{})
	if err != nil || !strings.Contains(mustJSON(t, found), `{"path":"src/app.txt","line":2,"text":"needle here"}`) {
		t.Fatalf("search = %v, %v", mustJSON(t, found), err)
	}
	named, err := m.RequestComputer(ctx, "1", http.MethodPost, "/workspace/search", map[string]any{"filename": "app"}, "", RequestOptions{})
	if err != nil || !strings.Contains(mustJSON(t, named), `{"path":"src/app.txt","size":18}`) {
		t.Fatalf("name search = %v, %v", mustJSON(t, named), err)
	}
	if _, err := m.RequestComputer(ctx, "1", http.MethodGet, "/workspace/files/content?path=missing.txt", nil, "", RequestOptions{}); err == nil {
		t.Fatal("a missing file read")
	}

	// A background process: start, type into it, read, stop.
	started, err := m.Process(ctx, "1", "", map[string]any{"action": "start", "command": "while read l; do echo got:$l; done", "cwd": WorkspaceDir})
	if err != nil || started.String("id") != "p1" || started.String("status") != "running" {
		t.Fatalf("start = %v, %v", started, err)
	}
	reply, err := m.Process(ctx, "1", "", map[string]any{"action": "input", "id": "p1", "input": "ping"})
	if err != nil || !strings.Contains(reply.String("output"), "got:ping") {
		t.Fatalf("input = %v, %v", reply, err)
	}
	listed, _ := m.Process(ctx, "1", "", map[string]any{"action": "list"})
	if !strings.Contains(mustJSON(t, listed), `"id":"p1"`) {
		t.Fatalf("list = %v", mustJSON(t, listed))
	}
	killed, err := m.Process(ctx, "1", "", map[string]any{"action": "kill", "id": "p1"})
	if err != nil || killed.String("status") != "stopped" {
		t.Fatalf("kill = %v, %v", killed, err)
	}
	if missing, _ := m.Process(ctx, "1", "", map[string]any{"action": "read", "id": "p9"}); missing.String("error") == "" {
		t.Fatalf("unknown process = %v", missing)
	}

	// No screen: the display is refused instead of showing the cloud's.
	if _, err := m.CreateDisplaySession("1", ProviderDaytona); err == nil {
		t.Fatal("a display session for a sandbox")
	}

	// Disconnecting with delete removes the sandbox; the default falls back.
	if err := m.DisconnectDaytona(ctx, "1", true); err != nil {
		t.Fatal(err)
	}
	if fake.state != "destroyed" || m.DaytonaConnected(ctx, "1") || m.DefaultTarget("1").String() != ProviderCloud {
		t.Fatalf("after disconnect: state %s, default %s", fake.state, m.DefaultTarget("1"))
	}
}

func TestDaytonaRestartsAStoppedSandbox(t *testing.T) {
	m, fake := newDaytonaManager(t)
	ctx := context.Background()
	if _, err := m.ConnectDaytona(ctx, "1", daytona.Connection{APIKey: "good-key", APIURL: fake.srv.URL + "/api"}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ExecuteCommand(ctx, "1", "true", ProviderDaytona, ExecOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Stop(ctx, "1", ProviderDaytona); err != nil {
		t.Fatal(err)
	}
	if fake.state != daytona.StateStopped {
		t.Fatalf("state after stop = %s", fake.state)
	}
	res, err := m.ExecuteCommand(ctx, "1", "echo back", ProviderDaytona, ExecOptions{})
	if err != nil || strings.TrimSpace(res.String("stdout")) != "back" || fake.state != daytona.StateStarted || fake.created != 1 {
		t.Fatalf("restart = %v, %v (state %s, created %d)", res, err, fake.state, fake.created)
	}
}

// Reading the devices status never waits for a sandbox being made.
func TestDaytonaStatusDoesNotWaitForCreation(t *testing.T) {
	m, fake := newDaytonaManager(t)
	ctx := context.Background()
	if _, err := m.ConnectDaytona(ctx, "1", daytona.Connection{APIKey: "good-key", APIURL: fake.srv.URL + "/api"}); err != nil {
		t.Fatal(err)
	}
	fake.creating, fake.release = make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := m.ExecuteCommand(ctx, "1", "true", ProviderDaytona, ExecOptions{})
		done <- err
	}()
	<-fake.creating
	read := make(chan struct{})
	go func() {
		m.DaytonaConnection(ctx, "1")
		m.daytona.Alive("1")
		m.daytona.Tracked("1")
		close(read)
	}()
	select {
	case <-read:
	case <-time.After(3 * time.Second):
		t.Fatal("status waited for the sandbox to be created")
	}
	close(fake.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// A sandbox made for settings the user replaced meanwhile is deleted, and the
// new settings are kept.
func TestDaytonaCreationSupersededByNewSettings(t *testing.T) {
	m, fake := newDaytonaManager(t)
	ctx := context.Background()
	if _, err := m.ConnectDaytona(ctx, "1", daytona.Connection{APIKey: "good-key", APIURL: fake.srv.URL + "/api", Target: "eu"}); err != nil {
		t.Fatal(err)
	}
	fake.creating, fake.release = make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := m.ExecuteCommand(ctx, "1", "true", ProviderDaytona, ExecOptions{})
		done <- err
	}()
	<-fake.creating
	if _, err := m.ConnectDaytona(ctx, "1", daytona.Connection{APIKey: "good-key", APIURL: fake.srv.URL + "/api", Target: "us"}); err != nil {
		t.Fatal(err)
	}
	close(fake.release)
	if err := <-done; err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("exec after the settings changed: %v", err)
	}
	conn, err := m.daytona.Store.Get(ctx, 1)
	fake.mu.Lock()
	deleted := fake.deleted
	fake.mu.Unlock()
	if err != nil || conn.Target != "us" || conn.SandboxID != "" || deleted != 1 {
		t.Fatalf("stored %+v, %v; deleted %d", conn, err, deleted)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
