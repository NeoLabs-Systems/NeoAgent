package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
)

// ProviderSandbox is a cloud sandbox of the user's NeoRouter.
const ProviderSandbox = "sandbox"

const (
	// sandboxStatusTTL is how long a read sandbox state answers Status without
	// asking NeoRouter again; Status runs on every status push.
	sandboxStatusTTL = 15 * time.Second
	// sandboxIdle is how long NeoRouter is asked to keep an unused sandbox.
	sandboxIdle = 30 * time.Minute
	// sandboxStartTimeout bounds making a sandbox and its workspace.
	sandboxStartTimeout = 4 * time.Minute
	// sandboxSessionKey is the user setting that remembers the sandbox over a
	// restart of this server.
	sandboxSessionKey = "sandbox_session"
)

// SandboxBackend is a computer in a cloud sandbox of the user's NeoRouter:
// shell, files and background processes, no screen. There is one per user,
// made on first use. NeoRouter deletes it with its files when it was idle or
// reached its longest life; the next command then runs in a new one.
type SandboxBackend struct {
	// Find returns the sandboxes the user's NeoRouter offers, nil when they
	// have none.
	Find func(ctx context.Context, userID int64) (*neorouter.Sandboxes, error)
	DB   *dbx.DB

	mu    sync.Mutex
	users map[string]*sandboxUser
}

// sandboxUser is what the backend remembers about one user's sandbox.
type sandboxUser struct {
	// startMu serialises making and stopping the sandbox, which can take
	// minutes; mu guards the fields below and is only held briefly, so status
	// reads never wait for a sandbox to come up.
	startMu sync.Mutex

	mu       sync.Mutex
	loaded   bool
	starting bool
	// client made the sandbox; nil for one remembered over a restart.
	client    *neorouter.Sandboxes
	account   string
	sandbox   neorouter.Sandbox
	read      time.Time
	workspace string
	lastErr   string
	// replaced is a sandbox that ended unasked; the next command says so.
	replaced bool
	procs    sandboxProcs
}

// sandboxSession is the stored sandboxSessionKey.
type sandboxSession struct {
	ID string `json:"id"`
	// Account is the router and key that made it (SandboxClient.Account).
	Account string `json:"account"`
}

func (b *SandboxBackend) user(key string) *sandboxUser {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.users == nil {
		b.users = map[string]*sandboxUser{}
	}
	u := b.users[key]
	if u == nil {
		u = &sandboxUser{}
		b.users[key] = u
	}
	return u
}

// known is the user's state with the sandbox an earlier server left.
func (b *SandboxBackend) known(ctx context.Context, key string) *sandboxUser {
	u := b.user(key)
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.loaded {
		return u
	}
	u.loaded = true
	var stored string
	var s sandboxSession
	err := b.DB.R.QueryRowContext(ctx, `SELECT value FROM user_settings WHERE user_id = ? AND key = ?`, key, sandboxSessionKey).Scan(&stored)
	if err == nil && json.Unmarshal([]byte(stored), &s) == nil {
		u.sandbox.ID, u.account = s.ID, s.Account
	}
	return u
}

// remember stores the user's sandbox, or that they have none.
func (b *SandboxBackend) remember(ctx context.Context, key string, s sandboxSession) error {
	if s.ID == "" {
		_, err := b.DB.W.ExecContext(ctx, `DELETE FROM user_settings WHERE user_id = ? AND key = ?`, key, sandboxSessionKey)
		return err
	}
	value, err := json.Marshal(s)
	if err != nil {
		return err
	}
	_, err = b.DB.W.ExecContext(ctx, `INSERT INTO user_settings (user_id, key, value) VALUES (?, ?, ?)
       ON CONFLICT(user_id, key) DO UPDATE SET value = excluded.value`, key, sandboxSessionKey, string(value))
	return err
}

func sandboxUnavailable() error {
	return &CodedError{Message: "Sandboxes are unavailable on this server.", Code: "SANDBOX_UNAVAILABLE", Status: 503}
}

func (b *SandboxBackend) find(ctx context.Context, key string) (*neorouter.Sandboxes, error) {
	if b == nil || b.Find == nil {
		return nil, sandboxUnavailable()
	}
	client, err := b.Find(ctx, userID(key))
	if err != nil {
		return nil, err
	}
	if client == nil {
		return nil, &CodedError{Message: "No NeoRouter is connected for sandboxes. Connect one in Settings and switch on its Sandboxes role.", Code: "SANDBOX_NOT_CONNECTED", Status: 409}
	}
	return client, nil
}

