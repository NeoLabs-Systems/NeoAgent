package agent

import (
	"context"
	"database/sql"
	"encoding/json"
)

// Work that goes on after a run (an agent task, a background command, a
// routine that wakes it) reports back the same way: a note in the run that
// started it while that run is still going, otherwise a new run where it
// answered its user.

// reportsTo is the run such work belongs to, the parent of a sub-agent, and
// the recorded route a later run answers its user on, nil when none can.
func (e *Engine) reportsTo(runID string) (*Run, *resumeRoute) {
	r, ok := e.RunInfo(runID)
	if !ok {
		return nil, nil
	}
	if r.SubagentDepth > 0 {
		if parent, ok := e.RunInfo(r.Options.ParentRunID); ok {
			r = parent
		}
	}
	if !answersAgain(r.Options) {
		return r, nil
	}
	return r, routeOf(r.Options)
}

// answersAgain: a run on these surfaces can be followed by another that
// reaches the same person.
func answersAgain(o Options) bool {
	source := o.TriggerSource
	if source == "" {
		source = "web"
	}
	return resumableSources[source] && o.TriggerType != "agent_delegation" && o.Audience != "public" && o.Public == nil
}

// liveRun is the run, or the one a restart resumed it as, while it is going.
func (e *Engine) liveRun(ctx context.Context, runID string) *Run {
	r, ok := e.RunInfo(runID)
	if !ok {
		var next sql.NullString
		_ = e.deps.DB.R.QueryRowContext(ctx, `SELECT json_extract(metadata_json, '$.resumedAs') FROM agent_runs WHERE id = ?`, runID).Scan(&next)
		r, ok = e.RunInfo(next.String)
	}
	if !ok || r.Aborted() {
		return nil
	}
	return r
}

// enqueueNote hands a run still going a harness note it reads at its next
// turn. metadata rides along, so a note the run never read can be owed again
// when it ends.
func (e *Engine) enqueueNote(runID, content, reason, trigger string, metadata map[string]any) bool {
	r, ok := e.RunInfo(runID)
	if !ok || !e.EnqueueSystemSteering(runID, content, reason) {
		return false
	}
	r.mu.Lock()
	if n := len(r.systemSteering); n > 0 {
		r.systemSteering[n-1].metadata, r.systemSteering[n-1].trigger = metadata, trigger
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
	// wokenBy is the trigger whose event the message carries; triggerType when
	// empty.
	wokenBy string
}

// startRunOnRoute starts r with no caller waiting; failed hears when the run
// could not be had. The channel answers once the run takes notes, with nil, or
// with why it never got that far.
func (e *Engine) startRunOnRoute(ctx context.Context, r reportRun, failed func(error)) <-chan error {
	var route resumeRoute
	var o Options
	if r.route != "" && json.Unmarshal([]byte(r.route), &route) == nil && (route.AgentID != "" || route.TriggerSource != "" || route.ConversationID != "") {
		o = route.options()
		o.Context.RawUserMessage = ""
		o.MediaAttachments = nil
		if o.AgentID == "" {
			o.AgentID = r.agentID
		}
		// The chat may have been deleted since; the main chat takes its reports.
		if o.TriggerSource == "web" && o.ConversationID != "" && !e.conversationExists(ctx, o.ConversationID) && e.deps.Memory != nil {
			o.ConversationID, _ = e.deps.Memory.DefaultWebConversationID(ctx, r.userID, o.AgentID)
		}
	} else {
		o = Options{TriggerType: r.triggerType, TriggerSource: "web", AgentID: r.agentID}
		if e.deps.Memory != nil {
			o.ConversationID, _ = e.deps.Memory.DefaultWebConversationID(ctx, r.userID, r.agentID)
		}
	}
	o.Title, o.WokenBy = r.title, orText(r.wokenBy, r.triggerType)
	started := make(chan error, 1)
	o.OnStarted = func() { started <- nil }
	go func() {
		if _, err := e.RunOnRoute(e.lifecycle, r.userID, r.message, o); err != nil {
			select {
			case started <- err:
			default:
			}
			failed(err)
		}
	}()
	return started
}
