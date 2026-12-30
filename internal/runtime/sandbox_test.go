package runtime

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"

	"github.com/NeoLabs-Systems/neoagent/internal/neorouterapi"
	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
)

// fakeRouter is NeoRouter's sandbox API over a real folder: commands run with
// sh in it, files are files.
type fakeRouter struct {
	t     *testing.T
	home  string
	tools string
	srv   *httptest.Server

	mu      sync.Mutex
	running map[string]bool
	created int
	stopped int
	// refuse answers every call as an error: a status and code.
	refuseStatus int
	refuseCode   string
	// misses fails that many commands after they were done.
	misses int
	// When set, creating a sandbox reports on creating and then waits for
	// release.
	creating, release chan struct{}
}

func newFakeRouter(t *testing.T) *fakeRouter {
	f := &fakeRouter{t: t, home: t.TempDir(), tools: t.TempDir(), running: map[string]bool{}}
	// The scripts are for Linux: a Mac lacks setsid and GNU stat.
	tool := func(name, script string) {
		if err := os.WriteFile(filepath.Join(f.tools, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	tool("sudo", "#!/bin/sh\nexit 1\n")
	if _, err := exec.LookPath("setsid"); err != nil {
		tool("setsid", "#!/usr/bin/perl\nuse POSIX; POSIX::setsid(); exec @ARGV;\n")
		tool("stat", `#!/usr/bin/perl
my $format;
while (@ARGV && $ARGV[0] =~ /^-/) { $format = $ARGV[1], shift if $ARGV[0] eq "-c"; shift; }
for (@ARGV) {
	my @s = stat $_ or next;
	my %is = (F => -d _ ? "directory" : "regular file", s => $s[7], Y => $s[9], Z => $s[10], n => $_);
	print $format =~ s/%(.)/$is{$1}/gr, "\n";
}
`)
	}
	mux := http.NewServeMux()
	handle := func(pattern string, h func(w http.ResponseWriter, r *http.Request)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			status, code := f.refuseStatus, f.refuseCode
			f.mu.Unlock()
			if status != 0 {
				f.fail(w, status, code)
				return
			}
			if id := r.PathValue("id"); id != "" && !f.isRunning(id) {
				f.fail(w, http.StatusNotFound, "SANDBOX_NOT_FOUND")
				return
			}
			h(w, r)
		})
	}
	sandbox := func(w http.ResponseWriter, id string) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "status": "running", "provider_label": "Fake", "vcpus": 2, "memory_mib": 2048})
	}
	handle("GET /v1/sandboxes", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"object":"list","data":[]}`)) })
	handle("POST /v1/sandboxes", func(w http.ResponseWriter, r *http.Request) {
		if f.release != nil {
			f.creating <- struct{}{}
			<-f.release
		}
		f.mu.Lock()
		f.created++
		id := fmt.Sprintf("sbx%d", f.created)
		f.running[id] = true
		f.mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		sandbox(w, id)
	})
	handle("GET /v1/sandboxes/{id}", func(w http.ResponseWriter, r *http.Request) { sandbox(w, r.PathValue("id")) })
	handle("DELETE /v1/sandboxes/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.end(r.PathValue("id"))
		f.mu.Lock()
		f.stopped++
		f.mu.Unlock()
		_, _ = w.Write([]byte(`{}`))
	})
	handle("POST /v1/sandboxes/{id}/exec", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Command string `json:"command"`
			Timeout int    `json:"timeout_seconds"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(min(req.Timeout, 120))*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "sh", "-c", req.Command)
		cmd.Env = append(os.Environ(), "HOME="+f.home, "PATH="+f.tools+":"+os.Getenv("PATH"))
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		_ = cmd.Run()
		// The shell that started a job mentions that it was killed.
		if stderr.Len() > 0 && !strings.Contains(stderr.String(), "Terminated") {
			t.Errorf("script error output: %s", stderr.String())
		}
		f.mu.Lock()
		miss := f.misses > 0
		if miss {
			f.misses--
		}
		f.mu.Unlock()
		if miss {
			f.fail(w, http.StatusBadGateway, "SANDBOX_UPSTREAM_ERROR")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"exit_code": cmd.ProcessState.ExitCode(), "stdout": stdout.String(), "stderr": stderr.String()})
	})
	handle("GET /v1/sandboxes/{id}/files/{path...}", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(r.PathValue("path"))
		if err != nil {
			f.fail(w, http.StatusNotFound, "SANDBOX_RESOURCE_NOT_FOUND")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"encoding": "base64", "content": data})
	})
	handle("PUT /v1/sandboxes/{id}/files/{path...}", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Content, Encoding string }
		_ = json.NewDecoder(r.Body).Decode(&req)
		data, err := base64.StdEncoding.DecodeString(req.Content)
		if err == nil {
			err = os.WriteFile(r.PathValue("path"), data, 0o644)
		}
		if err != nil {
			f.fail(w, http.StatusBadGateway, "SANDBOX_UPSTREAM_ERROR")
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeRouter) fail(w http.ResponseWriter, status int, code string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "refused: " + code, "code": code}})
}