// sandboxRefused words why NeoRouter refuses its sandboxes.
func sandboxRefused(reason string) error {
	message := "NeoAgent's NeoRouter key may not use sandboxes. Allow sandboxes for that key in NeoRouter, or use another computer."
	switch reason {
	case neorouter.RefusedOff:
		message = "Sandboxes are switched off in NeoRouter. Turn them on under Extensions there, or use another computer."
	case neorouter.RefusedUnsupported:
		message = "This NeoRouter has no sandboxes. Update it, or use another computer."
	}
	return &CodedError{Message: message, Code: "SANDBOX_REFUSED", Status: 409}
}

// sandboxError words an error of the sandbox API for people and agents.
func sandboxError(err error) error {
	var api *neorouter.APIError
	var unreachable *url.Error
	switch {
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, neorouter.ErrSandboxGone):
		return &CodedError{Message: "The sandbox ended while it was being used. Its files and processes are gone; run the command again to use a new one.", Code: "SANDBOX_ENDED", Status: 409}
	case errors.Is(err, neorouter.ErrSandboxFileNotFound):
		return &CodedError{Message: guestproto.PathNotExists, Code: "PATH_NOT_FOUND", Status: 404}
	case errors.As(err, &api):
		if reason := neorouter.SandboxRefusal(err); reason != "" {
			return sandboxRefused(reason)
		}
		return &CodedError{Message: api.Error(), Code: api.Code, Status: 502}
	case errors.As(err, &unreachable):
		return &CodedError{Message: "NeoRouter could not be reached.", Code: "NEOROUTER_UNREACHABLE", Status: 502}
	}
	return err
}

// Connected reports whether the user has a NeoRouter for sandboxes.
func (b *SandboxBackend) Connected(ctx context.Context, key string) bool {
	_, err := b.find(ctx, key)
	return err == nil
}

// Usable reports whether the user's NeoRouter lets them use a sandbox.
func (b *SandboxBackend) Usable(ctx context.Context, key string) bool {
	client, err := b.find(ctx, key)
	return err == nil && client.Refusal(ctx) == ""
}

// Readiness implements computer.
func (b *SandboxBackend) Readiness() *Object {
	return obj("ready", b != nil && b.Find != nil, "isolated", true, "managed", true, "missing", []string{})
}

// Status implements computer.
func (b *SandboxBackend) Status(ctx context.Context, key string) *Object {
	out := obj("provider", ProviderSandbox, "isolated", true, "capabilities", []string{"shell", "files"})
	client, err := b.find(ctx, key)
	if err != nil {
		return out.Set("state", StateStopped).Set("connected", false)
	}
	out.Set("connected", true)
	if reason := client.Refusal(ctx); reason != "" {
		return out.Set("state", StateStopped).Set("refused", reason).Set("lastError", sandboxRefused(reason).Error())
	}
	u := b.refreshed(ctx, key, client)
	u.mu.Lock()
	defer u.mu.Unlock()
	state := StateStopped
	switch {
	case u.starting || u.sandbox.Status == neorouter.SandboxStarting:
		state = StateStarting
	case u.sandbox.Status == neorouter.SandboxRunning:
		state = StateReady
	}
	if sb := u.sandbox; sb.Status != "" {
		out.Set("sandbox", obj("id", sb.ID, "provider", sb.Provider, "cpu", sb.VCPUs, "memoryMb", sb.MemoryMiB, "idleSeconds", sb.IdleSeconds))
	}
	if u.lastErr != "" {
		out.Set("lastError", u.lastErr)
	}
	return out.Set("state", state)
}

// refreshed is the user's state after asking NeoRouter about their sandbox,
// when the last answer is too old. An unanswered question changes nothing.
func (b *SandboxBackend) refreshed(ctx context.Context, key string, client *neorouter.Sandboxes) *sandboxUser {
	u := b.known(ctx, key)
	u.mu.Lock()
	id := u.sandbox.ID
	due := id != "" && !u.starting && u.account == client.Account() && time.Since(u.read) > sandboxStatusTTL
	u.mu.Unlock()
	if !due {
		return u
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	sb, err := client.Get(ctx, id)
	if errors.Is(err, neorouter.ErrSandboxGone) || err == nil && !sb.Usable() {
		b.ended(ctx, key, id)
	} else if err == nil {
		u.saw(client, sb)
	}
	return u
}

// saw records what NeoRouter just said about the user's sandbox.
func (u *sandboxUser) saw(client *neorouter.Sandboxes, sb neorouter.Sandbox) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.sandbox.ID != "" && u.sandbox.ID != sb.ID {
		return
	}
	u.client, u.account, u.sandbox, u.read = client, client.Account(), sb, time.Now()
}

// ended forgets a sandbox that is gone, unless a new one took its place.
func (b *SandboxBackend) ended(ctx context.Context, key, id string) {
	u := b.user(key)
	u.mu.Lock()
	defer u.mu.Unlock()
	if id == "" || u.sandbox.ID != id {
		return
	}
	u.sandbox, u.workspace, u.procs, u.replaced = neorouter.Sandbox{}, "", sandboxProcs{next: u.procs.next}, true
	_ = b.remember(context.WithoutCancel(ctx), key, sandboxSession{})
}

