package desktop

import (
	"encoding/json"
	"testing"
)

func TestCheckCommandFollowsReportedCapabilities(t *testing.T) {
	phone := &Device{DeviceID: "p1", Label: "Pixel", Capabilities: json.RawMessage(
		`{"click":true,"launchApp":true,"accessibilityTree":true,"shell":false,"files":false}`)}
	headless := &Device{DeviceID: "h1", Capabilities: json.RawMessage(cliCapabilitiesJSON())}
	desktopApp := &Device{DeviceID: "d1"}

	cases := []struct {
		device  *Device
		command string
		refused bool
	}{
		{phone, CmdClick, false},
		{phone, CmdLaunchApp, false},
		{phone, CmdGetTree, false},
		{phone, CmdExecute, true},
		{phone, CmdReadFile, true},
		{headless, CmdClick, true},
		{headless, CmdExecute, false},
		{desktopApp, CmdExecute, false},
		{desktopApp, CmdObserve, false},
	}
	for _, c := range cases {
		err := c.device.CheckCommand(c.command)
		if (err != nil) != c.refused {
			t.Errorf("%s %s: refused=%v, want %v (%v)", c.device.DeviceID, c.command, err != nil, c.refused, err)
		}
		if err != nil && (err.Code != "DEVICE_CAPABILITY_MISSING" || err.Status != 409) {
			t.Errorf("%s %s: unexpected error %+v", c.device.DeviceID, c.command, err)
		}
	}
	if err := phone.CheckCommand(CmdExecute); err == nil || err.Message != "Pixel cannot run commands. Use another device or the cloud computer for this." {
		t.Errorf("phone shell refusal message: %v", err)
	}
}

func cliCapabilitiesJSON() string {
	raw, _ := json.Marshal(CLICapabilities())
	return string(raw)
}
