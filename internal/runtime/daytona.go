package runtime

import (
	"context"
	"encoding/base64"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/daytona"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

// ProviderDaytona is a sandbox in the user's own Daytona account.
const ProviderDaytona = "daytona"

// daytonaStatusTTL is how long a read sandbox state answers Status without
// asking Daytona again; Status runs on every status push.
const daytonaStatusTTL = 15 * time.Second

// daytonaStartTimeout bounds creating or starting a sandbox.
const daytonaStartTimeout = 3 * time.Minute

// DaytonaBackend is a computer in a Daytona sandbox the user connected with
// their own API key: shell, files and background processes, no screen. One
// sandbox per user, made on first use, stopped by Daytona when idle and
// started again on the next command.
type DaytonaBackend struct {
	Store *daytona.Store
	HTTP  *http.Client

	mu    sync.Mutex
	users map[string]*daytonaUser
}

// daytonaUser is what the backend remembers about one user's sandbox.
type daytonaUser struct {
	// startMu serialises creating, starting and stopping the sandbox, which
	// can take minutes; mu guards the fields below and is only held briefly,
	// so status reads never wait for a sandbox to come up.
	startMu   sync.Mutex
	mu        sync.Mutex
	sandbox   daytona.Sandbox
	read      time.Time
	workspace string
	lastErr   string
	procs     daytonaProcs
}

func (b *DaytonaBackend) user(key string) *daytonaUser {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.users == nil {
		b.users = map[string]*daytonaUser{}
	}
	u := b.users[key]
	if u == nil {
		u = &daytonaUser{}
		b.users[key] = u
	}
	return u
}

// Forget drops what the backend remembers about the user's sandbox, after the
// connection changed or was removed.
func (b *DaytonaBackend) Forget(key string) {
	b.mu.Lock()
	delete(b.users, key)
	b.mu.Unlock()
}

func (b *DaytonaBackend) connection(ctx context.Context, key string) (daytona.Connection, error) {
	if b == nil || b.Store == nil {
		return daytona.Connection{}, daytonaUnavailable()
	}
	conn, err := b.Store.Get(ctx, userID(key))
	if err != nil {
		if err == daytona.ErrNotConnected {
			return conn, &CodedError{Message: "Daytona is not connected. Add it under Devices.", Code: "DAYTONA_NOT_CONNECTED", Status: 409}
		}
		return conn, err
	}
	return conn, nil
}

func daytonaUnavailable() error {
	return &CodedError{Message: "Daytona sandboxes are unavailable on this server.", Code: "DAYTONA_UNAVAILABLE", Status: 503}
}

// Connected reports whether the user has connected Daytona.
func (b *DaytonaBackend) Connected(ctx context.Context, key string) bool {
	_, err := b.connection(ctx, key)
	return err == nil
}

// Readiness implements computer.
func (b *DaytonaBackend) Readiness() *Object {
	return obj("ready", b != nil && b.Store != nil, "isolated", true, "managed", true, "missing", []string{})
}

// Status implements computer.
func (b *DaytonaBackend) Status(ctx context.Context, key string) *Object {
	out := obj("provider", ProviderDaytona, "isolated", true, "capabilities", []string{"shell", "files"})
	conn, err := b.connection(ctx, key)
	if err != nil {
		return out.Set("state", StateStopped).Set("connected", false)
	}
	out.Set("connected", true)
	u := b.user(key)
	u.mu.Lock()
	sb, read, lastErr := u.sandbox, u.read, u.lastErr
	u.mu.Unlock()
	if conn.SandboxID != "" && (sb.ID != conn.SandboxID || time.Since(read) > daytonaStatusTTL) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		fresh, err := conn.Client(b.HTTP).Get(ctx, conn.SandboxID)
		cancel()
		if err == nil {
			sb = fresh
			u.mu.Lock()
			u.sandbox, u.read = fresh, time.Now()
			u.mu.Unlock()
		} else if !daytona.IsNotFound(err) {
			lastErr = err.Error()
		}
	}
	state := StateStopped
	switch sb.State {
	case daytona.StateStarted:
		state = StateReady
	case "", daytona.StateStopped, daytona.StateArchived, "destroyed":
	case daytona.StateError, "build_failed":
		state = StateError
		if sb.ErrorReason != "" {
			lastErr = sb.ErrorReason
		}
	case "stopping", "archiving":
		state = StateStopping
	default:
		state = StateStarting
	}
	if sb.ID != "" {
		out.Set("sandbox", obj("id", sb.ID, "state", sb.State, "cpu", sb.CPU, "memoryGb", sb.Memory, "diskGb", sb.Disk, "region", sb.Target))
	}
	if lastErr != "" {
		out.Set("lastError", lastErr)
	}
	return out.Set("state", state)
}