// Alive implements computer: the last known state, no request.
func (b *SandboxBackend) Alive(key string) bool {
	u := b.user(key)
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.sandbox.Status == neorouter.SandboxRunning
}

// Tracked implements computer.
func (b *SandboxBackend) Tracked(key string) bool {
	u := b.user(key)
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.sandbox.ID != ""
}

// Wake implements computer.
func (b *SandboxBackend) Wake(ctx context.Context, key string) error { return b.Prepare(ctx, key) }

// Prepare implements computer.
func (b *SandboxBackend) Prepare(ctx context.Context, key string) error {
	return b.use(ctx, key, func(box sandboxBox) error { return nil })
}

// Stop implements computer: NeoRouter deletes the sandbox and its files.
func (b *SandboxBackend) Stop(ctx context.Context, key string) {
	u := b.known(ctx, key)
	u.startMu.Lock()
	defer u.startMu.Unlock()
	u.mu.Lock()
	id, client, account := u.sandbox.ID, u.client, u.account
	u.mu.Unlock()
	if id == "" {
		return
	}
	if client == nil {
		if client, _ = b.find(ctx, key); client == nil || client.Account() != account {
			return
		}
	}
	if err := client.Stop(ctx, id); err != nil && !errors.Is(err, neorouter.ErrSandboxGone) {
		u.fail(sandboxError(err))
		return
	}
	b.ended(ctx, key, id)
	u.mu.Lock()
	u.replaced = false
	u.mu.Unlock()
}

// Erase stops the user's sandbox and forgets them, for a deleted account.
func (b *SandboxBackend) Erase(ctx context.Context, key string) {
	if !b.Tracked(key) {
		return
	}
	b.Stop(ctx, key)
	b.mu.Lock()
	delete(b.users, key)
	b.mu.Unlock()
}

func (u *sandboxUser) fail(err error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.lastErr = ""
	if err != nil {
		u.lastErr = err.Error()
	}
}

// sandboxBox is a running sandbox and its workspace folder.
type sandboxBox struct {
	client    *neorouter.Sandboxes
	id        string
	workspace string
}

// sh runs a short script of NeoAgent's own and returns what it printed.
func (s sandboxBox) sh(ctx context.Context, script string, timeout time.Duration) (string, error) {
	return s.client.Exec(ctx, s.id, script, timeout)
}

// use runs do in the user's sandbox, starting one as needed. NeoRouter says
// that a sandbox ended before it does anything, so do then runs once more, in
// a new one.
func (b *SandboxBackend) use(ctx context.Context, key string, do func(sandboxBox) error) error {
	for retry := true; ; retry = false {
		box, err := b.ready(ctx, key)
		if err == nil {
			err = do(box)
		}
		if err == nil || !retry || !errors.Is(err, neorouter.ErrSandboxGone) {
			return sandboxError(err)
		}
		b.discard(ctx, key, box)
	}
}

// discard forgets a sandbox that ended. NeoRouter may still count one that its
// cloud provider lost, so it is told too.
func (b *SandboxBackend) discard(ctx context.Context, key string, box sandboxBox) {
	if box.id == "" {
		return
	}
	b.ended(ctx, key, box.id)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	_ = box.client.Stop(ctx, box.id)
}

// ready is the user's running sandbox, made when there is none.
func (b *SandboxBackend) ready(ctx context.Context, key string) (sandboxBox, error) {
	client, err := b.find(ctx, key)
	if err != nil {
		return sandboxBox{}, err
	}
	u := b.known(ctx, key)
	if box, ok := u.running(client); ok {
		return box, nil
	}
	// Making one goes on when the caller gives up: NeoRouter would make it
	// anyway, and nobody would know it to use or stop it.
	type made struct {
		box sandboxBox
		err error
	}
	done := make(chan made, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxStartTimeout)
		defer cancel()
		box, err := b.start(ctx, key, client, u)
		done <- made{box, err}
	}()
	select {
	case m := <-done:
		return m.box, m.err
	case <-ctx.Done():
		return sandboxBox{}, ctx.Err()
	}
}

// running is the user's sandbox when it was running as last seen.
func (u *sandboxUser) running(client *neorouter.Sandboxes) (sandboxBox, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.sandbox.Status != neorouter.SandboxRunning || u.workspace == "" || u.account != client.Account() {
		return sandboxBox{}, false
	}
	return sandboxBox{client: client, id: u.sandbox.ID, workspace: u.workspace}, true
}

