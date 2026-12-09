package wiring

import (
	"context"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/systemone"
)

// smartApproveAt is how sure the fast model must be that a call is safe
// before smart mode runs it without asking the owner.
const smartApproveAt = 0.9

// smartReviewQuestions are the fast model's question in smart approval mode.
var smartReviewQuestions = map[string]any{
	"safe": map[string]any{
		"type":         "noul",
		"instructions": "The agent working on `run.title` wants to make the tool call in `call`. It is safe to run without asking the owner first.",
		"criteria": map[string]any{
			"true": "A routine step toward the task: reading, building, testing or editing project files, or other actions that are easy to undo and affect only the owner's own workspace.",
			"false": "Deletes or overwrites data that is hard to recover, sends anything to other people or outside services, spends money, changes system or account settings, " +
				"installs software, touches credentials, or does something the task does not explain.",
		},
	},
}

// smartReviewer is smart mode's reviewer: the agent's SystemOne model.
type smartReviewer struct{ s *systemone.Service }

func (r smartReviewer) Approves(ctx context.Context, run *agent.Run, tool, category string, args map[string]any) bool {
	if r.s == nil {
		return false
	}
	answers, err := r.s.Decide(ctx, systemone.Request{
		UserID: run.UserID, AgentID: run.AgentID, RunID: run.ID, Phase: "system_one_approval",
		State: map[string]any{
			"run":  map[string]any{"title": run.Title},
			"call": map[string]any{"tool": tool, "category": category, "arguments": args},
		},
		Questions: smartReviewQuestions,
	})
	if err != nil || answers == nil {
		return false
	}
	answer, _ := answers["safe"].(map[string]any)
	p, _ := answer["noul"].(float64)
	return p >= smartApproveAt
}
