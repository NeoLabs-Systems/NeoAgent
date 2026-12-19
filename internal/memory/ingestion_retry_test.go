package memory

import (
	"context"
	"errors"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
)

// oneMailSweep offers one mail thread, unless it is in memory already.
type oneMailSweep struct{}

func (s oneMailSweep) SweepProvider(string) (SweepProvider, bool) { return s, true }
func (oneMailSweep) SaveRefreshedCredentials(Connection, any)     {}
func (oneMailSweep) CollectMemorySweep(_ context.Context, req SweepRequest) (SweepResult, error) {
	if req.SkipObjectIDs["thread-1"] {
		return SweepResult{}, nil
	}
	return SweepResult{Documents: []any{jsx.O("externalObjectId", "thread-1", "title", "Offer", "content", "Welcome to Acme.")}}, nil
}

func TestSweepAgainLearnsFromMailThatCouldNotBeReadTheFirstTime(t *testing.T) {
	mm, _, _ := newTestMemory(t)
	if _, err := mm.db.W.Exec(`INSERT INTO integration_connections (id, user_id, agent_id, provider_key, app_key, status, credentials_json)
		VALUES (7, 1, 'main', 'google_workspace', 'gmail', 'connected', '{}')`); err != nil {
		t.Fatal(err)
	}
	down := true
	read := 0
	s := NewIngestionService(IngestionConfig{Memory: mm, Integrations: oneMailSweep{},
		Extract: func(_ context.Context, _ int64, _ string, req ExtractRequest) ([]string, error) {
			if down {
				return nil, errors.New("The model is unavailable.")
			}
			read += len(req.Documents)
			return nil, nil
		}})
	t.Cleanup(func() { s.Stop() })
	conn := Connection{ID: 7, UserID: 1, AgentID: "main", ProviderKey: "google_workspace", AppKey: "gmail", Status: "connected"}

	if got := s.SweepConnection(conn, false); got.Status != "failed" {
		t.Fatalf("first sweep = %+v", got)
	}
	down = false
	if got := s.SweepConnection(conn, true); got.Status != "completed" || read != 1 {
		t.Fatalf("second sweep = %+v, read %d threads, want 1", got, read)
	}
	if got := s.SweepConnection(conn, true); got.Status != "completed" || read != 1 {
		t.Fatalf("third sweep = %+v, read %d threads, want still 1", got, read)
	}
}
