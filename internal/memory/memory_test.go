package memory

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
)

func newTestMemory(t *testing.T) (*Manager, *API, *http.ServeMux) {
	t.Helper()
	ctx := context.Background()
	db := schematest.Open(t, t.TempDir()+"/memory.db")
	if _, err := db.W.ExecContext(ctx, `INSERT INTO users (id, username, email, password) VALUES (1, 'alice', 'alice@example.com', 'hash')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.ExecContext(ctx, `INSERT INTO agents (id, user_id, slug, display_name, is_default) VALUES ('main', 1, 'main', 'Main', 1)`); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(localSecretPrefix, "fallback-secret-key-32bytes!")
	if err != nil {
		t.Fatal(err)
	}
	mm, err := New(ctx, Config{
		DB:           db,
		AgentDataDir: t.TempDir(),
		LocalBox:     box,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mm.Stop)

	api := NewAPI(APIConfig{
		Memory: mm,
		UserID: func(*http.Request) (int64, bool) { return 1, true },
	})
	mux := http.NewServeMux()
	api.Routes(mux)
	return mm, api, mux
}

func doJSON(t *testing.T, mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestMemoryCRUDRecallAndCoreRoutes(t *testing.T) {
	_, _, mux := newTestMemory(t)

	// Save a memory
	rec := doJSON(t, mux, http.MethodPost, "/api/memory/memories", `{
		"content":"Alice prefers dark roast coffee in the morning.",
		"category":"preferences",
		"importance":0.8
	}`)
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("save memory status %d: %s", rec.Code, rec.Body.String())
	}
	var saved map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("unmarshal save: %v", err)
	}
	memID, _ := saved["id"].(string)
	if memID == "" {
		t.Fatalf("expected memory id in %s", rec.Body.String())
	}

	// List memories
	rec = doJSON(t, mux, http.MethodGet, "/api/memory/memories", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "dark roast coffee") {
		t.Fatalf("list status %d: %s", rec.Code, rec.Body.String())
	}

	// Recall via FTS5
	rec = doJSON(t, mux, http.MethodPost, "/api/memory/memories/recall", `{"query":"coffee"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), memID) {
		t.Fatalf("recall status %d: %s", rec.Code, rec.Body.String())
	}

	// Update memory
	rec = doJSON(t, mux, http.MethodPut, "/api/memory/memories/"+memID, `{"content":"Alice prefers espresso."}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status %d: %s", rec.Code, rec.Body.String())
	}

	// Delete memory
	rec = doJSON(t, mux, http.MethodDelete, "/api/memory/memories/"+memID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status %d: %s", rec.Code, rec.Body.String())
	}

	// Core memory put / get / delete
	rec = doJSON(t, mux, http.MethodPut, "/api/memory/core/timezone", `{"value":"Europe/Berlin"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("put core status %d: %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, mux, http.MethodGet, "/api/memory/core", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Europe/Berlin") {
		t.Fatalf("get core status %d: %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, mux, http.MethodDelete, "/api/memory/core/timezone", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete core status %d: %s", rec.Code, rec.Body.String())
	}
}

// An archived memory leaves the search and comes back with everything it was
// found by; no one else's memory is touched.
func TestArchivedMemoryIsFoundAgainOnceRestored(t *testing.T) {
	ctx := t.Context()
	db, _, mm := newReplayStack(t, nil, nil, false)
	agent, err := mm.agentID(ctx, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec(`INSERT INTO memories (id, user_id, agent_id, category, content) VALUES ('tea', 1, ?, 'preferences', 'Maya drinks green tea')`, agent); err != nil {
		t.Fatal(err)
	}
	if _, err := mm.upsertMemoryIntelligence(ctx, 1, agent, "tea", intelligenceInput{content: "Maya drinks green tea", category: "preferences"}); err != nil {
		t.Fatal(err)
	}
	entry := func() (out string) {
		t.Helper()
		if err := db.R.QueryRow(`SELECT COALESCE(group_concat(content || '|' || category || '|' || entities), '') FROM memories_fts WHERE memories_fts MATCH 'tea'`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	archive := func(archived bool, user int64) {
		t.Helper()
		if _, err := mm.ArchiveMemories(ctx, []string{"tea"}, archived, user); err != nil {
			t.Fatal(err)
		}
	}
	before := entry()
	if !strings.Contains(before, "Maya") {
		t.Fatalf("indexed as %q", before)
	}
	archive(true, 2)
	if got := entry(); got != before {
		t.Fatalf("another user's request changed the entry to %q", got)
	}
	archive(true, 1)
	if got := entry(); got != "" {
		t.Fatalf("archived, still found as %q", got)
	}
	archive(false, 1)
	archive(false, 1)
	if got := entry(); got != before {
		t.Fatalf("restored as %q, was %q", got, before)
	}
}

// Nothing keeps the text of a deleted memory.
func TestDeletedMemoryLeavesNoText(t *testing.T) {
	ctx := t.Context()
	db, _, mm := newReplayStack(t, nil, nil, false)
	agent, err := mm.agentID(ctx, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec(`INSERT INTO memories (id, user_id, agent_id, category, content) VALUES ('code', 1, ?, 'events', 'The garage code is 4711')`, agent); err != nil {
		t.Fatal(err)
	}
	if views, err := mm.MaterializeKnowledgeViews(ctx, 1, ""); err != nil || len(views) == 0 {
		t.Fatalf("%d views, %v", len(views), err)
	}
	if n, err := mm.DeleteMemories(ctx, []string{"code"}, 1); err != nil || n != 1 {
		t.Fatalf("deleted %d, %v", n, err)
	}
	var left int
	if err := db.R.QueryRow(`SELECT COUNT(*) FROM materialized_knowledge_views WHERE markdown_text LIKE '%4711%' OR summary LIKE '%4711%'`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d views still quote it, %v", left, err)
	}
}
