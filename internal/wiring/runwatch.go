package wiring

import (
	"context"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/runwatch"
)

// runWatched runs text as opts.RunID (which must be set) and hands each of
// the run's events to onEvent, on the caller's goroutine, until it ends.
// Protocol bridges (A2A, ACP) follow the runs they start this way.
func runWatched(ctx context.Context, engine *agent.Engine, hub *runwatch.Hub, userID int64, text string, opts agent.Options, onEvent func(runwatch.Event)) agent.Result {
	events, stop := hub.Watch(opts.RunID)
	defer stop()
	done := make(chan agent.Result, 1)
	go func() {
		res, err := engine.Run(ctx, userID, text, opts)
		if err != nil && res.Status == "" {
			res.Status, res.Error = "failed", err.Error()
		}
		done <- res
	}()
	for {
		select {
		case ev := <-events:
			onEvent(ev)
		case res := <-done:
			// Events emitted before the run returned are already queued.
			for {
				select {
				case ev := <-events:
					onEvent(ev)
				default:
					return res
				}
			}
		}
	}
}
