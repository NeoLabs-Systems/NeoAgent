package voice

import (
	"slices"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/livevoice"
)

type stopTargetEngine struct {
	Engine
	t      *testing.T
	active map[string]bool
	stops  []string
}

func (e *stopTargetEngine) RunMeta(id string) (RunMeta, bool) {
	if !e.active[id] {
		return RunMeta{}, false
	}
	return RunMeta{Status: "running", Request: id}, true
}

func (e *stopTargetEngine) Abort(id string, userID int64, reason string) bool {
	e.t.Helper()
	if userID != 1 || reason != "voice_user_cancelled" {
		e.t.Fatalf("unexpected stop owner or reason: %d / %q", userID, reason)
	}
	e.stops = append(e.stops, id)
	if !e.active[id] {
		return false
	}
	delete(e.active, id)
	return true
}

func TestCancelFromScreenRespectsTaskTarget(t *testing.T) {
	tests := []struct {
		name      string
		requested string
		active    []string // oldest to newest, all in this same call
		wantStops []string
	}{
		{name: "finished target no longer present", requested: "finished", active: []string{"older", "newest"}},
		{name: "explicit older target", requested: "older", active: []string{"older", "newest"}, wantStops: []string{"older"}},
		{name: "no target stops newest", active: []string{"older", "newest"}, wantStops: []string{"newest"}},
		{name: "no target and no tasks"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			engine := &stopTargetEngine{t: t, active: map[string]bool{}}
			bridge := &taskBridge{
				engine: engine, userID: 1, runs: map[string]*runRecord{},
				// Leave the session disconnected: nothing is spoken or sent.
				session: livevoice.NewSession(livevoice.Config{}),
			}
			for _, id := range tc.active {
				engine.active[id] = true
				bridge.runs[id] = &runRecord{request: id}
				bridge.order = append(bridge.order, id)
			}
			result := bridge.CancelFromScreen(tc.requested)
			if !slices.Equal(engine.stops, tc.wantStops) {
				t.Fatalf("stop targets = %q, want %q", engine.stops, tc.wantStops)
			}
			if got, want := result["cancelled"], len(tc.wantStops) != 0; got != want {
				t.Errorf("cancelled = %v, want %v", got, want)
			}
			if len(tc.wantStops) != 0 && result["runId"] != tc.wantStops[0] {
				t.Errorf("returned run ID = %v, want %q", result["runId"], tc.wantStops[0])
			}
			for _, id := range tc.active {
				wantStopped := slices.Contains(tc.wantStops, id)
				if engine.active[id] != !wantStopped || bridge.runs[id].cancelled != wantStopped {
					t.Errorf("unexpected final state for task %q", id)
				}
			}
		})
	}
}
