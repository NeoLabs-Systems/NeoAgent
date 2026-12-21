package runtime

import (
	"testing"
)

func TestEmitStatusDeduplicatesIdenticalSnapshots(t *testing.T) {
	emitted := 0
	m := NewManager(ManagerOptions{
		EmitStatus: func(userKey string, status any) {
			emitted++
		},
	})

	m.EmitStatus("1")
	m.EmitStatus("1")
	m.EmitStatus("1")
	if emitted != 1 {
		t.Fatalf("emitted = %d, want 1 for identical consecutive snapshots", emitted)
	}
}
