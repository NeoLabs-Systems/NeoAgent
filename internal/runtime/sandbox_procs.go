package runtime

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/cli"
	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
)

// Background processes of a sandbox are jobs (sandbox_jobs.go) with the same
// answers the guest's process manager gives: ids p1, p2..., output read in
// pieces, input typed into stdin. The backend keeps the list; processes
// outlive runs, not a restart of this server or their sandbox.

const (
	sandboxMaxProcesses = 8
	sandboxReadLimit    = 16 << 10
	sandboxSettle       = 1500 * time.Millisecond
	sandboxMaxReadWait  = 20 * time.Second
)

type sandboxProc struct {
	job            sandboxJob
	id             string
	command, cwd   string
	started, ended time.Time
	exit           *int
	// stopped was killed by request.
	stopped bool
	seen    int
}

type sandboxProcs struct {
	next     int
	starting int // reserved slots of processes being started
	byID     map[string]*sandboxProc
}

// Process implements computer.
func (b *SandboxBackend) Process(ctx context.Context, key string, req map[string]any) (*Object, error) {
	u := b.user(key)
	action, _ := req["action"].(string)
	switch action {
	case "start":
		return b.startProc(ctx, key, req)
	case "list":
		return b.listProcs(ctx, key)
	}
	id, _ := req["id"].(string)
	u.mu.Lock()
	p := u.procs.byID[strings.TrimSpace(id)]
	u.mu.Unlock()
	if p == nil {
		return refusal("no background process has that id; list them to find it"), nil
	}
	var out *Object
	var err error
	switch action {
	case "read":
		wait := time.Duration(0)
		if ms, ok := req["wait_ms"].(float64); ok && ms > 0 {
			wait = min(time.Duration(ms)*time.Millisecond, sandboxMaxReadWait)
		}
		out, err = u.readProc(ctx, p, "", wait)
	case "input":
		text, _ := req["input"].(string)
		out, err = u.inputProc(ctx, p, text)
	case "kill":
		out, err = u.killProc(ctx, p)
	default:
		return refusal(fmt.Sprintf("unknown process action %q", action)), nil
	}
	if errors.Is(err, neorouter.ErrSandboxGone) {
		b.discard(ctx, key, p.job.box)
		return refusal("the sandbox ended, and the process with it"), nil
	}
	return out, sandboxError(err)
}

// refusal is an answer the agent can act on, as the guest words it.
func refusal(message string) *Object { return obj("error", message) }

func (b *SandboxBackend) startProc(ctx context.Context, key string, req map[string]any) (*Object, error) {
	command, _ := req["command"].(string)
	if command = strings.TrimSpace(command); command == "" {
		return refusal("command is required"), nil
	}
	cwd, _ := req["cwd"].(string)
	var out *Object
	err := b.use(ctx, key, func(box sandboxBox) (err error) {
		out, err = b.user(key).startProc(ctx, box, command, box.abs(cwd), cli.CommandEnv(req["env"]))
		return err
	})
	if err != nil {
		return nil, err
	}
	return b.user(key).noted(out), nil
}

func (u *sandboxUser) startProc(ctx context.Context, box sandboxBox, command, cwd string, env map[string]string) (*Object, error) {
	u.mu.Lock()
	running := u.procs.starting
	for _, p := range u.procs.byID {
		if p.running() {
			running++
		}
	}
	if running >= sandboxMaxProcesses {
		u.mu.Unlock()
		return refusal(fmt.Sprintf("%d background processes are already running; stop one first", running)), nil
	}
	u.procs.next++
	u.procs.starting++
	p := &sandboxProc{job: box.newJob(), id: fmt.Sprintf("p%d", u.procs.next), command: command, cwd: cwd, started: time.Now()}
	u.mu.Unlock()

	out, err := u.readProc(ctx, p, p.job.launch(command, cwd, env, inputPipe, false), sandboxSettle)

	u.mu.Lock()
	u.procs.starting = max(0, u.procs.starting-1)
	if err == nil {
		if u.procs.byID == nil {
			u.procs.byID = map[string]*sandboxProc{}
		}
		u.procs.byID[p.id] = p
	}
	u.mu.Unlock()
	if err != nil && !errors.Is(err, neorouter.ErrSandboxGone) {
		go p.job.kill(ctx)
	}
	return out, err
}

