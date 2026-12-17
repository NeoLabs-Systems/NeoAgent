package artifacts

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

func TestDeviceLibrary(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	db, err := dbx.Open(ctx, filepath.Join(tmp, "db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.W.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO users (id,username,password) VALUES (1,'one','x'),(2,'two','x')")
	exec("INSERT INTO conversations (id,user_id,title) VALUES ('s1',1,'Design'),('s2',2,'Private')")
	exec("INSERT INTO agent_runs (id,user_id,conversation_id,device_target) VALUES ('r1',1,'s1','daytona'),('r2',2,'s2','local:private')")
	exec("INSERT INTO conversation_history (user_id,agent_run_id,conversation_id,role,content) VALUES (1,'r1','s1','assistant',?),(2,'r2','s2','assistant','https://private.test'),(1,'r1','s1','tool','https://not-public.test')", "[Sources](https://example.test/guide)\n\n| Fruit | Qty |\n| --- | --- |\n| Apple | 1 |\n\n```mermaid\nflowchart LR\nA-->B\n```")
	store := Store{DB: db, Root: tmp}
	for i := 0; i < libraryPageSize+2; i++ {
		_, err := store.CreateBufferArtifact(ctx, "1", File{OriginalFilename: fmt.Sprintf("public-%d.txt", i), Content: []byte("ok")})
		if err != nil {
			t.Fatal(err)
		}
	}
	img, err := store.CreateBufferArtifact(ctx, "1", File{OriginalFilename: "figure.png", ContentType: "image/png", Metadata: map[string]any{"runId": "r1"}, Content: []byte("owned")})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.CreateBufferArtifact(ctx, "1", File{OriginalFilename: "foreign-reference.txt", Metadata: map[string]any{"runId": "r2"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.CreateBufferArtifact(ctx, "1", File{Kind: "workspace-file", OriginalFilename: "staged.csv", Metadata: map[string]any{"workspacePath": "/home/neo/workspace/out/staged.csv", "deviceTarget": "cloud", "runId": "r1"}})
	if err != nil {
		t.Fatal(err)
	}
	secret, err := store.CreateBufferArtifact(ctx, "2", File{OriginalFilename: "hidden.png", ContentType: "image/png"})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	uid := int64(1)
	New(Config{DB: db, Root: tmp, UserID: func(*http.Request) (int64, bool) { return uid, uid > 0 }}).Routes(mux)
	get := func(path string, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		return w.Body.String()
	}
	page := func(q string) libraryPage {
		t.Helper()
		s := get("/api/artifacts/library?"+q, 200)
		var v libraryPage
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(s, tmp) || strings.Contains(s, "private") || strings.Contains(s, "Private") {
			t.Fatalf("unowned data or disk path returned")
		}
		return v
	}
	if p := page("source=artifacts&kind=image&q=Design"); len(p.Items) != 1 || p.Items[0].ID != img.ID || p.Items[0].Device != "daytona" {
		t.Fatal(p)
	}
	if p := page("source=artifacts&q=staged.csv"); len(p.Items) != 1 || p.Items[0].WorkspacePath != "out/staged.csv" || p.Items[0].WorkspaceDevice != "cloud" {
		t.Fatal(p)
	}
	a := page("source=artifacts&kind=file")
	b := page(fmt.Sprintf("source=artifacts&kind=file&before=%d", a.Next))
	if len(a.Items) != libraryPageSize || len(b.Items) != 4 || b.Next != 0 {
		t.Fatal(a.Next, len(b.Items))
	}
	seen := map[string]bool{}
	for _, p := range []libraryPage{a, b} {
		for _, item := range p.Items {
			if seen[item.ID] {
				t.Fatal("duplicate")
			}
			seen[item.ID] = true
		}
	}
	if p := page("source=history&kind=link"); len(p.Items) != 1 || p.Items[0].Link != "https://example.test/guide" || p.Items[0].Session != "Design" {
		t.Fatal(p)
	}
	if p := page("source=history&kind=file"); len(p.Items) != 2 || p.Items[0].Name != "table.md" || p.Items[1].Name != "chart.mmd" {
		t.Fatal(p)
	}
	if p := page("source=history&q=apple"); len(p.Items) != 1 || p.Items[0].Text == "" {
		t.Fatal(p)
	}
	if get(URL(img.ID), 200) != "owned" {
		t.Fatal("wrong content")
	}
	get(URL(secret.ID), 404)
	get("/api/artifacts/library?source=history&before=oops", 400)
	uid = 0
	get("/api/artifacts/library?source=artifacts", 401)
	get(URL(img.ID), 401)
}
