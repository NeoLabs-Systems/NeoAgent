package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// Session is one editor conversation: a working folder and its history.
type Session struct {
	ID  string
	Cwd string
}

// Agent runs prompt turns. Prompt returns when the turn ends; a cancelled
// ctx means the editor cancelled it, and the turn should stop.
type Agent interface {
	Prompt(ctx context.Context, s Session, text string, turn *Turn) (StopReason, error)
}

// Info names the agent to the editor.
type Info struct {
	Name, Title, Version string
}

// Turn is what a prompt turn tells the editor while it runs.
type Turn struct {
	conn    *conn
	session string
}

// Say streams part of a reply; chunks with one messageID form one message.
func (t *Turn) Say(messageID, text string) {
	if text == "" {
		return
	}
	t.update(map[string]any{"sessionUpdate": "agent_message_chunk", "messageId": messageID,
		"content": map[string]string{"type": "text", "text": text}})
}

// ToolStarted shows a tool call.
func (t *Turn) ToolStarted(call ToolCall) {
	if call.Status == "" {
		call.Status = ToolInProgress
	}
	t.update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": call.ID, "title": call.Title, "kind": call.Kind,
		"status": call.Status, "rawInput": call.RawInput})
}

// ToolFinished settles a tool call with its output.
func (t *Turn) ToolFinished(id string, status ToolStatus, output string) {
	update := map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": status}
	if output != "" {
		update["content"] = []any{map[string]any{"type": "content", "content": map[string]string{"type": "text", "text": output}}}
	}
	t.update(update)
}

// Ask asks the editor's user to allow a tool call; a cancelled turn or an
// answer it does not know counts as a rejection.
func (t *Turn) Ask(ctx context.Context, call ToolCall) Permission {
	result, err := t.conn.request(ctx, "session/request_permission", map[string]any{
		"sessionId": t.session, "toolCall": call, "options": permissionOptions})
	if err != nil {
		return Rejected
	}
	var answer struct {
		Outcome struct {
			Outcome  string `json:"outcome"`
			OptionID string `json:"optionId"`
		} `json:"outcome"`
	}
	if json.Unmarshal(result, &answer) != nil || answer.Outcome.Outcome != "selected" {
		return Rejected
	}
	return permissionFor(answer.Outcome.OptionID)
}

func (t *Turn) update(update map[string]any) {
	t.conn.notify("session/update", map[string]any{"sessionId": t.session, "update": update})
}

// Serve speaks ACP on in/out until in closes or ctx ends. Messages are
// newline-delimited JSON-RPC.
func Serve(ctx context.Context, in io.Reader, out io.Writer, agent Agent, info Info) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	c := &conn{out: bufio.NewWriter(out), waiting: map[string]chan message{}}
	s := &server{conn: c, agent: agent, info: info, sessions: map[string]*session{}}
	defer s.wait()
	scanner := bufio.NewScanner(in)
	// An embedded file can be large; the default 64 KiB line is not enough.
	scanner.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var msg message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			c.reply(nil, nil, errParse)
			continue
		}
		s.handle(ctx, msg)
	}
	return scanner.Err()
}

type session struct {
	Session
	cancel context.CancelFunc // set while a prompt runs
}

type server struct {
	conn        *conn
	agent       Agent
	info        Info
	initialized bool

	mu       sync.Mutex
	sessions map[string]*session
	turns    sync.WaitGroup
}

func (s *server) wait() {
	s.mu.Lock()
	for _, sess := range s.sessions {
		if sess.cancel != nil {
			sess.cancel()
		}
	}
	s.mu.Unlock()
	s.turns.Wait()
}

func (s *server) handle(ctx context.Context, msg message) {
	switch {
	case msg.Method == "":
		s.conn.resolve(msg)
		return
	case len(msg.ID) == 0:
		if msg.Method == "session/cancel" {
			var p struct {
				SessionID string `json:"sessionId"`
			}
			_ = json.Unmarshal(msg.Params, &p)
			s.cancelTurn(p.SessionID)
		}
		return
	case msg.Method != "initialize" && !s.initialized:
		s.conn.reply(msg.ID, nil, errNotInitialized)
		return
	}
	switch msg.Method {
	case "initialize":
		s.initialized = true
		s.conn.reply(msg.ID, map[string]any{
			"protocolVersion": ProtocolVersion,
			"agentCapabilities": map[string]any{
				"loadSession":        false,
				"promptCapabilities": map[string]bool{"image": false, "audio": false, "embeddedContext": true},
			},
			"agentInfo":   map[string]string{"name": s.info.Name, "title": s.info.Title, "version": s.info.Version},
			"authMethods": []any{},
		}, nil)
	case "session/new":
		var p struct {
			Cwd string `json:"cwd"`
		}
		if err := json.Unmarshal(msg.Params, &p); err != nil || !filepath.IsAbs(p.Cwd) {
			s.conn.reply(msg.ID, nil, invalidParams("cwd must be an absolute path."))
			return
		}
		id := uuid.NewString()
		s.mu.Lock()
		s.sessions[id] = &session{Session: Session{ID: id, Cwd: p.Cwd}}
		s.mu.Unlock()
		s.conn.reply(msg.ID, map[string]string{"sessionId": id}, nil)
	case "session/prompt":
		s.prompt(ctx, msg)
	default:
		s.conn.reply(msg.ID, nil, errNoMethod)
	}
}

