package runtime

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/proc"
	"github.com/NeoLabs-Systems/neolabs-go/vm"

	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

const (
	displaySessionTTL = 5 * time.Minute
	controlLeaseTTL   = 35 * time.Minute
	// ProviderCloud is the user's computer on this server; ProviderLocal the
	// user's own device through the desktop companion.
	ProviderCloud = "cloud"
	ProviderLocal = "local"
	// codeRuntimeDownloadFailed is a start that could not fetch QEMU or the
	// guest image; runtimeRetryAfter is how long the computer then counts as
	// unusable before an agent may have it tried again.
	codeRuntimeDownloadFailed = "COMPUTER_RUNTIME_DOWNLOAD_FAILED"
	runtimeRetryAfter         = 10 * time.Minute
)

// ManagerOptions configure a Manager.
type ManagerOptions struct {
	// Backend runs guest computers; nil when TERMINAL_ENV=host.
	Backend *VMBackend
	// Host is the cloud computer when TERMINAL_ENV=host: this server itself.
	Host *LocalBackend
	// Local is the user's own device through the desktop app; nil without a
	// companion registry.
	Local *LocalBackend
	// Sandbox is a cloud sandbox of the user's NeoRouter; nil without the
	// NeoRouter service.
	Sandbox     *SandboxBackend
	TerminalEnv TerminalEnv
	Artifacts   ArtifactStore
	DB          *dbx.DB
	// WorkspaceRoot is the user's host workspace, imported into a new computer once.
	WorkspaceRoot func(ctx context.Context, userKey string) (string, error)
	// EmitStatus sends computer:status to the user's clients.
	EmitStatus func(userKey string, status any)
	// OnLeaseChange runs when a user's control leases change.
	OnLeaseChange func(userKey string)
	Env           Env
}

// Lease is who controls a computer: an agent run, the user or Teach Mode.
type Lease struct {
	OwnerType string
	OwnerID   string
	OwnerIDs  []string
	Provider  string
	ExpiresAt time.Time
}

// DisplaySession grants a viewer access to the user's running computer.
type DisplaySession struct {
	userKey   string
	viewOnly  bool
	expiresAt time.Time
}

// ViewOnly reports a session that may only watch.
func (d *DisplaySession) ViewOnly() bool { return d.viewOnly }

// Manager is every user's computer: provider choice, control leases, display
// sessions, start and stop, and access to its shell, browser and desktop.
type Manager struct {
	o       ManagerOptions
	backend *VMBackend
	cloud   computer
	local   *LocalBackend
	sandbox *SandboxBackend

	mu          sync.Mutex
	leases      map[string]*Lease
	displays    map[string]*DisplaySession
	startups    map[string]chan struct{}
	modes       map[string]string
	lastEmitted map[string]string
	// keepAwake reports a user whose cloud computer runs work that must
	// outlast idle time, such as a background job an agent waits on.
	keepAwake func(key string) bool
}

// NewManager creates the manager.
func NewManager(o ManagerOptions) *Manager {
	m := &Manager{o: o, backend: o.Backend, local: o.Local, sandbox: o.Sandbox, leases: map[string]*Lease{}, displays: map[string]*DisplaySession{}, startups: map[string]chan struct{}{}, modes: map[string]string{}, lastEmitted: map[string]string{}}
	switch {
	case o.Backend != nil:
		m.cloud = o.Backend
	case o.Host != nil:
		m.cloud = o.Host
	}
	if m.backend != nil {
		m.backend.IdleProtected = func(key string) bool { return m.ControlLease(key, ProviderCloud) != nil || m.keptAwake(key) }
		// A viewer of a stopped computer watches an address that no longer
		// answers; dropping its session makes the page reconnect.
		m.backend.vm.OnStopped(func(key string) { m.RevokeDisplaySessions(key) })
	}
	return m
}

// SetKeepAwake installs what keeps a user's idle cloud computer running.
func (m *Manager) SetKeepAwake(keep func(key string) bool) {
	m.mu.Lock()
	m.keepAwake = keep
	m.mu.Unlock()
}

func (m *Manager) keptAwake(key string) bool {
	m.mu.Lock()
	keep := m.keepAwake
	m.mu.Unlock()
	return keep != nil && keep(key)
}

// Computer states as ComputerState reports them.
const (
	// ComputerOn answers process requests without being started.
	ComputerOn = "on"
	// ComputerOff is stopped; the processes it ran went with it.
	ComputerOff = "off"
	// ComputerAway is a person's device out of reach for now; what it runs
	// may still be running.
	ComputerAway = "away"
)

// ComputerState says how the computer a target names is doing, without
// starting it.
func (m *Manager) ComputerState(key, deviceTarget string) string {
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return ComputerOff
	}
	if c.Alive(key) {
		return ComputerOn
	}
	if _, device := c.(*LocalBackend); device {
		return ComputerAway
	}
	return ComputerOff
}

