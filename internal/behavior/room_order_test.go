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
