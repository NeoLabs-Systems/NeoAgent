package agent

import (
	"context"
	"iter"

	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// ReplyRequest is one spoken answer of a call that has no live voice model.
type ReplyRequest struct {
	UserID  int64
	AgentID string
	// ModelID is the agent's voice reply model; empty or "auto" picks a fast one.
	ModelID   string
	Messages  []llm.Message
	Tools     []llm.Tool
	MaxTokens int
}

// StreamReply streams a quick answer from the voice reply model. A model that
// fails before it says anything gives way to the fallback model once; one that
// fails mid-answer does not, as part of the answer has been spoken.
func (e *Engine) StreamReply(ctx context.Context, req ReplyRequest) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		if req.MaxTokens <= 0 {
			req.MaxTokens = 600
		}
		requested := req.ModelID
		if requested == "auto" {
			requested = ""
		}
		failed := map[string]bool{}
		for attempt := 0; attempt < 2; attempt++ {
			selected, err := e.selectModel(ctx, req.UserID, req.AgentID, false, requested, aimodels.Hint{Purpose: "fast", CostMode: "economy"}, nil)
			if err != nil {
				yield(llm.Event{}, err)
				return
			}
			started := false
			var streamErr error
			for ev, err := range selected.Provider.Stream(ctx, req.Messages, req.Tools, llm.Options{Model: selected.Model, MaxTokens: req.MaxTokens, ReasoningEffort: "low"}) {
				if err != nil {
					streamErr = err
					break
				}
				started = started || ev.Type == llm.EventContent || ev.Type == llm.EventToolCalls
				if !yield(ev, nil) {
					return
				}
			}
			if streamErr == nil {
				e.deps.Failures.RecordSuccess(ctx, req.UserID, req.AgentID, selected.SelectionID)
				return
			}
			if ctx.Err() != nil {
				yield(llm.Event{}, ctx.Err())
				return
			}
			e.deps.Failures.RecordFailure(ctx, req.UserID, req.AgentID, selected.SelectionID, streamErr)
			failed[selected.SelectionID] = true
			next := ""
			if !started && attempt == 0 {
				next, _ = e.fallbackModelID(ctx, req.UserID, req.AgentID, selected.SelectionID, streamErr, failed)
			}
			if next == "" {
				yield(llm.Event{}, streamErr)
				return
			}
			requested = next
		}
	}
}