func (f *fakeRouter) isRunning(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.running[id]
}

// end is a sandbox NeoRouter deleted, with all it had.
func (f *fakeRouter) end(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.running, id)
	entries, _ := os.ReadDir(f.home)
	for _, e := range entries {
		_ = os.RemoveAll(filepath.Join(f.home, e.Name()))
	}
}

func (f *fakeRouter) refuse(status int, code string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refuseStatus, f.refuseCode = status, code
}

func (f *fakeRouter) count() (created, stopped int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.created, f.stopped
}

type routerEnv map[string]string

func (e routerEnv) Get(key string) string   { return e[key] }
func (e routerEnv) Set(key, v string) error { e[key] = v; return nil }

// noUserRouter is a person without a NeoRouter of their own.
type noUserRouter struct{ neorouterapi.SettingsStore }

func (noUserRouter) NeoRouter(context.Context, int64, string) (string, string, any, error) {
	return "", "", nil, nil
}

func (f *fakeRouter) manager(db *dbx.DB, env routerEnv) *Manager {
	router := neorouterapi.New(neorouterapi.Config{Env: env, Settings: noUserRouter{}, HTTPClient: f.srv.Client()})
	m := NewManager(ManagerOptions{DB: db, Sandbox: &SandboxBackend{Find: router.SandboxesFor, DB: db}})
	f.t.Cleanup(func() { m.Shutdown(); router.Close() })
	return m
}

func (f *fakeRouter) env() routerEnv {
	return routerEnv{"NEOROUTER_BASE_URL": f.srv.URL, "NEOROUTER_API_KEY": "nrt_test"}
}

