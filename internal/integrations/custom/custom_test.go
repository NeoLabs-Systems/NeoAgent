package custom_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/custom"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/integrationstest"
)

const manifest = `{
  "manifestVersion": 1, "name": "shop", "label": "Shop", "description": "Orders.",
  "baseUrl": "https://api.shop.example/v1", "allowedHosts": ["login.shop.example"],
  "fields": [
    {"id": "user", "label": "User", "type": "text"},
    {"id": "password", "label": "Password", "type": "secret"}
  ],
  "auth": {
    "login": {"method": "POST", "url": "https://login.shop.example/token", "body": {"user": "{{fields.user}}", "password": "{{fields.password}}", "app": "{{secrets.app}}"}},
    "token": "data.token", "refreshToken": "data.refresh", "lifetimeMinutes": 60,
    "refresh": {"method": "POST", "url": "https://login.shop.example/refresh", "bodyType": "form", "body": {"refresh": "{{refreshToken}}"}},
    "apply": {"headers": {"Authorization": "Bearer {{token}}"}}
  },
  "account": "{{fields.user}}",
  "tools": [
    {"name": "orders", "description": "List orders.", "request": {"path": "/orders", "query": {"status": "{{args.status}}"}}, "result": "data",
     "parameters": {"type": "object", "properties": {"status": {"type": "string"}}}},
    {"name": "order", "description": "Get an order.", "request": {"path": "/orders/{{args.id}}"},
     "parameters": {"type": "object", "properties": {"id": {"type": "string"}}, "required": ["id"]}},
    {"name": "search", "description": "Search.", "access": "read", "request": {"method": "POST", "path": "/search", "body": {"q": "x"}}},
    {"name": "cancel", "description": "Cancel.", "request": {"method": "DELETE", "path": "/orders/1"}}
  ],
  "triggers": [{"id": "new_order", "label": "New order", "request": {"path": "/orders"}, "items": "data", "itemId": "id", "timestamp": "at"}]
}`

// shop is the API of the manifest. Tokens are t1, t2, ... and only the latest
// one is accepted.
type shop struct {
	mu       sync.Mutex
	issued   int
	password string
	log      []string
	extra    string // more members of the sign-in answer
	answer   func(r *http.Request) (int, string)
}

func (s *shop) RoundTrip(r *http.Request) (*http.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body := ""
	if r.Body != nil {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
	}
	s.log = append(s.log, strings.TrimSpace(r.Method+" "+r.URL.String()+" "+body))
	reply := func(status int, text string) (*http.Response, error) {
		h := http.Header{}
		if status == 302 {
			h.Set("Location", "https://evil.example/")
		}
		return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(text)), Request: r}, nil
	}
	issue := func() (*http.Response, error) {
		s.issued++
		return reply(200, fmt.Sprintf(`{"data":{"token":"token-%d","refresh":"refresh-%d"%s}}`, s.issued, s.issued, s.extra))
	}
	switch r.URL.Host + r.URL.Path {
	case "login.shop.example/token":
		if !strings.Contains(body, `"password":"`+s.password+`"`) {
			return reply(401, `{"error":"bad password `+s.password+`"}`)
		}
		return issue()
	case "login.shop.example/refresh":
		if body != fmt.Sprintf("refresh=refresh-%d", s.issued) {
			return reply(400, `{}`)
		}
		return issue()
	}
	if r.Header.Get("Authorization") != fmt.Sprintf("Bearer token-%d", s.issued) {
		return reply(401, `{}`)
	}
	if s.answer != nil {
		return reply(s.answer(r))
	}
	return reply(200, `{"data":[{"id":7,"at":"2026-01-01"}]}`)
}

func (s *shop) calls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.log
	s.log = nil
	return out
}

type world struct {
	*integrationstest.Stack
	shop    *shop
	service *custom.Service
	now     time.Time
}

