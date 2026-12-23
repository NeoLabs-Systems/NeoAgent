package wiring

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/android"
	"github.com/NeoLabs-Systems/neoagent/internal/neorouterapi"
	"github.com/NeoLabs-Systems/neoagent/internal/settings"
)

type testToolsEnv struct{}

func (testToolsEnv) HostTerminal() bool               { return false }
func (testToolsEnv) WebSharingEnabled(int64) bool     { return false }
func (testToolsEnv) RemoteAgentsConnected(int64) bool { return false }

func TestAgentCatalogHidesUnavailableAndroidAndCheckInFields(t *testing.T) {
	reg, err := tools.NewRegistry(testToolsEnv{})
	if err != nil {
		t.Fatal(err)
	}
	host, err := android.NewHost(android.HostConfig{
		DataDir:     t.TempDir(),
		RuntimeHome: t.TempDir(),
		SDKDir:      t.TempDir(), // empty dir: no emulator binary installed
	})
	if err != nil {
		t.Fatal(err)
	}
	cat := agentCatalog{
		registry: reg,
		android:  host,
		getenv:   func(string) string { return "" },
	}

	// Headless run (not private chat, no Android device).
	defs := cat.Available(context.Background(), agent.CatalogRequest{
		UserID:           1,
		AgentID:          "main",
		PrivateOwnerChat: false,
	})
	var createTask *tools.Definition
	for i := range defs {
		d := &defs[i]
		if strings.HasPrefix(d.Name, "android_") || d.Name == "credential_fill_android" {
			t.Fatalf("Android tool %q should not be offered when no Android device exists", d.Name)
		}
		if d.Name == "create_task" {
			createTask = d
		}
	}
	if createTask == nil {
		t.Fatal("expected create_task in catalog")
	}
	props, _ := createTask.Parameters["properties"].(map[string]any)
	if _, ok := props["check_in_here"]; ok {
		t.Fatal("check_in_here should be omitted outside private owner chat")
	}
	if _, ok := props["check_in_expires_at"]; ok {
		t.Fatal("check_in_expires_at should be omitted outside private owner chat")
	}

	// Private owner chat should still receive check_in_here (proving registry wasn't mutated).
	privateDefs := cat.Available(context.Background(), agent.CatalogRequest{
		UserID:           1,
		AgentID:          "main",
		PrivateOwnerChat: true,
	})
	var privateCreateTask *tools.Definition
	for i := range privateDefs {
		if privateDefs[i].Name == "create_task" {
			privateCreateTask = &privateDefs[i]
			break
		}
	}
	if privateCreateTask == nil {
		t.Fatal("expected create_task in private chat catalog")
	}
	privateProps, _ := privateCreateTask.Parameters["properties"].(map[string]any)
	if _, ok := privateProps["check_in_here"]; !ok {
		t.Fatal("check_in_here should be present in private owner chat")
	}
}

func TestAgentModelsCatalogReportsUnreachableNeoRouter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}))
	defer srv.Close()

	nr := neorouterapi.New(neorouterapi.Config{
		HTTPClient: srv.Client(),
		Env: envAdapter{getenv: func(k string) string {
			switch k {
			case "NEOROUTER_API_KEY":
				return "nr-test-key"
			case "NEOROUTER_BASE_URL":
				return srv.URL
			}
			return ""
		}},
	})
	m := agentModels{catalog: settingsCatalogAdapter{
		store:      &settings.Store{},
		nr:         nr,
		serverOnly: true,
	}}
	_, _, err := m.Catalog(context.Background(), 1, "main", false)
	var unavail *aimodels.Unavailable
	if !errors.As(err, &unavail) {
		t.Fatalf("expected *aimodels.Unavailable, got %T (%v)", err, err)
	}
	if !strings.Contains(unavail.Error(), "NeoRouter") || !strings.Contains(unavail.Error(), "could not be reached") {
		t.Fatalf("unexpected error: %q", unavail.Error())
	}
}
