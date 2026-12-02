package messaging

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestFormatForChannelConvertsMarkdownLinksPerPlatform(t *testing.T) {
	input := "See [the docs](https://example.com/docs) and [https://example.com](https://example.com)."

	wa, _ := FormatForChannel("whatsapp", input, nil)
	if strings.Contains(wa, "[the docs](") || !strings.Contains(wa, "https://example.com/docs") {
		t.Fatalf("whatsapp should not emit markdown links: %q", wa)
	}
	if strings.Contains(wa, "(https://example.com)") {
		t.Fatalf("duplicate url label should collapse to bare URL: %q", wa)
	}

	slack, _ := FormatForChannel("slack", input, nil)
	if !strings.Contains(slack, "<https://example.com/docs|the docs>") {
		t.Fatalf("slack should convert to mrkdwn links: %q", slack)
	}

	discord, _ := FormatForChannel("discord", input, nil)
	if !strings.Contains(discord, "[the docs](https://example.com/docs)") {
		t.Fatalf("discord should preserve markdown links: %q", discord)
	}
}

func TestFormatForChannelFlattensTablesAndNestedListsOnPlainChat(t *testing.T) {
	doc := "## Summary\n\n| Name | Status |\n| --- | --- |\n| API | OK |\n\n- Top item\n  - Nested child\n    * Deep child"
	for _, plat := range []string{"whatsapp", "telegram", "signal"} {
		got, _ := FormatForChannel(plat, doc, nil)
		if strings.Contains(got, "| ---") || strings.Contains(got, "| API |") {
			t.Fatalf("%s: markdown table leaked into plain chat:\n%s", plat, got)
		}
		if strings.Contains(got, "  - ") || strings.Contains(got, "    * ") {
			t.Fatalf("%s: nested list leaked into plain chat:\n%s", plat, got)
		}
		if strings.Contains(got, "## Summary") {
			t.Fatalf("%s: heading leaked into plain chat:\n%s", plat, got)
		}
		if !strings.Contains(got, "API - OK") || !strings.Contains(got, "- Nested child") {
			t.Fatalf("%s: expected flattened content, got:\n%s", plat, got)
		}
	}

	// GitHub keeps full structured markdown.
	gh, violations := FormatForChannel("github", doc, nil)
	if gh != doc || len(violations) != 0 {
		t.Fatalf("github document should remain intact: %q", gh)
	}
}

func TestFormatForChannelLintsCondensesAndLogsViolations(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn}))

	// Exceeds WhatsApp char limit (1600), bubble limit (4), and link limit (5).
	var b strings.Builder
	for i := 1; i <= 7; i++ {
		b.WriteString("Section paragraph with link https://example.com/p" + string(rune('0'+i)) + " " + strings.Repeat("details ", 40) + "\n\n")
	}
	got, violations := FormatForChannel("whatsapp", b.String(), logger)
	if len(violations) < 3 {
		t.Fatalf("expected link_count, bubble_count, and char_count violations, got %+v", violations)
	}
	if utf16Len(got) > ChannelCapabilitiesFor("whatsapp").HardCharLimit {
		t.Fatalf("expected condensed length <= %d, got %d", ChannelCapabilitiesFor("whatsapp").HardCharLimit, utf16Len(got))
	}
	if len(strings.Split(got, "\n\n")) > ChannelCapabilitiesFor("whatsapp").MaxBubbles {
		t.Fatalf("expected <= %d bubbles, got %d", ChannelCapabilitiesFor("whatsapp").MaxBubbles, len(strings.Split(got, "\n\n")))
	}
	logOut := logs.String()
	for _, want := range []string{"platform=whatsapp", "reply_size=", "kind=link_count", "kind=bubble_count", "kind=char_count"} {
		if !strings.Contains(logOut, want) {
			t.Fatalf("expected %q in violation logs, got:\n%s", want, logOut)
		}
	}
}

func TestSendAgentMessageCondensesForChatWhileKeepingFullTextInDB(t *testing.T) {
	plat := &toolPlatform{}
	m, db, _ := agentToolsManager(t, plat)

	full := strings.Repeat("This is a detailed report sentence for the web UI. ", 45)
	_, err := m.SendAgentMessage(context.Background(), AgentSend{
		UserID: 1, AgentID: "main", Platform: "whatsapp", To: "chat-1",
		Content: full, RunID: "run-1",
	})
	if err != nil {
		t.Fatalf("send failed: %v", err)
	}
	if len(plat.sent) != 1 {
		t.Fatalf("expected 1 condensed WhatsApp message, got %d", len(plat.sent))
	}
	// Channel received condensed text <= 1600 chars (plus "chat-1|" and "|" wrapper in toolPlatform).
	parts := strings.SplitN(plat.sent[0], "|", 3)
	if len(parts) < 2 || utf16Len(parts[1]) > ChannelCapabilitiesFor("whatsapp").HardCharLimit {
		t.Fatalf("WhatsApp received uncondensed message of length %d", utf16Len(parts[1]))
	}
	// Database still holds the full structured version for the web interface.
	var stored string
	if err := db.R.QueryRow(`SELECT content FROM messages WHERE platform_chat_id = ?`, "chat-1").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if utf16Len(stored) <= ChannelCapabilitiesFor("whatsapp").HardCharLimit {
		t.Fatalf("expected full version stored in DB (>%d chars), got %d", ChannelCapabilitiesFor("whatsapp").HardCharLimit, utf16Len(stored))
	}
}