// FilesReachable reports whether a computer answers file requests as it is,
// without being started. The server's own machine always does.
func (m *Manager) FilesReachable(key, deviceTarget string) bool {
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return false
	}
	if l, device := c.(*LocalBackend); device && l.Host != nil {
		return true
	}
	return c.Alive(key)
}

// Backend is the guest backend, or nil.
func (m *Manager) Backend() *VMBackend { return m.backend }

func unavailable() error {
	return &CodedError{Message: "Computer runtime is unavailable.", Code: "COMPUTER_RUNTIME_UNAVAILABLE", Status: 503}
}

// Settings are the runtime settings reported to admins.
func (m *Manager) Settings() *omap {
	s := RuntimeSettings(string(m.o.TerminalEnv))
	out := obj("runtime_profile", s.RuntimeProfile, "computer_backend", "unified", "android_backend", "host", "mcp_backend", "host-remote", "runtime_backend", s.RuntimeBackend)
	return out
}

// DefaultTarget is the user's default computer target ("cloud", "sandbox", "local", or "local:<deviceId>").
func (m *Manager) DefaultTarget(key string) Target {
	m.mu.Lock()
	cached, ok := m.modes[key]
	m.mu.Unlock()
	target := Target{Provider: ProviderCloud}
	if ok {
		if t, err := ParseTarget(cached); err == nil && !t.IsZero() {
			target = t
		}
	} else if m.o.DB != nil && (m.local != nil || m.sandbox != nil) {
		var stored string
		err := m.o.DB.R.QueryRow(`SELECT value FROM user_settings WHERE user_id = ? AND key = 'computer_provider'`, key).Scan(&stored)
		if t, err := ParseTarget(stored); err == nil && (t.IsLocal() || t.IsSandbox()) {
			target = t
		}
		// A read that failed says nothing about the user's choice.
		if err == nil || errors.Is(err, sql.ErrNoRows) {
			m.mu.Lock()
			m.modes[key] = target.String()
			m.mu.Unlock()
		}
	}
	if target.IsLocal() && target.DeviceID != "" && m.local != nil && m.local.Registry != nil {
		if d := m.local.Registry.Device(context.Background(), userID(key), target.DeviceID); d == nil || d.RevokedAt != nil {
			return Target{Provider: ProviderCloud}
		}
	}
	if target.IsSandbox() && !m.sandbox.Connected(context.Background(), key) {
		return Target{Provider: ProviderCloud}
	}
	return target
}

// ClearDefaultIfDevice resets the user's default computer to cloud if it was pinned to deviceID.
func (m *Manager) ClearDefaultIfDevice(ctx context.Context, key, deviceID string) {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return
	}
	m.mu.Lock()
	cached := m.modes[key]
	m.mu.Unlock()
	pinned := ProviderLocal + ":" + deviceID
	needsReset := cached == pinned
	if !needsReset && m.o.DB != nil {
		var stored string
		_ = m.o.DB.R.QueryRowContext(ctx, `SELECT value FROM user_settings WHERE user_id = ? AND key = 'computer_provider'`, key).Scan(&stored)
		needsReset = stored == pinned
	}
	if !needsReset {
		return
	}
	if m.o.DB != nil {
		_, _ = m.o.DB.W.ExecContext(ctx, `INSERT INTO user_settings (user_id, key, value) VALUES (?, 'computer_provider', ?)
       ON CONFLICT(user_id, key) DO UPDATE SET value = excluded.value`, key, ProviderCloud)
	}
	m.mu.Lock()
	m.modes[key] = ProviderCloud
	m.mu.Unlock()
	m.emit(key)
	m.notifyLeaseChange(key)
}

// ComputerProvider is the kind of the user's default computer (DefaultTarget).
func (m *Manager) ComputerProvider(key string) string {
	return m.DefaultTarget(key).Provider
}

func localUnavailable() error {
	return &CodedError{Message: "Local computer control is unavailable on this server.", Code: "LOCAL_COMPUTER_UNAVAILABLE", Status: 503}
}

// ResolveTarget parses and validates a computer target, falling back to the user's default when empty.
func (m *Manager) ResolveTarget(key, override string) (Target, error) {
	t, err := ParseTarget(override)
	if err != nil {
		return Target{}, err
	}
	if t.IsZero() {
		t = m.DefaultTarget(key)
	}
	if t.IsLocal() && m.local == nil {
		return Target{}, localUnavailable()
	}
	if t.IsSandbox() && m.sandbox == nil {
		return Target{}, sandboxUnavailable()
	}
	return t, nil
}

// ResolveProvider validates an explicit device target and returns its provider ("cloud", "sandbox" or "local").
func (m *Manager) ResolveProvider(key, override string) (string, error) {
	t, err := m.ResolveTarget(key, override)
	if err != nil {
		return "", err
	}
	return t.Provider, nil
}

// computerFor is the computer a request goes to.
func (m *Manager) computerFor(key, deviceTarget string) (computer, Target, error) {
	t, err := m.ResolveTarget(key, deviceTarget)
	if err != nil {
		return nil, Target{}, err
	}
	c := m.computerOf(t)
	if c == nil {
		return nil, t, unavailable()
	}
	return c, t, nil
}

