package mobilesync_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/mobilesync"
)

func TestRevokingCalendarSharingStopsQueuedPhoneCalendarChanges(t *testing.T) {
	s := newStack(t)
	ctx := context.Background()
	const deviceID = "device-fixture-1234"
	post := func(path string, payload map[string]any) *http.Response {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest("POST", s.srv.URL+"/api/mobile/device-sync/"+path, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Test-User", "1")
		req.Header.Set("Content-Type", "application/json")
		resp, err := s.srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: got HTTP %d", path, resp.StatusCode)
		}
		return resp
	}
	register := func(kinds ...string) {
		t.Helper()
		resp := post("register", map[string]any{"deviceId": deviceID, "deviceName": "Test Phone", "platform": "android", "kinds": kinds})
		resp.Body.Close()
	}
	sync := func() []string {
		t.Helper()
		resp := post("sync", map[string]any{"deviceId": deviceID})
		defer resp.Body.Close()
		var state struct {
			Connected bool
			Commands  []struct{ Action string }
		}
		if err := json.NewDecoder(resp.Body).Decode(&state); err != nil || !state.Connected {
			t.Fatalf("test device sync failed: %v", err)
		}
		var actions []string
		for _, c := range state.Commands {
			actions = append(actions, c.Action)
		}
		return actions
	}
	register("calendar", "contacts")
	var agentID string
	if err := s.db.R.QueryRow("SELECT agent_id FROM integration_connections WHERE user_id=1 LIMIT 1").Scan(&agentID); err != nil {
		t.Fatal(err)
	}
	phone := mobilesync.Phone{DB: s.db, Box: s.box}
	scope := mobilesync.Scope{UserID: 1, AgentID: agentID, DeviceID: deviceID}
	calendar, err := phone.Enqueue(ctx, scope, "create_event", map[string]string{"title": "Fixture event"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := phone.Enqueue(ctx, scope, "create_contact", map[string]string{"name": "Fixture person"}); err != nil {
		t.Fatal(err)
	}
	register("contacts")
	if got := sync(); len(got) != 1 || got[0] != "create_contact" {
		t.Errorf("only the still-shared type should sync: got %v", got)
	}
	var gotStatus string
	if err := s.db.R.QueryRow("SELECT status FROM device_sync_commands WHERE id=?", calendar).Scan(&gotStatus); err != nil || gotStatus != "failed" {
		t.Errorf("revoked command should settle without reaching the phone: %q %v", gotStatus, err)
	}
	if _, err := phone.Enqueue(ctx, scope, "create_event", nil); err == nil {
		t.Error("must not queue work for a sharing kind that was turned off")
	}
	register("calendar", "contacts")
	if got := sync(); len(got) != 1 || got[0] != "create_contact" {
		t.Errorf("an old change must not revive after sharing again: got %v", got)
	}
}
