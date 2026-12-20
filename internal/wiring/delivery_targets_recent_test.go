package wiring

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

func TestRecentTargetsCountChatsRatherThanMessages(t *testing.T) {
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "recent.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.W.Exec(`CREATE TABLE messages (id INTEGER PRIMARY KEY, user_id INTEGER, agent_id TEXT, platform TEXT, platform_chat_id TEXT, metadata TEXT)`); err != nil {
		t.Fatal(err)
	}
	add := func(owner int, agent, platform, chat, metadata string) {
		t.Helper()
		if _, err := db.W.Exec(`INSERT INTO messages(user_id, agent_id, platform, platform_chat_id, metadata) VALUES (?, ?, ?, ?, ?)`, owner, agent, platform, chat, metadata); err != nil {
			t.Fatal(err)
		}
	}
	add(1, "main", "chat", "quiet", `{"groupName":"Quiet"}`)
	add(1, "main", "other", "busy", `{"groupName":"Other platform"}`)
	for range maxDeliveryTargets + 1 {
		add(1, "main", "chat", "busy", `{"groupName":"Old label"}`)
	}
	add(1, "main", "chat", "busy", `{"groupName":"Newest label"}`)
	add(1, "secondary", "chat", "foreign-agent", "{}")
	add(2, "main", "chat", "foreign-account", "{}")

	adapter := &taskMessagingAdapter{db: db}
	for _, tc := range []struct {
		platform string
		want     []string
	}{
		{"chat", []string{"Newest label", "Quiet"}},
		{"", []string{"Newest label", "Other platform", "Quiet"}},
	} {
		targets, err := adapter.recentChatTargets(ctx, 1, "main", tc.platform)
		if err != nil || len(targets) != len(tc.want) {
			t.Fatalf("platform %q: got %d targets, want %d; err %v", tc.platform, len(targets), len(tc.want), err)
		}
		for i, target := range targets {
			if target.Label != tc.want[i] {
				t.Errorf("platform %q target %d: %q, want %q", tc.platform, i, target.Label, tc.want[i])
			}
		}
	}
}