// computerOf is the computer behind a resolved target, or nil.
func (m *Manager) computerOf(t Target) computer {
	switch {
	case t.IsLocal():
		return m.local.On(t.DeviceID)
	case t.IsSandbox():
		if m.sandbox == nil {
			return nil
		}
		return m.sandbox
	case m.cloud == nil:
		return nil
	}
	return m.cloud
}

// SetComputerProvider stores the user's default computer ("cloud", "sandbox", "local", or "local:<deviceId>").
func (m *Manager) SetComputerProvider(ctx context.Context, key, provider string) (*omap, error) {
	t, err := ParseTarget(provider)
	if err != nil || t.IsZero() {
		return nil, &CodedError{Message: "Computer provider must be cloud, sandbox, local, or local:<deviceId>.", Code: "INVALID_DEVICE_TARGET", Status: 400}
	}
	if t.IsLocal() && m.local == nil {
		return nil, localUnavailable()
	}
	if t.IsSandbox() {
		if _, err := m.sandbox.find(ctx, key); err != nil {
			return nil, err
		}
	}
	if t.IsLocal() && t.DeviceID != "" && m.local != nil && m.local.Registry != nil {
		d := m.local.Registry.Device(ctx, userID(key), t.DeviceID)
		if d == nil {
			return nil, &CodedError{Message: fmt.Sprintf("Device %q was not found.", t.DeviceID), Code: "DEVICE_NOT_FOUND", Status: 404}
		}
		if d.RevokedAt != nil {
			return nil, &CodedError{Message: fmt.Sprintf("%s has been revoked.", d.Label), Code: "DEVICE_REVOKED", Status: 403}
		}
	}
	for _, lease := range m.ActiveLeases(key) {
		if lease.OwnerType == "agent" || lease.OwnerType == "teach" {
			return nil, &CodedError{Message: fmt.Sprintf("Cannot switch computers while %s control is active on the %s.", lease.OwnerType, strings.ToLower(computerLabel(lease.Provider))), Code: "COMPUTER_PROVIDER_IN_USE", Status: 409}
		}
	}
	canonical := t.String()
	if m.o.DB != nil {
		if _, err := m.o.DB.W.ExecContext(ctx, `INSERT INTO user_settings (user_id, key, value) VALUES (?, 'computer_provider', ?)
       ON CONFLICT(user_id, key) DO UPDATE SET value = excluded.value`, key, canonical); err != nil {
			return nil, err
		}
	}
	if t.IsLocal() && t.DeviceID != "" && m.local != nil && m.local.Registry != nil {
		_ = m.local.Registry.SetSelectedDeviceID(ctx, userID(key), t.DeviceID)
	}
	m.mu.Lock()
	m.modes[key] = canonical
	m.mu.Unlock()
	m.ReleaseControl(key, "", "")
	m.RevokeDisplaySessions(key)
	m.emit(key)
	m.notifyLeaseChange(key)
	return m.Status(key, "")
}

func computerLabel(provider string) string {
	if provider == ProviderLocal || strings.HasPrefix(provider, ProviderLocal+":") {
		return "Local computer"
	}
	if provider == ProviderSandbox {
		return "Sandbox"
	}
	return "Cloud computer"
}

// CloudWorkspaceLocal reports whether plain workspace file operations for this
// target should run directly against the server's per-user workspace rather
// than booting or downloading a cloud VM runtime.
func (m *Manager) CloudWorkspaceLocal(key, deviceTarget string) bool {
	t, err := m.ResolveTarget(key, deviceTarget)
	if err != nil || t.Provider != ProviderCloud {
		return false
	}
	if m.backend == nil || m.backend.Alive(key) {
		return false
	}
	if q, ok := m.backend.vm.(interface{ Installed() bool }); ok && !q.Installed() {
		return true
	}
	return !m.cloudRuns(key)
}

// cloudRuns reports whether the user's cloud computer runs or can be started.
// Nothing remembers a failed download but the status of the failed start, so
// starting it from the devices page tries again at any time.
func (m *Manager) cloudRuns(key string) bool {
	if m.cloud == nil {
		return false
	}
	if m.cloud.Alive(key) {
		return true
	}
	if !m.cloud.Readiness().Bool("ready") {
		return false
	}
	st := m.cloud.Status(context.Background(), key)
	if st.String("errorCode") != codeRuntimeDownloadFailed {
		return true
	}
	failedAt, err := time.Parse(time.RFC3339, st.String("failedAt"))
	return err != nil || time.Since(failedAt) >= runtimeRetryAfter
}

