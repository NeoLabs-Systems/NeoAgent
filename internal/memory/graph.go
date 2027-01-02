package memory

import (
	"context"
	"database/sql"

	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
)

// GraphNode is an entity with the memory category that mentions it most.
type GraphNode struct {
	Entity
	Category string `json:"category"`
}

// GraphEdge links two entities that current memories mention together.
type GraphEdge struct {
	Source string  `json:"source"`
	Target string  `json:"target"`
	Weight float64 `json:"weight"`
}

// GraphMemory is a current memory with the graph's entities it mentions.
type GraphMemory struct {
	ID        string   `json:"id"`
	Category  string   `json:"category"`
	Content   string   `json:"content"`
	CreatedAt *string  `json:"createdAt"`
	EntityIDs []string `json:"entityIds"`
}

// EntityGraph is what the app's memory map draws.
type EntityGraph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
	// Memories are the newest of each category, newest first.
	Memories []GraphMemory `json:"memories"`
	// MemoryCounts counts every current memory by category.
	MemoryCounts map[string]int `json:"memoryCounts"`
}

// currentMemory is a memory that recall would use: not archived, and with a fact
// that still holds unless it has none (see currentMemoryIDs).
const currentMemory = `m.archived = 0 AND (
         NOT EXISTS (SELECT 1 FROM memory_facts f WHERE f.memory_id = m.id)
         OR EXISTS (SELECT 1 FROM memory_facts f WHERE f.memory_id = m.id AND f.status = 'active'
                    AND (f.valid_to IS NULL OR datetime(f.valid_to) > datetime('now'))))`

// EntityGraphOf returns the most mentioned entities, how they are linked, and
// the newest memories of each category with the entities they mention.
func (m *Manager) EntityGraphOf(ctx context.Context, userID int64, agentID string, limit int) (EntityGraph, error) {
	if limit == 0 {
		limit = 60
	}
	scoped, err := m.agentID(ctx, userID, agentID)
	if err != nil {
		return EntityGraph{}, err
	}
	entities, err := m.ListEntities(ctx, userID, EntityFilter{AgentID: scoped, Limit: limit})
	if err != nil {
		return EntityGraph{}, err
	}
	ids := make([]any, len(entities))
	for i, n := range entities {
		ids[i] = n.ID
	}
	edges, err := m.graphEdges(ctx, ids)
	if err != nil {
		return EntityGraph{}, err
	}
	memories, counts, err := m.graphMemories(ctx, userID, scoped)
	if err != nil {
		return EntityGraph{}, err
	}

	type mention struct{ entityID, memoryID, category string }
	mentions, err := collect(ctx, m.db.R, func(r rowScanner) (mention, error) {
		var x mention
		var category sql.NullString
		err := r.Scan(&x.entityID, &x.memoryID, &category)
		x.category = NormalizeMemoryCategory(category.String)
		return x, err
	}, `SELECT mem.entity_id, mem.memory_id, m.category
       FROM memory_entity_mentions mem
       JOIN memories m ON m.id = mem.memory_id AND `+currentMemory+`
       WHERE mem.entity_id IN (`+placeholders(len(ids))+`)`, ids...)
	if err != nil {
		return EntityGraph{}, err
	}
	byEntity := map[string]map[string]int{}
	byMemory := map[string][]string{}
	for _, x := range mentions {
		if byEntity[x.entityID] == nil {
			byEntity[x.entityID] = map[string]int{}
		}
		byEntity[x.entityID][x.category]++
		byMemory[x.memoryID] = append(byMemory[x.memoryID], x.entityID)
	}
	nodes := make([]GraphNode, len(entities))
	for i, entity := range entities {
		nodes[i].Entity = entity
		most := 0
		for _, category := range Categories {
			if n := byEntity[entity.ID][category]; n > most {
				nodes[i].Category, most = category, n
			}
		}
	}
	for i := range memories {
		memories[i].EntityIDs = nonNilSlice(byMemory[memories[i].ID])
	}
	return EntityGraph{Nodes: nodes, Edges: edges, Memories: memories, MemoryCounts: counts}, nil
}

// graphEdges links entities by the current memories that mention both, trimmed to
// each entity's strongest links so the graph stays readable.
func (m *Manager) graphEdges(ctx context.Context, entityIDs []any) ([]GraphEdge, error) {
	const linksPerNode = 6
	in := placeholders(len(entityIDs))
	pairs, err := collect(ctx, m.db.R, func(r rowScanner) (GraphEdge, error) {
		var e GraphEdge
		err := r.Scan(&e.Source, &e.Target, &e.Weight)
		return e, err
	}, `SELECT a.entity_id AS source, b.entity_id AS target, COUNT(*) AS weight
       FROM memory_entity_mentions a
       JOIN memory_entity_mentions b ON b.memory_id = a.memory_id AND a.entity_id < b.entity_id
       JOIN memories m ON m.id = a.memory_id AND `+currentMemory+`
       WHERE a.entity_id IN (`+in+`) AND b.entity_id IN (`+in+`)
       GROUP BY a.entity_id, b.entity_id
       ORDER BY weight DESC`, append(append([]any{}, entityIDs...), entityIDs...)...)
	if err != nil {
		return nil, err
	}
	linkCounts := map[string]int{}
	edges := []GraphEdge{}
	for _, pair := range pairs {
		if linkCounts[pair.Source] >= linksPerNode && linkCounts[pair.Target] >= linksPerNode {
			continue
		}
		linkCounts[pair.Source]++
		linkCounts[pair.Target]++
		edges = append(edges, pair)
	}
	return edges, nil
}

// graphMemories lists the newest current memories of each category and counts
// all of them.
func (m *Manager) graphMemories(ctx context.Context, userID int64, agentID string) ([]GraphMemory, map[string]int, error) {
	const perCategory = 60
	counts := map[string]int{}
	memories, err := collect(ctx, m.db.R, func(r rowScanner) (GraphMemory, error) {
		var x GraphMemory
		var category, created sql.NullString
		var age, total int
		err := r.Scan(&x.ID, &category, &x.Content, &created, &age, &total)
		x.Category = NormalizeMemoryCategory(category.String)
		x.Content, x.CreatedAt = jsx.Head(x.Content, 240), optionalString(created)
		if age == 1 {
			counts[x.Category] += total
		}
		return x, err
	}, `SELECT id, category, content, created_at, age, total FROM (
         SELECT id, category, content, created_at, rowid AS inserted,
                ROW_NUMBER() OVER (PARTITION BY category ORDER BY created_at DESC, rowid DESC) AS age,
                COUNT(*) OVER (PARTITION BY category) AS total
         FROM memories m WHERE user_id = ? AND agent_id = ? AND `+currentMemory+`
       ) WHERE age <= ? ORDER BY created_at DESC, inserted DESC`, userID, agentID, perCategory)
	return nonNilSlice(memories), counts, err
}