func (b *SandboxBackend) start(ctx context.Context, key string, client *neorouter.Sandboxes, u *sandboxUser) (sandboxBox, error) {
	u.startMu.Lock()
	defer u.startMu.Unlock()
	// Another call may have started it while this one waited.
	if box, ok := u.running(client); ok {
		return box, nil
	}
	u.mu.Lock()
	u.starting = true
	u.mu.Unlock()
	box, err := b.obtain(ctx, key, client, u)
	u.fail(sandboxError(err))
	u.mu.Lock()
	u.starting = false
	u.mu.Unlock()
	return box, err
}

// obtain takes over the sandbox NeoAgent remembers or starts a new one, and sets
// up its workspace.
func (b *SandboxBackend) obtain(ctx context.Context, key string, client *neorouter.Sandboxes, u *sandboxUser) (sandboxBox, error) {
	u.mu.Lock()
	id, old, account := u.sandbox.ID, u.client, u.account
	u.mu.Unlock()
	if id != "" {
		var sb neorouter.Sandbox
		err := neorouter.ErrSandboxGone
		if account == client.Account() {
			sb, err = client.Get(ctx, id)
		} else if old != nil {
			// Another NeoRouter or key: the old one would only cost money.
			_ = old.Stop(ctx, id)
		}
		switch {
		case err == nil && sb.Usable():
			u.saw(client, sb)
		case err == nil || errors.Is(err, neorouter.ErrSandboxGone):
			b.ended(ctx, key, id)
			id = ""
		default:
			return sandboxBox{}, err
		}
	}
	if id == "" {
		sb, err := client.Start(ctx, sandboxIdle)
		if err != nil {
			return sandboxBox{}, err
		}
		id = sb.ID
		u.saw(client, sb)
		if err := b.remember(ctx, key, sandboxSession{ID: id, Account: client.Account()}); err != nil {
			return sandboxBox{}, err
		}
	}
	box := sandboxBox{client: client, id: id}
	if err := box.setUp(ctx); err != nil {
		return sandboxBox{}, err
	}
	u.mu.Lock()
	u.workspace = box.workspace
	u.mu.Unlock()
	return box, nil
}

// setUp makes ~/workspace and, where the sandbox user may, links
// /home/neo/workspace to it so paths the model reads in tool results work in
// its commands too.
func (s *sandboxBox) setUp(ctx context.Context) error {
	out, err := s.sh(ctx, `mkdir -p "$HOME/workspace" "$HOME/`+sandboxJobsDir+`"
root=; [ "$(id -u)" = 0 ] || root="sudo -n"
[ -e `+guestproto.WorkspaceDir+` ] || { $root mkdir -p `+guestproto.Home+` && $root ln -s "$HOME/workspace" `+guestproto.WorkspaceDir+`; } >/dev/null 2>&1
printf '%s' "$HOME/workspace"`, 30*time.Second)
	if err != nil {
		return err
	}
	s.workspace = strings.TrimSpace(out)
	if !strings.HasPrefix(s.workspace, "/") {
		return &CodedError{Message: "The sandbox did not report its home folder.", Code: "SANDBOX_WORKSPACE", Status: 502}
	}
	return nil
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
	return strings.TrimPrefix(p, s.workspace+"/")
}

// ExecuteCommand implements computer.
func (b *SandboxBackend) ExecuteCommand(ctx context.Context, key, command string, o ExecOptions) (*Object, error) {
	if o.PTY || len(o.Inputs) > 0 {
		return nil, &CodedError{Message: "A sandbox has no terminal for interactive input; start the command in the background and send input with process_manage.", Code: "SANDBOX_NO_PTY", Status: 400}
	}
	var out *Object
	err := b.use(ctx, key, func(box sandboxBox) (err error) {
		out, err = box.run(ctx, command, o)
		return err
	})
	if err != nil {
		return nil, err
	}
	return b.user(key).noted(out), nil
}

// noted tells the agent, once, that the sandbox it used before is gone.
func (u *sandboxUser) noted(out *Object) *Object {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.replaced {
		u.replaced = false
		out.Set("note", "The previous sandbox had ended, so this ran in a new, empty one. Files and processes from before are gone.")
	}
	return out
}

// KillCommand implements computer: a command ends with its call, so there is
// none to name later.
func (b *SandboxBackend) KillCommand(context.Context, string, any, string) (*Object, error) {
	return obj("success", false), nil
}

// OpenBrowser implements computer.
func (b *SandboxBackend) OpenBrowser(context.Context, string) (Browser, error) {
	return nil, noSandboxScreen()
}

// OpenDesktop implements computer.
func (b *SandboxBackend) OpenDesktop(string) Desktop { return headless{} }

// TouchActivity implements computer: NeoRouter counts the commands itself.
func (b *SandboxBackend) TouchActivity(string) {}

// Shutdown implements computer: the sandbox outlives a restart of this server.
func (b *SandboxBackend) Shutdown() {}

var _ computer = (*SandboxBackend)(nil)
