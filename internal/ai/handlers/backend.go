package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
)

// call is one tool call on its way through the handlers.
type call struct {
	b *Backend
	// session is the model loop the call came from; nil for a call made
	// outside one (ExecuteFor).
	session *ai.Session
	run     *Run
	name    string
	args    dyn.Map
	stepID  string
}

type handler func(ctx context.Context, c *call) (any, error)

// Backend runs tool calls (ai.ToolBackend).
type Backend struct {
	d        Deps
	handlers map[string]handler

	mu     sync.Mutex
	diag   map[string]map[string]diagnosticState
	sticky map[string]string

	screens screens
}

var (
	_ ai.ToolBackend = (*Backend)(nil)
	_ ai.CallWatcher = (*Backend)(nil)
)

// New builds the backend.
func New(d Deps) *Backend {
	if d.Now == nil {
		d.Now = time.Now
	}
	b := &Backend{d: d, diag: map[string]map[string]diagnosticState{}, sticky: map[string]string{}}
	b.handlers = map[string]handler{}
	for _, group := range []map[string]handler{
		shellHandlers, browserHandlers, deviceHandlers(), webHandlers, sharingHandlers, canvasHandlers,
		memoryHandlers, messagingHandlers, fileHandlers, codingHandlers, skillHandlers,
		controlHandlers, agentHandlers, taskHandlers, mcpHandlers, mediaHandlers, dataHandlers, remoteAgentHandlers,
	} {
		for name, h := range group {
			b.handlers[name] = h
		}
	}
	return b
}

// Handles reports whether a built-in handler owns the tool.
func (b *Backend) Handles(name string) bool {
	_, ok := b.handlers[name]
	return ok
}

// ForgetRun drops what the backend kept for a finished run.
func (b *Backend) ForgetRun(runID string) {
	b.mu.Lock()
	delete(b.diag, runID)
	delete(b.sticky, runID)
	b.mu.Unlock()
	b.screens.release(runID)
	if b.d.Canvases != nil {
		b.d.Canvases.RunEnded(runID)
	}
}

// ResolveCallDevice returns the resolved device metadata ({id, label, provider})
// for a tool call so run:tool_start and run:tool_end can report which machine is used.
func (b *Backend) ResolveCallDevice(ctx context.Context, s *ai.Session, aiCall ai.Call) map[string]any {
	run := b.runFor(s)
	args := aiCall.Arguments
	if args == nil {
		args = dyn.Map{}
	}
	_, info, _, _, err := b.resolveTarget(ctx, run, aiCall.Name, args)
	if info != nil {
		return info.Map()
	}
	if err != nil {
		var detailed struct{ Details any }
		if raw, mErr := json.Marshal(err); mErr == nil && json.Unmarshal(raw, &detailed) == nil {
			if m, ok := detailed.Details.(map[string]any); ok {
				label, _ := m["label"].(string)
				id, _ := m["deviceId"].(string)
				if label != "" || id != "" {
					out := map[string]any{"label": label, "provider": "local"}
					if label == "" {
						out["label"] = id
					}
					if id != "" {
						out["id"] = id
					}
					return out
				}
			}
		}
	}
	return nil
}

// Execute runs one call (executeTool of tools/index.js). Run limits were
// already checked by the loop. The result is a JSON document; an error is a
// failure the tool did not report in its result, or the run's cancellation.
func (b *Backend) Execute(ctx context.Context, s *ai.Session, aiCall ai.Call, stepID string) (any, error) {
	run := b.runFor(s)
	args := aiCall.Arguments
	if args == nil {
		args = dyn.Map{}
	}
	result, err := b.execute(ctx, s, run, aiCall.Name, args, stepID, b.fileArgs(s, aiCall.Name))
	return b.redacted(run, result, err)
}

