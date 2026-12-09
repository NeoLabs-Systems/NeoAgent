package desktop

import (
	"context"
	"encoding/json"
	"testing"
)

func TestHasScreenTrustsWhatTheDeviceSays(t *testing.T) {
	for raw, want := range map[string]bool{
		``:                true,
		`{}`:              true,
		`{"screen":true}`: true,
		`{"files":true,"shell":true,"screen":false}`: false,
	} {
		d := &Device{Capabilities: json.RawMessage(raw)}
		if got := d.HasScreen(); got != want {
			t.Errorf("%q: HasScreen = %v, want %v", raw, got, want)
		}
	}
}

func TestCommandHandlerFollowsPause(t *testing.T) {
	h, err := NewCommandHandler(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close("test")
	ctx := context.Background()
	if out, err := h.Handle(ctx, CmdPauseControl, map[string]any{"paused": true}); err != nil || out.(map[string]any)["success"] != true {
		t.Fatalf("pause: %v %v", out, err)
	}
	status, _ := h.Handle(ctx, CmdGetStatus, map[string]any{})
	if status.(map[string]any)["paused"] != true {
		t.Fatalf("status after pause: %v", status)
	}
	if _, err := h.Handle(ctx, CmdClick, map[string]any{}); err == nil {
		t.Fatal("a screenless device must refuse clicks")
	}
}
