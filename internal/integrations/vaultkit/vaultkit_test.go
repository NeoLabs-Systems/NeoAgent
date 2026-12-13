package vaultkit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/integrationstest"
)

type fakeBackend struct{ seen Config }

func (*fakeBackend) Fields() []Field {
	return []Field{{Key: "token", Label: "Token", Kind: "secret", Required: true},
		{Key: "server", Label: "Server", Kind: "url", Default: "https://default.example"}}
}

func (f *fakeBackend) Check(_ context.Context, cfg Config) (string, error) {
	f.seen = cfg
	if cfg["token"] != "good" {
		return "", errors.New("bad token")
	}
	return "team@" + strings.TrimPrefix(cfg["server"], "https://"), nil
}

func (f *fakeBackend) Items(_ context.Context, cfg Config) ([]credentials.Item, error) {
	return []credentials.Item{{ID: "a", Name: cfg["server"]}}, nil
}

func (f *fakeBackend) Item(_ context.Context, _ Config, ref string) (credentials.Item, error) {
	return credentials.Item{ID: ref}, nil
}

func TestSetupKeepsSecretsAndConnects(t *testing.T) {
	backend := &fakeBackend{}
	var p *Provider
	st := integrationstest.New(t, func(svc *integrations.Services) []integrations.Provider {
		p = New(svc, []byte(`{"key":"fakevault","label":"Fake Vault","apps":[{"id":"password_manager","label":"PM"}]}`), backend)
		return []integrations.Provider{p}
	}, integrations.Hooks{})
	agent := st.MainAgent(t, 1)
	ctx, scope := context.Background(), integrations.Scope{UserID: 1, AgentID: agent}

	_, err := p.Items(ctx, 1, agent)
	var coded *Error
	if !errors.As(err, &coded) || coded.ErrorCode() != "FAKEVAULT_NOT_CONNECTED" || !strings.Contains(err.Error(), "Connect Fake Vault") {
		t.Fatalf("items before connecting: %v", err)
	}
	if _, err := p.SaveSetup(ctx, scope, map[string]any{}); err == nil || !strings.Contains(err.Error(), "needs the token") {
		t.Fatalf("missing token: %v", err)
	}
	if _, err := p.SaveSetup(ctx, scope, map[string]any{"token": "bad"}); err == nil {
		t.Fatal("a token that does not sign in was saved")
	}
	out, err := p.SaveSetup(ctx, scope, map[string]any{"token": "good"})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), "good") || !strings.Contains(string(raw), `"account":"team@default.example"`) ||
		!strings.Contains(string(raw), `"value":"https://default.example"`) || !strings.Contains(string(raw), `"set":true`) {
		t.Fatalf("public setup = %s", raw)
	}
	// Changing only the server keeps the saved token; the new account replaces the old row.
	if _, err := p.SaveSetup(ctx, scope, map[string]any{"server": "https://other.example"}); err != nil {
		t.Fatal(err)
	}
	if backend.seen["token"] != "good" {
		t.Fatalf("token was not kept: %v", backend.seen)
	}
	items, err := p.Items(ctx, 1, agent)
	if err != nil || len(items) != 1 || items[0].Name != "https://other.example" {
		t.Fatalf("items = %+v, %v", items, err)
	}
	rows, _ := p.svc.ListConnections(ctx, 1, "fakevault", agent)
	if len(rows) != 1 {
		t.Fatalf("connections = %d", len(rows))
	}
	snap := p.Snapshot(rows, scope)
	if !snap.Connection.Connected || snap.Extra["passwordManager"] != true {
		t.Fatalf("snapshot = %+v", snap)
	}
	if err := p.ClearSetup(ctx, scope); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Items(ctx, 1, agent); err == nil {
		t.Fatal("items after disconnecting")
	}
}

func TestSettingsRouteTakesLargeFiles(t *testing.T) {
	backend := &fakeBackend{}
	var p *Provider
	st := integrationstest.New(t, func(svc *integrations.Services) []integrations.Provider {
		p = New(svc, []byte(`{"key":"fakevault","label":"Fake Vault","apps":[{"id":"password_manager","label":"PM"}]}`), backend)
		return []integrations.Provider{p}
	}, integrations.Hooks{})
	api := integrations.New(integrations.Config{Manager: st.Mgr, UserID: func(*http.Request) (int64, bool) { return 1, true }})
	mux := http.NewServeMux()
	Routes(mux, api, p)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	big := strings.Repeat("A", 3<<20) // past the 1 MB limit of the shared config route
	body, _ := json.Marshal(map[string]any{"config": map[string]any{"token": "good", "server": "https://x.example", "blob": big}})
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/integrations/fakevault/settings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"saved":true`) || backend.seen["token"] != "good" {
		t.Fatalf("%d %s", resp.StatusCode, raw)
	}
}
