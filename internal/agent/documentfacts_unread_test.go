package agent

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
)

// refusingProvider refuses every request that contains the refused text.
type refusingProvider struct {
	*scriptedProvider
	refused string
}

func (p *refusingProvider) Chat(_ context.Context, msgs []llm.Message, _ []llm.Tool, _ llm.Options) (*llm.Result, error) {
	for _, m := range msgs {
		if text, _ := any(m.Content).(string); p.refused != "" && strings.Contains(text, p.refused) {
			return nil, &llm.Error{Provider: "fake", Status: 400, Message: "The request was refused."}
		}
	}
	return &llm.Result{Content: `{"facts": []}`}, nil
}

// twoMailSweep offers two long mails that take a model call each, unless they
// are in memory already.
type twoMailSweep struct{ offered []string }

func (s *twoMailSweep) SweepProvider(string) (memory.SweepProvider, bool) { return s, true }
func (*twoMailSweep) SaveRefreshedCredentials(memory.Connection, any)     {}
func (s *twoMailSweep) CollectMemorySweep(_ context.Context, req memory.SweepRequest) (memory.SweepResult, error) {
	s.offered = nil
	var out memory.SweepResult
	for _, id := range []string{"alpha", "bravo"} {
		if !req.SkipObjectIDs[id] {
			s.offered = append(s.offered, id)
			out.Documents = append(out.Documents, jsx.O("externalObjectId", id, "title", id, "content", strings.Repeat(id+" ", 1800)))
		}
	}
	return out, nil
}

func TestSweepAgainReadsTheMailOfAFailedModelCall(t *testing.T) {
	st := newStack(t)
	ctx := context.Background()
	if _, err := st.db.W.Exec(`INSERT INTO integration_connections (id, user_id, agent_id, provider_key, app_key, status, credentials_json)
		VALUES (7, 1, 'main-agent', 'google_workspace', 'gmail', 'connected', '{}')`); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New("enc:local:v1:", "fallback-secret-key-32bytes!")
	if err != nil {
		t.Fatal(err)
	}
	mm, err := memory.New(ctx, memory.Config{DB: st.db, AgentDataDir: t.TempDir(), LocalBox: box})
	if err != nil {
		t.Fatal(err)
	}
	provider := &refusingProvider{scriptedProvider: st.provider, refused: "bravo bravo"}
	st.engine.deps.Memory = mm
	st.engine.deps.Models = fakeModels{provider}
	mail := &twoMailSweep{}
	s := memory.NewIngestionService(memory.IngestionConfig{Memory: mm, Integrations: mail, Extract: st.engine.ExtractDocumentFacts})
	t.Cleanup(func() { s.Stop() })
	conn := memory.Connection{ID: 7, UserID: 1, AgentID: "main-agent", ProviderKey: "google_workspace", AppKey: "gmail", Status: "connected"}

	for i, want := range [][]string{{"alpha", "bravo"}, {"bravo"}, nil} {
		if got := s.SweepConnection(conn, true); got.Status != "completed" {
			t.Fatalf("sweep %d = %+v", i+1, got)
		}
		if !slices.Equal(mail.offered, want) {
			t.Fatalf("sweep %d read %v, want %v", i+1, mail.offered, want)
		}
		provider.refused = ""
	}
}
