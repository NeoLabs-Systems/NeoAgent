package ai

import (
	"context"
	"fmt"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

// NotNested are the tools a call made from inside another may not use: those
// that end the turn or talk to the user (the model answers, not a script),
// and those that start agents or more nested work.
var NotNested = []string{"execute_code", "ask_user", "call_user", "send_interim_update", "reply_on_success", "send_message", "notify_user", "react_to_message", "task_ledger",
	"spawn_subagent", "wait_subagent", "cancel_subagent", "delegate_to_agent", "agent_task", "create_agent",
	"search_tools", "activate_tools"}

// CallTool runs a call from inside another call, such as a script's. It goes
// through everything a call the model made goes through (the run's limits,
// the policy gate, approvals, repetition guards, the journal and the run's
// evidence) and answers with the tool's own result, not the model's cut of it.
// Only tools the run is eligible for can be called.
func (s *Session) CallTool(ctx context.Context, name string, args dyn.Map) any {
	if slices.Contains(NotNested, name) {
		return dyn.Map{"error": name + " cannot be called from code; call it yourself."}
	}
	def := s.definitionFor(name)
	if def == nil {
		return dyn.Map{"error": fmt.Sprintf("%s is not a tool this run can use.", name)}
	}
	if args == nil {
		args = dyn.Map{}
	}
	s.nested.Lock()
	s.nestedSeq++
	id := fmt.Sprintf("nested_%d", s.nestedSeq)
	s.nested.Unlock()
	planned := &plannedCall{call: Call{ID: id, Name: name, Arguments: args}, definition: def, meta: s.Shaper.Tools.Meta(name, def)}
	outcome := s.runToolCall(ctx, planned, &s.nested)
	s.nested.Lock()
	s.Executions = append(s.Executions, outcome.execution)
	s.nested.Unlock()
	return outcome.result
}
