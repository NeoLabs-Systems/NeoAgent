package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	goruntime "runtime"
	"strconv"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

// inProcess is a companion transport without a socket: commands sent to it
// run in this process and the reply comes back as if from a device.
type inProcess struct {
	mu      sync.Mutex
	open    bool
	conn    *Connection
	handle  func(ctx context.Context, command string, payload map[string]any) (any, error)
	pending sync.WaitGroup
}

func (t *inProcess) Open() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.open
}

func (t *inProcess) Close(string) {
	t.mu.Lock()
	t.open = false
	t.mu.Unlock()
}

func (t *inProcess) Ping() error {
	t.mu.Lock()
	conn := t.conn
	open := t.open
	t.mu.Unlock()
	if open && conn != nil {
		conn.Pong()
	}
	return nil
}

func (t *inProcess) Send(data []byte) error {
	var m struct {
		Type    string         `json:"type"`
		ID      string         `json:"id"`
		Command string         `json:"command"`
		Payload map[string]any `json:"payload"`
	}
	if json.Unmarshal(data, &m) != nil || m.Type != "command" {
		return nil
	}
	if m.Payload == nil {
		m.Payload = map[string]any{}
	}
	t.pending.Add(1)
	go func() {
		defer t.pending.Done()
		payload, err := t.handle(context.Background(), m.Command, m.Payload)
		var out any
		if err != nil {
			code := any(nil)
			var de *Error
			if errors.As(err, &de) && de.Code != "" {
				code = de.Code
			}
			out = map[string]any{"type": "result", "id": m.ID, "ok": false, "error": err.Error(), "code": code}
		} else {
			if payload == nil {
				payload = map[string]any{}
			}
			out = map[string]any{"type": "result", "id": m.ID, "ok": true, "payload": payload}
		}
		t.mu.Lock()
		conn, open := t.conn, t.open
		t.mu.Unlock()
		if open && conn != nil {
			raw, _ := json.Marshal(out)
			conn.HandleMessage(raw)
		}
	}()
	return nil
}

// HostCompanion makes this server every user's companion device for
// TERMINAL_ENV=host: shell work goes to a CLI executor and file work to the
// user's workspace, through the same command path a desktop app uses.
type HostCompanion struct {
	Registry *Registry
	// Workspaces gives each user's workspace root.
	Workspaces *workspace.Manager

	mu      sync.Mutex
	running map[int64]*hostRun
	starts  map[int64]chan struct{}
}

type hostRun struct {
	t       *inProcess
	conn    *Connection
	handler *CommandHandler
}

// DeviceID is the stable companion device ID for this host machine.
func (h *HostCompanion) DeviceID() string {
	hostname, _ := os.Hostname()
	return "cli-" + hostname
}

func unsupported(command string) error {
	return &Error{
		Message: `The command-line companion cannot run "` + command + `" because it has no screen. Use the desktop app for screen control.`,
		Code:    "LOCAL_COMPANION_UNSUPPORTED",
	}
}

// Ensure registers the companion for the user unless this host device is connected.
func (h *HostCompanion) Ensure(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return errors.New("The host computer requires a user ID.")
	}
	deviceID := h.DeviceID()
	for {
		if h.Registry.IsDeviceConnected(userID, deviceID) {
			return nil
		}
		h.mu.Lock()
		if h.running == nil {
			h.running, h.starts = map[int64]*hostRun{}, map[int64]chan struct{}{}
		}
		if wait, busy := h.starts[userID]; busy {
			h.mu.Unlock()
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		done := make(chan struct{})
		h.starts[userID] = done
		old := h.running[userID]
		delete(h.running, userID)
		h.mu.Unlock()
		if old != nil {
			old.stop()
		}
		run, err := h.start(ctx, userID)
		h.mu.Lock()
		if err == nil {
			h.running[userID] = run
		}
		delete(h.starts, userID)
		close(done)
		h.mu.Unlock()
		return err
	}
}

func (h *HostCompanion) start(ctx context.Context, userID int64) (*hostRun, error) {
	key := strconv.FormatInt(userID, 10)
	root := ""
	if h.Workspaces != nil {
		var err error
		if root, err = h.Workspaces.Root(key); err != nil {
			return nil, err
		}
	}
	handler, err := NewCommandHandler(root, key)
	if err != nil {
		return nil, err
	}
	t := &inProcess{open: true, handle: handler.Handle}
	hostname, _ := os.Hostname()
	deviceID := h.DeviceID()
	conn, _, err := h.Registry.Register(ctx, userID, "", t, Hello{
		DeviceID: deviceID, Label: "NeoAgent CLI", Hostname: hostname, Platform: goruntime.GOOS,
		Capabilities: CLICapabilities(),
	})
	if err != nil {
		return nil, err
	}
	t.mu.Lock()
	t.conn = conn
	t.mu.Unlock()
	return &hostRun{t: t, conn: conn, handler: handler}, nil
}

func (r *hostRun) stop() {
	r.conn.Close("command-line run finished")
	r.t.Close("")
	r.t.pending.Wait()
	r.handler.Close("host stopped")
}

// Shutdown unregisters every host companion.
func (h *HostCompanion) Shutdown() {
	h.mu.Lock()
	runs := h.running
	h.running = map[int64]*hostRun{}
	h.mu.Unlock()
	for _, r := range runs {
		r.stop()
	}
}

func jsTextOr(v any) string {
	if !truthy(v) {
		return ""
	}
	return jsText(v)
}