// redacted normalizes a result and scrubs it, and an error, of the secrets
// the run handed to a computer, so a command's output or a UI dump never
// shows the model a credential it was not meant to see.
func (b *Backend) redacted(run *Run, result any, err error) (any, error) {
	creds := b.d.Credentials
	if err != nil {
		if creds != nil {
			if text := creds.RedactText(run.RunID, err.Error()); text != err.Error() {
				return nil, errors.New(text)
			}
		}
		return nil, err
	}
	out, err := normalize(result)
	if err != nil || creds == nil {
		return out, err
	}
	return creds.Redact(run.RunID, out), nil
}

// fileArgs are the arguments of a tool that name a file in the agent's
// workspace (metadata fileArgs).
func (b *Backend) fileArgs(s *ai.Session, name string) []string {
	if b.d.Tools == nil {
		return nil
	}
	var def *tools.Definition
	if s != nil {
		for _, list := range [][]tools.Definition{s.Catalog, s.Tools} {
			for i := range list {
				if list[i].Name == name {
					def = &list[i]
					break
				}
			}
			if def != nil {
				break
			}
		}
	}
	return b.d.Tools.Meta(name, def).FileArgs
}

// ExecuteFor runs a call outside the loop (sub-agent setup, tests).
func (b *Backend) ExecuteFor(ctx context.Context, run *Run, name string, args dyn.Map, stepID string) (any, error) {
	if args == nil {
		args = dyn.Map{}
	}
	result, err := b.execute(ctx, nil, run, name, args, stepID, b.fileArgs(nil, name))
	return b.redacted(run, result, err)
}

func (b *Backend) runFor(s *ai.Session) *Run {
	if b.d.Engine != nil {
		if run := b.d.Engine.Run(s.RunID); run != nil {
			return run
		}
	}
	return &Run{UserID: s.UserID, AgentID: s.AgentID, RunID: s.RunID, TriggerType: s.TriggerType, TriggerSource: s.TriggerSource}
}

func (b *Backend) isComputerTool(name string) bool {
	if b.d.Tools == nil {
		return false
	}
	prereq := b.d.Tools.Meta(name, nil).Prerequisites
	return slices.Contains(prereq, "computer") || slices.Contains(prereq, "desktop")
}

func (b *Backend) stickyTarget(run *Run) string {
	if run == nil {
		return ""
	}
	if run.RunID != "" {
		b.mu.Lock()
		s := b.sticky[run.RunID]
		b.mu.Unlock()
		if s != "" {
			return s
		}
	}
	return run.DeviceTarget
}

func (b *Backend) resolveTarget(ctx context.Context, run *Run, name string, args dyn.Map) (string, *DeviceInfo, bool, dyn.Map, error) {
	rawVal, hasDevice := args["device"]
	rawDevice := ""
	if hasDevice && rawVal != nil {
		rawDevice = strings.TrimSpace(fmt.Sprint(rawVal))
	}
	cleanArgs := args
	if hasDevice {
		cleanArgs = make(dyn.Map, len(args))
		for k, v := range args {
			if k != "device" {
				cleanArgs[k] = v
			}
		}
	}
	current := b.stickyTarget(run)
	if !b.isComputerTool(name) && rawDevice == "" {
		return current, nil, false, cleanArgs, nil
	}
	if b.d.Devices == nil {
		if rawDevice != "" {
			return rawDevice, nil, true, cleanArgs, nil
		}
		return current, nil, false, cleanArgs, nil
	}
	target, info, err := b.d.Devices.ResolveDeviceArg(ctx, run.UserID, rawDevice, current, run.OriginDeviceID)
	if err != nil {
		return "", nil, rawDevice != "", cleanArgs, err
	}
	return target, info, rawDevice != "", cleanArgs, nil
}

func attachDeviceInfo(result any, info *DeviceInfo) any {
	if info == nil || result == nil {
		return result
	}
	dev := info.Map()
	switch r := result.(type) {
	case dyn.Map:
		out := make(dyn.Map, len(r)+1)
		for k, v := range r {
			out[k] = v
		}
		out["device"] = dev
		return out
	case dyn.Ordered:
		out := make(dyn.Ordered, 0, len(r)+1)
		replaced := false
		for _, kv := range r {
			if kv.Key == "device" {
				out = append(out, dyn.KV{Key: "device", Value: dev})
				replaced = true
			} else {
				out = append(out, kv)
			}
		}
		if !replaced {
			out = append(out, dyn.KV{Key: "device", Value: dev})
		}
		return out
	default:
		return result
	}
}

