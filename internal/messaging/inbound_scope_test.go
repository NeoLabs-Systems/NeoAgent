package messaging

import (
	"testing"
)

func TestInboundIDsAreScopedToChatAndAgent(t *testing.T) {
	m, db, _ := agentToolsManager(t, &toolPlatform{})
	log := &replayLog{}
	m.cfg.Engine, m.cfg.Emitter = log, log
	if _, err := db.W.Exec("INSERT INTO agents (id, user_id, slug, display_name) VALUES ('secondary', 1, 'secondary', 'Secondary')"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Stop)

	deliver := func(agent, chat, content string) {
		t.Helper()
		m.Ingest(1, agent, "telegram", Inbound{
			Platform: "telegram", ChatID: chat, Content: content,
			MessageID: "17", Sender: "sender", Timestamp: "2026-01-02T03:04:05Z",
		})
		m.wg.Wait()
	}
	deliver("main", "-101", "first chat")
	deliver("main", "-102", "second chat")
	deliver("secondary", "-102", "second bot")
	deliver("secondary", "-102", "redelivery")
	handled, emitted := log.take()
	if len(handled) != 3 || len(emitted) != 3 {
		t.Fatalf("want 3 distinct deliveries and no replay: handled=%v emitted=%v", handled, emitted)
	}
	for i, want := range []string{"first chat", "second chat", "second bot"} {
		if got := handled[i][3]; got != want {
			t.Errorf("delivered content = %q, want %q", got, want)
		}
	}
}
