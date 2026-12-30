package accounterase

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/accounts"
	"github.com/NeoLabs-Systems/neoagent/internal/authapi"
	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/lockout"
	"github.com/NeoLabs-Systems/neolabs-go/passhash"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
)

type vectors struct {
	Seed          []string `json:"seed"`
	Export        string   `json:"export"`
	TablesCleared int      `json:"tablesCleared"`
	After         struct {
		Audit []map[string]any `json:"audit"`
	} `json:"after"`
}

func loadVectors(t *testing.T) vectors {
	t.Helper()
	raw, err := os.ReadFile("testdata/node_vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectors
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

type env struct {
	data     *Data
	users    *accounts.Repo
	dir      string
	sessions *sessionx.Store
	mgr      *sessionx.Manager
}

func newEnv(t *testing.T, seed []string) *env {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := dbx.Open(ctx, filepath.Join(dir, "neoagent.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	for _, s := range seed {
		if _, err := db.W.Exec(s); err != nil {
			t.Fatalf("seed %q: %v", s, err)
		}
	}
	sdb, err := dbx.Open(ctx, filepath.Join(dir, "sessions.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sdb.Close() })
	store, err := sessionx.NewStore(ctx, sdb.W)
	if err != nil {
		t.Fatal(err)
	}
	mgr, err := sessionx.NewManager(store, sessionx.Options{Name: "neoagent.sid", Secrets: []string{"s"}, MaxAge: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	return &env{dir: dir, sessions: store, mgr: mgr, users: &accounts.Repo{DB: db}, data: &Data{
		DB: db, DataDir: filepath.Join(dir, "data"), AgentDataDir: filepath.Join(dir, "agent"), Sessions: store,
	}}
}

func (e *env) account(t *testing.T, id int64) account.Account {
	t.Helper()
	a, err := e.users.Account(context.Background(), userid.FromInt(id))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func (e *env) export(t *testing.T, id int64) []byte {
	t.Helper()
	x, err := e.data.Exporter(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := x.WriteTo(context.Background(), &buf, e.account(t, id), time.Now()); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExportMatchesNode(t *testing.T) {
	v := loadVectors(t)
	e := newEnv(t, v.Seed)
	got := e.export(t, 1)
	var g, w map[string]any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, got)
	}
	if err := json.Unmarshal([]byte(v.Export), &w); err != nil {
		t.Fatal(err)
	}
	if _, err := time.Parse("2006-01-02T15:04:05.000Z", g["exportedAt"].(string)); err != nil {
		t.Errorf("exportedAt: %v", err)
	}
	delete(g, "exportedAt")
	delete(w, "exportedAt")
	// Every user-scoped table is listed, empty ones as []; Node left those
	// out.
	data := g["data"].(map[string]any)
	for k, rows := range data {
		if list, ok := rows.([]any); ok && len(list) == 0 {
			delete(data, k)
		}
	}
	// password_login_enabled says whether password sign-in is on; it is not a
	// secret, which Node's redaction missed.
	acc := w["data"].(map[string]any)["account"].(map[string]any)
	acc["password_login_enabled"] = float64(1)
	// Node had one chat per agent.
	for _, c := range w["data"].(map[string]any)["conversations"].([]any) {
		c.(map[string]any)["title_set"], c.(map[string]any)["read_history_id"] = float64(0), nil
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("export differs:\n got  %v\n want %v", g, w)
	}
	if !strings.Contains(string(got), `"password":"[redacted]"`) || !strings.Contains(string(got), "<&>") {
		t.Errorf("credentials must be redacted and HTML left unescaped:\n%s", got)
	}
}

func TestExportHoldsOnlyTheAccountsData(t *testing.T) {
	v := loadVectors(t)
	e := newEnv(t, v.Seed)
	got := string(e.export(t, 2))
	for _, theirs := range []string{"alice", "c1", "carol", "hi\\nthere"} {
		if strings.Contains(got, theirs) {
			t.Errorf("bob's export carries %q:\n%s", theirs, got)
		}
	}
	if !strings.Contains(got, `"userId":2`) || !strings.Contains(got, `"c2"`) {
		t.Errorf("bob's export misses his data:\n%s", got)
	}
}

func TestExportIncludesOnlyTheOwnersRoomTranscriptAndMembers(t *testing.T) {
	e := newEnv(t, loadVectors(t).Seed)
	for _, stmt := range []string{
		`INSERT INTO agents (id,user_id,slug,display_name) VALUES ('agent-a',1,'a','A'),('agent-b',2,'b','B')`,
		`INSERT INTO rooms (id,user_id,title) VALUES ('room-a',1,'A'),('room-b',2,'B')`,
		`INSERT INTO room_members (room_id,agent_id,position) VALUES ('room-a','agent-a',0),('room-b','agent-b',0)`,
		`INSERT INTO room_messages (room_id,content) VALUES ('room-a','first'),('room-b','other account'),('room-a','second')`,
	} {
		if _, err := e.data.DB.W.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	var export struct {
		Data struct {
			Members []struct {
				RoomID  string `json:"room_id"`
				AgentID string `json:"agent_id"`
			} `json:"room_members"`
			Messages []struct {
				RoomID  string `json:"room_id"`
				Content string `json:"content"`
			} `json:"room_messages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(e.export(t, 1), &export); err != nil {
		t.Fatal(err)
	}
	members, messages := export.Data.Members, export.Data.Messages
	if len(members) != 1 || members[0].RoomID != "room-a" || members[0].AgentID != "agent-a" {
		t.Fatalf("room members = %+v", members)
	}
	if len(messages) != 2 || messages[0].RoomID != "room-a" || messages[1].RoomID != "room-a" || messages[0].Content != "first" || messages[1].Content != "second" {
		t.Fatalf("room messages = %+v", messages)
	}
}

func TestEraseMatchesNode(t *testing.T) {
	v := loadVectors(t)
	e := newEnv(t, v.Seed)
	ctx := context.Background()
	for _, p := range []string{"data/artifacts/1/a.txt", "data/artifacts/2/b.txt", "agent/workspaces/1/f", "agent/workspaces/2/f"} {
		abs := filepath.Join(e.dir, p)
		if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(e.dir, "outside.txt")
	os.WriteFile(outside, []byte("keep"), 0o600)
	e.data.DB.W.Exec(`UPDATE artifacts SET storage_path = ? WHERE id = 'a1'`, outside)
	e.data.DB.W.Exec(`INSERT INTO login_failures (account_key, kind, failed_at_ms) VALUES ('confirm:user:1', 'password', 1), ('confirm:user:12', 'password', 1)`)

	d, err := e.data.Deleter().Delete(ctx, e.account(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	if n := d.Result["tablesCleared"]; n != v.TablesCleared {
		t.Errorf("tables cleared %v, node %d", n, v.TablesCleared)
	}

	col := func(q string) []string {
		rows, err := e.data.DB.W.Query(q)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var s string
			rows.Scan(&s)
			out = append(out, s)
		}
		return out
	}
	if got := col(`SELECT id FROM users ORDER BY id`); !reflect.DeepEqual(got, []string{"2", "3"}) {
		t.Errorf("users left: %v", got)
	}
	if got := col(`SELECT conversation_id FROM conversation_messages`); !reflect.DeepEqual(got, []string{"c2"}) {
		t.Errorf("messages left: %v", got)
	}
	if got := col(`SELECT account_key FROM login_failures`); !reflect.DeepEqual(got, []string{"confirm:user:12"}) {
		t.Errorf("throttle rows left: %v", got)
	}
	// Bob moved under Carol, the invite is revoked, and the audit log matches.
	if got := col(`SELECT managed_user_id || '>' || manager_user_id FROM user_delegations`); !reflect.DeepEqual(got, []string{"2>3"}) {
		t.Errorf("delegations: %v", got)
	}
	rows, _ := e.data.DB.W.Query(`SELECT action, actor_user_id, subject_user_id, detail_json FROM access_audit_log ORDER BY id`)
	defer rows.Close()
	var audit []map[string]any
	for rows.Next() {
		var action, detail string
		var actor, subject *int64
		rows.Scan(&action, &actor, &subject, &detail)
		m := map[string]any{"action": action, "detail_json": detail, "actor_user_id": nil, "subject_user_id": nil}
		if actor != nil {
			m["actor_user_id"] = float64(*actor)
		}
		if subject != nil {
			m["subject_user_id"] = float64(*subject)
		}
		audit = append(audit, m)
	}
	if !reflect.DeepEqual(audit, v.After.Audit) {
		t.Errorf("audit log:\n got  %v\n want %v", audit, v.After.Audit)
	}

	for p, want := range map[string]bool{
		"data/artifacts/1": false, "data/artifacts/2/b.txt": true,
		"agent/workspaces/1": false, "agent/workspaces/2/f": true, "outside.txt": true,
	} {
		_, err := os.Stat(filepath.Join(e.dir, p))
		if (err == nil) != want {
			t.Errorf("%s exists=%v want %v", p, err == nil, want)
		}
	}
}

func TestEraseKeepsPathsInside(t *testing.T) {
	e := newEnv(t, []string{
		`INSERT INTO users (id, username, password) VALUES (1, 'a', 'x')`,
		`INSERT INTO users (id, username, password) VALUES (2, 'b', 'x')`,
		`INSERT INTO artifacts (id, user_id, kind, backend, storage_path) VALUES ('a', 2, 'f', 'l', '../../victim.txt')`,
	})
	victim := filepath.Join(e.dir, "victim.txt")
	os.WriteFile(victim, []byte("x"), 0o600)
	os.MkdirAll(filepath.Join(e.dir, "data", "artifacts"), 0o700)
	if _, err := e.data.Deleter().Delete(context.Background(), e.account(t, 2)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(victim); err != nil {
		t.Error("a stored path escaped the artifacts directory")
	}
}

// ---- routes -----------------------------------------------------------------

const password = "correct horse battery"

func routeServer(t *testing.T, e *env) *httptest.Server {
	t.Helper()
	api, err := New(context.Background(), Config{Data: e.data, Account: account.Handlers{
		Directory: e.users, Identify: authapi.Identify, CurrentSession: authapi.CurrentSession,
		WriteError: authapi.WriteAccountError,
		Reauth: &account.Reauth{Lockout: lockout.Store{DB: e.data.DB.W},
			Verifier: &accounts.TwoFactor{DB: e.data.DB, Lockout: lockout.Store{DB: e.data.DB.W}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	api.Routes(mux)
	mux.Handle("DELETE /api/admin/users/{id}", api.AdminDelete())
	mux.HandleFunc("POST /test/login/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		sess := sessionx.FromContext(r.Context())
		sess.Regenerate()
		sess.Set("userId", id)
	})
	srv := httptest.NewServer(e.mgr.Middleware(mux))
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, c *http.Client, method, url, body string) (int, http.Header, string) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, string(raw)
}

func signedIn(t *testing.T, srv *httptest.Server, id int) *http.Client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	do(t, c, "POST", srv.URL+"/test/login/"+strconv.Itoa(id), "")
	return c
}

func seedAccounts(t *testing.T) []string {
	t.Helper()
	hash, err := passhash.Hash(password, 4)
	if err != nil {
		t.Fatal(err)
	}
	return []string{
		`INSERT INTO users (id, username, password, is_admin) VALUES (1, 'admin', '` + hash + `', 1)`,
		`INSERT INTO users (id, username, password, is_admin) VALUES (2, 'bob', '` + hash + `', 0)`,
		`INSERT INTO users (id, username, password, is_admin) VALUES (3, 'carol', '` + hash + `', 0)`,
		`INSERT INTO users (id, username, password, is_admin) VALUES (4, 'root', '` + hash + `', 1)`,
		`INSERT INTO conversations (id, user_id, title) VALUES ('cb', 2, 'bob chat'), ('cc', 3, 'carol chat')`,
	}
}

func TestExportRoute(t *testing.T) {
	e := newEnv(t, seedAccounts(t))
	srv := routeServer(t, e)

	if code, _, body := do(t, http.DefaultClient, "POST", srv.URL+"/api/account/export", `{"currentPassword":"`+password+`"}`); code != 401 || body != `{"error":"Unauthorized"}` {
		t.Fatalf("anonymous export: %d %s", code, body)
	}
	bob := signedIn(t, srv, 2)
	if code, _, _ := do(t, bob, "GET", srv.URL+"/api/account/export", ""); code != http.StatusMethodNotAllowed {
		t.Fatalf("the export is a POST now: %d", code)
	}
	if code, _, body := do(t, bob, "POST", srv.URL+"/api/account/export", `{}`); code != 401 || !strings.Contains(body, `"code":"WRONG_PASSWORD"`) {
		t.Fatalf("export without the password: %d %s", code, body)
	}
	code, h, body := do(t, bob, "POST", srv.URL+"/api/account/export", `{"currentPassword":"`+password+`"}`)
	if code != 200 || h.Get("Content-Disposition") != `attachment; filename="neoagent-data-export-2.json"` ||
		h.Get("Content-Type") != "application/json; charset=utf-8" || !strings.Contains(body, `"userId":2`) {
		t.Fatalf("export: %d %v %s", code, h, body)
	}
	if !strings.Contains(body, "bob chat") || strings.Contains(body, "carol chat") || strings.Contains(body, "$2") {
		t.Fatalf("the export must hold bob's data only, without the password hash:\n%s", body)
	}
}

func TestDeleteRoute(t *testing.T) {
	e := newEnv(t, seedAccounts(t))
	srv := routeServer(t, e)

	admin := signedIn(t, srv, 1)
	if code, _, body := do(t, admin, "POST", srv.URL+"/api/account/delete", `{"confirmUsername":"admin","currentPassword":"`+password+`"}`); code != 403 ||
		!strings.Contains(body, "neoagent admin revoke") || !strings.Contains(body, `"code":"ADMIN_SELF_DELETE"`) {
		t.Fatalf("admin delete: %d %s", code, body)
	}

	bob := signedIn(t, srv, 2)
	other := signedIn(t, srv, 2)
	if code, _, body := do(t, bob, "POST", srv.URL+"/api/account/delete", `{"confirmUsername":"nope","currentPassword":"`+password+`"}`); code != 400 ||
		!strings.Contains(body, `"code":"CONFIRMATION_MISMATCH"`) {
		t.Fatalf("wrong confirmation: %d %s", code, body)
	}
	if code, _, body := do(t, bob, "POST", srv.URL+"/api/account/delete", `{"confirmUsername":"bob","currentPassword":"wrong"}`); code != 401 ||
		!strings.Contains(body, `"code":"WRONG_PASSWORD"`) {
		t.Fatalf("wrong password: %d %s", code, body)
	}
	code, h, body := do(t, bob, "POST", srv.URL+"/api/account/delete", `{"confirmUsername":" Bob ","currentPassword":"`+password+`"}`)
	if code != 200 || !strings.HasPrefix(body, `{"ok":true,"tablesCleared":`) || !strings.Contains(h.Get("Set-Cookie"), "neoagent.sid=;") {
		t.Fatalf("delete: %d %v %s", code, h, body)
	}
	for _, c := range []*http.Client{bob, other} {
		if code, _, _ := do(t, c, "POST", srv.URL+"/api/account/export", `{"currentPassword":"`+password+`"}`); code != 401 {
			t.Errorf("every session must end with the account, got %d", code)
		}
	}
	var users, chats int
	e.data.DB.W.QueryRow(`SELECT COUNT(*) FROM users WHERE id = 2`).Scan(&users)
	e.data.DB.W.QueryRow(`SELECT COUNT(*) FROM conversations WHERE user_id = 3`).Scan(&chats)
	if users != 0 || chats != 1 {
		t.Errorf("bob's row must go and carol's data stay: users=%d carol chats=%d", users, chats)
	}
}

func TestAdminDeleteGuards(t *testing.T) {
	e := newEnv(t, seedAccounts(t))
	srv := routeServer(t, e)
	admin := signedIn(t, srv, 1)
	for _, tc := range []struct {
		path, code string
		status     int
	}{
		{"/api/admin/users/1", "CANNOT_DELETE_SELF", 400},
		{"/api/admin/users/4", "ADMIN_ACCOUNT", 403},
		{"/api/admin/users/99", "NOT_FOUND", 404},
		{"/api/admin/users/abc", "NOT_FOUND", 404},
	} {
		if code, _, body := do(t, admin, "DELETE", srv.URL+tc.path, ""); code != tc.status || !strings.Contains(body, `"code":"`+tc.code+`"`) {
			t.Errorf("%s: %d %s", tc.path, code, body)
		}
	}
	carol := signedIn(t, srv, 3)
	if code, _, body := do(t, admin, "DELETE", srv.URL+"/api/admin/users/3", ""); code != 200 || body != `{"success":true}` {
		t.Fatalf("admin delete: %d %s", code, body)
	}
	if code, _, _ := do(t, carol, "POST", srv.URL+"/api/account/export", `{"currentPassword":"`+password+`"}`); code != 401 {
		t.Errorf("the deleted account's sessions must end, got %d", code)
	}
	var n int
	e.data.DB.W.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	if n != 3 {
		t.Errorf("only carol may be gone: %d accounts left", n)
	}
}

// Thinking is a user's own: only their export carries it, and it goes with
// their account.
func TestThinkingFollowsItsAccount(t *testing.T) {
	e := newEnv(t, loadVectors(t).Seed)
	for _, stmt := range []string{
		`INSERT INTO agent_runs (id, user_id) VALUES ('think-1', 1), ('think-2', 2)`,
		`INSERT INTO agent_run_thinking (id, run_id, user_id, content, status, started_at) VALUES
			('t1', 'think-1', 1, 'thought of one', 'complete', ''), ('t2', 'think-2', 2, 'thought of two', 'complete', '')`,
	} {
		if _, err := e.data.DB.W.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if got := string(e.export(t, 1)); !strings.Contains(got, "thought of one") || strings.Contains(got, "thought of two") {
		t.Error("the export does not hold exactly the account's own thinking")
	}
	if _, err := e.data.Deleter().Delete(context.Background(), e.account(t, 1)); err != nil {
		t.Fatal(err)
	}
	var left string
	if err := e.data.DB.W.QueryRow(`SELECT group_concat(id) FROM agent_run_thinking`).Scan(&left); err != nil || left != "t2" {
		t.Fatalf("thinking left %q, %v", left, err)
	}
}
