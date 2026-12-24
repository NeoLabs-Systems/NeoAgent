package wiring

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/android"
	"github.com/NeoLabs-Systems/neoagent/internal/neorouterapi"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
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

// Without a computer that runs commands the agent is offered the workspace's
// file tools only, and told why; one of the user's own devices stands in.
func TestAgentCatalogOffersNoShellWithoutAComputer(t *testing.T) {
	db, reg, _ := setupMultiDeviceTest(t)
	dir := t.TempDir()
	backend := runtime.NewVMBackend(runtime.BackendOptions{IdleTimeout: -1, Manager: runtime.NewQemuManager(runtime.QemuOptions{
		Dirs: runtime.Dirs{AppDir: dir, RuntimeHome: dir, DataDir: dir}, Env: runtime.Env{Getenv: func(string) string { return "" }},
		QemuBinary: "-", QemuImgBinary: "-", Accelerators: []string{"tcg"}, Profile: &runtime.ResourceProfile{},
	})})
	mgr := runtime.NewManager(runtime.ManagerOptions{Backend: backend, Local: &runtime.LocalBackend{Registry: reg}, DB: db})
	t.Cleanup(mgr.Shutdown)
	registry, err := tools.NewRegistry(testToolsEnv{})
	if err != nil {
		t.Fatal(err)
	}
	cat := agentCatalog{registry: registry, computer: mgr, getenv: func(string) string { return "" }}
	offered := func() (names []string) {
		for _, d := range cat.Available(context.Background(), agent.CatalogRequest{UserID: 1, AgentID: "main"}) {
			names = append(names, d.Name)
		}
		return names
	}
	status := func() string {
		return capabilityHealth{computer: mgr}.Summary(context.Background(), 1, "main", "web", "", "")
	}

	names := offered()
	for _, name := range []string{"execute_command", "execute_code", "browser_navigate", "run_tests"} {
		if slices.Contains(names, name) {
			t.Errorf("%s is offered without a computer", name)
		}
	}
	for _, name := range []string{"read_file", "write_file", "search_files", "web_search"} {
		if !slices.Contains(names, name) {
			t.Errorf("%s needs no computer and is missing", name)
		}
	}
	if got := status(); !strings.Contains(got, "you have no shell") {
		t.Errorf("the agent is not told: %q", got)
	}

	connectTestDevice(t, reg, 1, "lin-1", "Linux Tower", "linux", false)
	if !slices.Contains(offered(), "execute_command") {
		t.Error("the user's own computer does not stand in")
	}
	if got := status(); strings.Contains(got, "you have no shell") {
		t.Errorf("the agent is told it has no shell: %q", got)
	}
}
