package mobilesync_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/mobilesync"
)

func TestSamePhoneNamesAndIDSuffixesKeepSeparateConnections(t *testing.T) {
	s := newStack(t)
	post := func(path string, payload map[string]any, result any) {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest("POST", s.srv.URL+"/api/mobile/device-sync/"+path, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-User", "1")
		resp, err := s.srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("phone route %s returned %d", path, resp.StatusCode)
		}
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			t.Fatal(err)
		}
	}
	ids := []string{"phone-1-1234", "phone-2-1234", "phone-3-1234"}
	labels := map[string]string{}
	for _, id := range ids {
		var registration mobilesync.Registration
		post("register", map[string]any{
			"deviceId": id, "deviceName": "Pixel", "platform": "android", "kinds": []string{"calendar"},
		}, &registration)
		label := registration.AccountEmail
		if !registration.Connected || label == "" || labels[label] != "" {
			t.Errorf("registration %s reused or omitted the label: %q (previous phone %s)", id, label, labels[label])
		}
		labels[label] = id
	}
	for _, id := range ids {
		var sync struct{ Connected bool }
		post("sync", map[string]any{"deviceId": id}, &sync)
		if !sync.Connected {
			t.Errorf("registering another phone disconnected %s", id)
		}
	}
}
