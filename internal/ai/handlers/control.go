package handlers

import (
	"context"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

var controlHandlers = map[string]handler{
	"task_ledger":      taskLedger,
	"search_tools":     searchTools,
	"activate_tools":   activateTools,
	"background_task":  backgroundTask,
	"reply_on_success": replyOnSuccess,
}

func (c *call) engine() (Engine, error) {
	if c.b.d.Engine == nil {
		return nil, errorf("Agent engine is unavailable.")
	}
	return c.b.d.Engine, nil
}

func taskLedger(ctx context.Context, c *call) (any, error) {
	e, err := c.engine()
	if err != nil {
		return nil, err
	}
	return e.UpdateTaskLedger(ctx, c.run.RunID, c.args)
}

// replyOnSuccess only takes the reply in. The loop delivers it once the whole
// turn went well and then the run is over, so a model that gets to read this
// result still owes its answer.
func replyOnSuccess(context.Context, *call) (any, error) {
	return dyn.Ordered{
		{Key: "status", Value: "held"},
		{Key: "note", Value: "The reply is delivered only by ending the run with this turn. If you are reading this, the run goes on and the user did not receive it: check the other results and anything new, finish the work, then answer with what is true now."},
	}, nil
}

func searchTools(ctx context.Context, c *call) (any, error) {
	e, err := c.engine()
	if err != nil {
		return errResult("search_tools failed: " + err.Error()), nil
	}
	result, err := e.SearchTools(ctx, c.run.RunID, str(c.args["query"]), c.args["limit"])
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return errResult("search_tools failed: " + err.Error()), nil
	}
	return result, nil
}

func activateTools(ctx context.Context, c *call) (any, error) {
	e, err := c.engine()
	if err != nil {
		return errResult("activate_tools failed: " + err.Error()), nil
	}
	result, err := e.ActivateTools(ctx, c.run.RunID, stringList(c.args["names"]))
	if err != nil {
		return errResult("activate_tools failed: " + err.Error()), nil
	}
	return result, nil
}

func backgroundTask(ctx context.Context, c *call) (any, error) {
	e, err := c.engine()
	if err != nil {
		return errResult("background_task failed: " + err.Error()), nil
	}
	result, err := e.ManageBackgroundRun(ctx, c.run.RunID, c.args)
	if err != nil {
		return errResult("background_task failed: " + err.Error()), nil
	}
	return result, nil
}
