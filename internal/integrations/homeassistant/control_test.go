package homeassistant

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/integrationstest"
)

// fakeHome answers the intent endpoint with intent and state reads from states.
type fakeHome struct {
	intent string
	states map[string]string
	all    string
	sent   map[string]any
}

func (f *fakeHome) RoundTrip(r *http.Request) (*http.Response, error) {
	status, body := http.StatusOK, ""
	switch {
	case r.URL.Path == "/api/intent/handle":
		_ = json.NewDecoder(r.Body).Decode(&f.sent)
		body = f.intent
	case r.URL.Path == "/api/states":
		body = "[" + f.all + "]"
	default:
		state, ok := f.states[strings.TrimPrefix(r.URL.Path, "/api/states/")]
		if !ok {
			status = http.StatusNotFound
		}
		body = `{"state":"` + state + `"}`
	}
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// A reply given with home_assistant_control may stand on its success; a plain
// service call answers the same whether or not the device was reachable.
func TestControlVouchesForItsSuccess(t *testing.T) {
	registry, err := tools.NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range integrations.LoadSpec(specJSON).Tools {
		tool, err := integrations.ParseTool(raw)
		if err != nil {
			t.Fatal(err)
		}
		var def tools.Definition
		if err := json.Unmarshal(tool.WithIntegration(providerKey), &def); err != nil {
			t.Fatal(err)
		}
		if got := tools.SettledBySuccess(registry.Meta(def.Name, &def), map[string]any{"method": "POST"}); got != (def.Name == "home_assistant_control") {
			t.Errorf("%s: settled by success = %v", def.Name, got)
		}
		if compact, _ := tools.Compact(def, true); def.Name == "home_assistant_control" && !strings.Contains(compact.Description, "if nothing matches") {
			t.Errorf("the model sees a cut description: %s", compact.Description)
		}
	}
}

func TestControl(t *testing.T) {
	const matched = `{"response_type":"action_done","speech":{},"data":{"targets":[],"success":[{"name":"Wohnzimmer","type":"area","id":"wohnzimmer"},{"name":"Decke","type":"entity","id":"light.decke"},{"name":"Regal","type":"entity","id":"light.regal"}],"failed":[]}}`
	for _, tc := range []struct {
		name, intent string
		states       map[string]string
		wantErr      string
		want         string
	}{
		{"all reachable", matched, map[string]string{"light.decke": "off", "light.regal": "on"}, "",
			`{"done":[{"name":"Decke","entity_id":"light.decke"},{"name":"Regal","entity_id":"light.regal"}]}`},
		{"one is unavailable", matched, map[string]string{"light.decke": "on", "light.regal": "unavailable"}, "",
			`{"error":"Not every matched device is reachable right now; those listed as unavailable did not change.","done":[{"name":"Decke","entity_id":"light.decke"}],"unavailable":[{"name":"Regal","entity_id":"light.regal"}]}`},
		{"a state cannot be read", matched, map[string]string{"light.decke": "on"}, "",
			`{"done":[{"name":"Decke","entity_id":"light.decke"},{"name":"Regal","entity_id":"light.regal"}]}`},
		{"one failed", `{"response_type":"action_done","data":{"success":[],"failed":[{"name":"Regal","type":"entity","id":"light.regal"}]}}`, nil, "",
			`{"error":"Home Assistant could not control every matched device.","done":[],"failed":[{"name":"Regal","entity_id":"light.regal"}]}`},
		{"no match", `{"response_type":"error","speech":{"plain":{"speech":"No entities matched the name"}},"data":{"code":"failed_to_handle"}}`, nil,
			"Home Assistant could not do this: No entities matched the name", ""},
		{"not an intent answer", `"ok"`, nil, "Home Assistant could not handle this intent.", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := &fakeHome{intent: tc.intent, states: tc.states}
			var p *provider
			integrationstest.New(t, func(svc *integrations.Services) []integrations.Provider {
				p = New(svc, Options{HTTP: &http.Client{Transport: home}, Lookup: lookup}).(*provider)
				return []integrations.Provider{p}
			}, integrations.Hooks{})
			got, err := p.control(context.Background(), credentials{BaseURL: "https://ha.example", Token: "tok"},
				map[string]any{"intent": "HassLightSet", "name": "Decke", "area": "Wohnzimmer", "domain": "", "brightness": 40, "slots": map[string]any{"extra": "x"}})
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("error %v, want %s", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if encoded := mustJSON(got); encoded != tc.want {
				t.Fatalf("\n got %s\nwant %s", encoded, tc.want)
			}
			if sent := mustJSON(home.sent); sent != `{"assistant":"conversation","data":{"area":"Wohnzimmer","brightness":40,"extra":"x","name":"Decke"},"name":"HassLightSet"}` {
				t.Fatalf("sent %s", sent)
			}
		})
	}
}

// A room is no target: turning on every switch of a kitchen turns on its coffee
// machine as well, and a reply given with the command would not mention it.
func TestControlNeedsADevice(t *testing.T) {
	home := &fakeHome{intent: `{"response_type":"action_done","data":{"success":[],"failed":[]}}`}
	p := New(&integrations.Services{}, Options{HTTP: &http.Client{Transport: home}, Lookup: lookup}).(*provider)
	for _, args := range []map[string]any{
		{"intent": "HassTurnOn", "area": "Küche", "domain": "switch"},
		{"intent": "HassTurnOff", "name": " ", "slots": map[string]any{"area": "Garten"}},
	} {
		if _, err := p.control(context.Background(), credentials{BaseURL: "https://ha.example", Token: "tok"}, args); err == nil || home.sent != nil {
			t.Errorf("%v was sent: %v (%v)", args, home.sent, err)
		}
	}
}

// Without a match the next command has to be the right one: looking the device
// up by hand took a live run eight turns.
func TestControlSuggestsSimilarDevices(t *testing.T) {
	home := &fakeHome{
		intent: `{"response_type":"error","speech":{"plain":{"speech":"No entities matched the name"}}}`,
		all: `{"entity_id":"cover.kitchen","attributes":{"friendly_name":"Rollo - Küche"}},
			{"entity_id":"cover.study","attributes":{"friendly_name":"Rollo - Arbeitszimmer"}},
			{"entity_id":"sensor.study","attributes":{"friendly_name":"Licht Arbeitszimmer Verbrauch"}},
			{"entity_id":"switch.study","attributes":{"friendly_name":"Licht - Arbeitszimmer 4"}}`,
	}
	p := New(&integrations.Services{}, Options{HTTP: &http.Client{Transport: home}, Lookup: lookup}).(*provider)
	for _, args := range []map[string]any{
		{"intent": "HassTurnOn", "name": "Arbeitszimmerlicht"},
		{"intent": "HassTurnOn", "name": "Gerät 4", "area": "Arbeitszimmer"},
	} {
		got, err := p.control(context.Background(), credentials{BaseURL: "https://ha.example", Token: "tok"}, args)
		if err != nil {
			t.Fatal(err)
		}
		result := got.(controlResult)
		if want := `[{"name":"Licht - Arbeitszimmer 4","entity_id":"switch.study"},{"name":"Rollo - Arbeitszimmer","entity_id":"cover.study"}]`; mustJSON(result.Similar) != want || result.Error == "" {
			t.Errorf("%v: got %s", args, mustJSON(got))
		}
	}
}
