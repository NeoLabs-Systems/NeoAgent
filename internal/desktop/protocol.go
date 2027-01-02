// Package desktop connects user devices as computers: the NeoAgent desktop
// app (the "local" computer) dials in over a WebSocket and runs commands sent
// to it, and with TERMINAL_ENV=host this server registers itself the same way
// so one command path serves both.
package desktop

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strings"
)

type originDeviceCtxKey struct{}

// WithOriginDevice attaches the run's origin device ID to ctx so ResolveDevice
// can prefer the device the user is typing on when no explicit device is given.
func WithOriginDevice(ctx context.Context, deviceID string) context.Context {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return ctx
	}
	return context.WithValue(ctx, originDeviceCtxKey{}, deviceID)
}

// OriginDeviceFromContext returns the origin device ID attached to ctx, if any.
func OriginDeviceFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(originDeviceCtxKey{}).(string)
	return id
}

// WebSocketPath is where desktop companions connect.
const WebSocketPath = "/api/computer/local/ws"

// Commands a companion understands.
const (
	CmdGetStatus     = "getStatus"
	CmdCaptureFrame  = "captureFrame"
	CmdStreamStart   = "startStream"
	CmdStreamStop    = "stopStream"
	CmdObserve       = "observe"
	CmdClick         = "click"
	CmdDrag          = "drag"
	CmdScroll        = "scroll"
	CmdTypeText      = "typeText"
	CmdPressKey      = "pressKey"
	CmdLaunchApp     = "launchApp"
	CmdListDisplays  = "listDisplays"
	CmdSelectDisplay = "selectDisplay"
	CmdGetTree       = "getTree"
	CmdPauseControl  = "pauseControl"
	CmdExecute       = "executeCommand"
	CmdCancel        = "cancelCommand"
	// CmdProcess manages background processes: {action: start|list|read|input|kill}.
	CmdProcess     = "process"
	CmdPing        = "ping"
	CmdMouseMove   = "mouseMove"
	CmdOpenURI     = "openUri"
	CmdListFiles   = "listFiles"
	CmdReadFile    = "readFile"
	CmdWriteFile   = "writeFile"
	CmdSearchFiles = "searchFiles"
)

const (
	frameTypeVideo = 0x01
	// MaxFrameBytes bounds one WebSocket message from a companion.
	MaxFrameBytes = 8 * 1024 * 1024
)

// Error is a companion failure with its code and HTTP status.
type Error struct {
	Message string
	Code    string
	Status  int
	Details any
}

func (e *Error) Error() string   { return e.Message }
func (e *Error) StatusCode() int { return e.Status }

// Unavailable is DesktopCompanionUnavailableError.
func Unavailable(message string) *Error {
	if message == "" {
		message = "Desktop companion is not connected."
	}
	return &Error{Message: message, Code: "DESKTOP_COMPANION_NOT_CONNECTED", Status: 409}
}

func deviceDisplayName(d *Device, fallback string) string {
	if d != nil && strings.TrimSpace(d.Label) != "" {
		return strings.TrimSpace(d.Label)
	}
	if d != nil && d.DeviceID != "" {
		return d.DeviceID
	}
	if fallback != "" {
		return fallback
	}
	return "Device"
}

// DeviceNotFound reports an unknown device ID or label.
func DeviceNotFound(ref string) *Error {
	return &Error{
		Message: fmt.Sprintf("Device %q was not found.", ref),
		Code:    "DEVICE_NOT_FOUND",
		Status:  404,
		Details: map[string]any{"deviceId": ref, "label": ref},
	}
}

// DeviceOffline reports a known device that is not currently connected.
func DeviceOffline(d *Device) *Error {
	label := deviceDisplayName(d, "")
	details := map[string]any{"label": label}
	if d != nil {
		details["deviceId"] = d.DeviceID
		if d.LastSeenAt != nil {
			details["lastSeenAt"] = *d.LastSeenAt
		}
	}
	msg := fmt.Sprintf("%s is offline.", label)
	if d != nil && d.LastSeenAt != nil && *d.LastSeenAt != "" {
		msg = fmt.Sprintf("%s is offline (last seen %s).", label, *d.LastSeenAt)
	}
	return &Error{Message: msg, Code: "DEVICE_OFFLINE", Status: 409, Details: details}
}

// DevicePaused reports a connected device whose agent control is paused.
func DevicePaused(d *Device) *Error {
	label := deviceDisplayName(d, "")
	details := map[string]any{"label": label}
	if d != nil {
		details["deviceId"] = d.DeviceID
	}
	return &Error{
		Message: fmt.Sprintf("%s is paused. Resume agent control on that device to continue.", label),
		Code:    "DEVICE_PAUSED",
		Status:  409,
		Details: details,
	}
}

// DeviceRevoked reports a device that was revoked by the user.
func DeviceRevoked(d *Device) *Error {
	label := deviceDisplayName(d, "")
	details := map[string]any{"label": label}
	if d != nil {
		details["deviceId"] = d.DeviceID
	}
	return &Error{
		Message: fmt.Sprintf("%s has been revoked. Re-enable Companion Mode on that device to use it again.", label),
		Code:    "DEVICE_REVOKED",
		Status:  403,
		Details: details,
	}
}

func commandMessage(id, command string, payload any) []byte {
	raw, _ := json.Marshal(struct {
		Type    string `json:"type"`
		ID      string `json:"id"`
		Command string `json:"command"`
		Payload any    `json:"payload"`
	}{"command", id, command, payload})
	return raw
}

// message is any JSON message from a companion.
type message struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	OK      *bool           `json:"ok"`
	Payload json.RawMessage `json:"payload"`
	Error   any             `json:"error"`
	Code    any             `json:"code"`
	Event   string          `json:"event"`
	Device  json.RawMessage `json:"device"`
}

func parseMessage(data []byte) *message {
	if len(data) == 0 {
		return nil
	}
	var m message
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	return &m
}

// Frame is one JPEG frame of a desktop stream.
type Frame struct {
	Seq, TS uint32
	Flags   byte
	JPEG    []byte
}

// FrameSink receives the frames of desktop streams.
type FrameSink interface {
	HandleFrame(userID, deviceID string, frame Frame)
}

// ParseFrame reads a binary stream frame: type, sequence, timestamp, flags, JPEG.
func ParseFrame(b []byte) *Frame {
	if len(b) <= 10 || len(b) > MaxFrameBytes || b[0] != frameTypeVideo {
		return nil
	}
	jpeg := b[10:]
	if len(jpeg) < 4 || jpeg[0] != 0xff || jpeg[1] != 0xd8 || jpeg[len(jpeg)-2] != 0xff || jpeg[len(jpeg)-1] != 0xd9 {
		return nil
	}
	return &Frame{Seq: binary.BigEndian.Uint32(b[1:5]), TS: binary.BigEndian.Uint32(b[5:9]), Flags: b[9], JPEG: jpeg}
}
