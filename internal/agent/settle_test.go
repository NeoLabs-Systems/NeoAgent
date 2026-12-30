package agent

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
)

// A follow-up is stored as part of the run that took it, so a run ends only
// once it has read all of them, and takes none after that.
func TestARunReadsEveryFollowUpItTookBeforeItEnds(t *testing.T) {
	st := newStack(t)
	r := &Run{ID: "run-s", UserID: 1, status: "running", Delivery: &Delivery{}}
	st.engine.mu.Lock()
	st.engine.runs[r.ID] = r
	st.engine.mu.Unlock()
	controls, s := &runControls{e: st.engine, r: r}, &ai.Session{}

	for _, text := range []string{"one more thing", "and another"} {
		if st.engine.EnqueueSteering(r.ID, text, nil) != 1 {
			t.Fatalf("%q was refused", text)
		}
		if controls.Settle(context.Background()) {
			t.Fatalf("the run ended without reading %q", text)
		}
		controls.ApplySteering(s)
	}
	if !controls.Settle(context.Background()) {
		t.Fatal("nothing waits, and the run does not end")
	}
	if st.engine.EnqueueSteering(r.ID, "too late", nil) != 0 {
		t.Fatal("a run that ended took a follow-up")
	}
}
