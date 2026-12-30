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

// settled says nothing is left that the run has to read before it ends.
func (s *Session) settled(ctx context.Context) bool {
	return !s.Env.Controls.HasPendingSteering() && !s.Env.Controls.AwaitBackgroundWork(ctx)
}

// passesChecks runs the check of every repository the run changed since that
// check last ran, and hands the model what did not pass. A repository that has
// not changed since is not checked again, so a check the model cannot get past
// is reported once and the answer that says so goes out.
func (s *Session) passesChecks(ctx context.Context) bool {
	if s.Env.Checkpoints == nil {
		return true
	}
	due := s.Env.Checkpoints.Unchecked(ctx)
	if len(due) == 0 {
		return true
	}
	// The answer ended the turn and the repository changed, so a check that
	// failed before may pass now.
	s.failedCalls.Reset()
	s.Repetition.ForgetFailures()
	passed := true
	for _, root := range due {
		args := dyn.Map{"command": "./" + ProjectCheck, "cwd": root, "timeout": float64(checkTimeout.Milliseconds())}
		result := s.CallTool(ctx, checkTool, args)
		if ctx.Err() != nil {
			return false
		}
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
	// A check takes minutes, and the user may have written meanwhile.
	return passed && !s.Env.Controls.HasPendingSteering()
}