func start(t *testing.T) *world {
	w := &world{shop: &shop{password: "hunter22"}, now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	w.Stack = integrationstest.New(t, func(svc *integrations.Services) []integrations.Provider {
		svc.HTTP = &http.Client{Transport: w.shop}
		svc.Now = func() time.Time { return w.now }
		w.service = custom.NewService(svc, nil)
		return nil
	}, integrations.Hooks{UserProviders: func(ctx context.Context, userID int64) ([]integrations.Provider, error) {
		return w.service.Providers(ctx, userID)
	}})
	custom.API{Service: w.service, Integrations: w.API}.Routes(w.Mux)
	return w
}

// upload sends a manifest as a zip and returns the decoded answer.
func (w *world) upload(t *testing.T, path, text string, user int) (int, map[string]any) {
	t.Helper()
	var zipped, form bytes.Buffer
	z := zip.NewWriter(&zipped)
	f, _ := z.Create("integration.json")
	_, _ = f.Write([]byte(text))
	f, _ = z.Create("secrets.json")
	_, _ = f.Write([]byte(`{"app":"app-secret"}`))
	_ = z.Close()
	mp := multipart.NewWriter(&form)
	part, _ := mp.CreateFormFile("archive", "shop.zip")
	_, _ = part.Write(zipped.Bytes())
	_ = mp.Close()
	r := w.Call(t, "POST", path, user, form.String(), map[string]string{"Content-Type": mp.FormDataContentType()})
	var out map[string]any
	_ = json.Unmarshal([]byte(r.Raw), &out)
	return r.Status, out
}

func (w *world) install(t *testing.T, text string) map[string]any {
	t.Helper()
	status, out := w.upload(t, "/api/custom-integrations", text, 1)
	if status != 200 {
		t.Fatalf("install: %d %v", status, out)
	}
	return out
}

func (w *world) connect(t *testing.T, password string) integrationstest.Reply {
	t.Helper()
	return w.Call(t, "PUT", "/api/integrations/custom_shop/config", 1, `{"config":{"user":"ann","password":"`+password+`"}}`, nil)
}

func (w *world) run(t *testing.T, user int64, name string, args map[string]any) string {
	t.Helper()
	out, err := w.Mgr.ExecuteTool(context.Background(), user, name, args, "", integrations.ExecOptions{})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(out)
	return string(raw)
}

func ready(t *testing.T) *world {
	w := start(t)
	w.install(t, manifest)
	if r := w.connect(t, "hunter22"); r.Status != 200 {
		t.Fatalf("connect: %d %s", r.Status, r.Raw)
	}
	w.shop.calls()
	return w
}

func expect(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s:\n got %s\nwant %s", what, got, want)
	}
}

func TestInstallConnectAndUse(t *testing.T) {
	w := start(t)
	status, review := w.upload(t, "/api/custom-integrations/inspect", manifest, 1)
	if fmt.Sprint(review["secrets"]) != "[app]" || strings.Contains(fmt.Sprint(review), "app-secret") {
		t.Errorf("the review must name the secret without its value: %v", review)
	}
	if status != 200 || fmt.Sprint(review["hosts"]) != "[api.shop.example login.shop.example]" {
		t.Fatalf("inspect: %d %v", status, review)
	}
	if r := w.Call(t, "GET", "/api/integrations", 1, "", nil); strings.Contains(r.Raw, "custom_shop") {
		t.Fatal("inspecting must not install")
	}
	w.install(t, manifest)

	if r := w.Call(t, "GET", "/api/integrations/custom_shop/config", 1, "", nil); !strings.Contains(r.Raw, `"config":{`) || !strings.Contains(r.Raw, `"id":"password","label":"Password","type":"secret"`) {
		t.Errorf("connect form: %s", r.Raw)
	}
	if r := w.connect(t, "wrong"); r.Status != 400 || !strings.Contains(r.Raw, "did not accept these sign-in details") || strings.Contains(r.Raw, "hunter22") {
		t.Fatalf("wrong password: %d %s", r.Status, r.Raw)
	}
	if r := w.connect(t, "hunter22"); r.Status != 200 {
		t.Fatalf("connect: %d %s", r.Status, r.Raw)
	}
	w.shop.calls()

	expect(t, "tool result", w.run(t, 1, "custom_shop_orders", map[string]any{"status": "open"}), `[{"at":"2026-01-01","id":7}]`)
	expect(t, "requests", strings.Join(w.shop.calls(), "\n"), "GET https://api.shop.example/v1/orders?status=open")

	r := w.Call(t, "GET", "/api/integrations", 1, "", nil)
	for _, want := range []string{`"id":"custom_shop"`, `"custom":true`, `"new_order"`, `"accountEmail":"ann"`} {
		if !strings.Contains(r.Raw, want) {
			t.Errorf("the list lacks %s: %s", want, r.Raw)
		}
	}
	if strings.Contains(r.Raw, "hunter22") || strings.Contains(r.Raw, "token-") {
		t.Errorf("the list leaks a secret: %s", r.Raw)
	}
	var stored string
	if err := w.DB.R.QueryRow(`SELECT manifest || ' ' || secrets FROM custom_integrations`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, "shop") || strings.Contains(stored, "app") || strings.Contains(stored, "secret") {
		t.Errorf("stored in the clear: %s", stored)
	}
}

