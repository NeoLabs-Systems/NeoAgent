package ai

import (
	"context"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
)

// ProjectCheck is the executable a repository declares as its own check. Exit
// status 0 means the repository is fine as it stands.
const ProjectCheck = ".neoagent/check"

// checkTool runs a project check: it keeps the whole log and reports the
// failures only.
const checkTool = "run_tests"

// checkTimeout is the longest checkTool lets a command run. A check that is cut
// off counts as failed, so it gets all of it.
const checkTimeout = 30 * time.Minute

// finished says the run may end: nothing waits to be read, and every repository
// the run changed passes its check. A repository that has not changed since its
// check ran is not checked again, so a check the model cannot get past is
// reported once and the answer that says so goes out.
func (s *Session) finished(ctx context.Context) bool {
	var due []string
	if s.Env.Checkpoints != nil {
		due = s.Env.Checkpoints.Unchecked(ctx)
	}
	if !s.Env.Controls.Settle(ctx) {
		return false
	}
	if len(due) == 0 {
		return true
	}
	// A check takes minutes, and the user may write meanwhile.
	s.Env.Controls.OpenSteeringIntake(true)
	return s.passesChecks(ctx, due) && s.Env.Controls.Settle(ctx)
}

// passesChecks runs the check of each repository and hands the model what did
// not pass.
func (s *Session) passesChecks(ctx context.Context, repositories []string) bool {
	passed := true
	for _, root := range repositories {
		args := dyn.Map{"command": "./" + ProjectCheck, "cwd": root, "timeout": float64(checkTimeout.Milliseconds())}
		calls, err := s.CallTools(ctx, []NestedCall{{Name: checkTool, Args: args}})
		if err != nil || ctx.Err() != nil {
			return false
		}
		result := calls[0].Result
		s.Env.Checkpoints.Checked(root)
		if code, ok := dyn.Float(dyn.Get(result, "exitCode")); ok && code == 0 {
			continue
		}
		passed = false
		limits := s.Guards.Policy.ResolveToolResultLimits(s.Shaper.Tools.Meta(checkTool, nil))
		s.Messages = append(s.Messages, llm.Message{Role: "system", Content: prompts.Render("runtime/check_failed.md", map[string]string{
			"repository": root, "check": ProjectCheck,
			"result": s.Shaper.CompactToolResult(checkTool, args, result, ResultOptions{SoftLimit: limits.Soft, HardLimit: limits.Hard}),
		})})
	}
	// The model was just asked about the failure; the evidence check would ask again.
	s.EvidenceChecked = s.EvidenceChecked || !passed
	return passed
}