// RunsCommands reports whether an agent has a computer for commands, code and
// the browser: the one its run uses, or another of the user's it can name.
func (m *Manager) RunsCommands(ctx context.Context, key, deviceTarget string) bool {
	t, err := m.ResolveTarget(key, deviceTarget)
	if err != nil || t.IsLocal() || m.cloudRuns(key) || m.sandbox.Usable(ctx, key) {
		return true
	}
	reg := m.LocalRegistry()
	return reg != nil && slices.ContainsFunc(reg.ListDevices(ctx, userID(key)), func(d desktop.Device) bool {
		return d.RevokedAt == nil && d.Online && d.Can("shell")
	})
}

// HasDesktop reports whether the target computer can provide an interactive
// desktop right now (without downloading a missing VM runtime).
func (m *Manager) HasDesktop(key, deviceTarget string) bool {
	t, err := m.ResolveTarget(key, deviceTarget)
	if err != nil {
		return false
	}
	if t.Provider == ProviderCloud && m.CloudWorkspaceLocal(key, deviceTarget) {
		return false
	}
	c := m.computerOf(t)
	if c == nil {
		return false
	}
	st := c.Status(context.Background(), key)
	if st == nil {
		return false
	}
	if raw, ok := st.Get("capabilities"); ok {
		if caps, ok := raw.([]string); ok {
			return contains(caps, "desktop")
		}
	}
	return false
}

// EmitStatus sends the user's computer status to their clients.
func (m *Manager) EmitStatus(key string) { m.emit(key) }

func (m *Manager) emit(key string) {
	if key == "" || m.o.EmitStatus == nil {
		return
	}
	status, err := m.Status(key, "")
	if err != nil {
		return
	}
	if encoded, err := json.Marshal(status); err == nil {
		sig := string(encoded)
		m.mu.Lock()
		if m.lastEmitted[key] == sig {
			m.mu.Unlock()
			return
		}
		m.lastEmitted[key] = sig
		m.mu.Unlock()
	}
	m.o.EmitStatus(key, status)
}

func (m *Manager) notifyLeaseChange(key string) {
	if key != "" && m.o.OnLeaseChange != nil {
		m.o.OnLeaseChange(key)
	}
}

func (m *Manager) statusOf(key string, t Target) *omap {
	c := m.computerOf(t)
	if c == nil {
		return obj("state", StateStopped, "capabilities", []string{}, "readiness", nil)
	}
	return c.Status(context.Background(), key)
}

