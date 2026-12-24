package agent

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
)

// A routine can wake the work that set it up instead of running on its own:
// when its trigger fires, the event goes to the run at work in that
// conversation, or starts a run there.

const (
	wakeLiveInstruction = "Take it into account in what you are doing now."
	wakeRunInstruction  = "Carry on with the work this belongs to: act on it, or tell the user what matters in your own words."
	wakeSilence         = "If nothing is worth telling them, answer exactly [NO RESPONSE]."
)

// Wake is a routine firing for the conversation that set it up.
type Wake struct {
	UserID int64
	// Origin is what WakeOrigin recorded when the routine was created.
	Origin string
	TaskID int64
	Name   string
	Prompt string
	// Trigger is the trigger's type, Summary what it watches in words.
	Trigger, Summary string
	// Event is what the trigger carried, fenced as outside data.
	Event string
	At    string
}

func (w Wake) render(instruction string) string {
	return prompts.Render("runtime/routine_fired.md", map[string]string{"name": w.Name, "trigger": w.Summary, "at": w.At,
		"prompt": w.Prompt, "event": w.Event, "instruction": instruction})
}

// wakeOrigin is the run that set a routine up and where it answers its user.
type wakeOrigin struct {
	RunID string       `json:"runId"`
	Route *resumeRoute `json:"route"`
}

// WakeOrigin records where a routine the run sets up wakes it, "" when no
// later run could follow it there.
func (e *Engine) WakeOrigin(runID string) string {
	owner, route := e.reportsTo(runID)
	if route == nil {
		return ""
	}
	raw, err := json.Marshal(wakeOrigin{RunID: owner.ID, Route: route})
	if err != nil {
		return ""
	}
	return string(raw)
}

// Wake hands the event to the run that set the routine up or, as a routine
// outlives it, to the one now at work in its conversation; with neither going
// it starts one there. It returns once a run has the event.
func (e *Engine) Wake(ctx context.Context, w Wake) error {
	if e.ShuttingDown() {
		return errors.New("The server is shutting down.")
	}
	var origin wakeOrigin
	if err := json.Unmarshal([]byte(w.Origin), &origin); err != nil {
		return err
	}
	if origin.Route == nil {
		return errors.New("The routine does not name the conversation it wakes.")
	}
	live := e.liveRun(ctx, origin.RunID)
	if live == nil && origin.Route.ConversationID != "" {
		live = e.FindSteerableRun(w.UserID, origin.Route.TriggerSource, origin.Route.ConversationID)
	}
	if live != nil && e.enqueueNote(live.ID, w.render(wakeLiveInstruction), "routine_fired", w.Trigger, map[string]any{"wake": w}) {
		return nil
	}
	instruction := wakeRunInstruction
	if origin.Route.TriggerSource == "messaging" {
		instruction += " " + prompts.ReplyDelivery(origin.Route.Source, origin.Route.ChatID, wakeSilence)
	}
	route, err := json.Marshal(origin.Route)
	if err != nil {
		return err
	}
	return <-e.startRunOnRoute(ctx, reportRun{userID: w.UserID, route: string(route), triggerType: "routine_fired", wokenBy: w.Trigger,
		title: ai.ClampRunContext(w.Name, 80), message: w.render(instruction)}, func(err error) {
		e.log.Error("Run woken by a routine failed", "task", w.TaskID, "error", err)
	})
}

// onWokenRunEnded hands on the events a run was told of but never read.
func (e *Engine) onWokenRunEnded(r *Run) {
	r.mu.Lock()
	unread := r.systemSteering
	r.mu.Unlock()
	for _, item := range unread {
		if w, ok := item.metadata["wake"].(Wake); ok {
			if err := e.Wake(context.Background(), w); err != nil {
				e.log.Error("Handing on a routine's event failed", "task", w.TaskID, "error", err)
			}
		}
	}
}
