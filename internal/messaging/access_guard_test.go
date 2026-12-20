package messaging

import "testing"

func TestAccessGuardProvidesIndependentPolicySnapshots(t *testing.T) {
	policy := DefaultAccessPolicy("telegram")
	policy.DirectRules = []Rule{{Scope: "user", Value: "123", Label: "Example participant"}}
	guard := NewAccessGuard("telegram", Config{AccessPolicy: policy}, nil)
	snapshot := guard.Policy()
	snapshot.DirectRules[0].Label = "Changed only in the view"
	if got := guard.Policy().DirectRules[0].Label; got != "Example participant" {
		t.Errorf("editing a view changed the published policy label: %q", got)
	}
	policy.DirectRules[0].Label = "Saved through settings"
	guard.SetPolicy(policy)
	if got := guard.Policy().DirectRules[0].Label; got != "Saved through settings" {
		t.Errorf("did not receive the saved revision: %q", got)
	}
}
