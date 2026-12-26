package runtime

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/cli"
	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
)

// NeoRouter ends a request to a sandbox after two minutes, and a request that
// breaks off leaves nothing to ask about. So every command runs as a job: in a
// session of its own, with its output in files, asked about until it ends.

const (
	// sandboxJobsDir, below the home folder, has one folder per job:
	//
	//	pid   the job's process group
	//	out   what it printed; err its errors when they are kept apart
	//	in    its input, a file or a pipe
	//	exit  its exit code, once it ended by itself
	//
	// They go with the sandbox.
	sandboxJobsDir = ".neoagent"

	// jobMargin is what a request may take beyond that wait.
	jobMargin = 30 * time.Second
	// jobMisses is how many requests in a row may fail before a running
	// command is given up.
	jobMisses     = 3
	jobRetryDelay = 2 * time.Second

	jobStdoutPreview = 50_000
	jobStderrPreview = 10_000

	jobMarker = "neoagent-job"
)

// jobSlice is how long one request waits for a job; tests shorten it.
var jobSlice = 40 * time.Second

// jobShell are the shell functions the requests about a job use; $d is its
// folder. ended comes before reading output, which is then complete.
const jobShell = `
ended() { [ -e "$d/exit" ] && return 0; read -r p 2>/dev/null <"$d/pid" || return 0; ! kill -0 "$p" 2>/dev/null; }
size() { [ -e "$d/$1" ] && wc -c <"$d/$1" | tr -d ' ' || echo 0; }
state() {
  e=running
  if ended; then e=killed; [ -e "$d/exit" ] && read -r e <"$d/exit"; fi
  s=$(size out)
  printf '\n` + jobMarker + ` %s %s %s\n' "$e" "$s" "$(size err)"
}
await() {
  t=$(($(date +%s) + $1)); n=0
  until ended || [ "$(date +%s)" -ge "$t" ]; do
    [ -n "$2" ] && [ "$(size out)" -gt "$2" ] && return
    n=$((n + 1)); if [ "$n" -lt 20 ]; then sleep 0.1; else sleep 0.5; fi
  done
}
text() { base64 | tr -d '\n'; echo; }
preview() {
  b=$(size "$1")
  if [ "$b" -le "$2" ]; then cat "$d/$1"; else
    head -c "$(($2 / 5))" "$d/$1"; printf '\n...[truncated preview, %s bytes total]\n' "$b"; tail -c "$(($2 - $2 / 5))" "$d/$1"
  fi | text
}
since() {
  f=$1; [ "$((s - f))" -gt "$2" ] && f=$((s - $2))
  if [ "$s" -gt "$f" ]; then tail -c "+$((f + 1))" "$d/out" | head -c "$((s - f))"; fi | text
}
stop() {
  read -r p <"$d/pid" || return
  kill -TERM "-$p" 2>/dev/null; n=0
  while [ "$n" -lt 20 ] && kill -0 "-$p" 2>/dev/null; do sleep 0.1; n=$((n + 1)); done
  kill -KILL "-$p" 2>/dev/null
}
`

// sandboxJob is one command running, or having run, in a sandbox.
type sandboxJob struct {
	box sandboxBox
	dir string
}

// jobState is what a request learned about a job.
type jobState struct {
	ended bool
	// exit is nil while it runs, and when it was killed.
	exit               *int
	outBytes, errBytes int
	// texts are the outputs asked for.
	texts []string
}

func (s sandboxBox) newJob() sandboxJob {
	id := make([]byte, 6)
	_, _ = rand.Read(id)
	return sandboxJob{box: s, dir: path.Join(path.Dir(s.workspace), sandboxJobsDir, hex.EncodeToString(id))}
}

// jobInput is what a job reads.
type jobInput int

const (
	inputNone jobInput = iota
	// inputFile is a file put next to the job's folder before the start.
	inputFile
	// inputPipe stays open for text sent later.
	inputPipe
)

// launch is the script that starts the job. The environment is only in the
// request, never in a file. Without splitErrors errors join the output.
func (j sandboxJob) launch(command, cwd string, env map[string]string, in jobInput, splitErrors bool) string {
	var b strings.Builder
	b.WriteString("mkdir -p -m 700 \"$d\" || exit 1\n")
	from, errs := "</dev/null", "2>&1"
	switch in {
	case inputFile:
		b.WriteString("mv \"$d.in\" \"$d/in\"\n")
		from = `<"$d/in"`
	case inputPipe:
		b.WriteString("mkfifo \"$d/in\"\n")
		from = `<>"$d/in"`
	}
	if splitErrors {
		errs = `2>"$d/err"`
	}
	for _, name := range slices.Sorted(maps.Keys(env)) {
		b.WriteString("export " + name + "=" + shellQuote(env[name]) + "\n")
	}
	b.WriteString("shell=sh; command -v bash >/dev/null 2>&1 && shell=bash\n")
	b.WriteString(`setsid sh -c 'cd "$2" && "$3" -c "$4"; echo $? >"$1/code"; mv "$1/code" "$1/exit"' job "$d" ` +
		shellQuote(cwd) + ` "$shell" ` + shellQuote(command) + " " + from + ` >"$d/out" ` + errs + " &\n")
	b.WriteString("echo $! >\"$d/pid\"\n")
	return b.String()
}

