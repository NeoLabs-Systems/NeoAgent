package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/daytona"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/cli"
)

// Background processes on a Daytona sandbox run in toolbox sessions, one per
// process, with the same answers the guest's process manager gives: ids p1,
// p2..., output read in pieces, input typed into stdin, kill by ending the
// session. The backend keeps the list; processes outlive runs, not a
// restart of this server or of the sandbox.

const (
	daytonaMaxProcesses = 8
	daytonaReadLimit    = 16 << 10
	daytonaSettle       = 1500 * time.Millisecond
	daytonaMaxReadWait  = 20 * time.Second
)

type daytonaProc struct {
	id, session, cmd string
	command, cwd     string
	started, ended   time.Time
	exitCode         *int
	stopped          bool
	seen             int
}

type daytonaProcs struct {
	next     int
	starting int // reserved slots of processes being started
	byID     map[string]*daytonaProc
}

func (ps *daytonaProcs) clear() { ps.byID = nil }

// Process implements computer.
func (b *DaytonaBackend) Process(ctx context.Context, key string, req map[string]any) (*Object, error) {
	box, err := b.ready(ctx, key)
	if err != nil {
		return nil, err
	}
	u := b.user(key)
	action, _ := req["action"].(string)
	id, _ := req["id"].(string)
	if action == "start" {
		command, _ := req["command"].(string)
		cwd, _ := req["cwd"].(string)
		return u.startProc(ctx, box, strings.TrimSpace(command), box.cwd(cwd), cli.CommandEnv(req["env"]))
	}
	if action == "list" {
		return u.listProcs(ctx, box), nil
	}
	u.mu.Lock()
	p := u.procs.byID[strings.TrimSpace(id)]
	u.mu.Unlock()
	if p == nil {
		return refusal("no background process has that id; list them to find it"), nil
	}
	switch action {
	case "read":
		wait := time.Duration(0)
		if ms, ok := req["wait_ms"].(float64); ok && ms > 0 {
			wait = min(time.Duration(ms)*time.Millisecond, daytonaMaxReadWait)
		}
		return u.readProc(ctx, box, p, wait)
	case "input":
		text, _ := req["input"].(string)
		u.refresh(ctx, box, p)
		if p.exitCode != nil || p.stopped {
			return refusal("the process has already ended"), nil
		}
		if !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		if err := box.tb.Input(ctx, p.session, p.cmd, text); err != nil {
			return nil, err
		}
		return u.readProc(ctx, box, p, daytonaSettle)
	case "kill":
		out, err := u.readProc(ctx, box, p, 0)
		if err != nil {
			return nil, err
		}
		if p.exitCode == nil {
			if err := box.tb.EndSession(ctx, p.session); err != nil {
				return nil, err
			}
			u.mu.Lock()
			p.stopped, p.ended = true, time.Now()
			u.mu.Unlock()
		}
		return out.Merge(p.summary()), nil
	}
	return refusal(fmt.Sprintf("unknown process action %q", action)), nil
}

// refusal is an answer the agent can act on, as the guest words it.
func refusal(message string) *Object { return obj("error", message) }

func (u *daytonaUser) startProc(ctx context.Context, box sandboxBox, command, cwd string, env map[string]string) (*Object, error) {
	if command == "" {
		return refusal("command is required"), nil
	}
	u.mu.Lock()
	running := u.procs.starting
	for _, p := range u.procs.byID {
		if p.exitCode == nil && !p.stopped {
			running++
		}
	}
	if running >= daytonaMaxProcesses {
		u.mu.Unlock()
		return refusal(fmt.Sprintf("%d background processes are already running; stop one first", running)), nil
	}
	u.procs.next++
	u.procs.starting++
	id := fmt.Sprintf("p%d", u.procs.next)
	u.mu.Unlock()
	registered := false
	defer func() {
		if !registered {
			u.mu.Lock()
			u.procs.starting--
			u.mu.Unlock()
		}
	}()

	suffix := make([]byte, 4)
	_, _ = rand.Read(suffix)
	session := "neoagent-" + id + "-" + hex.EncodeToString(suffix)
	if err := box.tb.StartSession(ctx, session); err != nil {
		return nil, err
	}
	var line strings.Builder
	line.WriteString("cd " + daytona.Quote(cwd) + " && ")
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		line.WriteString(k + "=" + daytona.Quote(env[k]) + " ")
	}
	line.WriteString("sh -c " + daytona.Quote(command))
	cmd, err := box.tb.RunAsync(ctx, session, line.String())
	if err != nil {
		_ = box.tb.EndSession(context.WithoutCancel(ctx), session)
		return nil, err
	}
	if cmd == "" {
		_ = box.tb.EndSession(context.WithoutCancel(ctx), session)
		return nil, errors.New("Daytona did not return the started command's id.")
	}
	p := &daytonaProc{id: id, session: session, cmd: cmd, command: command, cwd: cwd, started: time.Now()}
	u.mu.Lock()
	if u.procs.byID == nil {
		u.procs.byID = map[string]*daytonaProc{}
	}
	u.procs.byID[id] = p
	u.procs.starting--
	registered = true
	u.mu.Unlock()
	return u.readProc(ctx, box, p, daytonaSettle)
}

