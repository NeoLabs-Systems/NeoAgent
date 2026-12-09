package handlers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace/repotools"
)

// The execute_code tool: a Python script on the run's computer that calls the
// agent's tools as functions, so work over many items takes one step instead
// of one model turn per item. The script runs as a background process and
// talks to this call over its own output and input: a line starting with
// callMarker asks for a tool call, and the result goes back as one JSON line.
// Every call it makes goes through the run like a call the model made.

const (
	callMarker         = "\x1eneoagent:"
	maxCodeBytes       = 64 << 10
	defaultCodeTimeout = 5 * time.Minute
	maxCodeTimeout     = 20 * time.Minute
	codePollWait       = 15 * time.Second
	// maxCodeOutput bounds the printed output kept for the result.
	maxCodeOutput = 256 << 10
)

// codeBootstrap runs the agent's code with `tools` in scope. It is sent with
// the code, so nothing has to be installed on the computer.
const codeBootstrap = `import base64, json, sys
_out, _in, _seq = sys.__stdout__, sys.stdin, 0
class ToolError(Exception):
    pass
def call_tool(name, **args):
    global _seq
    _seq += 1
    _out.write("\x1eneoagent:" + json.dumps({"id": _seq, "tool": name, "args": args}, default=str) + "\n")
    _out.flush()
    line = _in.readline()
    if not line:
        raise ToolError("the agent stopped answering tool calls")
    reply = json.loads(line)
    if "fault" in reply:
        raise ToolError(reply["fault"])
    return reply["result"]
class _Tools:
    def __getattr__(self, name):
        return lambda **args: call_tool(name, **args)
tools = _Tools()
exec(compile(base64.b64decode(%q).decode(), "<execute_code>", "exec"), {"__name__": "__main__", "tools": tools, "call_tool": call_tool, "ToolError": ToolError})
`

func executeCode(ctx context.Context, c *call) (any, error) {
	if c.session == nil {
		return errResult("execute_code only runs inside an agent run."), nil
	}
	if c.b.d.Runtime == nil {
		return errResult("Code execution is unavailable. No runtime manager found."), nil
	}
	code := str(c.args["code"])
	if strings.TrimSpace(code) == "" || len(code) > maxCodeBytes {
		return errResult(fmt.Sprintf("code must be 1 to %d bytes of Python.", maxCodeBytes)), nil
	}
	timeout := defaultCodeTimeout
	if s := jsNumber(c.args["timeout_seconds"]); s == s && s > 0 {
		timeout = min(time.Duration(s)*time.Second, maxCodeTimeout)
	}
	return runCode(ctx, c, code, timeout, c.session.CallTool)
}

// runCode runs a script, answering its tool calls with callTool.
func runCode(ctx context.Context, c *call, code string, timeout time.Duration, callTool func(context.Context, string, dyn.Map) any) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	program := fmt.Sprintf(codeBootstrap, base64.StdEncoding.EncodeToString([]byte(code)))
	command := "python3 -u -c " + shellQuote(program)
	s := &codeSession{c: c, callTool: callTool}
	out, err := s.process(ctx, map[string]any{"action": "start", "command": command, "cwd": repotools.GuestWorkspaceDir, "fullReads": true})
	if err != nil {
		return failure(ctx, err)
	}
	for s.running(out) && ctx.Err() == nil {
		if out, err = s.process(ctx, map[string]any{"action": "read", "id": s.id, "wait_ms": float64(codePollWait.Milliseconds())}); err != nil {
			break
		}
	}
	if ctx.Err() != nil || err != nil {
		// Timed out, stopped, or the computer went away: end the script.
		final, _ := c.b.d.Runtime.Process(context.WithoutCancel(ctx), c.run.UserID, c.run.DeviceTarget, map[string]any{"action": "kill", "id": s.id})
		s.consume(dyn.Str(final["output"]))
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil, ctx.Err()
		}
		reason := fmt.Sprintf("The script did not finish within %s and was stopped.", timeout)
		if err != nil && ctx.Err() == nil {
			reason = err.Error()
		}
		return s.result(nil, reason), nil
	}
	if signal := dyn.Str(out["signal"]); signal != "" {
		return s.result(nil, "The script was ended by signal "+signal+"."), nil
	}
	exit, _ := dyn.Float(out["exitCode"])
	return s.result(&exit, ""), nil
}

