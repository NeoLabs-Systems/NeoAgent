package memory

import (
	"context"
	"testing"
)

func TestRefreshPublishesEmbeddingAndSearchIndexTogether(t *testing.T) {
	mm, _, _ := newTestMemory(t)
	mm.embedder = &hashEmbedder{}
	ctx := context.Background()
	if _, err := mm.db.W.Exec(`INSERT INTO memories(id,user_id,agent_id,content) VALUES('refresh-test',1,'main','synthetic example')`); err != nil {
		t.Fatal(err)
	}
	if _, err := mm.db.W.Exec(`CREATE TRIGGER suspend_test_index BEFORE INSERT ON memory_embedding_bands BEGIN SELECT RAISE(ABORT,'test index unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if n, _, err := mm.refresher.refresh(ctx, 1); err == nil || n != 0 {
		t.Fatalf("expected no published item while index unavailable: count=%d err=%v", n, err)
	}
	var missing bool
	if err := mm.db.R.QueryRow(`SELECT embedding IS NULL FROM memories WHERE id='refresh-test'`).Scan(&missing); err != nil || !missing {
		t.Fatalf("embedding already visible without its index: missing=%t err=%v", missing, err)
	}
	if _, err := mm.db.W.Exec(`DROP TRIGGER suspend_test_index`); err != nil {
		t.Fatal(err)
	}
	if n, _, err := mm.refresher.refresh(ctx, 1); err != nil || n != 1 {
		t.Fatalf("recovery: count=%d err=%v", n, err)
	}
	var bands int
	if err := mm.db.R.QueryRow(`SELECT count(*) FROM memory_embedding_bands b JOIN memories m ON m.id=b.memory_id WHERE m.id='refresh-test' AND m.embedding IS NOT NULL`).Scan(&bands); err != nil || bands != len(CreateEmbeddingBands(make([]float32, 16))) {
		t.Fatalf("expected complete index: count=%d err=%v", bands, err)
	}
}