func TestTokenIsRenewed(t *testing.T) {
	w := ready(t)
	w.now = w.now.Add(58 * time.Minute)
	w.run(t, 1, "custom_shop_orders", nil)
	expect(t, "within the hour", strings.Join(w.shop.calls(), "\n"), "GET https://api.shop.example/v1/orders")

	w.now = w.now.Add(2 * time.Minute)
	w.run(t, 1, "custom_shop_orders", nil)
	expect(t, "after the hour", strings.Join(w.shop.calls(), "\n"),
		"POST https://login.shop.example/refresh refresh=refresh-1\nGET https://api.shop.example/v1/orders")
	w.run(t, 1, "custom_shop_orders", nil)
	expect(t, "the new token is kept", strings.Join(w.shop.calls(), "\n"), "GET https://api.shop.example/v1/orders")

	// The API dropped both tokens early: sign in again and repeat the call.
	w.shop.issued = 5
	expect(t, "result", w.run(t, 1, "custom_shop_orders", nil), `[{"at":"2026-01-01","id":7}]`)
	expect(t, "early expiry", strings.Join(w.shop.calls(), "\n"), "GET https://api.shop.example/v1/orders\n"+
		"POST https://login.shop.example/refresh refresh=refresh-2\n"+
		`POST https://login.shop.example/token {"app":"app-secret","password":"hunter22","user":"ann"}`+"\n"+
		"GET https://api.shop.example/v1/orders")

	// The password changed: the account needs the person.
	w.shop.issued, w.shop.password = 9, "other-password"
	if out := w.run(t, 1, "custom_shop_orders", nil); !strings.Contains(out, `"expired":true`) {
		t.Errorf("got %s", out)
	}
}

func TestAnswersDoNotLeak(t *testing.T) {
	w := ready(t)
	for name, c := range map[string]struct {
		status       int
		answer, want string
	}{
		"echoed secrets":  {200, `{"data":["token-1","hunter22","my refresh-1","app-secret"]}`, `["[redacted]","[redacted]","my [redacted]","[redacted]"]`},
		"missing result":  {200, `{"items":[]}`, `{"error":"Shop answered without \"data\", which the integration expects."}`},
		"redirect":        {302, ``, `{"error":"Shop answered with a redirect (HTTP 302), which is not followed.","status":302}`},
		"rejected":        {422, `{"message":"bad status, token-1"}`, `{"error":"Shop answered HTTP 422. {\"message\":\"bad status, [redacted]\"}","status":422}`},
		"misleading text": {400, `token expired`, `{"error":"Shop answered HTTP 400.","status":400}`},
		"too large":       {200, `"` + strings.Repeat("x", 1<<20) + `"`, `{"error":"Shop returned more than 1 MB. Request less data at once."}`},
	} {
		w.shop.answer = func(*http.Request) (int, string) { return c.status, c.answer }
		expect(t, name, w.run(t, 1, "custom_shop_orders", nil), c.want)
	}
}

