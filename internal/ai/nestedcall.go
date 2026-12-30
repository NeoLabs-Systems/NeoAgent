package ai

import (
	"context"
	"fmt"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
)

// notNested are the tools a call made from inside another may not use: those
// that end the turn or talk to the user (the model answers, not a script),
// and those that start agents or more nested work.
var notNested = []string{"execute_code", "ask_user", "call_user", "send_interim_update", "reply_on_success", "send_message", "notify_user", "react_to_message", "task_ledger",
	"spawn_subagent", "wait_subagent", "cancel_subagent", "delegate_to_agent", "agent_task", "create_agent",
	"search_tools", "activate_tools"}

// NestedCall is one call made from inside another call, such as a script's.
type NestedCall struct {
	Name string
	Args dyn.Map
}

// NestedResult is what came of a nested call.
type NestedResult struct {
	// Result is the tool's own result, not the model's cut of it.
	Result any
	// Refused is why the call did not run, or "".
	Refused string
	// Acted: the call ran and may have changed something, even if it Failed.
	Acted, Failed bool
}

// CallTools runs calls made from inside another call. Each goes through
// everything a call the model made goes through: the run's limits, the policy
// gate, approvals, the journal and the run's evidence. They are scheduled like
// the calls of one model turn: reads overlap, a change runs alone.
func (s *Session) CallTools(ctx context.Context, calls []NestedCall) ([]NestedResult, error) {
	planned := make([]*plannedCall, len(calls))
	for i, c := range calls {
		args := c.Args
		if args == nil {
			args = dyn.Map{}
		}
		s.nestedCalls++
		def := s.definitionFor(c.Name)
		planned[i] = &plannedCall{call: Call{ID: fmt.Sprintf("nested_%d", s.nestedCalls), Name: c.Name, Arguments: args},
			definition: def, meta: s.Shaper.Tools.Meta(c.Name, def), nested: true}
	}
	var mu sync.Mutex
	results := make([]NestedResult, 0, len(calls))
	err := ScheduleToolCalls(ctx, planned,
		func(p *plannedCall) bool { return tools.IsParallelSafeCall(p.meta, p.call.Arguments) },
		func(ctx context.Context, p *plannedCall) (callOutcome, error) { return s.runToolCall(ctx, p, &mu), nil },
		func(o callOutcome, p *plannedCall) {
			s.Executions = append(s.Executions, o.execution)
			result := NestedResult{Result: o.result, Acted: !o.blocked && !p.isReadOnly, Failed: !o.success}
			if o.blocked && !o.success {
				result.Refused = o.execution.Error
			}
			results = append(results, result)
		}, s.Options.MaxParallelToolCalls)
	return results, err
}
