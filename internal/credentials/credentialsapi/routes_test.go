package credentialsapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/integrationstest"
)

type fakeBroker struct{ sources []string }

func (f fakeBroker) SourceKeys() []string { return f.sources }
func (fakeBroker) ListVaultItems(_ context.Context, _ int64, _, source string) ([]credentials.SafeItem, error) {
	return []credentials.SafeItem{{ID: source + "-item", Name: "x", Origins: []string{}, Fields: []credentials.ItemField{}}}, nil
}
func (fakeBroker) VaultItem(_ context.Context, _ int64, _, source, ref string) (credentials.SafeItem, error) {
	return credentials.SafeItem{ID: source + ":" + ref}, nil
}
func (fakeBroker) ListSourceBindings(_ context.Context, _ int64, _, source string) ([]credentials.Binding, error) {
	return []credentials.Binding{{ID: "b", Alias: "from:" + source}}, nil
}
func (fakeBroker) CreateBinding(_ context.Context, _ int64, _ string, in map[string]any) (*credentials.Binding, error) {
	return &credentials.Binding{ID: "new", Alias: in["alias"].(string)}, nil
}
func (fakeBroker) UpdateBinding(_ context.Context, _ int64, _, id string, _ map[string]any) (*credentials.Binding, error) {
	return &credentials.Binding{ID: id}, nil
}
func (fakeBroker) DeleteBinding(context.Context, int64, string, string) (bool, error) {
	return true, nil
}
func (fakeBroker) ListLogins(context.Context, int64) ([]credentials.SavedLogin, error) {
	return []credentials.SavedLogin{}, nil
}
func (fakeBroker) SaveLogin(context.Context, int64, string, map[string]any) (*credentials.SavedLogin, error) {
	return &credentials.SavedLogin{ID: "l"}, nil
}
func (fakeBroker) DeleteLogin(context.Context, int64, string) (bool, error) { return false, nil }

func TestRoutes(t *testing.T) {
	s := integrationstest.New(t, func(*integrations.Services) []integrations.Provider { return nil }, integrations.Hooks{})
	api := integrations.New(integrations.Config{Manager: s.Mgr, UserID: func(*http.Request) (int64, bool) { return 1, true }})
	mux := http.NewServeMux()
	Routes(mux, api, fakeBroker{sources: []string{"bitwarden", "onepassword"}})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	for _, c := range []struct{ method, path, body, want string }{
		{"GET", "/api/credentials/sources", "", `{"sources":["bitwarden","onepassword"]}`},
		{"GET", "/api/credentials/sources/onepassword/items", "", `"id":"onepassword-item"`},
		{"GET", "/api/credentials/sources/onepassword/items/vault%2Fitem", "", `"id":"onepassword:vault/item"`},
		{"GET", "/api/credentials/sources/hashicorp_vault/items/apps/db", "", `"id":"hashicorp_vault:apps/db"`},
		{"GET", "/api/credentials/bindings?source=bitwarden", "", `"alias":"from:bitwarden"`},
		{"GET", "/api/credentials/bindings", "", `"alias":"from:"`},
		{"POST", "/api/credentials/bindings", `{"alias":"gh"}`, `"alias":"gh"`},
		{"GET", "/api/integrations/bitwarden/items", "", `"id":"bitwarden-item"`},
		{"GET", "/api/integrations/onepassword/bindings", "", `"alias":"from:onepassword"`},
		{"PUT", "/api/integrations/bitwarden/bindings/b9", `{}`, `"id":"b9"`},
		{"DELETE", "/api/integrations/onepassword/bindings/b9", "", `{"deleted":true}`},
		{"GET", "/api/credentials/logins", "", `{"logins":[]}`},
	} {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 || !strings.Contains(string(raw), c.want) {
			t.Errorf("%s %s: %d %s, want %s", c.method, c.path, resp.StatusCode, raw, c.want)
		}
	}
}