// Alive implements computer: the last known state, no request.
func (b *DaytonaBackend) Alive(key string) bool {
	u := b.user(key)
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.sandbox.State == daytona.StateStarted
}

// Tracked implements computer.
func (b *DaytonaBackend) Tracked(key string) bool {
	u := b.user(key)
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.sandbox.ID != ""
}

// Wake implements computer.
func (b *DaytonaBackend) Wake(ctx context.Context, key string) error {
	_, err := b.ready(ctx, key)
	return err
}

// Prepare implements computer.
func (b *DaytonaBackend) Prepare(ctx context.Context, key string) error {
	_, err := b.ready(ctx, key)
	return err
}

// Stop implements computer: the sandbox stops and keeps its files.
func (b *DaytonaBackend) Stop(ctx context.Context, key string) {
	conn, err := b.connection(ctx, key)
	if err != nil || conn.SandboxID == "" {
		return
	}
	u := b.user(key)
	u.startMu.Lock()
	defer u.startMu.Unlock()
	u.mu.Lock()
	u.procs.clear()
	u.mu.Unlock()
	if err := conn.Client(b.HTTP).Stop(ctx, conn.SandboxID); err == nil {
		u.mu.Lock()
		u.sandbox.State, u.read = daytona.StateStopped, time.Now()
		u.mu.Unlock()
	}
}

// sandboxBox is a running sandbox and its workspace folder.
type sandboxBox struct {
	tb        *daytona.Toolbox
	workspace string
}

// ready makes sure the user's sandbox exists and runs, creating or starting
// it as needed.
func (b *DaytonaBackend) ready(ctx context.Context, key string) (sandboxBox, error) {
	conn, err := b.connection(ctx, key)
	if err != nil {
		return sandboxBox{}, err
	}
	u := b.user(key)
	client := conn.Client(b.HTTP)
	if box, ok := u.runningBox(client, conn.SandboxID); ok {
		return box, nil
	}
	u.startMu.Lock()
	defer u.startMu.Unlock()
	// Another call may have started it while this one waited.
	if box, ok := u.runningBox(client, conn.SandboxID); ok {
		return box, nil
	}
	box, err := b.start(ctx, key, conn, u)
	u.mu.Lock()
	u.lastErr = ""
	if err != nil {
		u.lastErr = err.Error()
	}
	u.mu.Unlock()
	return box, err
}

// runningBox is the sandbox as last seen, while that is fresh and running.
func (u *daytonaUser) runningBox(client *daytona.Client, sandboxID string) (sandboxBox, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if sandboxID == "" || u.sandbox.ID != sandboxID || u.sandbox.State != daytona.StateStarted || u.workspace == "" || time.Since(u.read) >= daytonaStatusTTL {
		return sandboxBox{}, false
	}
	return sandboxBox{tb: client.Toolbox(u.sandbox), workspace: u.workspace}, true
}

