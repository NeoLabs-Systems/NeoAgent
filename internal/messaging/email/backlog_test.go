package email

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/mailbox"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

func TestReconnectReceivesAllMissedMailInOrder(t *testing.T) {
	deliver, _ := mailServer(t)
	events := &recorder{}
	p := newPlatform(t, events, allow("ada@example.com"))
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	// Simulate a previously connected inbox whose cursor was saved before
	// more than a batch of mail arrived while NeoAgent was offline.
	c, err := mailbox.Open(ctx, p.account, nil)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := c.Select("INBOX", nil).Wait()
	_ = c.Close()
	if err != nil {
		t.Fatal(err)
	}
	p.saveCursor(cursor{Validity: selected.UIDValidity, Last: uint32(selected.UIDNext) - 1})
	const count = maxBatch + 3
	id := func(n int) string { return fmt.Sprintf("<fixture-%d@example.com>", n) }
	for i := 1; i <= count; i++ {
		deliver(mail("ada@example.com", "Fixture", id(i), "dmarc=pass header.from=example.com", "A harmless test message."))
	}
	if err := p.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Disconnect(context.Background()) })

	waitFor(t, func() bool { return len(events.messages()) >= maxBatch })
	if got := events.messages()[0].MessageID; got != id(1) {
		t.Fatalf("catch-up started at %q instead of the oldest missed message", got)
	}
	waitFor(t, func() bool { return len(events.messages()) >= count })
	if got := p.Status(); got != messaging.StatusConnected {
		t.Errorf("expected connected mailbox, got %q", got)
	}
	for i, msg := range events.messages() {
		if msg.MessageID != id(i+1) {
			t.Errorf("message %d id = %q, want %q", i+1, msg.MessageID, id(i+1))
		}
	}
}
