package desktop

import (
	"encoding/json"
	"fmt"
)

// commandCapability is the capability a device must not have switched off
// for a command to reach it. A device that says nothing about a capability
// has it, so desktops from before capabilities were reported keep working.
var commandCapability = map[string]string{
	CmdCaptureFrame: "screen", CmdStreamStart: "screen", CmdObserve: "screen",
	CmdClick: "screen", CmdDrag: "screen", CmdScroll: "screen", CmdMouseMove: "screen",
	CmdTypeText: "screen", CmdPressKey: "screen",
	CmdListDisplays: "screen", CmdSelectDisplay: "screen",
	CmdExecute: "shell", CmdProcess: "shell",
	CmdListFiles: "files", CmdReadFile: "files", CmdWriteFile: "files", CmdSearchFiles: "files",
}

// capabilityAction says what a missing capability stops, for the error the
// model reads back.
var capabilityAction = map[string]string{
	"screen": "show or control a screen",
	"shell":  "run commands",
	"files":  "read or write files",
}

// Can reports whether the device has not switched capability key off.
func (d *Device) Can(key string) bool {
	var caps map[string]any
	if d == nil || json.Unmarshal(d.Capabilities, &caps) != nil {
		return true
	}
	value, said := caps[key]
	return !said || value != false
}

// HasScreen reports whether a device can be seen and clicked; a device that
// says nothing about it is a desktop app, which can.
func (d *Device) HasScreen() bool { return d.Can("screen") }

// CheckCommand refuses a command the device cannot run before it is sent, so
// the agent learns what to use instead of a device-side failure.
func (d *Device) CheckCommand(command string) *Error {
	key, gated := commandCapability[command]
	if !gated || d.Can(key) {
		return nil
	}
	label := deviceDisplayName(d, "This device")
	return &Error{
		Message: fmt.Sprintf("%s cannot %s. Use another device or the cloud computer for this.", label, capabilityAction[key]),
		Code:    "DEVICE_CAPABILITY_MISSING",
		Status:  409,
		Details: map[string]any{"deviceId": d.DeviceID, "label": label, "capability": key},
	}
}
