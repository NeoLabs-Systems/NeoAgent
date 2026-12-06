package messaging

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestMatchDuplicate(t *testing.T) {
	if dup, reason := MatchDuplicate("The build is green!", "the build is green."); !dup || reason != "exact_duplicate" {
		t.Fatalf("expected exact_duplicate, got dup=%v reason=%q", dup, reason)
	}
	if dup, reason := MatchDuplicate("The deployment finished cleanly and all health checks passed.", "The deployment finished cleanly and all health checks passed. Let me know if you need anything."); !dup || reason != "near_duplicate_substring" {
		t.Fatalf("expected near_duplicate_substring, got dup=%v reason=%q", dup, reason)
	}
	if dup, reason := MatchDuplicate("All six open issues were fixed and verified with unit tests.", "All six open issues have been fixed and verified with unit tests."); !dup || reason != "near_duplicate_overlap" {
		t.Fatalf("expected near_duplicate_overlap, got dup=%v reason=%q", dup, reason)
	}
	if dup, _ := MatchDuplicate("Started the backup.", "Backup finished: 42 files archived."); dup {
		t.Fatal("distinct progress messages should not be treated as duplicates")
	}
	if dup, reason := MatchDuplicate("The deployment is ready for production.", "The deployment is not ready for production."); dup {
		t.Fatalf("polarity correction must not be suppressed as duplicate (reason=%q)", reason)
	}
	if dup, reason := MatchDuplicate("The meeting is confirmed for 3pm today.", "The meeting is confirmed for 4pm today."); dup {
		t.Fatalf("numeric correction must not be suppressed as duplicate (reason=%q)", reason)
	}
}

func TestOutboundDeduperWindow(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	d := NewOutboundDeduper(30*time.Second, func() time.Time { return now })

	if dup, _ := d.Check("whatsapp:chat1", "Deploy complete."); dup {
		t.Fatal("first message should not be duplicate")
	}
	d.Record("whatsapp:chat1", "Deploy complete.")

	if dup, reason := d.Check("whatsapp:chat1", "Deploy complete."); !dup || reason == "" {
		t.Fatalf("expected duplicate within window, got dup=%v reason=%q", dup, reason)
	}
	// Different chat is unaffected.
	if dup, _ := d.Check("whatsapp:chat2", "Deploy complete."); dup {
		t.Fatal("different chat should not be deduplicated")
	}
	// After window expires, same message is allowed again.
	now = now.Add(31 * time.Second)
	if dup, _ := d.Check("whatsapp:chat1", "Deploy complete."); dup {
		t.Fatal("expired message should not suppress new send")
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

	// Second send with near-identical text to the same chat (reproducing send_message + final reply).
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
}
