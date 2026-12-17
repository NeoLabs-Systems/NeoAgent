package behavior

import (
	"context"
	"testing"
)

func TestRecentRoomMessagesKeepNewestWithinOneTimestamp(t *testing.T) {
	db := testDB(t)
	for _, content := range []string{"first", "second", "third"} {
		_, err := db.W.Exec(`INSERT INTO messages (user_id, agent_id, role, content, platform, platform_chat_id, created_at)
             VALUES (1, 'a1', 'user', ?, 'telegram', '-100', '2026-01-24 16:20:00')`, content)
		if err != nil {
			t.Fatal(err)
		}
	}
	got := loadRecentRoomMessages(context.Background(), db, 1, "a1", "telegram", "-100", 2)
	if len(got) != 2 || got[0].Content != "second" || got[1].Content != "third" {
		t.Fatalf("want last two messages in arrival order; got %+v", got)
	}
}

func TestRecentRoomMessagesCompareInboundAndOutgoingTimes(t *testing.T) {
	db := testDB(t)
	// Inbound adapters supply ISO timestamps; sent replies use SQLite's UTC default format.
	for _, row := range []struct{ role, content, at string }{
		{"user", "early", "2026-01-24T06:00:00.000Z"},
		{"assistant", "late", "2026-01-24 19:00:00"},
	} {
		_, err := db.W.Exec(`INSERT INTO messages (user_id, agent_id, role, content, platform, platform_chat_id, created_at)
             VALUES (1, 'a1', ?, ?, 'telegram', '-100', ?)`, row.role, row.content, row.at)
		if err != nil {
			t.Fatal(err)
		}
	}
	got := loadRecentRoomMessages(context.Background(), db, 1, "a1", "telegram", "-100", 1)
	if len(got) != 1 || got[0].Content != "late" {
		t.Fatalf("want the later outbound reply; got %+v", got)
	}
}
