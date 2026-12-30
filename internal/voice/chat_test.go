package voice

import (
	"maps"
	"testing"
)

type sentKinds map[string]map[string]any

func (s sentKinds) Send(kind string, payload map[string]any) { s[kind] = maps.Clone(payload) }

// The app learns which chat shows a call from the event that says it is ready.
func TestAReadyCallNamesItsChat(t *testing.T) {
	sent := sentKinds{}
	sink := chatSink{sent, "chat-1"}
	sink.Send("session_ready", map[string]any{"sessionId": "s1"})
	sink.Send("state", map[string]any{"sessionId": "s1"})
	if ready := sent["session_ready"]; ready["conversationId"] != "chat-1" || ready["sessionId"] != "s1" {
		t.Errorf("session_ready %v", ready)
	}
	if _, named := sent["state"]["conversationId"]; named {
		t.Errorf("state %v", sent["state"])
	}
}