func (b *DaytonaBackend) start(ctx context.Context, key string, conn daytona.Connection, u *daytonaUser) (sandboxBox, error) {
	ctx, cancel := context.WithTimeout(ctx, daytonaStartTimeout)
	defer cancel()
	client := conn.Client(b.HTTP)
	var sb daytona.Sandbox
	var err error
	if conn.SandboxID != "" {
		sb, err = client.Get(ctx, conn.SandboxID)
		if err != nil && !daytona.IsNotFound(err) {
			return sandboxBox{}, err
		}
	}
	if sb.ID == "" || sb.State == "destroyed" || sb.State == "destroying" {
		// No sandbox yet, or the user deleted it in Daytona: make a new one.
		sb, err = client.Create(ctx, daytona.CreateRequest{
			Snapshot: conn.Snapshot, Target: conn.Target,
			Labels:           map[string]string{"app": "neoagent"},
			AutoStopInterval: 30,
		})
		if err != nil {
			return sandboxBox{}, err
		}
		if err := b.adopt(ctx, key, conn, sb.ID); err != nil {
			// Nobody will ever use it: delete it rather than leave it billing.
			_ = client.Delete(context.WithoutCancel(ctx), sb.ID)
			return sandboxBox{}, err
		}
		conn.SandboxID = sb.ID
		u.mu.Lock()
		u.workspace = ""
		u.mu.Unlock()
	}
	if sb.State == daytona.StateStopped || sb.State == daytona.StateArchived {
		if err := client.Start(ctx, sb.ID); err != nil {
			return sandboxBox{}, err
		}
	}
	if sb.State != daytona.StateStarted {
		if sb, err = client.WaitStarted(ctx, sb.ID); err != nil {
			return sandboxBox{}, err
		}
	}
	tb := client.Toolbox(sb)
	u.mu.Lock()
	u.sandbox, u.read = sb, time.Now()
	ws := u.workspace
	u.mu.Unlock()
	if ws == "" {
		if ws, err = setUpWorkspace(ctx, tb); err != nil {
			return sandboxBox{}, err
		}
		u.mu.Lock()
		u.workspace = ws
		u.mu.Unlock()
	}
	return sandboxBox{tb: tb, workspace: ws}, nil
}

// adopt records a new sandbox as the user's, unless the connection changed
// or was removed while it was being made.
func (b *DaytonaBackend) adopt(ctx context.Context, key string, made daytona.Connection, sandboxID string) error {
	current, err := b.connection(ctx, key)
	if err != nil {
		return err
	}
	if current != made {
		return &CodedError{Message: "The Daytona connection changed while the sandbox was being made; try again.", Code: "DAYTONA_CONNECTION_CHANGED", Status: 409}
	}
	current.SandboxID = sandboxID
	return b.Store.Put(ctx, userID(key), current)
}

// setUpWorkspace makes ~/workspace and, where the sandbox user may use sudo,
// links /home/neo/workspace to it so paths the model reads in tool results
// work in its commands too.
func setUpWorkspace(ctx context.Context, tb *daytona.Toolbox) (string, error) {
	script := `mkdir -p "$HOME/workspace" && ` +
		`{ [ -e ` + guestproto.WorkspaceDir + ` ] || { sudo -n mkdir -p ` + guestproto.Home + ` && sudo -n ln -s "$HOME/workspace" ` + guestproto.WorkspaceDir + `; } ; } >/dev/null 2>&1; ` +
		`printf '%s' "$HOME/workspace"`
	res, err := tb.Execute(ctx, "sh -c "+daytona.Quote(script), "", 30*time.Second, nil)
	if err != nil {
		return "", err
	}
	ws := strings.TrimSpace(res.Output)
	if !strings.HasPrefix(ws, "/") {
		return "", &CodedError{Message: "The Daytona sandbox did not report its home folder.", Code: "DAYTONA_WORKSPACE", Status: 502}
	}
	return ws, nil
}

// abs is the sandbox path of a workspace-relative or absolute guest path.
func (s sandboxBox) abs(p string) string {
	rel := guestproto.FromWorkspacePath(p, "")
	if strings.HasPrefix(rel, "/") {
		return path.Clean(rel)
	}
	return path.Join(s.workspace, rel)
}

