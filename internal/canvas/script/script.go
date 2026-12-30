// Package script runs the sources that agents write in JavaScript. A kind of
// canvas brings its words and its guide; the settings the user can change, what
// a script expects, and how a mistake is told are the same for all of them.
package script

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

//go:embed lib/*.js
var shared embed.FS

// Language is what a kind of canvas is written in.
type Language struct {
	// Main is the name of the author's file.
	Main string
	// Words is a folder with the files that define the words, Order the order they
	// load in; none is called like Main. The last one leaves internal.finish, which
	// answers with a report. If there is an internal.sketch, it runs before a script
	// that is still being written.
	Words fs.FS
	Order []string
	// Guide explains a word in a line that starts with "- `word(".
	Guide string
	// Slow says what to look for when a script takes too long.
	Slow string
}

// Runner runs scripts of one language.
type Runner struct {
	Language
	kernel  *kernel.Kernel
	sources []kernel.Source
	frame   *regexp.Regexp
}

// New prepares a language. Kinds of canvas share one kernel.
func New(k *kernel.Kernel, l Language) *Runner {
	r := &Runner{Language: l, kernel: k, frame: regexp.MustCompile(`\b` + regexp.QuoteMeta(l.Main) + `:(\d+)(?::(\d+))?`)}
	r.load(shared, "lib/start.js", "lib/controls.js")
	r.load(l.Words, l.Order...)
	return r
}

func (r *Runner) load(from fs.FS, names ...string) {
	for _, name := range names {
		code, err := fs.ReadFile(from, name)
		if err != nil {
			panic("script: " + err.Error()) // the files are compiled in
		}
		r.sources = append(r.sources, kernel.Source{Name: "lib/" + strings.TrimPrefix(name, "lib/"), Code: string(code)})
	}
}

// Run executes the author's file and reads its report into out. It returns the
// meshes the script made. A mistake of the author is a *canvas.SourceError.
func (r *Runner) Run(ctx context.Context, src canvas.Source, out any) ([]kernel.Mesh, error) {
	values, err := json.Marshal(src.Values)
	if err != nil {
		return nil, err
	}
	if src.Values == nil {
		values = []byte("{}")
	}
	code := src.Files[r.Main]
	author := []kernel.Source{{Name: r.Main, Code: code}}
	if src.Draft {
		author = []kernel.Source{{Name: "sketch", Code: "globalThis.internal.sketch?.()"}, {Name: "draft", Code: sketched(code)}}
	}
	sources := append(r.sources[:len(r.sources):len(r.sources)],
		kernel.Source{Name: "values", Code: fmt.Sprintf("Object.assign(globalThis.internal, { main: %q, values: %s })", r.Main, values)})
	sources = append(append(sources, author...),
		kernel.Source{Name: "finish", Code: "globalThis.internal.finish()"})
	answer, meshes, err := r.kernel.Run(ctx, sources...)
	if err != nil {
		return nil, r.explain(err, code)
	}
	if err := json.Unmarshal([]byte(answer), out); err != nil {
		return nil, fmt.Errorf("the report of %s is unreadable: %w", r.Main, err)
	}
	return meshes, nil
}

// Where is a line of the author's file as findings name it.
func (r *Runner) Where(line int) string {
	if line == 0 {
		return ""
	}
	return r.Main + ":" + strconv.Itoa(line)
}

var (
	wordFrame = regexp.MustCompile(`at (\w+) \(lib/`)
	guideWord = regexp.MustCompile("^- .*`\\.?(\\w+)\\(")
)

// explain turns an exception into a mistake its author can find: the line that
// was running, its text, and how the word it used is written.
func (r *Runner) explain(err error, code string) error {
	if errors.Is(err, kernel.ErrTimeout) || errors.Is(err, kernel.ErrCrashed) {
		return &canvas.SourceError{Message: r.Main + " was stopped: " + err.Error(), Hint: r.Slow}
	}
	var thrown *kernel.ScriptError
	if !errors.As(err, &thrown) {
		return err
	}
	out := &canvas.SourceError{Message: thrown.Message}
	for _, frame := range strings.Split(thrown.Stack, "\n") {
		if at := r.frame.FindStringSubmatch(frame); at != nil {
			out.Where = at[0]
			line, _ := strconv.Atoi(at[1])
			if lines := strings.Split(code, "\n"); line > 0 && line <= len(lines) {
				out.Line = strings.TrimSpace(lines[line-1])
			}
			break
		}
		if word := wordFrame.FindStringSubmatch(frame); word != nil {
			out.Hint = r.usage(word[1])
		}
	}
	return out
}

// usage is the line of the guide that explains a word.
func (r *Runner) usage(word string) string {
	for _, line := range strings.Split(r.Guide, "\n") {
		if m := guideWord.FindStringSubmatch(line); m != nil && m[1] == word {
			return strings.TrimPrefix(line, "- ")
		}
	}
	return ""
}

// Check is something a script expected of its result.
type Check struct {
	What   string `json:"what"`
	Actual any    `json:"actual"`
	Wanted any    `json:"wanted"`
	OK     bool   `json:"ok"`
	Line   int    `json:"line"`
}

// Broken are findings for the checks that do not hold.
func (r *Runner) Broken(checks []Check) []canvas.Finding {
	var out []canvas.Finding
	for _, c := range checks {
		if c.OK {
			continue
		}
		text := fmt.Sprintf("%s: is %v, wanted %v", c.What, c.Actual, c.Wanted)
		if c.Wanted == true {
			text = fmt.Sprintf("%s: does not hold, it is %v", c.What, c.Actual)
		}
		out = append(out, canvas.Finding{Kind: "expectation", Text: text, Where: r.Where(c.Line)})
	}
	return out
}
