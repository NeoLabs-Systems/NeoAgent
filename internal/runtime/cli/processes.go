package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/proc"
)

// Processes are commands left running in the background (dev servers,
// watchers, long builds) that the agent checks on, feeds and stops later. The
// guest and the in-process host both answer the same requests through Handle,
// so every computer manages processes the same way.
type Processes struct {
	exec *Executor
	// StartWait is how long a start waits for early output or an early exit.
	StartWait time.Duration

	mu   sync.Mutex
	byID map[string]*background
	next int
	// starting counts the starts between the check against
	// maxRunningProcesses and their process joining byID.
	starting int
}

const (
	maxRunningProcesses = 8
	// maxKeptProcesses bounds the registry; the oldest finished ones go first.
	maxKeptProcesses = 24
	// processOutputKeep is how much of a process's latest output is kept.
	processOutputKeep = 256 << 10
	// processReadLimit is the most one read returns, unless the process was
	// started with fullReads.
	processReadLimit = 16 << 10
	defaultStartWait = 1500 * time.Millisecond
	// maxReadWait bounds how long a read waits for output.
	maxReadWait = 20 * time.Second
)

// NewProcesses is a registry whose commands run with e's shell and environment.
func NewProcesses(e *Executor) *Processes {
	return &Processes{exec: e, StartWait: defaultStartWait, byID: map[string]*background{}}
}

type background struct {
	id, command, cwd string
	started          time.Time
	p                *proc.Process
	// finished closes once the exit is recorded; wrote closes at the next
	// output and is then replaced.
	finished chan struct{}
	wrote    chan struct{}
	// stdin is the write end of an OS pipe the process reads; an OS pipe goes
	// to the process as is, so its exit is not held up by a copy.
	stdin *os.File
	// readLimit is the most one read returns.
	readLimit int64

	mu    sync.Mutex
	out   []byte // the latest output, at most processOutputKeep bytes
	total int64  // every byte ever written
	seen  int64  // up to where a read has returned output
	ended time.Time
	exit  *proc.Exit
}

func (b *background) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.out = append(b.out, p...)
	if over := len(b.out) - processOutputKeep; over > 0 {
		b.out = b.out[over:]
	}
	b.total += int64(len(p))
	close(b.wrote)
	b.wrote = make(chan struct{})
	return len(p), nil
}

// ErrUnknownProcess is a process id the registry does not know.
var ErrUnknownProcess = errors.New("No background process has that id. List the processes to see which are known.")

// Handle answers one request: {action: start|list|read|input|kill, ...}.
func (ps *Processes) Handle(ctx context.Context, req map[string]any) (map[string]any, error) {
	action, _ := req["action"].(string)
	id, _ := req["id"].(string)
	switch action {
	case "start":
		command, _ := req["command"].(string)
		cwd, _ := req["cwd"].(string)
		readLimit := int64(processReadLimit)
		// A program reading another's output line by line, such as
		// execute_code, needs every line whole.
		if full, _ := req["fullReads"].(bool); full {
			readLimit = processOutputKeep
		}
		return ps.start(ctx, strings.TrimSpace(command), cwd, CommandEnv(req["env"]), readLimit)
	case "list":
		return ps.list(), nil
	case "read":
		b, err := ps.get(id)
		if err != nil {
			return nil, err
		}
		if wait, ok := req["wait_ms"].(float64); ok && wait > 0 {
			b.awaitOutput(ctx, min(time.Duration(wait)*time.Millisecond, maxReadWait))
		}
		return b.read(), nil
	case "input":
		b, err := ps.get(id)
		if err != nil {
			return nil, err
		}
		text, _ := req["input"].(string)
		return b.input(ctx, text, ps.StartWait)
	case "kill":
		b, err := ps.get(id)
		if err != nil {
			return nil, err
		}
		b.p.Terminate("killed")
		select {
		case <-b.finished:
		case <-time.After(forceKillGrace + time.Second):
		}
		return b.read(), nil
	}
	return nil, fmt.Errorf("unknown process action %q", action)
}

func (ps *Processes) start(ctx context.Context, command, cwd string, env map[string]string, readLimit int64) (map[string]any, error) {
	if command == "" {
		return nil, errors.New("command is required")
	}
	ps.mu.Lock()
	// Processes still starting count too, so two starts at once cannot
	// both take the last place.
	running := ps.starting
	for _, b := range ps.byID {
		if b.running() {
			running++
		}
	}
	if running >= maxRunningProcesses {
		ps.mu.Unlock()
		return nil, fmt.Errorf("%d background processes are already running; stop one first", running)
	}
	ps.next++
	ps.starting++
	id := fmt.Sprintf("p%d", ps.next)
	ps.mu.Unlock()
	started := false
	defer func() {
		if !started {
			ps.mu.Lock()
			ps.starting--
			ps.mu.Unlock()
		}
	}()

	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	b := &background{id: id, command: command, cwd: resolveCwd(cwd), started: time.Now(), stdin: stdinW, readLimit: readLimit,
		finished: make(chan struct{}), wrote: make(chan struct{})}
	p, err := ps.exec.sup.Start(proc.Spec{
		Path: ps.exec.shell, Args: ShellArgs(ps.exec.shell, WrapForShell(command, ps.exec.shell)),
		Dir: b.cwd, Env: ps.exec.buildEnv(env), Stdin: stdinR, Stdout: b, Stderr: b,
	})
	stdinR.Close()
	if err != nil {
		stdinW.Close()
		return nil, err
	}
	b.p = p
	go func() {
		exit := p.Wait()
		stdinW.Close()
		b.mu.Lock()
		b.exit, b.ended = &exit, time.Now()
		b.mu.Unlock()
		close(b.finished)
	}()
	ps.mu.Lock()
	ps.byID[id] = b
	ps.starting--
	started = true
	ps.prune()
	ps.mu.Unlock()
	b.settle(ctx, ps.StartWait)
	return b.read(), nil
}

