package memory

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
)

func TestConnectionStatusIsNotLimitedByAnotherConnectionsHistory(t *testing.T) {
	mm, _, _ := newTestMemory(t)
	ctx := context.Background()
	const setup = `
INSERT INTO integration_connections (id,user_id,agent_id,provider_key,app_key,account_email) VALUES
 (31,1,'main','example','mail','quiet@example.test'),(32,1,'main','example','mail','busy@example.test');
INSERT INTO memory_ingestion_jobs(id,user_id,agent_id,provider_key,connection_id,source_type,status,error_text,document_count,updated_at)
 VALUES('quiet-result',1,'main','example',31,'email','failed','Synthetic sync error',4,'2026-02-01 00:00:00');
WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<101)
INSERT INTO memory_ingestion_jobs(id,user_id,agent_id,provider_key,connection_id,source_type,status,document_count,updated_at)
 SELECT 'busy-'||i,1,'main','example',32,'email','completed',i,datetime('2026-02-02','+'||i||' seconds') FROM n;
`
	if _, err := mm.db.W.Exec(setup); err != nil {
		t.Fatal(err)
	}
	svc := &IngestionService{mm: mm}
	statuses, err := svc.ListConnectionStatuses(ctx, 1, "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 2 {
		t.Fatalf("got %d connections", len(statuses))
	}
	for _, s := range statuses {
		switch s.ConnectionID {
		case 31:
			if s.Status != "failed" || s.Error == nil || *s.Error != "Synthetic sync error" || s.DocumentCount != 4 {
				t.Fatalf("quiet connection lost last known sync: %+v", s)
			}
		case 32:
			if s.Status != "completed" || s.DocumentCount != 101 {
				t.Fatalf("busy connection: %+v", s)
			}
		}
	}
	snap, err := svc.DecorateProviderSnapshot(ctx, jsx.O("id", "example"), 1, "main")
	if err != nil {
		t.Fatal(err)
	}
	cov, ok := snap.Value("memoryCoverage").(*jsx.Obj)
	if !ok || jsx.ToNumber(cov.Value("documentCount")) != 105 || cov.String("status") != "completed" {
		t.Fatalf("provider coverage omitted the quiet connection: %v", cov)
	}
	rows, err := mm.ListIngestionJobs(ctx, 1, JobFilter{AgentID: "main", Limit: 100})
	if err != nil || len(rows) != 100 {
		t.Fatalf("history page = %d, %v", len(rows), err)
	}
}
