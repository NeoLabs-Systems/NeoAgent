package wiring

import (
	"context"
	"strconv"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/NeoLabs-Systems/neoagent/internal/security"
)

type announcedApprovals chan string

func (a announcedApprovals) EmitToUser(_ int64, event string, payload any) {
	if event == "tool:approval_required" {
		a <- payload.(map[string]any)["approvalId"].(string)
	}
}

// With several approvals open in one chat, a typed answer belongs to the one
// it quotes, else to the one asked first.
func TestTypedApprovalAnswersTheRightPrompt(t *testing.T) {
	db, _, _ := setupMultiDeviceTest(t)
	reg, err := tools.NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	announced := make(announcedApprovals, 1)
	gate := security.NewGate(db, announced, &security.Policies{DB: db, Catalog: security.NewCatalog(reg)}, nil)
	c := newChatApprovals(nil, gate, &inboundHandler{}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const open = 8
	var ids [open]string
	var results [open]chan string
	for i := range open {
		results[i] = make(chan string, 1)
		go func() {
			results[i] <- gate.Request(ctx, security.ApprovalRequest{UserID: 1, ToolName: "execute_command", Args: map[string]any{"command": strconv.Itoa(i)}})
		}()
		ids[i] = <-announced
		options := security.Options("en")
		in := messaging.Interaction{}
		for _, op := range options {
			in.Options = append(in.Options, messaging.InteractionOption{ID: op.ID, Words: approvalReplyWords[op.ID]})
		}
		c.add(&chatPrompt{approvalID: ids[i], userID: 1, agentID: "a", platform: "whatsapp", chatID: "chat", options: options, interaction: in,
			ref: messaging.InteractionRef{MessageID: "m" + strconv.Itoa(i)}})
	}
	reply := func(text, quoted string) {
		t.Helper()
		if !c.HandleInbound(1, "a", "whatsapp", &messaging.Inbound{ChatID: "chat", Content: text, ReplyToMessageID: quoted, Metadata: map[string]any{"selfChat": true}}) {
			t.Fatalf("%q was not taken as an answer", text)
		}
	}
	reply("deny", "m5")
	if gate.IsPending(ids[5]) {
		t.Fatal("the quoted approval still waits")
	}
	if got := <-results[5]; got != "denied" {
		t.Fatalf("quoted approval: %s", got)
	}
	c.mu.Lock()
	delete(c.prompts, ids[5])
	c.mu.Unlock()
	for _, i := range []int{0, 1, 2, 3, 4, 6, 7} {
		reply("allow", "")
		if gate.IsPending(ids[i]) {
			t.Fatalf("approval %d was skipped", i)
		}
		if got := <-results[i]; got != "approved" {
			t.Fatalf("approval %d: %s", i, got)
		}
		c.mu.Lock()
		delete(c.prompts, ids[i])
		c.mu.Unlock()
	}
}
