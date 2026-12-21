package agent

import (
	"context"
	"encoding/json"
)

// Work that goes on after a run (an agent task, a background command) reports
// back the same way: a note in the run that started it while that run is
// still going, otherwise a new run where it answered its user.

// enqueueNote hands a run still going a harness note it reads at its next
// turn. metadata rides along, so a note the run never read can be owed again
// when it ends.
func (e *Engine) enqueueNote(runID, content, reason string, metadata map[string]any) bool {
	r, ok := e.RunInfo(runID)
	if !ok || !e.EnqueueSystemSteering(runID, content, reason) {
		return false
	}
	r.mu.Lock()
	if n := len(r.systemSteering); n > 0 {
		r.systemSteering[n-1].metadata = metadata
	}
	r.mu.Unlock()
	return true
}

// reportRun is a run started to hand the agent news of work it left going.
type reportRun struct {
	userID int64
	// route is the recorded resumeRoute of the run the work belongs to; when
	// it names nowhere the report goes to agentID's web chat.
	route, agentID string
	triggerType    string
	title, message string
}

// startRunOnRoute starts r with no caller waiting; failed hears when the run
// could not be had.
func (e *Engine) startRunOnRoute(ctx context.Context, r reportRun, failed func(error)) {
	var route resumeRoute
	var o Options
	if r.route != "" && json.Unmarshal([]byte(r.route), &route) == nil && (route.AgentID != "" || route.TriggerSource != "" || route.ConversationID != "") {
		o = route.options()
		o.Context.RawUserMessage = ""
		o.MediaAttachments = nil
		if o.AgentID == "" {
			o.AgentID = r.agentID
		}
	} else {
		o = Options{TriggerType: r.triggerType, TriggerSource: "web", AgentID: r.agentID}
		if e.deps.Memory != nil {
			o.ConversationID, _ = e.deps.Memory.DefaultWebConversationID(ctx, r.userID, r.agentID)
		}
	}
	o.Title = r.title
	go func() {
		if _, err := e.RunOnRoute(e.lifecycle, r.userID, r.message, o); err != nil && failed != nil {
			failed(err)
		}
	}()
}