func (b *Backend) execute(ctx context.Context, s *ai.Session, run *Run, name string, args dyn.Map, stepID string, fileArgs []string) (any, error) {
	if run.Public != nil {
		if refusal := publicRefusal(run.Public, name, args); refusal != "" {
			return dyn.Map{"error": refusal}, nil
		}
	}
	target, deviceInfo, explicit, cleanArgs, err := b.resolveTarget(ctx, run, name, args)
	if err != nil {
		if fallback, ok := tryServerReadFallback(ctx, b, run.UserID, name, cleanArgs); ok {
			return fallback, nil
		}
		return nil, err
	}
	args = cleanArgs
	runCopy := *run
	runCopy.DeviceTarget = target
	if explicit && target != "" {
		if run.RunID != "" {
			b.mu.Lock()
			b.sticky[run.RunID] = target
			b.mu.Unlock()
			if b.d.SetRunDeviceTarget != nil {
				b.d.SetRunDeviceTarget(run.RunID, target)
			}
		}
	}

	if b.d.Trace != nil {
		device := ""
		if b.isComputerTool(name) || len(fileArgs) > 0 {
			device = target
		}
		ctx = b.d.Trace(ctx, &runCopy, device)
	}

	// Files the agent made are fetched from its computer into owned artifacts
	// before the tool reads them.
	if len(fileArgs) > 0 && b.d.StageFiles != nil {
		staged, err := b.d.StageFiles(ctx, &runCopy, args, fileArgs)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return dyn.Map{"error": err.Error()}, nil
		}
		args = staged
	}
	if refusal := b.screens.take(&runCopy, name, b.d.Now()); refusal != "" {
		return attachDeviceInfo(dyn.Map{"error": refusal}, deviceInfo), nil
	}
	c := &call{b: b, session: s, run: &runCopy, name: name, args: args, stepID: stepID}
	if err := b.acquireComputerControl(c); err != nil {
		if fallback, ok := tryServerReadFallback(ctx, b, run.UserID, name, args); ok {
			return fallback, nil
		}
		return nil, err
	}

	var result any
	if b.d.Integrations != nil {
		res, owned, err := b.d.Integrations.Execute(ctx, &runCopy, name, args)
		if err != nil {
			return nil, err
		}
		if owned {
			return attachDeviceInfo(res, deviceInfo), nil
		}
	}
	if res, ok, err := b.integrated(ctx, c); ok || err != nil {
		if err != nil {
			return nil, err
		}
		return attachDeviceInfo(res, deviceInfo), nil
	}
	if h, ok := b.handlers[name]; ok {
		result, err = h(ctx, c)
	} else {
		result, err = b.external(ctx, c)
	}
	if err != nil {
		return nil, err
	}
	return attachDeviceInfo(result, deviceInfo), nil
}

func publicRefusal(scope *PublicScope, name string, args dyn.Map) string {
	if !scope.ToolNames[name] {
		return fmt.Sprintf("%s is not available when answering a public %s thread.", name, scope.Platform)
	}
	if name == "send_message" {
		if dyn.Truthy(args["media_path"]) {
			return "Attachments cannot be sent into a public thread."
		}
		platform := strings.TrimSpace(orString(args["platform"], scope.Platform))
		to := strings.TrimSpace(orString(args["to"], scope.ChatID))
		if platform != scope.Platform || to != scope.ChatID {
			return fmt.Sprintf("Replies from this run can only go to %s %s.", scope.Platform, scope.ChatID)
		}
	}
	return ""
}

func (b *Backend) usesLocalWorkspace(run *Run) bool {
	if b == nil || b.d.Workspace == nil || run == nil {
		return false
	}
	u, ok := b.d.Workspace.(interface{ UsesLocal(int64, string) bool })
	return ok && u.UsesLocal(run.UserID, run.DeviceTarget)
}