// refresh reads whether the process has ended.
func (u *daytonaUser) refresh(ctx context.Context, box sandboxBox, p *daytonaProc) {
	u.mu.Lock()
	done := p.exitCode != nil || p.stopped
	u.mu.Unlock()
	if done {
		return
	}
	state, err := box.tb.Command(ctx, p.session, p.cmd)
	if err != nil || state.ExitCode == nil {
		return
	}
	u.mu.Lock()
	p.exitCode, p.ended = state.ExitCode, time.Now()
	u.mu.Unlock()
}

// readProc waits up to wait for new output or the end, then answers with the
// summary and what the process printed since the last read.
func (u *daytonaUser) readProc(ctx context.Context, box sandboxBox, p *daytonaProc, wait time.Duration) (*Object, error) {
	deadline := time.Now().Add(wait)
	for {
		logs, err := box.tb.Logs(ctx, p.session, p.cmd)
		if err != nil && !daytona.IsNotFound(err) {
			return nil, err
		}
		u.refresh(ctx, box, p)
		u.mu.Lock()
		fresh := len(logs) > p.seen
		ended := p.exitCode != nil || p.stopped
		u.mu.Unlock()
		if fresh || ended || time.Now().After(deadline) {
			return u.take(p, logs), nil
		}
		select {
		case <-ctx.Done():
			return u.take(p, logs), nil
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func (u *daytonaUser) take(p *daytonaProc, logs string) *Object {
	u.mu.Lock()
	defer u.mu.Unlock()
	from := min(p.seen, len(logs))
	skipped := 0
	if len(logs)-from > daytonaReadLimit {
		skipped = len(logs) - from - daytonaReadLimit
		from = len(logs) - daytonaReadLimit
	}
	p.seen = len(logs)
	out := p.summary().Set("output", cli.StripANSI(strings.ToValidUTF8(logs[from:], "�")))
	if skipped > 0 {
		out.Set("skippedBytes", skipped)
	}
	return out
}

func (u *daytonaUser) listProcs(ctx context.Context, box sandboxBox) *Object {
	u.mu.Lock()
	all := make([]*daytonaProc, 0, len(u.procs.byID))
	for _, p := range u.procs.byID {
		all = append(all, p)
	}
	u.mu.Unlock()
	sort.Slice(all, func(i, j int) bool { return all[i].started.Before(all[j].started) })
	items := make([]any, len(all))
	for i, p := range all {
		u.refresh(ctx, box, p)
		u.mu.Lock()
		items[i] = p.summary()
		u.mu.Unlock()
	}
	return obj("processes", items)
}

// summary describes the process; the user's lock is held.
func (p *daytonaProc) summary() *Object {
	s := obj("id", p.id, "command", p.command, "cwd", p.cwd, "startedAt", p.started.UTC().Format(time.RFC3339), "status", "running")
	end := time.Now()
	switch {
	case p.stopped:
		end = p.ended
		s.Set("status", "stopped").Set("endedAt", p.ended.UTC().Format(time.RFC3339))
	case p.exitCode != nil:
		end = p.ended
		status := "exited"
		if *p.exitCode != 0 {
			status = "failed"
		}
		s.Set("status", status).Set("endedAt", p.ended.UTC().Format(time.RFC3339)).Set("exitCode", *p.exitCode)
	}
	return s.Set("runningMs", end.Sub(p.started).Milliseconds())
}