// settle waits a moment for a process to print something or end, so a start
// or an input answers with what happened right away.
func (b *background) settle(ctx context.Context, wait time.Duration) {
	select {
	case <-b.finished:
	case <-time.After(wait):
	case <-ctx.Done():
	}
}

// awaitOutput waits until the process prints something not yet read, ends,
// or the wait is over.
func (b *background) awaitOutput(ctx context.Context, wait time.Duration) {
	b.mu.Lock()
	unread, wrote := b.total > b.seen, b.wrote
	b.mu.Unlock()
	if unread {
		return
	}
	select {
	case <-wrote:
	case <-b.finished:
	case <-time.After(wait):
	case <-ctx.Done():
	}
}

// prune drops the oldest finished processes over the registry's bound.
func (ps *Processes) prune() {
	if len(ps.byID) <= maxKeptProcesses {
		return
	}
	var done []*background
	for _, b := range ps.byID {
		if !b.running() {
			done = append(done, b)
		}
	}
	sort.Slice(done, func(i, j int) bool { return done[i].started.Before(done[j].started) })
	for _, b := range done[:max(0, min(len(done), len(ps.byID)-maxKeptProcesses))] {
		delete(ps.byID, b.id)
	}
}

func (ps *Processes) get(id string) (*background, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	b := ps.byID[strings.TrimSpace(id)]
	if b == nil {
		return nil, ErrUnknownProcess
	}
	return b, nil
}

func (ps *Processes) list() map[string]any {
	ps.mu.Lock()
	all := make([]*background, 0, len(ps.byID))
	for _, b := range ps.byID {
		all = append(all, b)
	}
	ps.mu.Unlock()
	sort.Slice(all, func(i, j int) bool { return all[i].started.Before(all[j].started) })
	items := make([]any, len(all))
	for i, b := range all {
		b.mu.Lock()
		items[i] = b.summary()
		b.mu.Unlock()
	}
	return map[string]any{"processes": items}
}

func (b *background) running() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.exit == nil
}

// summary describes the process; b.mu is held.
func (b *background) summary() map[string]any {
	s := map[string]any{"id": b.id, "command": b.command, "cwd": b.cwd, "pid": b.p.PID(),
		"startedAt": b.started.UTC().Format(time.RFC3339), "status": "running"}
	end := time.Now()
	if b.exit != nil {
		end = b.ended
		s["endedAt"] = b.ended.UTC().Format(time.RFC3339)
		switch {
		case b.exit.Reason != "":
			s["status"] = "stopped"
		case b.exit.Code == 0:
			s["status"] = "exited"
		default:
			s["status"] = "failed"
		}
		if b.exit.Signal != "" {
			s["signal"] = b.exit.Signal
		} else {
			s["exitCode"] = b.exit.Code
		}
	}
	s["runningMs"] = end.Sub(b.started).Milliseconds()
	return s
}

// read is the process's summary with the output it printed since the last
// read, at most readLimit bytes of it, the newest kept.
func (b *background) read() map[string]any {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.summary()
	first := b.total - int64(len(b.out)) // offset of b.out[0]
	from := max(b.seen, first)
	skipped := from - b.seen
	if b.total-from > b.readLimit {
		skipped += b.total - from - b.readLimit
		from = b.total - b.readLimit
	}
	s["output"] = ansiEscape.ReplaceAllString(strings.ToValidUTF8(string(b.out[from-first:]), "�"), "")
	if skipped > 0 {
		s["skippedBytes"] = skipped
	}
	b.seen = b.total
	return s
}

// input writes a line to the process's stdin and answers as soon as it
// prints a reply, ends, or wait is over.
func (b *background) input(ctx context.Context, text string, wait time.Duration) (map[string]any, error) {
	if !b.running() {
		return nil, errors.New("the process has already ended")
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	// A process that never reads fills the pipe; the write then gives up.
	b.stdin.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(b.stdin, text); err != nil {
		return nil, fmt.Errorf("the process does not read input: %w", err)
	}
	b.awaitOutput(ctx, wait)
	return b.read(), nil
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// CommandEnv keeps only well-formed variable names with text values, as the
// host's per-command routing sends them.
func CommandEnv(v any) map[string]string {
	raw, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	env := map[string]string{}
	for key, value := range raw {
		if s, ok := value.(string); ok && envName.MatchString(key) {
			env[key] = s
		}
	}
	return env
}
