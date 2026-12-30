package agent

import (
	"context"
	"errors"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
)

// An overloaded or rate-limited provider says when it wants to be asked again.
// With no other model left, a run waits for that moment and goes on with the
// same turn, so the work it already did is kept and a message sent during the
// outage is still answered.

// maxOutageWait is how long after its first failure a run still waits for a
// model. Longer outages end the run; a routine's occurrence is then held.
const maxOutageWait = 20 * time.Minute

// awaitRecovery waits until a model resting after a passing failure may be asked
// again, for an outage that began at since. It returns false when that is not in
// sight or the wait was cancelled.
func (e *Engine) awaitRecovery(ctx context.Context, r *Run, since time.Time) bool {
	// Nobody holds the line for minutes.
	if r.Options.LatencyProfile == "voice" {
		return false
	}
	ready, ok := e.deps.Failures.RecoversAt(ctx, r.UserID, r.AgentID)
	if !ok || ready.After(since.Add(maxOutageWait)) {
		return false
	}
	wait := time.Until(ready)
	e.log.Info("Waiting for a model to recover", "run", shortID(r.ID), "until", ready.UTC().Format(time.RFC3339))
	e.announceWait(r, "Model service busy; trying again in "+formatElapsed(wait)+".")
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// selectWhenReady picks the run's model, waiting out an outage since then.
func (e *Engine) selectWhenReady(ctx context.Context, r *Run, since time.Time) (selectedModel, error) {
	for {
		_, resting := e.deps.Failures.RecoversAt(ctx, r.UserID, r.AgentID)
		selected, err := e.selectModel(ctx, r.UserID, r.AgentID, r.TriggerType == "subagent", r.Options.Model, aimodels.Hint{}, e.statusNotifier(r))
		var none *aimodels.Unavailable
		if errors.As(err, &none) {
			if e.awaitRecovery(ctx, r, since) {
				continue
			}
			// The rest may have ended since the selection: then there is nothing
			// left to wait for, and the model can be asked.
			if _, still := e.deps.Failures.RecoversAt(ctx, r.UserID, r.AgentID); resting && !still && ctx.Err() == nil {
				continue
			}
		}
		if ctx.Err() != nil {
			return selectedModel{}, ctx.Err()
		}
		return selected, err
	}
}

func (e *Engine) announceWait(r *Run, message string) {
	e.Emit(r.UserID, "run:interim", map[string]any{"runId": r.ID, "message": message, "phase": "recovering"})
}

// Await is the way on when a failure left no model to switch to. It always waits
// before it asks again, so a failure that no pause mends cannot spin.
func (m *runModels) Await(ctx context.Context, s *ai.Session) bool {
	if !m.e.awaitRecovery(ctx, m.r, m.failingSince) {
		return false
	}
	selected, err := m.e.selectWhenReady(ctx, m.r, m.failingSince)
	if err != nil {
		return false
	}
	clear(s.FailedModelIDs)
	m.e.adoptModel(m.r, s, selected)
	return true
}
