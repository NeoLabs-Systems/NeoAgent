package httpplatforms

import (
	"bufio"
	"context"
	"net"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

func TestIRCRepliesToPrivateSender(t *testing.T) {
	adapter, rec := build(t, "irc", map[string]any{"nick": "neo"})
	p := adapter.(*IRC)
	p.handleLine(":ann!u@h PRIVMSG neo :Hello from Ann")
	p.handleLine(":bo!u@h PRIVMSG neo :Hello from Bo")
	p.handleLine(":ann!u@h PRIVMSG #parts :Hello to the group")
	if len(rec.messages) != 3 {
		t.Fatalf("received %d messages, want 3", len(rec.messages))
	}
	if first, next, group := rec.messages[0], rec.messages[1], rec.messages[2]; first.ChatID != "ann" || first.IsGroup ||
		next.ChatID != "bo" || next.IsGroup || group.ChatID != "#parts" || !group.IsGroup {
		t.Errorf("wrong conversation addresses: Ann=%q, Bo=%q, group=%q", first.ChatID, next.ChatID, group.ChatID)
	}

	local, server := net.Pipe()
	defer local.Close()
	defer server.Close()
	if err := server.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	p.conn = local
	p.setStatus(messaging.StatusConnected)
	sent := make(chan error, 1)
	go func() {
		_, err := p.SendMessage(context.Background(), rec.messages[0].ChatID, "Hi Ann", messaging.SendOptions{})
		sent <- err
	}()
	got, err := bufio.NewReader(server).ReadString('\n')
	if err != nil {
		t.Fatalf("reading reply: %v", err)
	}
	if err := <-sent; err != nil {
		t.Fatalf("sending reply: %v", err)
	}
	if want := "PRIVMSG ann :Hi Ann\r\n"; got != want {
		t.Fatalf("reply = %q, want %q", got, want)
	}
}
