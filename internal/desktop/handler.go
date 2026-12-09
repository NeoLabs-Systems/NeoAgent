package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strconv"
	"sync/atomic"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/cli"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

// CommandHandler answers the companion commands a machine without a screen can
// run: shell commands and the files under one root. The server's own host
// companion and the `neoagent connect` client both use it, so a command-line
// device behaves the same wherever it runs.
type CommandHandler struct {
	root     string
	key      string
	files    *workspace.Manager
	executor *cli.Executor
	// processes are the background processes started on the executor, so
	// Close ends them too.
	processes *cli.Processes
	// paused mirrors the server's Pause switch; the server already refuses
	// commands to a paused device, this is what getStatus reports.
	paused atomic.Bool
}

// CLICapabilities is what a command-line device reports in its hello.
func CLICapabilities() map[string]any {
	return map[string]any{"files": true, "shell": true, "screen": false}
}

// HasScreen reports whether a device can be seen and clicked; a device that
// says nothing about it is a desktop app, which can.
func (d *Device) HasScreen() bool {
	var caps map[string]any
	if json.Unmarshal(d.Capabilities, &caps) != nil {
		return true
	}
	screen, said := caps["screen"]
	return !said || screen != false
}

// NewCommandHandler serves files under root; key names the workspace user and
// may be empty when root is pinned to one machine.
func NewCommandHandler(root, key string) (*CommandHandler, error) {
	files, err := workspace.New(root, true)
	if err != nil {
		return nil, err
	}
	executor, err := cli.NewExecutor()
	if err != nil {
		return nil, err
	}
	// A model can read anything a command can: commands get a fixed environment.
	executor.BaseEnvironment = func() []string { return cli.WorkerEnv(os.Environ(), "") }
	return &CommandHandler{root: root, key: key, files: files, executor: executor, processes: cli.NewProcesses(executor)}, nil
}

// Handle runs one command and returns its result payload.
func (h *CommandHandler) Handle(ctx context.Context, command string, p map[string]any) (any, error) {
	switch command {
	case CmdGetStatus:
		return map[string]any{"paused": h.paused.Load(), "capabilities": CLICapabilities()}, nil
	case CmdPauseControl:
		paused := truthy(p["paused"])
		h.paused.Store(paused)
		return map[string]any{"success": true, "paused": paused}, nil
	case CmdPing:
		return map[string]any{}, nil
	case CmdExecute:
		cwd := jsTextOr(p["cwd"])
		if cwd == "" || cwd == "__neoagent_workspace__" {
			cwd = h.root
		}
		o := cli.Options{Cwd: cwd, TimeoutMs: number(p["timeout"])}
		if s, ok := p["stdin_input"].(string); ok {
			o.StdinInput = s
		} else if s, ok := p["stdinInput"].(string); ok {
			o.StdinInput = s
		}
		return h.executor.Execute(ctx, jsTextOr(p["command"]), o), nil
	case CmdCancel:
		pid, _ := strconv.Atoi(jsTextOr(p["commandId"]))
		return h.executor.Kill(pid, "aborted"), nil
	case CmdProcess:
		if p["action"] == "start" && jsTextOr(p["cwd"]) == "__neoagent_workspace__" {
			p["cwd"] = h.root
		}
		out, err := h.processes.Handle(ctx, p)
		if err != nil {
			// A refusal the agent can act on, not a failure of the device.
			return map[string]any{"error": err.Error()}, nil
		}
		return out, nil
	case CmdListFiles:
		return h.files.ListDirectory(h.key, workspace.Options(p))
	case CmdReadFile:
		result, err := h.files.ReadFile(h.key, workspace.Options(p))
		if errors.Is(err, fs.ErrNotExist) {
			// The words a guest uses, so callers tell this apart the same way.
			return nil, errors.New(guestproto.PathNotExists)
		}
		return result, err
	case CmdWriteFile:
		return h.files.WriteFile(h.key, workspace.Options(p))
	case CmdSearchFiles:
		return h.files.SearchFiles(h.key, workspace.Options(p))
	}
	return nil, unsupported(command)
}

// Close ends every command still running.
func (h *CommandHandler) Close(reason string) { h.executor.KillAll(reason) }
