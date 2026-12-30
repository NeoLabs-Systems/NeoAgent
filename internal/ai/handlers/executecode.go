package handlers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/textx"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace/repotools"
)

// The execute_code tool: a Python script on the run's computer that calls the
// agent's tools as functions, so work over many items takes one step instead
// of one model turn per item. The script runs as a background process and
// talks to this call over its own output and input: a line starting with
// callMarker asks for a tool call, and the result goes back as one JSON line
// with the call's id. Threads of the script can each have a call open; what is
// open together goes to the run together. Every call it makes goes through the
// run like a call the model made.

const (
	callMarker         = "\x1eneoagent:"
	maxCodeBytes       = 64 << 10
	defaultCodeTimeout = 5 * time.Minute
	// maxCodeTimeout bounds a script with the tool calls it waits for.
	maxCodeTimeout = 20 * time.Minute
	codePollWait   = 15 * time.Second
	// maxCodeOutput bounds the printed output kept for the result.
	maxCodeOutput = 256 << 10
)

// codeBootstrap runs the agent's code with `tools` in scope. It is sent with
// the code, so nothing has to be installed on the computer. Of the threads that
// wait for a reply one reads, and hands the others theirs.
const codeBootstrap = `import base64, json, sys, threading
_out, _in, _turn, _replies, _seq, _reading = sys.__stdout__, sys.stdin, threading.Condition(), {}, 0, False
class ToolError(Exception):
    pass
def _read_reply():
    global _reading
    _reading = True
    _turn.release()
    try:
        line = _in.readline()
    finally:
        _turn.acquire()
        _reading = False
        _turn.notify_all()
    if not line:
        raise ToolError("the agent stopped answering tool calls")
    reply = json.loads(line)
    _replies[reply["id"]] = reply
def call_tool(tool, /, **args):
    global _seq
    with _turn:
        _seq += 1
        seq = _seq
        _out.write("\x1eneoagent:" + json.dumps({"id": seq, "tool": tool, "args": args}, default=str) + "\n")
        _out.flush()
        while seq not in _replies:
            if _reading:
                _turn.wait()
            else:
                _read_reply()
        reply = _replies.pop(seq)
    if "fault" in reply:
        raise ToolError(reply["fault"])
    return reply["result"]
class _Tools:
    def __getattr__(self, name):
        return lambda **args: call_tool(name, **args)
tools = _Tools()
_code = base64.b64decode(%q).decode()
exec(compile(_code, "<execute_code>", "exec"), {"__name__": "__main__", "tools": tools, "call_tool": call_tool, "ToolError": ToolError})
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
	return runCode(ctx, c, code, timeout, c.session.CallTools)
}

// callTools runs the tool calls a script has open, answering in their order.
type callTools func(context.Context, []ai.NestedCall) ([]ai.NestedResult, error)

// runCode runs a script for up to timeout of its own time, answering its tool
// calls with run.
func runCode(parent context.Context, c *call, code string, timeout time.Duration, run callTools) (any, error) {
	ctx, cancel := context.WithTimeout(parent, maxCodeTimeout)
	defer cancel()
	program := fmt.Sprintf(codeBootstrap, base64.StdEncoding.EncodeToString([]byte(code)))
	command := "python3 -u -c " + shellQuote(program)
	s := &codeSession{c: c, run: run, left: timeout, stop: cancel}
	s.resume()
	defer s.pause()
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
		if parent.Err() != nil {
			return nil, parent.Err()
		}
		limit := timeout
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			limit = maxCodeTimeout
		}
		reason := fmt.Sprintf("The script did not finish within %s and was stopped.", limit)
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
	c       *call
	run     callTools
	id      string
	partial string
	printed strings.Builder
	cut     bool
	calls   int
	// done are the calls that may have changed something, one line each.
	done []string
	// left is what remains of the script's own time. It stands still while the
	// agent answers: tools have their own limits, and an approval waits for a
	// person. stop ends the script when it is used up.
	left    time.Duration
	resumed time.Time
	timer   *time.Timer
	stop    context.CancelFunc
}

func (s *codeSession) resume() {
	s.resumed = time.Now()
	s.timer = time.AfterFunc(s.left, s.stop)
}

func (s *codeSession) pause() {
	s.timer.Stop()
	s.left -= time.Since(s.resumed)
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
		s.pause()
		replies, err := s.answer(ctx, requests)
		s.resume()
		if err != nil {
			return nil, err
		}
		req = map[string]any{"action": "input", "id": s.id, "input": replies}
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

// answer runs the tool calls the script asked for and returns the reply lines.
func (s *codeSession) answer(ctx context.Context, requests []string) (string, error) {
	ids, calls := make([]int, len(requests)), make([]ai.NestedCall, len(requests))
	for i, request := range requests {
		var req struct {
			ID   int     `json:"id"`
			Tool string  `json:"tool"`
			Args dyn.Map `json:"args"`
		}
		if err := json.Unmarshal([]byte(request), &req); err != nil {
			return "", errors.New("A tool call of the script arrived garbled, because a thread printed at the same moment. Print from one thread only.")
		}
		ids[i], calls[i] = req.ID, ai.NestedCall{Name: req.Tool, Args: req.Args}
	}
	s.calls += len(calls)
	results, runErr := s.run(ctx, calls)
	replies := make([]string, len(results))
	for i, r := range results {
		if r.Acted {
			s.note(calls[i], r.Failed)
		}
		reply := map[string]any{"id": ids[i], "result": r.Result}
		if r.Refused != "" {
			reply = map[string]any{"id": ids[i], "fault": r.Refused}
		}
		line, err := json.Marshal(reply)
		if err != nil {
			return "", err
		}
		replies[i] = string(line)
	}
	return strings.Join(replies, "\n"), runErr
}

func (s *codeSession) note(call ai.NestedCall, failed bool) {
	line := call.Name + " " + textx.Head(dyn.Stringify(call.Args), 160)
	if failed {
		line += " (failed)"
	}
	s.done = append(s.done, line)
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
	// Run again from the start, a script that broke off would repeat these.
	if (exitCode == nil || *exitCode != 0) && len(s.done) > 0 {
		out["alreadyDone"] = strings.Join(s.done, "\n")
	}
	if s.cut {
		out["note"] = fmt.Sprintf("The script printed more than %d KiB; the rest was dropped. Print less, such as a summary.", maxCodeOutput>>10)
	}
	return out
}

// shellQuote quotes text as one POSIX shell word.
func shellQuote(text string) string { return "'" + strings.ReplaceAll(text, "'", `'"'"'`) + "'" }