// readProc runs first, waits up to wait for new output or the end, and answers
// with the summary and what the process printed since the last read.
func (u *sandboxUser) readProc(ctx context.Context, p *sandboxProc, first string, wait time.Duration) (*Object, error) {
	u.mu.Lock()
	seen := p.seen
	u.mu.Unlock()
	script := first
	if wait > 0 {
		script += fmt.Sprintf("await %d %d\n", seconds(wait), seen)
	}
	st, err := p.job.ask(ctx, script+fmt.Sprintf("state\nsince %d %d\n", seen, sandboxReadLimit), wait)
	if err != nil {
		return nil, err
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	p.learn(st)
	// Someone else may have read on meanwhile.
	p.seen = max(p.seen, st.outBytes)
	out := p.summary().Set("output", st.text(0))
	if skipped := st.outBytes - seen - sandboxReadLimit; skipped > 0 {
		out.Set("skippedBytes", skipped)
	}
	return out, nil
}

func (u *sandboxUser) inputProc(ctx context.Context, p *sandboxProc, text string) (*Object, error) {
	u.mu.Lock()
	running := p.running()
	u.mu.Unlock()
	if !running {
		return refusal("the process has already ended"), nil
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	// Opened for reading too, the pipe of a process that just ended does not
	// block.
	typed := "printf %s " + shellQuote(base64.StdEncoding.EncodeToString([]byte(text))) + ` | base64 -d 1<>"$d/in"` + "\n"
	return u.readProc(ctx, p, typed, sandboxSettle)
}

func (u *sandboxUser) killProc(ctx context.Context, p *sandboxProc) (*Object, error) {
	u.mu.Lock()
	running := p.running()
	u.mu.Unlock()
	first := ""
	if running {
		first = "ended || stop\n"
	}
	out, err := u.readProc(ctx, p, first, 0)
	if err != nil {
		return nil, err
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if running && p.exit == nil {
		p.stopped = true
		if p.running() {
			p.ended = time.Now()
		}
	}
	return out.Merge(p.summary()), nil
}

// listProcs reads in one request how the running processes are doing.
func (b *SandboxBackend) listProcs(ctx context.Context, key string) (*Object, error) {
	u := b.user(key)
	u.mu.Lock()
	var all, running []*sandboxProc
	for _, p := range u.procs.byID {
		all = append(all, p)
		if p.running() {
			running = append(running, p)
		}
	}
	u.mu.Unlock()
	if len(running) > 0 {
		script := jobShell
		for _, p := range running {
			script += "d=" + shellQuote(p.job.dir) + "\nstate\n"
		}
		box := running[0].job.box
		out, err := box.sh(ctx, script, jobMargin)
		if errors.Is(err, neorouter.ErrSandboxGone) {
			b.discard(ctx, key, box)
			return obj("processes", []any{}), nil
		}
		if err != nil {
			return nil, sandboxError(err)
		}
		states := readJobStates(out)
		u.mu.Lock()
		for i, st := range states[:min(len(states), len(running))] {
			running[i].learn(st)
		}
		u.mu.Unlock()
	}
	sort.Slice(all, func(i, j int) bool { return all[i].started.Before(all[j].started) })
	u.mu.Lock()
	defer u.mu.Unlock()
	items := make([]any, len(all))
	for i, p := range all {
		items[i] = p.summary()
	}
	return obj("processes", items), nil
}

// running, learn and summary need the user's lock.

func (p *sandboxProc) running() bool { return p.ended.IsZero() }

func (p *sandboxProc) learn(st jobState) {
	if st.ended && p.running() {
		p.exit, p.ended = st.exit, time.Now()
	}
}

func (p *sandboxProc) summary() *Object {
	s := obj("id", p.id, "command", p.command, "cwd", p.cwd, "startedAt", p.started.UTC().Format(time.RFC3339), "status", "running")
	if p.running() {
		return s.Set("runningMs", time.Since(p.started).Milliseconds())
	}
	status := "failed"
	switch {
	case p.stopped:
		status = "stopped"
	case p.exit != nil && *p.exit == 0:
		status = "exited"
	}
	s.Set("status", status).Set("endedAt", p.ended.UTC().Format(time.RFC3339))
	if p.exit != nil {
		s.Set("exitCode", *p.exit)
	}
	return s.Set("runningMs", p.ended.Sub(p.started).Milliseconds())
}
