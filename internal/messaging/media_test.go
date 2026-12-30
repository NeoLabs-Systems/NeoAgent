package messaging

import (
	"context"
	"strings"
	"testing"
)

// textOnly is a platform without FileSender.
type textOnly struct{ sent []string }

func (p *textOnly) Connect(context.Context) error    { return nil }
func (p *textOnly) Disconnect(context.Context) error { return nil }
func (p *textOnly) Status() string                   { return StatusConnected }
func (p *textOnly) AuthInfo() map[string]any         { return nil }
func (p *textOnly) SetAccessPolicy(AccessPolicy)     {}
func (p *textOnly) AccessPolicy() AccessPolicy       { return AccessPolicy{} }
func (p *textOnly) SendMessage(_ context.Context, _, content string, _ SendOptions) (SendResult, error) {
	p.sent = append(p.sent, content)
	return SendResult{Success: true}, nil
}

func TestPlatformWithoutFilesRefusesBeforeAnythingGoesOut(t *testing.T) {
	p := &textOnly{}
	m, db, e := agentToolsManager(t, &toolPlatform{})
	m.conns[connKey{userID: 1, agentID: "main", platform: "slack"}] = &managedConn{platform: p}
	ctx := context.Background()
	refused := func(err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), "slack cannot send files") {
			t.Fatalf("not refused: %v", err)
		}
	}
	_, err := m.SendMessage(ctx, 1, "", "slack", "c", "look", "a.png")
	refused(err)
	_, err = m.SendAgentMessage(ctx, AgentSend{UserID: 1, Platform: "slack", To: "c", Content: strings.Repeat("word ", 20000), MediaReference: "a.png"})
	refused(err)
	if se, ok := err.(*SendError); !ok || se.Ambiguous {
		t.Fatalf("nothing went out, so it must not be ambiguous: %v", err)
	}
	refused(m.CheckAttachment(ctx, 1, "", "slack", "a.png"))
	var stored int
	if err := db.R.QueryRow(`SELECT COUNT(*) FROM messages`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if len(p.sent) != 0 || stored != 0 || len(e.events) != 0 {
		t.Fatalf("something went out: %q, %d stored, %v", p.sent, stored, e.events)
	}
}

func TestSharedRouteSendsFilesOnlyWhenItsAccountCan(t *testing.T) {
	m, db, _ := agentToolsManager(t, &toolPlatform{})
	if _, err := db.W.Exec(`INSERT INTO messaging_identity_links (platform, external_id, chat_id, user_id, agent_id) VALUES ('telegram', '7', 'dm_7', 1, 'main')`); err != nil {
		t.Fatal(err)
	}
	var shared Platform
	m.conns[connKey{userID: 1, agentID: "main", platform: "telegram"}] = &managedConn{
		platform: NewSharedRoute(db.R, "telegram", 1, "main", func(string) Platform { return shared }),
	}
	ctx := context.Background()

	files := &toolPlatform{}
	shared = files
	if _, err := m.SendMessage(ctx, 1, "", "telegram", "7", "look", "a.png"); err != nil {
		t.Fatal(err)
	}
	if len(files.sent) != 1 || files.sent[0] != "dm_7|look|/resolved/a.png" {
		t.Fatalf("shared account got %q", files.sent)
	}
	if _, err := m.SendMessage(ctx, 1, "", "telegram", "someone-else", "look", "a.png"); err == nil {
		t.Fatal("a file reached a chat that is not the linked one")
	}

	plain := &textOnly{}
	shared = plain
	if _, err := m.SendMessage(ctx, 1, "", "telegram", "7", "look", "a.png"); err == nil || len(plain.sent) != 0 {
		t.Fatalf("%v %q", err, plain.sent)
	}
}
