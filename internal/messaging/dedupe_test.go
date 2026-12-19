package messaging

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMatchDuplicate(t *testing.T) {
	if dup, reason := MatchDuplicate("The build is green!", "the build is green."); !dup || reason != "exact_duplicate" {
		t.Fatalf("expected exact_duplicate, got dup=%v reason=%q", dup, reason)
	}
	// Anything but the same message goes out: corrections, changed numbers,
	// negation in any language, and a reply that adds to an earlier one.
	for _, pair := range [][2]string{
		{"The deployment finished cleanly.", "The deployment finished cleanly. Let me know if you need anything."},
		{"All six open issues were fixed.", "All six open issues have been fixed."},
		{"The deployment is ready for production.", "The deployment is not ready for production."},
		{"Das Deployment ist bereit.", "Das Deployment ist nicht bereit."},
		{"El pago está confirmado.", "El pago no está confirmado."},
		{"The meeting is confirmed for 3pm today.", "The meeting is confirmed for 4pm today."},
	} {
		if dup, reason := MatchDuplicate(pair[0], pair[1]); dup {
			t.Fatalf("%q then %q was suppressed (%s)", pair[0], pair[1], reason)
		}
	}
}

func TestOutboundDeduperClaim(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	d := NewOutboundDeduper(30*time.Second, func() time.Time { return now })

	ok, _, release := d.Claim("chat1:run1", "Deploy complete.")
	if !ok {
		t.Fatal("first message should be claimed")
	}
	release(true)
	if ok, reason, _ := d.Claim("chat1:run1", "deploy complete"); ok || reason != "exact_duplicate" {
		t.Fatalf("expected the repeat to be refused, got ok=%v reason=%q", ok, reason)
	}
	if ok, _, _ := d.Claim("chat1:run2", "Deploy complete."); !ok {
		t.Fatal("another run asking again must not be deduplicated")
	}
	// A send that did not go out gives its claim back.
	ok, _, release = d.Claim("chat2:run1", "Retry me.")
	if !ok {
		t.Fatal("claim refused")
	}
	release(false)
	if ok, _, _ := d.Claim("chat2:run1", "Retry me."); !ok {
		t.Fatal("a failed send must be retryable")
	}
	now = now.Add(31 * time.Second)
	if ok, _, _ := d.Claim("chat1:run1", "Deploy complete."); !ok {
		t.Fatal("expired message should not block a new send")
	}
}

func TestOutboundDeduperConcurrentClaims(t *testing.T) {
	d := NewOutboundDeduper(time.Minute, nil)
	var wg sync.WaitGroup
	var mu sync.Mutex
	won := 0
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _, release := d.Claim("chat:run", "Same message"); ok {
				mu.Lock()
				won++
				mu.Unlock()
				release(true)
			}
		}()
	}
	wg.Wait()
	if won != 1 {
		t.Fatalf("%d concurrent sends of the same message passed, want 1", won)
	}
}

func TestSendAgentMessageSuppressesDuplicateAndLogsReason(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn}))

	plat := &toolPlatform{}
	m, _, _ := agentToolsManager(t, plat)
	m.log = logger

	first, err := m.SendAgentMessage(context.Background(), AgentSend{
		UserID: 1, AgentID: "main", Platform: "whatsapp", To: "chat-1",
		Content: "The report is ready and uploaded to the shared folder.", RunID: "run-1",
	})
	if err != nil {
		t.Fatalf("first send failed: %v", err)
	}
	if first["suppressed"] == true {
		t.Fatalf("first send should not be suppressed: %v", first)
	}

	// The same run sending the same message again (a retry loop).
	second, err := m.SendAgentMessage(context.Background(), AgentSend{
		UserID: 1, AgentID: "main", Platform: "whatsapp", To: "chat-1",
		Content: "The report is ready and uploaded to the shared folder!", RunID: "run-1",
	})
	if err != nil {
		t.Fatalf("second send failed: %v", err)
	}
	if second["suppressed"] != true || second["duplicate"] != true {
		t.Fatalf("expected second send to be suppressed as duplicate, got %v", second)
	}
	if len(plat.sent) != 1 {
		t.Fatalf("expected exactly 1 delivered message bubble, got %d", len(plat.sent))
	}
	if !strings.Contains(logs.String(), "Suppressed duplicate outbound message") || !strings.Contains(logs.String(), "reason=exact_duplicate") {
		t.Fatalf("expected warning log with suppression reason, got %q", logs.String())
	}
	// The log names the run and the decision, never the recipient or text.
	if strings.Contains(logs.String(), "chat-1") || strings.Contains(logs.String(), "shared folder") {
		t.Fatalf("log exposes the recipient or content: %q", logs.String())
	}

	// A later request in another run may ask for the same text again.
	third, err := m.SendAgentMessage(context.Background(), AgentSend{
		UserID: 1, AgentID: "main", Platform: "whatsapp", To: "chat-1",
		Content: "The report is ready and uploaded to the shared folder.", RunID: "run-2",
	})
	if err != nil || third["suppressed"] == true || len(plat.sent) != 2 {
		t.Fatalf("a repeat in another run was suppressed: %v %v (sent %d)", third, err, len(plat.sent))
	}
}

func TestOutboundDeduperExpiresOneOffRuns(t *testing.T) {
	now := time.Unix(700, 0)
	d := NewOutboundDeduper(time.Minute, func() time.Time { return now })
	for i := range 50 {
		key := string(rune('a' + i))
		ok, _, release := d.Claim(key, "A sent message")
		if !ok {
			t.Fatal("fresh run was blocked")
		}
		release(true)
	}
	now = now.Add(time.Minute)
	if ok, _, _ := d.Claim("a", "A sent message"); ok {
		t.Fatal("a claim at the exact expiration boundary should still be active")
	}
	now = now.Add(time.Minute + time.Nanosecond)
	if ok, _, release := d.Claim("new run", "Another message"); ok {
		release(true)
	} else {
		t.Fatal("unrelated run was blocked")
	}
	if len(d.history) != 1 {
		t.Fatalf("one-time run keys survive expiry: %d", len(d.history))
	}
}

func TestOutboundDeduperDropsFailedRunKey(t *testing.T) {
	d := NewOutboundDeduper(time.Minute, nil)
	_, _, release := d.Claim("failed run", "Retry me.")
	release(false)
	if _, exists := d.history["failed run"]; exists {
		t.Fatal("failed send retained an empty run key")
	}
}
