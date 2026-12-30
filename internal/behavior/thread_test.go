package behavior

import (
	"encoding/json"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

// What is set for a room, and what is remembered about it, holds in its threads.
func TestThreadsShareTheirRoom(t *testing.T) {
	stored := NormalizeStored(json.RawMessage(`{"roomOverrides":{"slack::C1":{"participationMode":"mention_only"}}}`))
	for chat, want := range map[string]string{
		"C1": "room", messaging.ThreadChatID("C1", "1.1"): "room", messaging.ThreadChatID("C2", "1.1"): "agent",
	} {
		if cfg := resolve(stored, true, "slack", chat, true); cfg.ParticipationModeSource != want {
			t.Errorf("%s: mode %s from %s, want %s", chat, cfg.ParticipationMode, cfg.ParticipationModeSource, want)
		}
	}
	if got := ChannelScopeID("slack", messaging.ThreadChatID("C1", "1.1")); got != ChannelScopeID("slack", "C1") {
		t.Errorf("memory scope %s", got)
	}
}
