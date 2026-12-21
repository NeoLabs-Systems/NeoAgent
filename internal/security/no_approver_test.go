package security

import (
	"context"
	"strings"
	"testing"
	"time"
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