// rel is the workspace-relative form of a sandbox path, or the path itself
// outside the workspace.
func (s sandboxBox) rel(p string) string {
	if p == s.workspace {
		return ""
	}
	if strings.HasPrefix(p, s.workspace+"/") {
		return p[len(s.workspace)+1:]
	}
	return p
}

// cwd maps a guest working directory onto the sandbox.
func (s sandboxBox) cwd(dir string) string {
	if dir == "" {
		return s.workspace
	}
	return s.abs(dir)
}

// ExecuteCommand implements computer.
func (b *DaytonaBackend) ExecuteCommand(ctx context.Context, key, command string, o ExecOptions) (*Object, error) {
	if o.PTY || len(o.Inputs) > 0 {
		return nil, &CodedError{Message: "A Daytona sandbox has no terminal for interactive input; start the command in the background and send input with process_manage.", Code: "DAYTONA_NO_PTY", Status: 400}
	}
	box, err := b.ready(ctx, key)
	if err != nil {
		return nil, err
	}
	timeout := 10 * time.Minute
	if o.TimeoutMs > 0 {
		timeout = time.Duration(o.TimeoutMs) * time.Millisecond
	}
	script := command
	if o.StdinInput != nil {
		script = "printf '%s' " + daytona.Quote(base64.StdEncoding.EncodeToString([]byte(*o.StdinInput))) + " | base64 -d | { " + command + "\n}"
	}
	cwd := box.cwd(o.Cwd)
	ctx, cancel := context.WithTimeout(ctx, timeout+30*time.Second)
	defer cancel()
	started := time.Now()
	res, err := box.tb.Execute(ctx, "sh -c "+daytona.Quote(script), cwd, timeout, o.Env)
	if err != nil {
		return nil, err
	}
	elapsed := time.Since(started)
	b.user(key).touch()
	return obj("exitCode", res.ExitCode, "stdout", res.Output, "stderr", "", "killed", false,
		"timedOut", elapsed >= timeout, "durationMs", elapsed.Milliseconds(), "command", command, "cwd", cwd), nil
}

func (u *daytonaUser) touch() {
	u.mu.Lock()
	u.read = time.Now()
	u.mu.Unlock()
}

// KillCommand implements computer: Daytona cannot stop a foreground command;
// it ends with its timeout.
func (b *DaytonaBackend) KillCommand(context.Context, string, any, string) (*Object, error) {
	return obj("success", false), nil
}

// OpenBrowser implements computer.
func (b *DaytonaBackend) OpenBrowser(context.Context, string) (Browser, error) {
	return nil, noDaytonaScreen()
}

// OpenDesktop implements computer.
func (b *DaytonaBackend) OpenDesktop(string) Desktop { return headless{} }

// TouchActivity implements computer: Daytona's own idle timer stops the sandbox.
func (b *DaytonaBackend) TouchActivity(string) {}

// Shutdown implements computer.
func (b *DaytonaBackend) Shutdown() {}

// Disconnect forgets the user's Daytona connection, deleting the sandbox
// first when asked.
func (b *DaytonaBackend) Disconnect(ctx context.Context, key string, deleteSandbox bool) error {
	conn, err := b.connection(ctx, key)
	if err != nil {
		return nil
	}
	if deleteSandbox && conn.SandboxID != "" {
		if err := conn.Client(b.HTTP).Delete(ctx, conn.SandboxID); err != nil {
			return err
		}
	}
	b.Forget(key)
	return b.Store.Delete(ctx, userID(key))
}

var _ computer = (*DaytonaBackend)(nil)

// DaytonaConnected reports whether the user connected a Daytona account.
func (m *Manager) DaytonaConnected(ctx context.Context, key string) bool {
	return m.daytona != nil && m.daytona.Connected(ctx, key)
}