func newSandboxManager(t *testing.T) (*Manager, *fakeRouter) {
	t.Helper()
	f := newFakeRouter(t)
	return f.manager(newTestDesktopDB(t), f.env()), f
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSandboxRunsCommandsFilesAndProcesses(t *testing.T) {
	m, fake := newSandboxManager(t)
	ctx := context.Background()
	if _, err := m.SetComputerProvider(ctx, "1", ProviderSandbox); err != nil {
		t.Fatal(err)
	}
	if got := m.DefaultTarget("1").String(); got != ProviderSandbox {
		t.Fatalf("default = %q", got)
	}
	if created, _ := fake.count(); created != 0 {
		t.Fatal("choosing the sandbox already made one")
	}

	// The first command makes the sandbox; the workspace is ~/workspace.
	res, err := m.ExecuteCLICommand(ctx, "1", `pwd; echo "$GREETING"; echo oops >&2; exit 3`, "", ExecOptions{Cwd: WorkspaceDir, Env: map[string]string{"GREETING": "it's hi"}})
	if err != nil {
		t.Fatal(err)
	}
	ws := filepath.Join(fake.home, "workspace")
	if out := res.String("stdout"); !strings.Contains(out, "workspace\nit's hi\n") || res.String("stderr") != "oops\n" || res.Float("exitCode") != 3 || res.Bool("killed") || res.String("backend") != "sandbox" {
		t.Fatalf("exec = %v", res.Map())
	}
	if _, ok := res.Get("note"); ok {
		t.Fatalf("first sandbox reported as a replacement: %v", res.Map())
	}
	stdin := "piped 'in'"
	if res, err := m.ExecuteCommand(ctx, "1", "cat", "", ExecOptions{StdinInput: &stdin}); err != nil || res.String("stdout") != stdin {
		t.Fatalf("stdin = %v, %v", res, err)
	}
	long, err := m.ExecuteCommand(ctx, "1", "yes | head -c 100000", "", ExecOptions{})
	if err != nil || !long.Bool("truncated") || !strings.Contains(long.String("stdout"), "truncated preview, 100000 bytes total") || len(long.String("stdout")) > jobStdoutPreview+100 {
		t.Fatalf("long output = %v", err)
	}
	if whole, err := m.RequestComputer(ctx, "1", http.MethodGet, "/workspace/files/content?path="+long.String("outputFilePath"), nil, "", RequestOptions{}); err != nil || whole.Float("size") != 100000 {
		t.Fatalf("whole output: %v", err)
	}

	// Files go through the guest's workspace routes.
	if _, err := m.RequestComputer(ctx, "1", http.MethodPut, "/workspace/files/content", map[string]any{"path": "src/app.txt", "content": "alpha\nneedle: here\n"}, "", RequestOptions{}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(ws, "src", "app.txt")); !strings.Contains(string(data), "needle") {
		t.Fatalf("file = %q", data)
	}
	read, err := m.RequestComputer(ctx, "1", http.MethodGet, "/workspace/files/content?path="+WorkspaceDir+"/src/app.txt", nil, "", RequestOptions{})
	if err != nil || read.String("content") != "alpha\nneedle: here\n" || read.String("path") != "src/app.txt" {
		t.Fatalf("read = %v, %v", read, err)
	}
	_ = os.WriteFile(filepath.Join(ws, "a|b.txt"), []byte("x"), 0o644)
	list, err := m.RequestComputer(ctx, "1", http.MethodGet, "/workspace/files?path=.", nil, "", RequestOptions{})
	if got := mustJSON(t, list); err != nil || !strings.Contains(got, `"path":"src","type":"directory"`) || !strings.Contains(got, `"path":"a|b.txt","type":"file"`) {
		t.Fatalf("list = %v, %v", got, err)
	}
	found, err := m.RequestComputer(ctx, "1", http.MethodPost, "/workspace/search", map[string]any{"query": "needle"}, "", RequestOptions{})
	if err != nil || !strings.Contains(mustJSON(t, found), `{"path":"src/app.txt","line":2,"text":"needle: here"}`) {
		t.Fatalf("search = %v, %v", mustJSON(t, found), err)
	}
	lately, err := m.RequestComputer(ctx, "1", http.MethodPost, "/workspace/search", map[string]any{"changedWithin": 60.0}, "", RequestOptions{})
	if got := mustJSON(t, lately); err != nil || !strings.Contains(got, `{"path":"src/app.txt","size":19,"modifiedAt":"20`) || !strings.Contains(got, `"path":"a|b.txt"`) {
		t.Fatalf("changed lately = %v, %v", got, err)
	}
	named, err := m.RequestComputer(ctx, "1", http.MethodPost, "/workspace/search", map[string]any{"filename": "app"}, "", RequestOptions{})
	if err != nil || !strings.Contains(mustJSON(t, named), `{"path":"src/app.txt","size":19}`) {
		t.Fatalf("name search = %v, %v", mustJSON(t, named), err)
	}
	for _, missing := range []string{"/workspace/files/content?path=missing.txt", "/workspace/files?path=missing"} {
		var coded *CodedError
		if _, err := m.RequestComputer(ctx, "1", http.MethodGet, missing, nil, "", RequestOptions{}); !errors.As(err, &coded) || coded.Status != http.StatusNotFound {
			t.Fatalf("%s: %v", missing, err)
		}
	}

	// A background process: start, type into it, read, stop.
	started, err := m.Process(ctx, "1", "", map[string]any{"action": "start", "command": "while read l; do echo got:$l; done", "cwd": WorkspaceDir})
	if err != nil || started.String("id") != "p1" || started.String("status") != "running" {
		t.Fatalf("start = %v, %v", started, err)
	}
	reply, err := m.Process(ctx, "1", "", map[string]any{"action": "input", "id": "p1", "input": "ping"})
	if err != nil || reply.String("output") != "got:ping\n" {
		t.Fatalf("input = %v, %v", reply, err)
	}
	failing, err := m.Process(ctx, "1", "", map[string]any{"action": "start", "command": "echo bye; exit 4"})
	if err != nil || failing.String("status") != "failed" || failing.Float("exitCode") != 4 || failing.String("output") != "bye\n" {
		t.Fatalf("failing = %v, %v", failing, err)
	}
	listed, err := m.Process(ctx, "1", "", map[string]any{"action": "list"})
	if got := mustJSON(t, listed); err != nil || !strings.Contains(got, `"id":"p1"`) || !strings.Contains(got, `"status":"running"`) || !strings.Contains(got, `"exitCode":4`) {
		t.Fatalf("list = %v, %v", got, err)
	}
	killed, err := m.Process(ctx, "1", "", map[string]any{"action": "kill", "id": "p1"})
	if err != nil || killed.String("status") != "stopped" {
		t.Fatalf("kill = %v, %v", killed, err)
	}
	if missing, _ := m.Process(ctx, "1", "", map[string]any{"action": "read", "id": "p9"}); missing.String("error") == "" {
		t.Fatalf("unknown process = %v", missing)
	}

	// No screen: the display is refused instead of showing the cloud's.
	if _, err := m.CreateDisplaySession("1", ProviderSandbox); err == nil {
		t.Fatal("a display session for a sandbox")
	}
	if created, _ := fake.count(); created != 1 {
		t.Fatalf("created %d sandboxes", created)
	}

	// Stopping deletes it; the next command is in a new one and nobody is
	// told of an end they asked for.
	if status, err := m.Stop(ctx, "1", ""); err != nil || status.String("state") != StateStopped {
		t.Fatalf("stop = %v, %v", status, err)
	}
	res, err = m.ExecuteCommand(ctx, "1", "ls", "", ExecOptions{})
	if _, noted := res.Get("note"); err != nil || noted || res.String("stdout") != "" {
		t.Fatalf("after stop = %v, %v", res, err)
	}
	if created, stopped := fake.count(); created != 2 || stopped != 1 {
		t.Fatalf("created %d, stopped %d", created, stopped)
	}
}

// A command may take longer than one request, and one failed request on the
// way does not cost its result.
func TestSandboxCommandOutlivesRequests(t *testing.T) {
	slice := jobSlice
	jobSlice = time.Second
	t.Cleanup(func() { jobSlice = slice })
	m, fake := newSandboxManager(t)
	ctx := context.Background()
	if err := m.Sandbox().Prepare(ctx, "1"); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.misses = 1
	fake.mu.Unlock()
	res, err := m.ExecuteCommand(ctx, "1", "echo a; sleep 3; echo b", ProviderSandbox, ExecOptions{})
	if err != nil || res.String("stdout") != "a\nb\n" || res.Float("exitCode") != 0 || res.Bool("timedOut") {
		t.Fatalf("long command = %v, %v", res, err)
	}
}

// A command that runs out of time, or whose caller gave up, is killed with
// everything it started.
func TestSandboxKillsCommands(t *testing.T) {
	m, fake := newSandboxManager(t)
	ctx := context.Background()
	beating := func(name string) bool {
		file := filepath.Join(fake.home, "workspace", name)
		before, _ := os.ReadFile(file)
		time.Sleep(700 * time.Millisecond)
		after, _ := os.ReadFile(file)
		return len(before) == 0 || len(after) > len(before)
	}
	command := func(name string) string {
		return "echo on; (while :; do echo x >>" + name + "; sleep 0.1; done) & wait"
	}
	res, err := m.ExecuteCommand(ctx, "1", command("one"), ProviderSandbox, ExecOptions{TimeoutMs: 1500})
	if err != nil || !res.Bool("timedOut") || !res.Bool("killed") || res.String("stdout") != "on\n" {
		t.Fatalf("timed out = %v, %v", res, err)
	}
	if beating("one") {
		t.Fatal("the command runs on after its timeout")
	}

	ctx, cancel := context.WithCancel(ctx)
	time.AfterFunc(1500*time.Millisecond, cancel)
	if _, err := m.ExecuteCommand(ctx, "1", command("two"), ProviderSandbox, ExecOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled = %v", err)
	}
	for deadline := time.Now().Add(10 * time.Second); beating("two"); {
		if time.Now().After(deadline) {
			t.Fatal("the command runs on after its caller gave up")
		}
	}
}

// NeoRouter ends sandboxes on its own: the next command runs in a new one and
// says that the old one's files are gone.
func TestSandboxThatEndedIsReplaced(t *testing.T) {
	m, fake := newSandboxManager(t)
	ctx := context.Background()
	if _, err := m.Process(ctx, "1", ProviderSandbox, map[string]any{"action": "start", "command": "sleep 60"}); err != nil {
		t.Fatal(err)
	}
	fake.end("sbx1")
	if listed, err := m.Process(ctx, "1", ProviderSandbox, map[string]any{"action": "list"}); err != nil || mustJSON(t, listed) != `{"processes":[]}` {
		t.Fatalf("list = %v, %v", listed, err)
	}
	if m.ComputerState("1", ProviderSandbox) != ComputerOff {
		t.Fatal("an ended sandbox counts as on")
	}
	if created, _ := fake.count(); created != 1 {
		t.Fatal("listing processes made a sandbox")
	}
	res, err := m.ExecuteCommand(ctx, "1", "echo ok", ProviderSandbox, ExecOptions{})
	if err != nil || res.String("stdout") != "ok\n" || res.String("note") == "" {
		t.Fatalf("replaced = %v, %v", res, err)
	}
	// Found out by the command itself.
	fake.end("sbx2")
	res, err = m.ExecuteCommand(ctx, "1", "echo ok", ProviderSandbox, ExecOptions{})
	if err != nil || res.String("stdout") != "ok\n" || res.String("note") == "" {
		t.Fatalf("replaced = %v, %v", res, err)
	}
	if res, _ = m.ExecuteCommand(ctx, "1", "echo ok", ProviderSandbox, ExecOptions{}); res.String("note") != "" {
		t.Fatalf("told twice: %v", res)
	}
}

// Without the Sandboxes extension, the right to use it, or a NeoRouter that
// has it, agents are not offered a sandbox and using one says why.
func TestSandboxRefused(t *testing.T) {
	for _, c := range []struct {
		status             int
		code, reason, says string
	}{
		{http.StatusForbidden, "EXTENSION_OFF", neorouter.RefusedOff, "Extensions"},
		{http.StatusForbidden, "SANDBOX_FORBIDDEN", neorouter.RefusedKey, "key"},
		{http.StatusNotFound, "NOT_FOUND", neorouter.RefusedUnsupported, "Update"},
	} {
		t.Run(c.reason, func(t *testing.T) {
			m, fake := newSandboxManager(t)
			ctx := context.Background()
			fake.refuse(c.status, c.code)
			if m.RunsCommands(ctx, "1", "") || m.RunsCommands(ctx, "1", ProviderSandbox) {
				t.Fatal("agents are offered commands no computer runs")
			}
			status := m.Sandbox().Status(ctx, "1")
			if status.String("refused") != c.reason || !strings.Contains(status.String("lastError"), c.says) || status.String("state") != StateStopped {
				t.Fatalf("status = %v", status.Map())
			}
			var coded *CodedError
			if _, err := m.ExecuteCommand(ctx, "1", "true", ProviderSandbox, ExecOptions{}); !errors.As(err, &coded) || coded.Status != http.StatusConflict || !strings.Contains(coded.Message, c.says) {
				t.Fatalf("command = %v", err)
			}
			// Switched on again, it works at once.
			fake.refuse(0, "")
			if _, err := m.ExecuteCommand(ctx, "1", "true", ProviderSandbox, ExecOptions{}); err != nil {
				t.Fatal(err)
			}
			if !m.RunsCommands(ctx, "1", "") {
				t.Fatal("still refused after a command worked")
			}
		})
	}
}

// A NeoRouter that is down refuses nothing: a chosen sandbox stays the default.
func TestSandboxUnreachableRouterKeepsTheChoice(t *testing.T) {
	m, fake := newSandboxManager(t)
	ctx := context.Background()
	if _, err := m.SetComputerProvider(ctx, "1", ProviderSandbox); err != nil {
		t.Fatal(err)
	}
	fake.srv.Close()
	if got := m.DefaultTarget("1").String(); got != ProviderSandbox || !m.RunsCommands(ctx, "1", "") {
		t.Fatalf("default = %q", got)
	}
	_, err := m.ExecuteCommand(ctx, "1", "true", "", ExecOptions{})
	if err == nil || strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("command = %v", err)
	}
}