// IsWorkspaceFileTool names the computer tools that also work on the server's
// copy of the workspace, without a computer.
func IsWorkspaceFileTool(name string) bool {
	switch name {
	case "read_file", "read_files", "write_file", "edit_file", "replace_file_range", "list_directory", "search_files":
		return true
	}
	return false
}

func (b *Backend) acquireComputerControl(c *call) error {
	if b.d.Runtime == nil || b.d.Tools == nil {
		return nil
	}
	if IsWorkspaceFileTool(c.name) && b.usesLocalWorkspace(c.run) {
		return nil
	}
	prereq := b.d.Tools.Meta(c.name, nil).Prerequisites
	if !slices.Contains(prereq, "computer") && !slices.Contains(prereq, "desktop") {
		return nil
	}
	id := c.run.RunID
	if id == "" {
		id = c.stepID
	}
	if id == "" {
		id = c.run.AgentID
	}
	return b.d.Runtime.AcquireControl(c.run.UserID, "agent", id, c.run.DeviceTarget)
}

// external runs a name the built-in registry does not own: MCP servers first,
// then skills, then a recoverable unknown-tool answer.
func (b *Backend) external(ctx context.Context, c *call) (any, error) {
	if b.d.MCP != nil {
		result, found, err := b.d.MCP.CallByName(ctx, c.run.UserID, c.run.AgentID, c.name, c.args)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return dyn.Ordered{{Key: "error", Value: err.Error()}, {Key: "tool", Value: c.name}, {Key: "source", Value: "mcp"}}, nil
		}
		if found {
			return result, nil
		}
	}
	if b.d.Skills != nil {
		result, found, err := b.d.Skills.Execute(ctx, c.run, c.name, c.args)
		if err != nil {
			return nil, err
		}
		if found {
			return result, nil
		}
	}
	var suggestions []string
	if b.d.Engine != nil && c.run.RunID != "" {
		if found, err := b.d.Engine.SearchTools(ctx, c.run.RunID, c.name, nil); err == nil {
			for _, item := range dyn.List(dyn.Get(asMap(found), "results")) {
				if name := dyn.Str(dyn.Get(item, "name")); name != "" {
					suggestions = append(suggestions, name)
				}
			}
		}
	}
	recovery := "Use search_tools with a capability description, activate the result with activate_tools, then retry with the exact name."
	if len(suggestions) > 0 {
		recovery = "Closest available tools: " + strings.Join(suggestions, ", ") + ". Activate what you need with activate_tools, then retry with the exact name."
	}
	return dyn.Ordered{
		{Key: "error", Value: "Unknown tool: " + c.name + ". It is not part of this run's toolset."},
		{Key: "recovery", Value: recovery},
	}, nil
}

// normalize turns a result into plain JSON values (dyn.Map, []any, float64,
// string, bool, nil), the shape the loop's result shaping reads.
func normalize(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// asMap reads a result of any Go shape as a JSON object.
func asMap(v any) dyn.Map {
	if m, ok := v.(dyn.Map); ok {
		return m
	}
	out, err := normalize(v)
	if err != nil {
		return nil
	}
	m, _ := out.(dyn.Map)
	return m
}

func errResult(msg string) dyn.Map { return dyn.Map{"error": msg} }

// failure is a caught exception: {error: message}, unless the run was
// cancelled.
func failure(ctx context.Context, err error) (any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return errResult(err.Error()), nil
}

// orString is `value || fallback` read as a string.
func orString(v any, fallback string) string {
	if dyn.Truthy(v) {
		return dyn.String(v)
	}
	return fallback
}

// str is String(v ?? ”).
func str(v any) string {
	if v == nil {
		return ""
	}
	return dyn.String(v)
}

// spread is {...base, ...extra} with base's keys first.
func spread(base any, extra dyn.Ordered) dyn.Ordered {
	out := dyn.Ordered{}
	m := asMap(base)
	for _, k := range dyn.SortedKeys(m) {
		out = append(out, dyn.KV{Key: k, Value: m[k]})
	}
	for _, kv := range extra {
		out = out.Set(kv.Key, kv.Value)
	}
	return out
}
