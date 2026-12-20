package neorecall

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/replaytest"
)

func TestRotatedCredentialsSurviveFailedToolRequest(t *testing.T) {
	tr := &replaytest.Transport{}
	s, _ := replaytest.Stack(t, func(svc *integrations.Services) []integrations.Provider {
		return []integrations.Provider{New(svc, Options{HTTP: tr.Client(), Now: func() time.Time { return replaytest.Now }})}
	})
	ctx := context.Background()
	agentID := s.MainAgent(t, 1)
	const origin = "https://recall.invalid"
	if err := s.Svc.SetProviderConfig(ctx, integrations.Scope{UserID: 1, AgentID: agentID}, "neorecall", map[string]any{"baseUrl": origin}); err != nil {
		t.Fatal(err)
	}
	s.Connect(t, 1, "neorecall", "recall", "test@example.invalid", `{"baseUrl":"https://recall.invalid","client_id":"fixture","access_token":"old-access","refresh_token":"old-refresh","expires_at_ms":0}`)
	tr.Script([]replaytest.Answer{
		{Body: []byte(`{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`)},
		{Status: 404, Body: []byte(`{"error":"missing record"}`)},
	})
	got, err := s.Mgr.ExecuteTool(ctx, 1, "neorecall_get_memory", map[string]any{"memory_id": "missing"}, agentID, integrations.ExecOptions{})
	failure, ok := got.(*integrations.ToolFailure)
	if err != nil || !ok || failure.Status != 404 {
		t.Fatalf("failed read should still report the upstream error: %v (%v)", got, err)
	}
	requests := tr.Requests()
	if len(requests) != 2 || requests[0].URL != origin+"/oauth/token" ||
		requests[0].Body == nil || !strings.Contains(*requests[0].Body, "refresh_token=old-refresh") ||
		requests[1].Headers["authorization"] != "Bearer new-access" {
		t.Fatalf("unexpected rotate/read sequence: %v", requests)
	}
	conns, err := s.Svc.ListConnections(ctx, 1, "neorecall", agentID)
	if err != nil || len(conns) != 1 || s.Svc.Credentials(conns[0]).String("refresh_token") != "new-refresh" {
		t.Fatal("a failed read discarded the newly rotated credentials")
	}
	tr.Script([]replaytest.Answer{{Body: []byte(`{"id":"present"}`)}})
	if _, err := s.Mgr.ExecuteTool(ctx, 1, "neorecall_get_memory", map[string]any{"memory_id": "present"}, agentID, integrations.ExecOptions{}); err != nil {
		t.Fatal(err)
	}
	requests = tr.Requests()
	if len(requests) != 1 || requests[0].Headers["authorization"] != "Bearer new-access" {
		t.Fatal("next read should use the stored access token without requesting another refresh")
	}
}