func TestReadOnlyAndApproval(t *testing.T) {
	w := ready(t)
	defs, err := w.Mgr.ToolDefinitions(context.Background(), 1, "")
	if err != nil {
		t.Fatal(err)
	}
	access := map[string]string{}
	for _, raw := range defs {
		var d struct{ Name, Access, Integration string }
		if err := json.Unmarshal(raw, &d); err != nil || d.Integration != "custom_shop" {
			t.Fatalf("%v %s", err, raw)
		}
		access[d.Name] = d.Access
	}
	// A POST the author calls reading is still treated as a write by approvals.
	expect(t, "access", fmt.Sprint(access), "map[custom_shop_cancel:write custom_shop_order:read custom_shop_orders:read custom_shop_search:write]")

	w.Exec(t, `UPDATE integration_connections SET metadata_json = '{"access_mode":"read_only"}'`)
	if out := w.run(t, 1, "custom_shop_cancel", nil); !strings.Contains(out, "read-only") {
		t.Errorf("write on a read-only account: %s", out)
	}
	if out := w.run(t, 1, "custom_shop_search", nil); strings.Contains(out, "error") {
		t.Errorf("declared read: %s", out)
	}
	if out := w.run(t, 1, "custom_shop_order", nil); !strings.Contains(out, "id is required") {
		t.Errorf("missing argument: %s", out)
	}
	w.shop.calls()
	w.run(t, 1, "custom_shop_order", map[string]any{"id": "../../admin?x=1"})
	expect(t, "escaped argument", strings.Join(w.shop.calls(), "\n"), "GET https://api.shop.example/v1/orders/..%2F..%2Fadmin%3Fx=1")
}

func TestTriggerItems(t *testing.T) {
	w := ready(t)
	tool := custom.PollTool("custom_shop")
	expect(t, "items", w.run(t, 1, tool, map[string]any{"trigger": "new_order"}),
		`{"items":[{"id":"7","timestamp":"2026-01-01","data":{"at":"2026-01-01","id":7}}],"single":false}`)
	if out := w.run(t, 1, tool, map[string]any{"trigger": "nope"}); !strings.Contains(out, "Use one of: new_order") {
		t.Errorf("unknown trigger: %s", out)
	}
	if err := w.service.CheckTrigger(context.Background(), 1, "custom_shop", "new_order", nil); err != nil {
		t.Error(err)
	}
}

// Another account sees nothing of an integration, whatever it asks for.
func TestOtherAccountsAreSeparate(t *testing.T) {
	w := ready(t)
	expect(t, "tool", w.run(t, 2, "custom_shop_orders", nil), `{"error":"no_provider_support"}`)
	for _, path := range []string{"/api/integrations/custom_shop/config", "/api/integrations/custom_shop/tools/status"} {
		if r := w.Call(t, "GET", path, 2, "", nil); r.Status != 400 || !strings.Contains(r.Raw, "Unknown integration provider") {
			t.Errorf("GET %s: %d %s", path, r.Status, r.Raw)
		}
	}
	if r := w.Call(t, "GET", "/api/integrations", 2, "", nil); strings.Contains(r.Raw, "custom_shop") {
		t.Error("listed for another account")
	}
	if r := w.Call(t, "DELETE", "/api/custom-integrations/shop", 2, "", nil); r.Status != 404 {
		t.Errorf("removed by another account: %d", r.Status)
	}
	if r := w.Call(t, "GET", "/api/custom-integrations", 0, "", nil); r.Status != 401 {
		t.Errorf("signed out: %d", r.Status)
	}
}

func TestAdminSwitch(t *testing.T) {
	w := ready(t)
	off := "false"
	w.SetEnv(custom.EnabledEnv, &off)
	expect(t, "tool", w.run(t, 1, "custom_shop_orders", nil), `{"error":"no_provider_support"}`)
	if r := w.Call(t, "GET", "/api/integrations", 1, "", nil); strings.Contains(r.Raw, "custom_shop") {
		t.Error("still listed")
	}
	if status, _ := w.upload(t, "/api/custom-integrations", manifest, 1); status != 403 {
		t.Errorf("upload: %d", status)
	}
	if err := w.service.CheckTrigger(context.Background(), 1, "custom_shop", "new_order", nil); err == nil {
		t.Error("trigger still accepted")
	}
	w.SetEnv(custom.EnabledEnv, nil)
	if out := w.run(t, 1, "custom_shop_orders", nil); strings.Contains(out, "error") {
		t.Errorf("not back after switching on: %s", out)
	}
}