// Status is the user's computer as clients see it.
func (m *Manager) Status(key, deviceTarget string) (*omap, error) {
	t, err := m.ResolveTarget(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	status := m.statusOf(key, t).Clone()
	lease := m.ControlLease(key, t.String())
	state := status.String("state")
	if state == StateReady && lease != nil {
		switch lease.OwnerType {
		case "teach":
			state = "teaching"
		case "agent":
			state = "agent_control"
		default:
			state = "user_control"
		}
	}
	var control any
	if lease != nil {
		control = obj("ownerType", lease.OwnerType, "ownerId", lease.OwnerID, "ownerIds", append([]string{}, lease.OwnerIDs...), "provider", lease.Provider, "expiresAt", lease.ExpiresAt.UnixMilli())
	}
	def := m.DefaultTarget(key)
	return status.
		Set("provider", t.Provider).
		Set("deviceTarget", t.String()).
		Set("defaultProvider", def.Provider).
		Set("defaultTarget", def.String()).
		Set("providers", obj("cloud", obj("available", true), "local", obj("available", m.local != nil, "connected", m.local != nil && m.local.connected(key)),
			ProviderSandbox, obj("available", m.sandbox != nil, "connected", m.sandbox.Connected(context.Background(), key)))).
		Set("state", state).
		Set("control", control), nil
}

// CapabilitySnapshot is what the agent's computer offers right now.
func (m *Manager) CapabilitySnapshot(key, deviceTarget string) (*omap, error) {
	t, err := m.ResolveTarget(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	compStatus := m.statusOf(key, t)
	active, c := backendName(t), m.computerOf(t)
	tracked := c != nil && c.Tracked(key)
	return obj(
		"computer", compStatus,
		"browser", obj("activeBackend", active, "vmInitialized", tracked),
		"desktop", compStatus,
		"android", obj("initialized", false, "status", nil),
	), nil
}

// EnsureDisplay boots the computer far enough to show its screen. Viewing must
// not re-run startup, which would restart X and close the user's tabs.
func (m *Manager) EnsureDisplay(ctx context.Context, key, deviceTarget string) (*omap, error) {
	m.emit(key)
	defer m.emit(key)
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	if err := c.Wake(ctx, key); err != nil {
		return nil, err
	}
	return m.Status(key, deviceTarget)
}

// EnsureComputer starts the computer and brings up its desktop session,
// repairing it when the guest reports it down.
func (m *Manager) EnsureComputer(ctx context.Context, key, deviceTarget string) (*omap, error) {
	m.emit(key)
	defer m.emit(key)
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	if err := c.Prepare(ctx, key); err != nil {
		return nil, err
	}
	// Only a guest has a Linux desktop session to bring up; a person's own
	// machine is already sitting in one and must not be "repaired".
	b, isGuest := c.(*VMBackend)
	if isGuest && contains(b.vm.Capabilities(), "desktop") {
		session := b.vm.Instance(key)
		ensured, err := b.RequestGuest(ctx, key, http.MethodPost, "/desktop/ensure", map[string]any{}, RequestOptions{Timeout: 3 * time.Minute})
		if err != nil {
			m.o.Env.logger().Warn("Desktop ensure endpoint failed", "user", key, "error", err)
			ensured = obj("available", false, "error", err.Error())
		}
		if ensured.Bool("available") {
			if session != nil {
				session.SetDesktop(obj("available", true, "error", nil))
			}
		} else {
			fallback := ensured.String("error")
			repaired, err := b.ExecuteCommand(ctx, key, GuestDesktopRepairCommand(), ExecOptions{TimeoutMs: float64(10 * time.Minute / time.Millisecond)})
			var summary *omap
			if err != nil {
				msg := err.Error()
				if msg == "" {
					msg = fallback
				}
				summary = SummarizeDesktopRepairOutput("", "", msg)
			} else {
				summary = SummarizeDesktopRepairOutput(repaired.String("stdout"), repaired.String("stderr"), "The Linux graphical session is not running.")
			}
			if session != nil {
				session.SetDesktop(summary)
			}
			if !summary.Bool("available") {
				m.o.Env.logger().Warn("Desktop repair failed", "user", key, "error", summary.String("error"))
			}
		}
		if session != nil {
			if ms, first := session.RecordStartup(); first && session.DirectBoot && ms >= startupTargetMs {
				m.o.Env.logger().Warn("Startup SLA exceeded", "user", key, "ms", ms)
			}
		}
	}
	return m.Status(key, deviceTarget)
}

// Start shows the computer at once and finishes its startup in the background.
func (m *Manager) Start(ctx context.Context, key, deviceTarget string) (*omap, error) {
	status, err := m.EnsureDisplay(ctx, key, deviceTarget)
	if err != nil {
		return nil, err
	}
	m.queueStartup(key, deviceTarget)
	return status, nil
}

func (m *Manager) queueStartup(key, deviceTarget string) {
	c, t, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return
	}
	jobKey := key + ":" + t.String()
	m.mu.Lock()
	if _, running := m.startups[jobKey]; running {
		m.mu.Unlock()
		return
	}
	done := make(chan struct{})
	m.startups[jobKey] = done
	m.mu.Unlock()
	go func() {
		defer func() {
			m.mu.Lock()
			delete(m.startups, jobKey)
			m.mu.Unlock()
			close(done)
		}()
		ctx := context.Background()
		guest, isGuest := c.(*VMBackend)
		if isGuest && !guest.Alive(key) {
			return
		}
		if _, err := m.EnsureComputer(ctx, key, deviceTarget); err != nil {
			m.o.Env.logger().Warn("Computer startup completion failed", "user", key, "error", err)
			return
		}
		if isGuest {
			if !guest.Alive(key) {
				return
			}
			if err := m.migrateWorkspace(ctx, key); err != nil {
				m.o.Env.logger().Warn("Workspace import failed", "user", key, "error", err)
			}
			if !guest.Alive(key) {
				return
			}
		}
		m.emit(key)
	}()
}

// migrateWorkspace copies the user's host workspace into a new computer once.
func (m *Manager) migrateWorkspace(ctx context.Context, key string) error {
	if m.o.WorkspaceRoot == nil {
		return nil
	}
	session := m.backend.vm.Instance(key)
	if session == nil || session.InstanceDir == "" {
		return nil
	}
	marker := filepath.Join(session.InstanceDir, "workspace-migration.json")
	if fileExists(marker) {
		return nil
	}
	root, err := m.o.WorkspaceRoot(ctx, key)
	if err != nil {
		return err
	}
	archive := filepath.Join(session.InstanceDir, fmt.Sprintf("workspace-import-%d.tar.gz", os.Getpid()))
	defer os.Remove(archive)
	res, err := proc.Run(ctx, 30*time.Minute, proc.Spec{Path: "tar", Args: []string{"-czf", archive, "-C", root, "."}}, 64*1024)
	if err != nil {
		return err
	}
	if res.Code != 0 {
		msg := strings.TrimSpace(res.Stderr)
		if msg == "" {
			msg = fmt.Sprintf("Workspace archive failed with exit %d.", res.Code)
		}
		return errors.New(msg)
	}
	digest, err := hashFile(archive, sha256.New())
	if err != nil {
		return err
	}
	imported, err := m.backend.ImportWorkspaceArchive(ctx, key, archive, digest)
	if err != nil {
		return err
	}
	if imported.String("sha256") != digest {
		return errors.New("Workspace migration did not return the verified checksum.")
	}
	entries := imported.Float("entries")
	raw, _ := json.MarshalIndent(map[string]any{"migratedAt": isoNow(), "sha256": digest, "entries": entries}, "", "  ")
	return writePrivate(marker, string(raw)+"\n")
}

// Stop releases control, closes viewers and stops the computer.
func (m *Manager) Stop(ctx context.Context, key, deviceTarget string) (*omap, error) {
	c, t, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	m.ReleaseControl(key, "", t.String())
	m.RevokeDisplaySessions(key)
	c.Stop(ctx, key)
	status, err := m.Status(key, deviceTarget)
	m.emit(key)
	return status, err
}

// ExecuteCommand runs a shell command on the user's computer.
func (m *Manager) ExecuteCommand(ctx context.Context, key, command, deviceTarget string, o ExecOptions) (*Object, error) {
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	return c.ExecuteCommand(ctx, key, command, o)
}

// ExecuteCLICommand is ExecuteCommand tagged with the backend that ran it.
func (m *Manager) ExecuteCLICommand(ctx context.Context, key, command, deviceTarget string, o ExecOptions) (*Object, error) {
	result, err := m.ExecuteCommand(ctx, key, command, deviceTarget, o)
	if err != nil {
		return nil, err
	}
	t, _ := m.ResolveTarget(key, deviceTarget)
	return result.Clone().Set("backend", backendName(t)), nil
}

// backendName tags what ran a command or drives a browser.
func backendName(t Target) string {
	switch {
	case t.IsLocal():
		return "local-computer"
	case t.IsSandbox():
		return "sandbox"
	}
	return "cloud-computer"
}

// KillCommand stops a running command.
func (m *Manager) KillCommand(ctx context.Context, key string, pid any, reason, deviceTarget string) (*Object, error) {
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	return c.KillCommand(ctx, key, pid, reason)
}

// Process manages the background processes of the user's computer.
func (m *Manager) Process(ctx context.Context, key, deviceTarget string, req map[string]any) (*Object, error) {
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	return c.Process(ctx, key, req)
}

// GuestHostAddress is how the user's guest computer reaches this server; ""
// when commands run on a person's own machine.
func (m *Manager) GuestHostAddress() string {
	if m.backend == nil {
		return ""
	}
	return m.backend.vm.GuestHostAddress()
}

// Browser is the browser of the user's computer.
func (m *Manager) Browser(ctx context.Context, key, deviceTarget string) (Browser, error) {
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	return c.OpenBrowser(ctx, key)
}

// Desktop is the desktop of the user's computer.
func (m *Manager) Desktop(key, deviceTarget string) (Desktop, error) {
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	return c.OpenDesktop(key), nil
}

// Sandbox is the sandbox computer, or nil.
func (m *Manager) Sandbox() *SandboxBackend { return m.sandbox }

// KillUserRuntime stops an erased account's computer and deletes its disk.
// Local devices keep no server-side state.
func (m *Manager) KillUserRuntime(key string) error {
	if m.backend != nil {
		m.backend.vm.Kill(key)
		m.backend.vm.RemoveUserData(key)
	}
	if m.sandbox != nil {
		m.sandbox.Erase(context.Background(), key)
	}
	return nil
}

// HasVM reports a running computer.
func (m *Manager) HasVM(key string) bool { return m.backend != nil && m.backend.vm.Alive(key) }

// RunningGuest is the agent of a running computer, never booting one.
func (m *Manager) RunningGuest(key string) (baseURL, token string, ok bool) {
	if m.backend == nil {
		return "", "", false
	}
	return m.backend.RunningGuest(key)
}

// GuestReady reports whether the computer's agent answers now.
func (m *Manager) GuestReady(ctx context.Context, key string, timeout time.Duration) bool {
	return m.backend != nil && m.backend.GuestReady(ctx, key, timeout)
}

// RequestComputer sends one request to the user's guest agent.
func (m *Manager) RequestComputer(ctx context.Context, key, method, path string, body any, deviceTarget string, o RequestOptions) (*Object, error) {
	c, _, err := m.computerFor(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	return c.RequestGuest(ctx, key, method, path, body, o)
}

func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// CreateDisplaySession hands out a short-lived token for the noVNC viewer.
func (m *Manager) CreateDisplaySession(key, deviceTarget string) (*omap, error) {
	t, err := m.ResolveTarget(key, deviceTarget)
	if err != nil {
		return nil, err
	}
	if t.IsLocal() {
		if !m.local.On(t.DeviceID).connected(key) {
			return nil, &CodedError{Message: "This device is not connected to NeoAgent.", Code: "LOCAL_COMPUTER_NOT_CONNECTED", Status: 409}
		}
		return obj("provider", ProviderLocal, "deviceTarget", t.String(), "local", true, "viewUrl", nil, "viewOnly", false), nil
	}
	if t.IsSandbox() {
		return nil, noSandboxScreen()
	}
	if _, ok := m.DisplayTarget(key); !ok {
		return nil, &CodedError{Message: "Cloud computer display is not running.", Code: "COMPUTER_DISPLAY_UNAVAILABLE", Status: 409}
	}
	lease := m.ControlLease(key, ProviderCloud)
	viewOnly := lease == nil || lease.OwnerType == "agent"
	token := randomToken()
	expires := time.Now().Add(displaySessionTTL)
	m.mu.Lock()
	m.purgeDisplaysLocked()
	// The session grants whichever computer the user has running, never an
	// address: a restarted computer listens somewhere else.
	m.displays[token] = &DisplaySession{userKey: key, viewOnly: viewOnly, expiresAt: expires}
	m.mu.Unlock()
	return obj(
		"token", token,
		"expiresAt", isoTime(expires),
		"viewUrl", "/api/computer/display/"+token,
		"websocketPath", "/api/computer/display-ws?token="+token,
		"viewOnly", viewOnly,
	), nil
}

// DisplayTarget is where the user's live computer serves its screen.
func (m *Manager) DisplayTarget(key string) (vm.Address, bool) {
	if m.backend == nil || !m.backend.vm.Alive(key) {
		return vm.Address{}, false
	}
	s := m.backend.vm.Instance(key)
	if s == nil || s.Display.IsZero() {
		return vm.Address{}, false
	}
	return s.Display, true
}

// ResolveDisplaySession returns the user's live display session for token.
func (m *Manager) ResolveDisplaySession(key, token string) *DisplaySession {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.purgeDisplaysLocked()
	s := m.displays[token]
	if s == nil || s.userKey != key {
		return nil
	}
	return s
}

// DisplaySessionActive reports whether session is still the one for token.
func (m *Manager) DisplaySessionActive(key, token string, session *DisplaySession) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	current := m.displays[token]
	return current != nil && current == session && current.userKey == key
}

// TouchDisplaySession keeps a session alive while frames flow.
func (m *Manager) TouchDisplaySession(session *DisplaySession) {
	if session == nil {
		return
	}
	m.mu.Lock()
	session.expiresAt = time.Now().Add(displaySessionTTL)
	m.mu.Unlock()
}

// TouchComputerActivity records use and extends the control lease.
func (m *Manager) TouchComputerActivity(key string) {
	if m.cloud != nil {
		m.cloud.TouchActivity(key)
	}
	m.mu.Lock()
	if lease := m.leases[key+":"+ProviderCloud]; lease != nil {
		lease.ExpiresAt = time.Now().Add(controlLeaseTTL)
	}
	m.mu.Unlock()
}

// RevokeDisplaySessions closes every viewer of the user's computer.
func (m *Manager) RevokeDisplaySessions(key string) {
	m.mu.Lock()
	m.revokeDisplaysLocked(key)
	m.mu.Unlock()
}

func (m *Manager) revokeDisplaysLocked(key string) {
	for token, s := range m.displays {
		if s.userKey == key {
			delete(m.displays, token)
		}
	}
}

func (m *Manager) purgeDisplaysLocked() {
	now := time.Now()
	for token, s := range m.displays {
		if !s.expiresAt.After(now) {
			delete(m.displays, token)
		}
	}
}

func leaseKey(key, canonicalTarget string) string { return key + ":" + canonicalTarget }

func (m *Manager) leaseTarget(key, target string) string {
	if t, err := ParseTarget(target); err == nil && !t.IsZero() {
		return t.String()
	}
	return m.DefaultTarget(key).String()
}

// ActiveLeases returns a snapshot of all live control leases for the user,
// keyed by canonical target ("cloud", "sandbox", "local", or "local:<deviceId>").
func (m *Manager) ActiveLeases(key string) map[string]*Lease {
	prefix := key + ":"
	now := time.Now()
	out := map[string]*Lease{}
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, lease := range m.leases {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		target := strings.TrimPrefix(k, prefix)
		if !lease.ExpiresAt.After(now) {
			delete(m.leases, k)
			if target == ProviderCloud {
				m.revokeDisplaysLocked(key)
			}
			continue
		}
		copied := *lease
		copied.OwnerIDs = append([]string{}, lease.OwnerIDs...)
		out[target] = &copied
	}
	return out
}

// AcquireControl gives the computer to an owner. An agent may take over from
// the user; anything else conflicts with a different owner type.
func (m *Manager) AcquireControl(key, ownerType, ownerID, provider string) (*omap, error) {
	target := m.leaseTarget(key, provider)
	ownerType = strings.TrimSpace(ownerType)
	ownerID = strings.TrimSpace(ownerID)
	if (ownerType != "agent" && ownerType != "user" && ownerType != "teach") || ownerID == "" {
		return nil, errors.New("A valid computer control owner is required.")
	}
	existing := m.ControlLease(key, target)
	agentOverUser := existing != nil && ownerType == "agent" && existing.OwnerType == "user"
	if existing != nil && existing.OwnerType != ownerType && !agentOverUser {
		return nil, &CodedError{Message: fmt.Sprintf("%s is controlled by %s.", computerLabel(target), existing.OwnerType), Code: "COMPUTER_CONTROL_CONFLICT", Status: 409}
	}
	if existing != nil && existing.OwnerType != "agent" && existing.OwnerID != ownerID && !agentOverUser {
		return nil, &CodedError{Message: fmt.Sprintf("%s is controlled by %s.", computerLabel(target), existing.OwnerType), Code: "COMPUTER_CONTROL_CONFLICT", Status: 409}
	}
	sameType := existing != nil && existing.OwnerType == ownerType
	var ids []string
	if sameType {
		for _, id := range existing.OwnerIDs {
			if id != ownerID {
				ids = append(ids, id)
			}
		}
	}
	ids = append(ids, ownerID)
	lease := &Lease{OwnerType: ownerType, OwnerID: ownerID, OwnerIDs: ids, Provider: target, ExpiresAt: time.Now().Add(controlLeaseTTL)}
	m.mu.Lock()
	if !sameType && target == ProviderCloud {
		m.revokeDisplaysLocked(key)
	}
	m.leases[leaseKey(key, target)] = lease
	m.mu.Unlock()
	if existing == nil || existing.OwnerType != ownerType || existing.OwnerID != ownerID {
		m.emit(key)
		m.notifyLeaseChange(key)
	}
	return obj("ownerType", ownerType, "ownerId", ownerID, "ownerIds", append([]string{}, ids...), "provider", target, "expiresAt", isoTime(lease.ExpiresAt)), nil
}

// ControlLease is the live lease of the user's computer, or nil.
func (m *Manager) ControlLease(key, provider string) *Lease {
	target := m.leaseTarget(key, provider)
	m.mu.Lock()
	defer m.mu.Unlock()
	k := leaseKey(key, target)
	lease := m.leases[k]
	if lease == nil {
		return nil
	}
	if !lease.ExpiresAt.After(time.Now()) {
		delete(m.leases, k)
		if target == ProviderCloud {
			m.revokeDisplaysLocked(key)
		}
		return nil
	}
	copied := *lease
	copied.OwnerIDs = append([]string{}, lease.OwnerIDs...)
	return &copied
}

// ReleaseControl frees the computer: all owners when ownerID is empty, or one.
// An empty provider releases all of the user's leases.
func (m *Manager) ReleaseControl(key, ownerID, provider string) bool {
	prefix := key + ":"
	var keys []string
	released := false
	m.mu.Lock()
	if provider != "" {
		keys = []string{leaseKey(key, m.leaseTarget(key, provider))}
	} else {
		for k := range m.leases {
			if strings.HasPrefix(k, prefix) {
				keys = append(keys, k)
			}
		}
	}
	for _, k := range keys {
		lease := m.leases[k]
		if lease == nil {
			continue
		}
		target := strings.TrimPrefix(k, prefix)
		if ownerID == "" {
			delete(m.leases, k)
			if target == ProviderCloud {
				m.revokeDisplaysLocked(key)
			}
			released = true
			continue
		}
		var rest []string
		found := false
		for _, id := range lease.OwnerIDs {
			if id == ownerID {
				found = true
			} else {
				rest = append(rest, id)
			}
		}
		if !found {
			continue
		}
		released = true
		if len(rest) == 0 {
			delete(m.leases, k)
			if target == ProviderCloud {
				m.revokeDisplaysLocked(key)
			}
			continue
		}
		lease.OwnerIDs = rest
		lease.OwnerID = rest[len(rest)-1]
	}
	m.mu.Unlock()
	if released {
		m.emit(key)
		m.notifyLeaseChange(key)
	}
	return released
}

// ReleaseOwner frees every lease held by ownerID across all targets and users
// (for example, when an agent run ends).
func (m *Manager) ReleaseOwner(ownerID string) bool {
	ownerID = strings.TrimSpace(ownerID)
	if ownerID == "" {
		return false
	}
	affected := map[string]bool{}
	m.mu.Lock()
	for k, lease := range m.leases {
		if lease == nil {
			continue
		}
		var rest []string
		found := false
		for _, id := range lease.OwnerIDs {
			if id == ownerID {
				found = true
			} else {
				rest = append(rest, id)
			}
		}
		if !found {
			continue
		}
		userKey, target, _ := strings.Cut(k, ":")
		affected[userKey] = true
		if len(rest) == 0 {
			delete(m.leases, k)
			if target == ProviderCloud {
				m.revokeDisplaysLocked(userKey)
			}
			continue
		}
		lease.OwnerIDs = rest
		lease.OwnerID = rest[len(rest)-1]
	}
	m.mu.Unlock()
	for userKey := range affected {
		m.emit(userKey)
		m.notifyLeaseChange(userKey)
	}
	return len(affected) > 0
}

// Shutdown stops every computer.
func (m *Manager) Shutdown() {
	m.mu.Lock()
	m.displays = map[string]*DisplaySession{}
	m.leases = map[string]*Lease{}
	m.mu.Unlock()
	if m.cloud != nil {
		m.cloud.Shutdown()
	}
	if m.local != nil {
		m.local.Shutdown()
	}
}

// WorkspaceDir is where interactive commands run unless the caller pins one.
const WorkspaceDir = guestproto.WorkspaceDir

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
