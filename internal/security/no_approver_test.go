package security

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
)

func TestGateFailsFastWhenNoApproverConnected(t *testing.T) {
	db := testDB(t)
	reg := registry(t)
	policies := &Policies{DB: db, Catalog: NewCatalog(reg)}
	rec := &recorder{}
	gate := NewGate(db, rec, policies, nil)
	gate.SetHasClient(func(int64) bool { return false })

	start := time.Now()
	decision := gate.Request(context.Background(), ApprovalRequest{
		UserID:   1,
		RunID:    "run-no-client",
		ToolName: "execute_command",
		Args:     map[string]any{"command": "ls"},
	})
	if decision != "no_approver" {
		t.Fatalf("decision = %q, want no_approver", decision)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("expected immediate return, waited %v", elapsed)
	}
	if events := rec.snapshot(); len(events) != 0 {
		t.Fatalf("should not emit tool:approval_required with no approver, got %v", events)
	}

	// Guard.Gate tells the agent plainly that nobody can approve and not to try other gated tools.
	guard := &Guard{DB: db, Policies: policies, Approvals: gate, Registry: reg}
	addAgent(t, db, "main")
	rg := guard.Gate(&agent.Run{ID: "run-no-client", UserID: 1, AgentID: "main", TriggerSource: "web"})
	blocked, reason := rg.BeforeToolCall(context.Background(), nil, aiCall("execute_command", map[string]any{"command": "ls"}), reg.Meta("execute_command", nil))
	if !blocked || !strings.Contains(reason, "no client or chat is connected") || !strings.Contains(reason, "Do not try other tools that require approval") {
		t.Fatalf("unexpected guard result: blocked=%v reason=%q", blocked, reason)
	}

	// ACP runs have their own approval handler even without a Socket.IO client.
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	acpDecision := gate.Request(ctx, ApprovalRequest{
		UserID:        1,
		RunID:         "run-acp",
		TriggerSource: "acp",
		ToolName:      "execute_command",
		Args:          map[string]any{"command": "ls"},
	})
	if acpDecision == "no_approver" {
		t.Fatalf("ACP run should not fail with no_approver")
	}
	if !strings.Contains("expired", acpDecision) {
		t.Fatalf("expected cancelled ACP request to expire, got %q", acpDecision)
	}
}
