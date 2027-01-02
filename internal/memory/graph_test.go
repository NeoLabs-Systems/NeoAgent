package memory

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// The memory map places an entity in the category that mentions it most,
// counts every current memory and sends only the newest of each category.
func TestEntityGraphPlacesEntitiesByCategory(t *testing.T) {
	ctx := t.Context()
	db, _, mm := newReplayStack(t, nil, nil, false)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.W.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	agent, err := mm.agentID(ctx, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO memory_entities (id, user_id, agent_id, entity_key, name, mention_count) VALUES ('apollo', 1, ?, 'apollo', 'Apollo', 4)`, agent)
	remember := func(category string, minute, archived int) string {
		id := uuid.NewString()
		exec(`INSERT INTO memories (id, user_id, agent_id, category, content, archived, created_at) VALUES (?, 1, ?, ?, ?, ?, ?)`,
			id, agent, category, fmt.Sprintf("%s %d about Apollo", category, minute), archived, fmt.Sprintf("2026-01-01 %02d:%02d:00", minute/60, minute%60))
		exec(`INSERT INTO memory_entity_mentions (entity_id, memory_id, user_id, agent_id, in_sentence) VALUES ('apollo', ?, 1, ?, 1)`, id, agent)
		return id
	}
	for minute := range 70 {
		remember("projects", minute, 0)
	}
	remember("identity", 1, 0)
	remember("user_fact", 2, 0) // the legacy name of identity
	remember("events", 3, 1)
	for minute, status := range []string{"superseded", "active"} {
		exec(`INSERT INTO memory_facts (id, user_id, agent_id, memory_id, category, subject, predicate, object, status) VALUES (?, 1, ?, ?, 'contacts', 'Maya', 'lives in', ?, ?)`,
			status, agent, remember("contacts", 200+minute, 0), status, status)
	}

	graph, err := mm.EntityGraphOf(ctx, 1, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(graph.Nodes) != 1 || graph.Nodes[0].Category != "projects" {
		t.Fatalf("nodes = %+v, want Apollo in projects", graph.Nodes)
	}
	if len(graph.MemoryCounts) != 3 || graph.MemoryCounts["projects"] != 70 || graph.MemoryCounts["identity"] != 2 || graph.MemoryCounts["contacts"] != 1 {
		t.Fatalf("counts = %v", graph.MemoryCounts)
	}
	if len(graph.Memories) != 63 {
		t.Fatalf("%d memories, want the newest 60 projects, both identity ones and the contact that still holds", len(graph.Memories))
	}
	if newest := graph.Memories[0]; newest.Content != "contacts 201 about Apollo" || len(newest.EntityIDs) != 1 || newest.EntityIDs[0] != "apollo" {
		t.Fatalf("newest = %+v", newest)
	}
}
