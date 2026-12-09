package wiring

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neoagent/internal/acp"
	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/runwatch"
	"github.com/NeoLabs-Systems/neoagent/internal/security"
)

// ServeACP lets an editor use an agent over the Agent Client Protocol on
// in/out: the install's only account, and the agent named by agentSlug or
// else its default one. Each editor session is a conversation of its own,
// working in the session's folder.
func (a *App) ServeACP(ctx context.Context, in io.Reader, out io.Writer, agentSlug string, info acp.Info) error {
	userID, agentID, err := a.headlessAgent(ctx, agentSlug)
	if err != nil {
		return err
	}
	return acp.Serve(ctx, in, out, &acpAgent{app: a, userID: userID, agentID: agentID}, info)
}

type acpAgent struct {
	app     *App
	userID  int64
	agentID string
	// turns runs one session's turn at a time: off the host, every turn
	// lends its folder to the same workspace on the user's computer.
	turns sync.Mutex
}

func (r *acpAgent) Prompt(ctx context.Context, s acp.Session, text string, turn *acp.Turn) (acp.StopReason, error) {
	engine := r.app.engine
	if engine == nil {
		return "", errEngineNotReady
	}
	conversation, err := r.app.memory.EnsureConversation(ctx, r.userID, memory.ConversationParams{
		Platform: "acp", PlatformChatID: s.ID, Title: filepath.Base(s.Cwd), AgentID: r.agentID,
	})
	if err != nil {
		return "", err
	}
	r.turns.Lock()
	defer r.turns.Unlock()
	restore, err := r.app.lendHeadlessWorkspace(ctx, r.userID, s.Cwd, func(line string) { fmt.Fprintln(os.Stderr, line) })
	if err != nil {
		return "", err
	}
	defer restore()
	// A cancel from the editor stops the run the way the app's Stop does, so
	// it ends as a stopped run rather than a broken one.
	runID := uuid.NewString()
	stopAbort := context.AfterFunc(ctx, func() { engine.Abort(runID, r.userID, "Cancelled in the editor.") })
	defer stopAbort()
	stream := acpStream{turn: turn, runID: runID, sent: map[int]string{}}
	// Approvals still open when the run ends are withdrawn with it.
	askCtx, endAsks := context.WithCancel(ctx)
	var asks sync.WaitGroup
	defer func() {
		endAsks()
		asks.Wait()
	}()
	res := runWatched(context.WithoutCancel(ctx), engine, r.app.runWatch, r.userID, text, agent.Options{
		RunID: runID, AgentID: r.agentID, ConversationID: conversation, DeviceTarget: "cloud", WorkspaceRoot: s.Cwd,
		TriggerType: "user", TriggerSource: "acp",
	}, func(ev runwatch.Event) {
		switch ev.Name {
		case "run:stream":
			stream.add(ev.Payload)
		case "run:tool_start":
			name, _ := ev.Payload["toolName"].(string)
			args, _ := ev.Payload["toolArgs"].(map[string]any)
			turn.ToolStarted(acp.ToolCall{ID: str(ev.Payload["stepId"]), Title: name, Kind: r.kind(name, args), RawInput: args})
		case "run:tool_end":
			status, output := acp.ToolCompleted, str(ev.Payload["result"])
			if ev.Payload["status"] == "failed" {
				status, output = acp.ToolFailed, str(ev.Payload["error"])
			}
			turn.ToolFinished(str(ev.Payload["stepId"]), status, output)
		case "tool:approval_required":
			// Asked off the event loop, so the stream keeps flowing.
			asks.Go(func() { r.ask(askCtx, turn, ev.Payload) })
		}
	})
	if ctx.Err() != nil || res.Status == "stopped" {
		return acp.StopCancelled, nil
	}
	if res.Status != "completed" {
		if res.Error != "" {
			return "", errors.New(res.Error)
		}
		return "", fmt.Errorf("Run %s", res.Status)
	}
	stream.finish(res.Content)
	return acp.StopEndTurn, nil
}

// ask puts an approval to the editor's user and settles it with their
// answer; "Always allow" saves the category's policy, as in the app.
func (r *acpAgent) ask(ctx context.Context, turn *acp.Turn, p map[string]any) {
	id := str(p["approvalId"])
	name, _ := p["toolName"].(string)
	args, _ := p["toolArgs"].(map[string]any)
	title := str(p["title"])
	if title == "" {
		title = name
	}
	decision, scope := "denied", "once"
	switch turn.Ask(ctx, acp.ToolCall{ID: id, Title: title, Kind: r.kind(name, args), Status: acp.ToolPending, RawInput: args}) {
	case acp.AllowedOnce:
		decision = "approved"
	case acp.AllowedAlways:
		decision, scope = "approved", "always"
	}
	if ctx.Err() != nil {
		return
	}
	r.app.approvals.Decide(context.WithoutCancel(ctx), security.Decision{ID: id, UserID: r.userID, Decision: decision, Scope: scope})
}

// kind is the editor's icon for a tool, from its security category.
func (r *acpAgent) kind(name string, args map[string]any) acp.ToolKind {
	switch r.app.policies.Catalog.CategoryFor(name, args) {
	case "shell":
		return acp.KindExecute
	case "file_write":
		return acp.KindEdit
	case "network_write":
		return acp.KindFetch
	}
	return acp.KindOther
}

// acpStream turns the run's cumulative per-iteration text into the chunks
// ACP wants; each iteration is a message of its own.
type acpStream struct {
	turn  *acp.Turn
	runID string
	sent  map[int]string
	last  int
}

func (s *acpStream) add(p map[string]any) {
	content := str(p["content"])
	iteration, _ := p["iteration"].(int)
	prev := s.sent[iteration]
	if len(content) <= len(prev) || !strings.HasPrefix(content, prev) {
		return
	}
	s.turn.Say(s.messageID(iteration), content[len(prev):])
	s.sent[iteration], s.last = content, iteration
}

// finish sends whatever of the final answer the stream did not carry.
func (s *acpStream) finish(answer string) {
	switch shown := s.sent[s.last]; {
	case answer == "" || answer == shown:
	case shown != "" && strings.HasPrefix(answer, shown):
		s.turn.Say(s.messageID(s.last), answer[len(shown):])
	default:
		s.turn.Say(s.runID+"-answer", answer)
	}
}

func (s *acpStream) messageID(iteration int) string { return fmt.Sprintf("%s-%d", s.runID, iteration) }

func str(v any) string {
	s, _ := v.(string)
	return s
}
