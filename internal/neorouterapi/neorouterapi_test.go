package neorouterapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/cloudsec"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

type memEnv struct {
	mu   sync.Mutex
	vals map[string]string
}

func (e *memEnv) Get(k string) string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.vals[k]
}

func (e *memEnv) Set(k, v string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.vals[k] = v
	return nil
}

type memSettings struct {
	mu           sync.Mutex
	apiKey       string
	baseURL      string
	roles        any
	liveProvider string
	usableLive   map[string]bool
}

func (m *memSettings) NeoRouter(context.Context, int64, string) (string, string, any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.apiKey, m.baseURL, m.roles, nil
}

func (m *memSettings) SaveUserNeoRouter(_ context.Context, _ int64, _ string, baseURL, apiKey string, roles []string, _ bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.baseURL = baseURL
	m.apiKey = apiKey
	m.roles = roles
	return nil
}

func (m *memSettings) ClearUserNeoRouter(context.Context, int64, string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.baseURL = ""
	m.apiKey = ""
	m.roles = nil
	return nil
}

func (m *memSettings) UpdateUserRoles(_ context.Context, _ int64, _ string, roles []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.roles = roles
	return nil
}

func (m *memSettings) GetVoiceLiveProvider(context.Context, int64, string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.liveProvider, nil
}

func (m *memSettings) SetVoiceLiveProvider(_ context.Context, _ int64, _ string, provider string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.liveProvider = provider
	return nil
}

func (m *memSettings) IsLiveProviderUsable(_ context.Context, _ string, _ int64, _ string, provider string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.usableLive[provider], nil
}

type memAccounts struct {
	admins map[int64]bool
}

func (a *memAccounts) IsAdmin(_ context.Context, userID int64) bool { return a.admins[userID] }
func (a *memAccounts) ResolveAgentID(_ context.Context, _ int64, raw string) string {
	if raw == "" {
		return "main"
	}
	return raw
}

func newTestSessions(t *testing.T) *sessionx.Manager {
	t.Helper()
	db, err := dbx.Open(context.Background(), t.TempDir()+"/sessions.db", dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store, err := sessionx.NewStore(context.Background(), db.W)
	if err != nil {
		t.Fatal(err)
	}
	mgr, err := sessionx.NewManager(store, sessionx.Options{Name: "neoagent.sid", Secrets: []string{"test-secret"}})
	if err != nil {
		t.Fatal(err)
	}
	return mgr
}

func withSession(t *testing.T, mgr *sessionx.Manager, userID int64, h http.Handler) http.Handler {
	t.Helper()
	return mgr.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if userID > 0 {
			sessionx.FromContext(r.Context()).Set("userId", userID)
		}
		h.ServeHTTP(w, r)
	}))
}

func TestStoredRoles(t *testing.T) {
	for _, test := range []struct {
		stored any
		want   []string
	}{
		{nil, Roles.Names()},
		{[]any{"search", "chat", "unknown", 3.0}, []string{"chat", "search"}},
		{"images, chat", []string{"chat", "images"}},
		{[]any{}, []string{}},
	} {
		if got := storedRoles(test.stored); !slices.Equal(got, test.want) {
			t.Errorf("storedRoles(%v) = %v", test.stored, got)
		}
	}
}