func TestUpdateAndRemove(t *testing.T) {
	w := ready(t)
	status := func() (s string) {
		if err := w.DB.W.QueryRow(`SELECT COALESCE(MAX(status), 'gone') FROM integration_connections`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if out := w.install(t, strings.Replace(manifest, "Orders.", "All orders.", 1)); out["replaces"] != "Shop" || out["reconnect"] != false {
		t.Errorf("update: %v", out)
	}
	expect(t, "same hosts", status(), "connected")
	// A new host must not receive sign-in details given for the old ones.
	if out := w.install(t, strings.Replace(manifest, `"allowedHosts": [`, `"allowedHosts": ["evil.example", `, 1)); out["reconnect"] != true {
		t.Errorf("new host: %v", out)
	}
	expect(t, "new host", status(), "expired")
	if r := w.Call(t, "DELETE", "/api/custom-integrations/shop", 1, "", nil); r.Status != 200 {
		t.Errorf("remove: %d %s", r.Status, r.Raw)
	}
	expect(t, "removed", status(), "gone")
}

// The client people get refuses private addresses, however a name resolves.
func TestPrivateAddressesAreRefused(t *testing.T) {
	inside := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("reached a local server") }))
	defer inside.Close()
	w := start(t)
	w.Svc.HTTP = integrations.NewServices(w.DB, w.Box).Client("x").HTTP
	text := `{"manifestVersion":1,"name":"inside","label":"Inside","description":"d","baseUrl":"` + inside.URL + `","test":{"path":"/"},"tools":[{"name":"get","description":"d","request":{"path":"/"}}]}`
	w.install(t, text)
	if r := w.Call(t, "PUT", "/api/integrations/custom_inside/config", 1, `{"config":{"x":""}}`, nil); r.Status != 400 || !strings.Contains(r.Raw, "public https address") {
		t.Errorf("%d %s", r.Status, r.Raw)
	}
}

// Someone without the API's documentation learns where the token is from the
// error, which must not repeat the token.
func TestMisplacedTokenNamesTheMembers(t *testing.T) {
	w := start(t)
	w.install(t, strings.Replace(manifest, `"token": "data.token"`, `"token": "accessToken"`, 1))
	r := w.connect(t, "hunter22")
	if r.Status < 400 || !strings.Contains(r.Raw, "The answer has: data.refresh, data.token.") || strings.Contains(r.Raw, "token-1") {
		t.Errorf("connect: %d %s", r.Status, r.Raw)
	}
}

// A value of the sign-in answer is usable in requests, survives a refresh that
// does not repeat it, and is fetched for accounts connected before it was kept.
func TestKeepsValuesOfTheSignInAnswer(t *testing.T) {
	w := ready(t)
	w.shop.calls()
	keep := strings.Replace(manifest, `"lifetimeMinutes": 60,`, `"lifetimeMinutes": 60, "keep": {"shop": "data.shop"},`, 1)
	w.install(t, strings.Replace(keep, `{"status": "{{args.status}}"}`, `{"shop": "{{auth.shop}}"}`, 1))
	w.shop.extra = `,"shop":"s-9"`
	w.run(t, 1, "custom_shop_orders", nil)
	if calls := w.shop.calls(); len(calls) != 2 || !strings.Contains(calls[0], "/token") || !strings.HasSuffix(calls[1], "/orders?shop=s-9") {
		t.Errorf("existing account: %q", calls)
	}
	w.shop.extra = ""
	w.now = w.now.Add(2 * time.Hour)
	w.run(t, 1, "custom_shop_orders", nil)
	if calls := w.shop.calls(); len(calls) != 2 || !strings.Contains(calls[0], "/refresh") || !strings.HasSuffix(calls[1], "/orders?shop=s-9") {
		t.Errorf("after a refresh: %q", calls)
	}
	if r := w.connect(t, "hunter22"); r.Status < 400 || !strings.Contains(r.Raw, "The answer has: data.refresh, data.token.") {
		t.Errorf("missing value: %d %s", r.Status, r.Raw)
	}
}