// DaytonaConnection is the user's Daytona settings as clients see them: never
// the key itself, only its last characters.
func (m *Manager) DaytonaConnection(ctx context.Context, key string) *Object {
	out := obj("available", m.daytona != nil, "connected", false)
	if m.daytona == nil {
		return out
	}
	conn, err := m.daytona.connection(ctx, key)
	if err != nil {
		return out
	}
	hint := conn.APIKey
	if len(hint) > 4 {
		hint = hint[len(hint)-4:]
	}
	return out.Set("connected", true).Set("keyHint", hint).Set("apiUrl", conn.APIURL).Set("region", conn.Target).
		Set("snapshot", conn.Snapshot).Set("status", m.daytona.Status(ctx, key))
}

// TestDaytona checks an API key without storing it and says how long Daytona
// took to answer.
func (m *Manager) TestDaytona(ctx context.Context, conn daytona.Connection) (*Object, error) {
	if m.daytona == nil {
		return nil, daytonaUnavailable()
	}
	if strings.TrimSpace(conn.APIKey) == "" {
		return nil, &CodedError{Message: "Enter your Daytona API key.", Code: "DAYTONA_KEY_REQUIRED", Status: 400}
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	started := time.Now()
	if err := conn.Client(m.daytona.HTTP).Check(ctx); err != nil {
		return nil, err
	}
	return obj("ok", true, "latencyMs", time.Since(started).Milliseconds()), nil
}

// ConnectDaytona checks and stores the user's Daytona account. A new key
// keeps the sandbox only when it reaches the same Daytona.
func (m *Manager) ConnectDaytona(ctx context.Context, key string, conn daytona.Connection) (*Object, error) {
	if _, err := m.TestDaytona(ctx, conn); err != nil {
		return nil, err
	}
	conn.APIKey, conn.APIURL = strings.TrimSpace(conn.APIKey), strings.TrimRight(strings.TrimSpace(conn.APIURL), "/")
	warning := ""
	if old, err := m.daytona.connection(ctx, key); err == nil && old.SandboxID != "" {
		if old.APIURL == conn.APIURL && old.Target == conn.Target && old.Snapshot == conn.Snapshot {
			conn.SandboxID = old.SandboxID
		} else {
			// Another region, image or server: the next command makes a new
			// sandbox, so the old one would only cost the user money.
			if err := m.daytonaIdle(key); err != nil {
				return nil, err
			}
			if err := old.Client(m.daytona.HTTP).Delete(ctx, old.SandboxID); err != nil {
				m.o.Env.logger().Warn("Old Daytona sandbox not deleted", "user", key, "sandbox", old.SandboxID, "error", err)
				warning = "The previous sandbox (" + old.SandboxID + ") could not be deleted; remove it in the Daytona dashboard."
			}
		}
	}
	if err := m.daytona.Store.Put(ctx, userID(key), conn); err != nil {
		return nil, err
	}
	m.daytona.Forget(key)
	m.emit(key)
	m.notifyLeaseChange(key)
	out := m.DaytonaConnection(ctx, key)
	if warning != "" {
		out.Set("warning", warning)
	}
	return out, nil
}

// daytonaIdle refuses while an agent holds the Daytona sandbox.
func (m *Manager) daytonaIdle(key string) error {
	for target, lease := range m.ActiveLeases(key) {
		if target == ProviderDaytona && lease.OwnerType == "agent" {
			return &CodedError{Message: "An agent is using the Daytona sandbox; stop the run first.", Code: "COMPUTER_PROVIDER_IN_USE", Status: 409}
		}
	}
	return nil
}

// DisconnectDaytona forgets the user's Daytona account, deleting its sandbox
// when asked. A default pointing at it goes back to the cloud computer.
func (m *Manager) DisconnectDaytona(ctx context.Context, key string, deleteSandbox bool) error {
	if m.daytona == nil {
		return daytonaUnavailable()
	}
	if err := m.daytonaIdle(key); err != nil {
		return err
	}
	if err := m.daytona.Disconnect(ctx, key, deleteSandbox); err != nil {
		return err
	}
	m.ReleaseControl(key, "", ProviderDaytona)
	m.mu.Lock()
	delete(m.modes, key)
	m.mu.Unlock()
	m.emit(key)
	m.notifyLeaseChange(key)
	return nil
}