// A restart of this server finds the sandbox again; another NeoRouter account
// gets one of its own and the old one is not left running.
func TestSandboxSurvivesARestartButNotAnotherAccount(t *testing.T) {
	fake := newFakeRouter(t)
	db := newTestDesktopDB(t)
	ctx := context.Background()
	run := func(m *Manager, command string) *Object {
		t.Helper()
		res, err := m.ExecuteCommand(ctx, "1", command, ProviderSandbox, ExecOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	run(fake.manager(db, fake.env()), "echo kept >file")
	env := fake.env()
	m := fake.manager(db, env)
	if status := m.Sandbox().Status(ctx, "1"); status.String("state") != StateReady {
		t.Fatalf("status after a restart = %v", status.Map())
	}
	if res := run(m, "cat file"); res.String("stdout") != "kept\n" {
		t.Fatalf("after a restart = %v", res.Map())
	}
	env["NEOROUTER_API_KEY"] = "nrt_other"
	if res := run(m, "ls"); res.String("stdout") != "" {
		t.Fatalf("other account = %v", res.Map())
	}
	if created, stopped := fake.count(); created != 2 || stopped != 1 {
		t.Fatalf("created %d, stopped %d", created, stopped)
	}
	if err := m.KillUserRuntime("1"); err != nil {
		t.Fatal(err)
	}
	if _, stopped := fake.count(); stopped != 2 {
		t.Fatal("the sandbox of a deleted account runs on")
	}
}

// Reading the devices status never waits for a sandbox being made, and one
// whose caller gave up is kept for the next command.
func TestSandboxStatusDoesNotWaitForCreation(t *testing.T) {
	m, fake := newSandboxManager(t)
	fake.creating, fake.release = make(chan struct{}, 1), make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := m.ExecuteCommand(ctx, "1", "true", ProviderSandbox, ExecOptions{})
		done <- err
	}()
	<-fake.creating
	read := make(chan string)
	go func() { read <- m.Sandbox().Status(context.Background(), "1").String("state") }()
	select {
	case state := <-read:
		if state != StateStarting {
			t.Fatalf("state = %s", state)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("status waited for the sandbox to be created")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled = %v", err)
	}
	close(fake.release)
	if _, err := m.ExecuteCommand(context.Background(), "1", "true", ProviderSandbox, ExecOptions{}); err != nil {
		t.Fatal(err)
	}
	if created, _ := fake.count(); created != 1 {
		t.Fatalf("created %d sandboxes", created)
	}
}