// codeSession is one script run: its process, what it printed, and the
// tool calls it made.
type codeSession struct {
	c        *call
	callTool func(context.Context, string, dyn.Map) any
	id       string
	partial  string
	printed  strings.Builder
	cut      bool
	calls    int
}

// process sends one request to the script's process and answers the tool
// calls in what it printed, until a reply holds none.
func (s *codeSession) process(ctx context.Context, req map[string]any) (dyn.Map, error) {
	for {
		out, err := s.c.b.d.Runtime.Process(ctx, s.c.run.UserID, s.c.run.DeviceTarget, req)
		if err != nil {
			return nil, err
		}
		if msg := dyn.Str(out["error"]); msg != "" {
			return nil, errors.New(msg)
		}
		if s.id == "" {
			s.id = dyn.Str(out["id"])
		}
		// A line read in part is a tool call the script waits on forever.
		if skipped, _ := dyn.Float(out["skippedBytes"]); skipped > 0 {
			return nil, errors.New("The script printed more at once than can be read back; print less between tool calls.")
		}
		requests := s.consume(dyn.Str(out["output"]))
		if len(requests) == 0 {
			return out, nil
		}
		replies := make([]string, len(requests))
		for i, request := range requests {
			line, _ := json.Marshal(s.answer(ctx, request))
			replies[i] = string(line)
		}
		req = map[string]any{"action": "input", "id": s.id, "input": strings.Join(replies, "\n")}
	}
}

func (s *codeSession) running(out dyn.Map) bool { return dyn.Str(out["status"]) == "running" }

// consume splits output into the script's own lines, which are kept, and its
// tool calls, which are returned.
func (s *codeSession) consume(output string) []string {
	text := s.partial + output
	lines := strings.Split(text, "\n")
	s.partial = lines[len(lines)-1]
	var requests []string
	for _, line := range lines[:len(lines)-1] {
		if i := strings.Index(line, callMarker); i >= 0 {
			s.keep(line[:i])
			requests = append(requests, line[i+len(callMarker):])
			continue
		}
		s.keep(line + "\n")
	}
	return requests
}

func (s *codeSession) keep(text string) {
	if text == "" {
		return
	}
	if s.printed.Len()+len(text) > maxCodeOutput {
		s.cut = true
		return
	}
	s.printed.WriteString(text)
}

// answer runs one tool call the script asked for.
func (s *codeSession) answer(ctx context.Context, request string) map[string]any {
	var req struct {
		Tool string  `json:"tool"`
		Args dyn.Map `json:"args"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(request)), &req); err != nil || req.Tool == "" {
		return map[string]any{"fault": "malformed tool call"}
	}
	s.calls++
	result := s.callTool(ctx, req.Tool, req.Args)
	if ctx.Err() != nil {
		return map[string]any{"fault": "the run was stopped"}
	}
	return map[string]any{"result": result}
}

func (s *codeSession) result(exitCode *float64, failure string) dyn.Map {
	s.keep(s.partial)
	out := dyn.Map{"stdout": s.printed.String(), "toolCalls": float64(s.calls)}
	if exitCode != nil {
		out["exitCode"] = *exitCode
	}
	if failure != "" {
		out["error"] = failure
	}
	if s.cut {
		out["note"] = fmt.Sprintf("The script printed more than %d KiB; the rest was dropped. Print less, such as a summary.", maxCodeOutput>>10)
	}
	return out
}

// shellQuote quotes text as one POSIX shell word.
func shellQuote(text string) string { return "'" + strings.ReplaceAll(text, "'", `'"'"'`) + "'" }
