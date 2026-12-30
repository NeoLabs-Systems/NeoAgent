package messaging

import "testing"

func TestThreadChatIDs(t *testing.T) {
	id := ThreadChatID("C1", "1700000000.000100")
	if chat, thread := SplitThread(id); chat != "C1" || thread != "1700000000.000100" {
		t.Fatalf("%s splits into %q and %q", id, chat, thread)
	}
	if one, two := (&Message{ChatID: id}), (&Message{ChatID: ThreadChatID("C1", "2")}); QueueKey(1, one) == QueueKey(1, two) {
		t.Error("two threads share a queue")
	}
	for _, plain := range []string{"C1", "-100123", "dm_7", "4915:3@s.whatsapp.net", "acme/repo#5:77", "!room:server"} {
		if chat, thread := SplitThread(plain); chat != plain || thread != "" {
			t.Errorf("%s splits into %q and %q", plain, chat, thread)
		}
	}
}

// Whatever is allowed for a channel or group holds in its threads, also for a
// queued message, whose access is checked again from what was stored.
func TestThreadsFollowTheRulesOfTheirChat(t *testing.T) {
	for _, c := range []struct{ platform, chat, scope string }{
		{"slack", "C1", "chat"}, {"slack", "C1", "channel"}, {"telegram", "-100", "group"}, {"telegram", "-100", "chat"},
	} {
		policy := NormalizeAccessPolicy(c.platform, map[string]any{"schemaVersion": 3.0, "sharedPolicy": "allowlist",
			"sharedSpaceRules": []any{map[string]any{"scope": c.scope, "value": c.chat}}})
		if len(policy.SharedSpaceRules) != 1 {
			t.Fatalf("%s does not offer %s rules", c.platform, c.scope)
		}
		for chat, want := range map[string]bool{c.chat: true, ThreadChatID(c.chat, "42"): true, ThreadChatID("other", "42"): false} {
			m := Message{Platform: c.platform, ChatID: chat, Sender: "U1", IsGroup: true, WasMentioned: true}
			if got := EvaluateAccessPolicy(policy, ContextFromMessage(m), c.platform); got.Allowed != want {
				t.Errorf("%s rule %s:%s for %s: allowed %v (%s)", c.platform, c.scope, c.chat, chat, got.Allowed, got.Reason)
			}
		}
	}
}

// The access screen offers the group, never one of its topics.
func TestRecentThreadIsOfferedAsItsChat(t *testing.T) {
	got, ok := ClassifyRecentTarget("telegram", RecentRow{PlatformChatID: ThreadChatID("-100", "42")})
	if !ok || got.Value != "-100" || got.Scope != "group" {
		t.Fatalf("%+v %v", got, ok)
	}
}