func TestRoutesAndDeviceSignIn(t *testing.T) {
	var tokenCalls int
	routerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/device/code":
			w.Write([]byte(`{"device_code":"dc1","user_code":"ABCD-1234","verification_uri":"https://router.example/approve","interval":1,"expires_in":60}`))
		case "/oauth/token":
			tokenCalls++
			if tokenCalls == 1 {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error":"authorization_pending"}`))
				return
			}
			w.Write([]byte(`{"access_token":"nrt_new_key"}`))
		case "/v1/models":
			w.Write([]byte(`{"data":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer routerSrv.Close()

	env := &memEnv{vals: map[string]string{}}
	settings := &memSettings{usableLive: map[string]bool{}}
	svc := New(Config{
		Env:        env,
		Settings:   settings,
		Accounts:   &memAccounts{admins: map[int64]bool{1: true}},
		HTTPClient: routerSrv.Client(),
		Checker: &cloudsec.Checker{
			Lookup: func(context.Context, string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
			},
		},
	})
	defer svc.Close()

	mux := http.NewServeMux()
	svc.Routes(mux)
	mgr := newTestSessions(t)

	// Unauthenticated -> 401
	rec := httptest.NewRecorder()
	withSession(t, mgr, 0, mux).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/neorouter", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Non-admin trying server scope -> 403
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/neorouter/server", nil)
	withSession(t, mgr, 2, mux).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}

	// Admin connects server scope via device flow
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/neorouter/connect", strings.NewReader(`{"scope":"server","address":"`+routerSrv.URL+`"}`))
	withSession(t, mgr, 1, mux).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("connect status %d: %s", rec.Code, rec.Body.String())
	}
	var started neorouter.SignInStarted
	if err := json.Unmarshal(rec.Body.Bytes(), &started); err != nil || started.ID == "" || started.UserCode != "ABCD-1234" {
		t.Fatalf("unexpected start response: %s", rec.Body.String())
	}

	// Poll until completed
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		rec = httptest.NewRecorder()
		withSession(t, mgr, 1, mux).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/neorouter/connect/"+started.ID, nil))
		if rec.Code == http.StatusOK {
			var st neorouter.SignInStatus
			_ = json.Unmarshal(rec.Body.Bytes(), &st)
			if st.Status == "completed" {
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if env.Get(neorouter.EnvAPIKey) != "nrt_new_key" {
		t.Fatalf("expected server key saved, got %q", env.Get(neorouter.EnvAPIKey))
	}

	// Update roles & disconnect
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/neorouter/server/roles", strings.NewReader(`{"roles":["chat","search"]}`))
	withSession(t, mgr, 1, mux).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update roles status %d: %s", rec.Code, rec.Body.String())
	}
	if env.Get(neorouter.EnvRoles) != "chat,search" {
		t.Fatalf("expected roles chat,search, got %q", env.Get(neorouter.EnvRoles))
	}
	// Switching every role off is not the same as never having chosen any.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/neorouter/server/roles", strings.NewReader(`{"roles":[]}`))
	withSession(t, mgr, 1, mux).ServeHTTP(rec, req)
	if server := svc.ServerConnection(); rec.Code != http.StatusOK || server == nil || len(server.Roles) != 0 {
		t.Fatalf("all roles off: %d, %+v", rec.Code, server)
	}

	// A person connects their own, then disconnects it.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/neorouter/connect", strings.NewReader(`{"scope":"user","address":"`+routerSrv.URL+`"}`))
	withSession(t, mgr, 2, mux).ServeHTTP(rec, req)
	if err := json.Unmarshal(rec.Body.Bytes(), &started); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("user connect: %d %s", rec.Code, rec.Body)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if own, _ := svc.UserConnection(context.Background(), 2, "main"); own != nil {
			if own.Scope != neorouter.ScopeUser || own.APIKey != "nrt_new_key" || !own.HasRole(RoleSandbox) {
				t.Fatalf("own connection = %+v", own)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the person's key was not saved")
		}
	}
	rec = httptest.NewRecorder()
	withSession(t, mgr, 2, mux).ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/neorouter/user", nil))
	if own, _ := svc.UserConnection(context.Background(), 2, "main"); rec.Code != http.StatusOK || own != nil {
		t.Fatalf("disconnect: %d, %+v", rec.Code, own)
	}
}

func TestOperatorRouterMayBePrivateButUserRouterMayNot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"data":[]}`)) }))
	defer srv.Close()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("private user endpoint was contacted") }))
	defer other.Close()
	env := &memEnv{vals: map[string]string{"NEOROUTER_BASE_URL": srv.URL, "NEOROUTER_API_KEY": "key"}}
	svc := New(Config{Env: env})
	defer svc.Close()
	server := svc.ServerConnection()
	if _, err := svc.ListModels(context.Background(), server, "moderation"); err != nil {
		t.Fatalf("operator router: %v", err)
	}
	same := &neorouter.Connection{Scope: "user", APIBase: server.APIBase, APIKey: "user-key"}
	if _, err := svc.ListModels(context.Background(), same, "moderation"); err != nil {
		t.Fatalf("user key on operator router: %v", err)
	}
	user := &neorouter.Connection{Scope: "user", APIBase: other.URL + "/v1", APIKey: "key"}
	if _, err := svc.ListModels(context.Background(), user, "moderation"); err == nil {
		t.Fatal("user supplied private router accepted")
	}
}
