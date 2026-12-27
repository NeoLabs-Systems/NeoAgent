package admin

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustomIntegrationsSwitch(t *testing.T) {
	t.Setenv(customIntegrationsEnv, "")
	a := New(Deps{EnvFile: filepath.Join(t.TempDir(), ".env")})
	put := func(body string) (any, error) {
		req := httptest.NewRequest(http.MethodPut, "/api/admin/config/integrations", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		return a.putIntegrationConfig(req)
	}
	value := func(v any, err error) any {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		entry := v.(map[string]any)["integrations"].([]map[string]any)[0]
		return entry["fields"].([]map[string]any)[0]["value"]
	}
	if value(a.getIntegrationConfig(nil)) != true {
		t.Error("not on by default")
	}
	if value(put(`{"integrations":{"custom_integrations":{"enabled":false}}}`)) != false {
		t.Error("not switched off")
	}
	// Saving something else leaves it alone.
	if value(put(`{"integrations":{"google_workspace":{"clientId":"x"}}}`)) != false {
		t.Error("switched by another integration")
	}
	if _, err := put(`{"integrations":{"custom_integrations":{"enabled":"maybe"}}}`); err == nil {
		t.Error("accepted a value that is not a boolean")
	}
}