// ask runs script about the job and reads the state it printed.
func (j sandboxJob) ask(ctx context.Context, script string, wait time.Duration) (jobState, error) {
	out, err := j.box.sh(ctx, "d="+shellQuote(j.dir)+jobShell+script, wait+jobMargin)
	if err != nil {
		return jobState{}, err
	}
	states := readJobStates(out)
	if len(states) != 1 {
		return jobState{}, errors.New("The sandbox did not say how the command is doing.")
	}
	return states[0], nil
}

// readJobStates reads what state and the output functions printed.
func readJobStates(out string) []jobState {
	var states []jobState
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 4 && fields[0] == jobMarker {
			st := jobState{ended: fields[1] != "running"}
			if code, err := strconv.Atoi(fields[1]); err == nil {
				st.exit = &code
			}
			st.outBytes, _ = strconv.Atoi(fields[2])
			st.errBytes, _ = strconv.Atoi(fields[3])
			states = append(states, st)
			continue
		}
		if len(states) == 0 {
			continue
		}
		if data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(line)); err == nil {
			last := &states[len(states)-1]
			last.texts = append(last.texts, cli.StripANSI(strings.ToValidUTF8(string(data), "\uFFFD")))
		}
	}
	return states
}

func (st jobState) text(i int) string {
	if i < len(st.texts) {
		return st.texts[i]
	}
	return ""
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func seconds(d time.Duration) int { return int((d + time.Second - 1) / time.Second) }

// kill ends a job nobody waits for any more.
func (j sandboxJob) kill(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), jobMargin)
	defer cancel()
	_, _ = j.ask(ctx, "stop\nstate\n", 0)
}

// run is a command in the foreground: it returns when the command ended, ran
// out of time or ctx is done, which both kill it.
func (s sandboxBox) run(ctx context.Context, command string, o ExecOptions) (*Object, error) {
	timeout := 10 * time.Minute
	if o.TimeoutMs > 0 {
		timeout = time.Duration(o.TimeoutMs) * time.Millisecond
	}
	job, cwd, in := s.newJob(), s.abs(o.Cwd), inputNone
	if o.StdinInput != nil {
		if err := s.client.WriteFile(ctx, s.id, job.dir+".in", []byte(*o.StdinInput)); err != nil {
			return nil, err
		}
		in = inputFile
	}
	output := fmt.Sprintf("state\npreview out %d\npreview err %d\n", jobStdoutPreview, jobStderrPreview)
	started := time.Now()
	wait := func() (string, time.Duration) {
		slice := min(jobSlice, timeout-time.Since(started))
		return fmt.Sprintf("await %d\n", max(1, seconds(slice))) + output, slice
	}
	script, slice := wait()
	st, err := job.ask(ctx, job.launch(command, cwd, o.Env, in, true)+script, slice)
	if errors.Is(err, neorouter.ErrSandboxGone) {
		return nil, err
	}
	for misses := 0; !st.ended && time.Since(started) < timeout; {
		if err != nil {
			// The command may run all the same: ask again before giving up.
			if misses++; ctx.Err() != nil || misses > jobMisses || !passing(err) {
				go job.kill(ctx)
				return nil, sandboxError(err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(jobRetryDelay):
			}
		} else {
			misses = 0
		}
		script, slice := wait()
		var next jobState
		if next, err = job.ask(ctx, script, slice); err == nil {
			st = next
		}
	}
	timedOut := !st.ended
	if timedOut {
		if st, err = job.ask(ctx, "stop\n"+output, 0); err != nil {
			return nil, sandboxError(err)
		}
	}
	truncated := st.outBytes > jobStdoutPreview || st.errBytes > jobStderrPreview
	var code any
	if st.exit != nil {
		code = *st.exit
	}
	out := obj("exitCode", code, "stdout", st.text(0), "stderr", st.text(1), "stdoutBytes", st.outBytes, "stderrBytes", st.errBytes, "truncated", truncated)
	if truncated {
		out.Set("outputFilePath", job.dir+"/out")
	}
	return out.Set("killed", st.exit == nil).Set("timedOut", timedOut).
		Set("durationMs", time.Since(started).Milliseconds()).Set("command", command).Set("cwd", cwd), nil
}

// passing reports an error that may be over at the next request.
func passing(err error) bool {
	var api *neorouter.APIError
	if errors.As(err, &api) {
		return api.Status == 429 || api.Status >= 500
	}
	return !errors.Is(err, neorouter.ErrSandboxGone)
}
