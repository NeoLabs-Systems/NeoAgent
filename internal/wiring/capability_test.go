package wiring

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
)

func TestMessagingHealthLines(t *testing.T) {
	cases := []struct {
		statuses map[string]string
		source   string
		want     string
	}{
		{map[string]string{"telegram": "connected"}, "", ""},
		{map[string]string{}, "", ""},
		{map[string]string{"telegram": "disconnected"}, "", "messaging: unhealthy - telegram: disconnected"},
		{map[string]string{"telegram": "connected", "discord": "error"}, "", "messaging: degraded - discord: error; telegram: connected"},
		// The message that started the run proves its platform works.
		{map[string]string{"whatsapp": "connecting"}, "whatsapp", ""},
		{map[string]string{"telegram": "disconnected"}, "whatsapp", "messaging: degraded - telegram: disconnected; whatsapp: connected; this conversation is on whatsapp"},
	}
	for _, c := range cases {
		if got := messagingSummary(c.statuses, c.source); got != c.want {
			t.Errorf("%v %q: %q want %q", c.statuses, c.source, got, c.want)
		}
	}
}

func TestDevicesLineDistinguishesInteractiveDesktop(t *testing.T) {
	ctx := context.Background()
	_, reg, mgr := setupMultiDeviceTest(t)

	cliTransport := &fakeDeviceTransport{open: true}
	if _, _, err := reg.Register(ctx, 1, "", cliTransport, desktop.Hello{
		DeviceID: "vm-1", Label: "Build VM", Platform: "linux", Capabilities: desktop.CLICapabilities(),
	}); err != nil {
		t.Fatal(err)
	}
	macTransport := &fakeDeviceTransport{open: true}
	if _, _, err := reg.Register(ctx, 1, "", macTransport, desktop.Hello{
		DeviceID: "mac-1", Label: "MacBook", Platform: "darwin",
	}); err != nil {
		t.Fatal(err)
	}

	got := (capabilityHealth{computer: mgr}).devicesLine(ctx, 1)
	if !strings.Contains(got, "- Build VM (Linux, online, no interactive desktop; shell and files only)") {
		t.Errorf("unexpected CLI device line:\n%s", got)
	}
	if !strings.Contains(got, "- MacBook (macOS, online)") {
		t.Errorf("unexpected desktop device line:\n%s", got)
	}
}

