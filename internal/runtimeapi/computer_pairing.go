package runtimeapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/pairing"
	"github.com/NeoLabs-Systems/neolabs-go/ratelimit"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"

	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
)

// Adding a command-line machine: the app mints a one-time code and shows the
// command that uses it; `neoagent connect` on the machine swaps the code for a
// device token and connects to the companion socket with it.

// RemoteDevicePrefix starts the id of every machine added with a code, so
// it never collides with desktop apps or this server's own host companion.
const RemoteDevicePrefix = "remote-"

var remoteDeviceID = regexp.MustCompile(`^` + RemoteDevicePrefix + `[a-z0-9]{8,64}$`)

// PairingConfig is what the pairing routes need; nil Store turns them off.
type PairingConfig struct {
	Store  *pairing.Store
	Tokens *desktop.Tokens
	// BaseURL is where devices reach this server.
	BaseURL func(*http.Request) string
	// TrustProxy reads the client address from X-Forwarded-For for the limit.
	TrustProxy bool
}

func (c *ComputerAPI) pairingRoutes(mux *http.ServeMux) {
	p := c.cfg.Pairing
	if p.Store == nil || p.Tokens == nil {
		return
	}
	route := func(pattern string, h handler) { mux.HandleFunc(pattern, c.wrap(h)) }
	route("POST /api/computer/devices/pairing", c.startPairing)
	route("GET /api/computer/devices/pairing/{code}", c.pairingStatus)
	limit := ratelimit.New(ratelimit.Config{
		Window:  15 * time.Minute,
		Max:     30,
		Message: map[string]string{"error": "Too many pairing attempts, try again shortly"},
		Key:     func(r *http.Request) string { return httpx.ClientIP(r, p.TrustProxy) },
	})
	mux.Handle("POST /api/computer/devices/pair", limit.Middleware(http.HandlerFunc(c.redeemPairing)))
	mux.HandleFunc("DELETE /api/computer/local/device", c.removeSelf)
}

const installScriptURL = "https://raw.githubusercontent.com/NeoLabs-Systems/NeoAgent/main/install.sh"

func (c *ComputerAPI) startPairing(r *http.Request, user int64, _ *sessionx.Session) (any, error) {
	server := c.cfg.Pairing.BaseURL(r)
	started, err := c.cfg.Pairing.Store.Start(r.Context(), user, server)
	if err != nil {
		return nil, appError(err)
	}
	connect := "connect " + server + " " + started.Code
	return map[string]any{
		"code":      started.Code,
		"expiresAt": started.ExpiresAt,
		"server":    server,
		"command":   "neoagent " + connect,
		// For a machine without neoagent: install it and connect in one go.
		"installCommand": "bash <(curl -fsSL " + installScriptURL + ") " + connect,
	}, nil
}

func (c *ComputerAPI) pairingStatus(r *http.Request, user int64, _ *sessionx.Session) (any, error) {
	st, err := c.cfg.Pairing.Store.Status(r.Context(), user, r.PathValue("code"))
	if err != nil {
		return nil, appError(err)
	}
	return st, nil
}

// redeemPairing is the machine's swap of a code for its device token.
func (c *ComputerAPI) redeemPairing(w http.ResponseWriter, r *http.Request) {
	b := body(r)
	deviceID := strings.TrimSpace(jsString(b["deviceId"]))
	if !remoteDeviceID.MatchString(deviceID) {
		c.sendError(w, &httpError{400, "deviceId must be " + RemoteDevicePrefix + " followed by 8 to 64 lowercase letters or digits.", "INVALID_DEVICE_ID"})
		return
	}
	user, err := c.cfg.Pairing.Store.Redeem(r.Context(), strings.TrimSpace(jsString(b["code"])), jsString(b["label"]))
	if err != nil {
		c.sendError(w, appError(err))
		return
	}
	token, err := c.cfg.Pairing.Tokens.Issue(r.Context(), user, deviceID)
	if err != nil {
		c.sendError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"token": token, "deviceId": deviceID})
}

// removeSelf is `neoagent disconnect`: the machine removes itself with its token.
func (c *ComputerAPI) removeSelf(w http.ResponseWriter, r *http.Request) {
	claims, ok := c.cfg.Pairing.Tokens.Resolve(r.Context(), desktop.BearerToken(r))
	if !ok {
		httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"error": "Unauthorized"})
		return
	}
	// A machine that paired but never connected has no device row yet; its
	// token still has to go.
	err := c.removeDevice(r.Context(), claims.UserID, claims.DeviceID)
	var de *desktop.Error
	if errors.As(err, &de) && de.Code == "DEVICE_NOT_FOUND" {
		err = c.cfg.Pairing.Tokens.Revoke(r.Context(), claims.UserID, claims.DeviceID)
	}
	if err != nil {
		c.sendError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"revoked": true, "deviceId": claims.DeviceID})
}

// removeDevice revokes a device everywhere: its socket, its token, a control
// lease and the default computer it was.
func (c *ComputerAPI) removeDevice(ctx context.Context, user int64, id string) error {
	if c.cfg.Devices == nil {
		return &httpError{503, "Local computer control is unavailable on this server.", "LOCAL_COMPUTER_UNAVAILABLE"}
	}
	if err := c.cfg.Devices.Revoke(ctx, user, id); err != nil {
		return err
	}
	if err := c.cfg.Pairing.Tokens.Revoke(ctx, user, id); err != nil {
		return err
	}
	if c.cfg.Manager != nil {
		c.cfg.Manager.ReleaseControl(key(user), "", runtime.ProviderLocal+":"+id)
		c.cfg.Manager.ClearDefaultIfDevice(ctx, key(user), id)
	}
	return nil
}

// appError keeps a shared library's status and code.
func appError(err error) error {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return &httpError{ae.Status, ae.Message, ae.Code}
	}
	return err
}