// prompt runs a turn in the background, so cancel and permission answers
// keep flowing while it works.
func (s *server) prompt(ctx context.Context, msg message) {
	var p struct {
		SessionID string         `json:"sessionId"`
		Prompt    []contentBlock `json:"prompt"`
	}
	if err := json.Unmarshal(msg.Params, &p); err != nil {
		s.conn.reply(msg.ID, nil, invalidParams("The prompt could not be read."))
		return
	}
	text := promptText(p.Prompt)
	if text == "" {
		s.conn.reply(msg.ID, nil, invalidParams("The prompt is empty."))
		return
	}
	s.mu.Lock()
	sess := s.sessions[p.SessionID]
	if sess == nil {
		s.mu.Unlock()
		s.conn.reply(msg.ID, nil, sessionNotFound(p.SessionID))
		return
	}
	if sess.cancel != nil {
		s.mu.Unlock()
		s.conn.reply(msg.ID, nil, &rpcError{Code: -32600, Message: "A prompt is already running in this session."})
		return
	}
	turnCtx, cancel := context.WithCancel(ctx)
	sess.cancel = cancel
	s.mu.Unlock()
	s.turns.Add(1)
	go func() {
		defer s.turns.Done()
		stop, err := s.agent.Prompt(turnCtx, sess.Session, text, &Turn{conn: s.conn, session: sess.ID})
		cancelled := turnCtx.Err() != nil
		s.mu.Lock()
		sess.cancel = nil
		s.mu.Unlock()
		cancel()
		switch {
		case cancelled:
			s.conn.reply(msg.ID, map[string]StopReason{"stopReason": StopCancelled}, nil)
		case err != nil:
			s.conn.reply(msg.ID, nil, &rpcError{Code: -32603, Message: err.Error()})
		default:
			s.conn.reply(msg.ID, map[string]StopReason{"stopReason": stop}, nil)
		}
	}()
}

func (s *server) cancelTurn(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess := s.sessions[id]; sess != nil && sess.cancel != nil {
		sess.cancel()
	}
}

// promptText joins a prompt's blocks into the text the agent reads; files
// the editor attached come with their path.
func promptText(blocks []contentBlock) string {
	var parts []string
	for _, b := range blocks {
		switch b.Type {
		case "text":
			parts = append(parts, b.Text)
		case "resource_link":
			parts = append(parts, fmt.Sprintf("[%s](%s)", b.Name, b.URI))
		case "resource":
			if b.Resource.Text != "" {
				parts = append(parts, fmt.Sprintf("%s:\n```\n%s\n```", b.Resource.URI, b.Resource.Text))
			}
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

// conn writes messages one at a time and matches responses to the requests
// this side sent.
type conn struct {
	mu      sync.Mutex
	out     *bufio.Writer
	next    int
	waiting map[string]chan message
}

func (c *conn) write(msg any) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.out.Write(data)
	c.out.WriteByte('\n')
	c.out.Flush()
}

func (c *conn) reply(id json.RawMessage, result any, err *rpcError) {
	if id == nil {
		id = json.RawMessage("null")
	}
	msg := map[string]any{"jsonrpc": "2.0", "id": id}
	if err != nil {
		msg["error"] = err
	} else {
		msg["result"] = result
	}
	c.write(msg)
}

func (c *conn) notify(method string, params any) {
	c.write(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

func (c *conn) request(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	c.next++
	n := c.next
	id := strconv.Itoa(n)
	ch := make(chan message, 1)
	c.waiting[id] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()
	}()
	c.write(map[string]any{"jsonrpc": "2.0", "id": n, "method": method, "params": params})
	select {
	case msg := <-ch:
		if msg.Error != nil {
			return nil, msg.Error
		}
		return msg.Result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *conn) resolve(msg message) {
	key := strings.Trim(string(msg.ID), `"`)
	c.mu.Lock()
	ch := c.waiting[key]
	c.mu.Unlock()
	if ch != nil {
		ch <- msg
	}
}
