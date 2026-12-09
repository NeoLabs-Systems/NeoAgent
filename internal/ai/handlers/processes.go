package handlers

import (
	"context"
	"strings"
)

// Background processes: execute_command with background starts one on the
// run's computer (a dev server, a watcher, a long build) and returns at once;
// process_manage lists them, reads their new output, types into them and
// stops them. The computer keeps them, so they outlive the run that started
// them and any run on that computer can manage them.

func startProcess(ctx context.Context, c *call, opts CommandOptions) (any, error) {
	if opts.PTY {
		return errResult("A background process cannot use pty; send its input with process_manage instead."), nil
	}
	req := map[string]any{"action": "start", "command": str(c.args["command"]), "cwd": opts.Cwd}
	if len(opts.Env) > 0 {
		env := make(map[string]any, len(opts.Env))
		for k, v := range opts.Env {
			env[k] = v
		}
		req["env"] = env
	}
	return processCall(ctx, c, req)
}

func processManage(ctx context.Context, c *call) (any, error) {
	if c.b.d.Runtime == nil {
		return errResult("Process management is unavailable. No runtime manager found."), nil
	}
	action := strings.TrimSpace(str(c.args["action"]))
	req := map[string]any{"action": action}
	switch action {
	case "list":
	case "read":
		req["id"] = str(c.args["process_id"])
		if wait := jsNumber(c.args["wait_seconds"]); wait > 0 {
			req["wait_ms"] = min(wait, 20) * 1000
		}
	case "kill":
		req["id"] = str(c.args["process_id"])
	case "input":
		req["id"], req["input"] = str(c.args["process_id"]), str(c.args["input"])
	default:
		return errResult(`action must be "list", "read", "input" or "kill".`), nil
	}
	if action != "list" && req["id"] == "" {
		return errResult("process_id is required; list the processes to find it."), nil
	}
	return processCall(ctx, c, req)
}

func processCall(ctx context.Context, c *call, req map[string]any) (any, error) {
	result, err := c.b.d.Runtime.Process(ctx, c.run.UserID, c.run.DeviceTarget, req)
	if err != nil {
		return failure(ctx, err)
	}
	return result, nil
}
