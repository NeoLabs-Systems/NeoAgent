package companion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	goruntime "runtime"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/wsclient"

	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
)

const (
	helloTimeout      = 10 * time.Second
	heartbeatInterval = 10 * time.Second
	// stableAfter resets the reconnect backoff once a connection has lasted.
	stableAfter = 30 * time.Second
)

// ErrRemoved means the device was removed in the app: its token is gone, so
// reconnecting cannot help.
var ErrRemoved = errors.New("This machine was removed from NeoAgent. Run `neoagent connect` with a new code to add it again.")

// Client keeps this machine connected to its server.
type Client struct {
	Config     *Config
	AppVersion string
	Log        *slog.Logger
	// OnConnected reports each successful hello.
	OnConnected func()
}

// Run connects, answers commands and reconnects until ctx ends or the device
// is removed.
func (c *Client) Run(ctx context.Context) error {
	handler, err := desktop.NewCommandHandler(c.Config.Workspace, "")
	if err != nil {
		return err
	}
	defer handler.Close("disconnected")
	var fatal error
	loop := wsclient.Reconnect{
		Dial: func(ctx context.Context) (*wsclient.Conn, error) {
			conn, err := wsclient.Dial(ctx, c.Config.Server+desktop.WebSocketPath, wsclient.Options{
				Header:           http.Header{"Authorization": {"Bearer " + c.Config.Token}},
				ReadLimit:        desktop.MaxFrameBytes,
				HandshakeTimeout: helloTimeout,
			})
			var hs *wsclient.HandshakeError
			if errors.As(err, &hs) && hs.Status == http.StatusUnauthorized {
				fatal = ErrRemoved
				return nil, err
			}
			if err != nil {
				c.log().Warn("cannot reach the server; retrying", "server", c.Config.Server, "error", err)
			}
			return conn, err
		},
		Serve: func(ctx context.Context, conn *wsclient.Conn) error {
			err := c.serve(ctx, conn, handler)
			if strings.Contains(wsclient.CloseReason(err), "revoked") {
				err = ErrRemoved
			}
			if errors.Is(err, ErrRemoved) {
				fatal = err
				return nil
			}
			if err != nil && ctx.Err() == nil {
				c.log().Warn("connection lost; reconnecting", "error", err)
			}
			return err
		},
		Backoff: wsclient.DefaultBackoff,
		Stable:  stableAfter,
		Sleep: func(ctx context.Context, d time.Duration) error {
			if fatal != nil {
				return fatal
			}
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-t.C:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}
	err = loop.Run(ctx)
	if fatal != nil {
		return fatal
	}
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func (c *Client) log() *slog.Logger {
	if c.Log != nil {
		return c.Log
	}
	return slog.Default()
}

// message is every frame of the companion protocol this client reads.
type message struct {
	Type    string         `json:"type"`
	OK      *bool          `json:"ok"`
	Error   string         `json:"error"`
	ID      string         `json:"id"`
	Command string         `json:"command"`
	Payload map[string]any `json:"payload"`
}

func (c *Client) serve(ctx context.Context, conn *wsclient.Conn, handler *desktop.CommandHandler) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if err := conn.WriteJSON(ctx, c.hello()); err != nil {
		return err
	}
	helloCtx, helloCancel := context.WithTimeout(ctx, helloTimeout)
	_, raw, err := conn.Read(helloCtx)
	helloCancel()
	if err != nil {
		return fmt.Errorf("no answer to hello: %w", err)
	}
	var reply message
	if json.Unmarshal(raw, &reply) != nil || reply.Type != "hello" || reply.OK == nil {
		return errors.New("the server did not answer the hello")
	}
	if !*reply.OK {
		if strings.Contains(strings.ToLower(reply.Error), "revoked") {
			return ErrRemoved
		}
		return fmt.Errorf("the server refused this machine: %s", reply.Error)
	}
	c.log().Info("connected", "server", c.Config.Server, "device", c.Config.DeviceID)
	if c.OnConnected != nil {
		c.OnConnected()
	}

	go c.heartbeat(ctx, conn)
	for {
		binary, raw, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		var m message
		if binary || json.Unmarshal(raw, &m) != nil || m.Type != "command" || m.ID == "" {
			continue
		}
		// A long command must not hold up the next one; a reply for a
		// connection that dropped meanwhile is simply lost.
		go func() { _ = conn.WriteJSON(ctx, result(m, handler)) }()
	}
}

func result(m message, handler *desktop.CommandHandler) map[string]any {
	payload := m.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	out, err := handler.Handle(context.Background(), m.Command, payload)
	if err != nil {
		reply := map[string]any{"type": "result", "id": m.ID, "ok": false, "error": err.Error()}
		var de *desktop.Error
		if errors.As(err, &de) && de.Code != "" {
			reply["code"] = de.Code
		}
		return reply
	}
	if out == nil {
		out = map[string]any{}
	}
	return map[string]any{"type": "result", "id": m.ID, "ok": true, "payload": out}
}

func (c *Client) heartbeat(ctx context.Context, conn *wsclient.Conn) {
	t := time.NewTicker(heartbeatInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if conn.WriteJSON(ctx, map[string]any{"type": "event", "event": "heartbeat", "payload": map[string]any{}}) != nil {
				return
			}
		}
	}
}

func (c *Client) hello() map[string]any {
	hostname, _ := os.Hostname()
	label := c.Config.Label
	if label == "" {
		label = hostname
	}
	return map[string]any{"type": "hello", "device": map[string]any{
		"deviceId": c.Config.DeviceID, "activationId": c.Config.ActivationID,
		"label": label, "hostname": hostname,
		"platform": goruntime.GOOS, "appVersion": c.AppVersion,
		"companionEnabled": true, "paused": false,
		"capabilities": desktop.CLICapabilities(),
		"permissions":  map[string]any{"files": "available", "shell": "available"},
		"metadata":     map[string]any{"client": "cli"},
	}}
}
