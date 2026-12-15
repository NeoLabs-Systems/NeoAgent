package handlers

import (
	"context"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace/repotools"
)

var shellHandlers = map[string]handler{"execute_command": executeCommand, "process_manage": processManage, "execute_code": executeCode}

// executeCommand runs a command in the user's computer. Short by default, so a
// command that hangs costs minutes; a long job says so.
func executeCommand(ctx context.Context, c *call) (any, error) {
	rt := c.b.d.Runtime
	if rt == nil {
		return errResult("Command execution is unavailable. No runtime manager found."), nil
	}
	timeout := 3 * time.Minute
	if c.args["pty"] == true {
		timeout = 20 * time.Minute
	}
	if dyn.Truthy(c.args["timeout"]) {
		if ms := jsNumber(c.args["timeout"]); ms == ms && ms > 0 {
			timeout = time.Duration(ms) * time.Millisecond
		}
	}
	opts := CommandOptions{
		Cwd:          orString(c.args["cwd"], repotools.GuestWorkspaceDir),
		Timeout:      timeout,
		StdinInput:   c.args["stdin_input"],
		PTY:          c.args["pty"] == true,
		Inputs:       dyn.List(c.args["inputs"]),
		RunID:        c.run.RunID,
		StepID:       c.stepID,
		DeviceTarget: c.run.DeviceTarget,
	}
	if opts.Inputs == nil {
		opts.Inputs = []any{}
	}
	if guestHost := rt.GuestHostAddress(c.run.UserID, c.run.DeviceTarget); guestHost != "" && c.b.d.GitEnv != nil {
		env, err := c.b.d.GitEnv(ctx, c.run, guestHost, timeout)
		if err != nil {
			return commandFailure(ctx, c.run.DeviceTarget, err)
		}
		opts.Env = env
	}
	if ids := credentialIDs(c.args["credentials"]); len(ids) > 0 {
		if c.b.d.Credentials == nil {
			return errResult("Credential broker is unavailable."), nil
		}
		env, err := c.b.d.Credentials.CommandEnv(ctx, c.run, ids)
		if err != nil {
			return errResult(err.Error()), nil
		}
		if opts.Env == nil {
			opts.Env = map[string]string{}
		}
		for k, v := range env {
			opts.Env[k] = v
		}
	}
	if c.args["background"] == true {
		return startProcess(ctx, c, opts)
	}
	result, err := rt.ExecuteCommand(ctx, c.run.UserID, str(c.args["command"]), opts)
	if err != nil {
		return commandFailure(ctx, c.run.DeviceTarget, err)
	}
	return result, nil
}

func commandFailure(ctx context.Context, target string, err error) (any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	msg := err.Error()
	out := dyn.Ordered{
		{Key: "error", Value: msg},
		{Key: "stderr", Value: msg},
		{Key: "stdout", Value: ""},
		{Key: "exitCode", Value: nil},
		{Key: "commandStarted", Value: false},
		{Key: "timedOut", Value: false},
		{Key: "killed", Value: false},
	}
	if target != "" {
		out = append(out, dyn.KV{Key: "target", Value: target})
	}
	return out, nil
}

// credentialIDs are the env binding IDs a command names: a list, or one ID.
func credentialIDs(v any) []string {
	if id, ok := v.(string); ok {
		if id = strings.TrimSpace(id); id != "" {
			return []string{id}
		}
		return nil
	}
	var out []string
	for _, id := range stringList(v) {
		if id = strings.TrimSpace(id); id != "" {
			out = append(out, id)
		}
	}
	return out
}
