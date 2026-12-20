package microsoft

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
)

func TestOutlookSweepKeepsTheNewestMessageAcrossMailFolders(t *testing.T) {
	s, f := setup(t)
	id := s.Connect(t, 1, "microsoft_365", "outlook", "reader@example.test",
		`{"access_token":"at","refresh_token":"rt","expires_at":"`+later()+`"}`)
	f.on("GET /v1.0/me/messages", 200, `{"value":[
		{"id":"one-a","conversationId":"one","subject":"Original question","bodyPreview":"Awaiting reply.","receivedDateTime":"2026-11-01T10:00:00Z"},
		{"id":"two-a","conversationId":"two","subject":"Newest incoming answer","receivedDateTime":"2026-11-01T17:00:00.2Z"}
	]}`)
	f.on("GET /v1.0/me/mailFolders/sentitems/messages", 200, `{"value":[
		{"id":"one-b","conversationId":"one","subject":"New reply","bodyPreview":"Confirmed for Monday.","sentDateTime":"2026-11-01T13:00:00Z","receivedDateTime":"2026-11-01T09:00:00Z"},
		{"id":"two-b","conversationId":"two","subject":"Older sent message","sentDateTime":"2026-11-01T17:00:00.1Z"},
		{"id":"two-c","conversationId":"two","subject":"Invalid timestamp","sentDateTime":"unknown"}
	]}`)

	ctx := context.Background()
	conn, err := s.Svc.ConnectionByID(ctx, 1, id, s.MainAgent(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	if conn == nil {
		t.Fatal("test Outlook connection not found")
	}
	sweeper := s.Mgr.Provider("microsoft_365").(integrations.MemorySweeper)
	out, err := sweeper.CollectMemorySweep(ctx, *conn, integrations.SweepInput{SourceTypes: []string{"email"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Documents) != 2 {
		t.Fatalf("expected two conversations, got %d", len(out.Documents))
	}
	docs := make(map[string]map[string]any, len(out.Documents))
	for _, doc := range out.Documents {
		m := doc.(map[string]any)
		docs[m["externalObjectId"].(string)] = m
	}
	newSent := docs["one"]
	if newSent["title"] != "New reply" || newSent["sourceTimestamp"] != "2026-11-01T13:00:00Z" ||
		!strings.Contains(newSent["content"].(string), "Confirmed for Monday.") {
		t.Fatalf("newer sent message not represented: %+v", newSent)
	}
	newReceived := docs["two"]
	if newReceived["title"] != "Newest incoming answer" || newReceived["sourceTimestamp"] != "2026-11-01T17:00:00.2Z" {
		t.Fatalf("newest received message should not be overwritten: %+v", newReceived)
	}
}
