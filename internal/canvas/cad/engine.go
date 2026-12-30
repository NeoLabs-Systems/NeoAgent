package cad

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/cad/kernel"
)

// mainFile is the one source of a 3D canvas.
const mainFile = "model.js"

// The language of the scripts, in the order its files load.
var libraryFiles = []string{"start.js", "shapes.js", "placing.js", "solids.js", "motion.js", "printing.js", "parts.js", "hardware.js", "bought.js"}

//go:embed lib/*.js
var library embed.FS

//go:embed guide.md
var guide string

// report is what finish answers.
type report struct {
	Controls []canvas.Control `json:"controls"`
	Parts    []part           `json:"parts"`
	Pairs    []pair           `json:"pairs"`
	Motion   *motion          `json:"motion"`
	Checks   []check          `json:"checks"`
	Notes    []note           `json:"notes"`
}

// motion is how the moving parts are played: t runs from 0 to until in seconds,
// and every one of them has a pose for each frame and one for the end.
type motion struct {
	Until   float64 `json:"until"`
	Seconds float64 `json:"seconds"`
	Frames  int     `json:"frames"`
	Checked int     `json:"checked"` // moments looked at for clashes
}

type part struct {
	measures
	Color   string     `json:"color"`
	Line    int        `json:"line"`
	Print   [3]float64 `json:"print"`
	Origins []origin   `json:"origins"`
	Pivot   vec        `json:"pivot,omitzero"`
	Poses   []pose     `json:"poses,omitempty"`
	// Mesh and Single say which meshes are all pieces and one piece of it.
	Mesh   int `json:"mesh"`
	Single int `json:"single"`

	mesh, single kernel.Mesh
}

// measures are what is known about a part, in millimetres. Size, volume and
// area are those of one piece, min and max those of all.
type measures struct {
	Name     string     `json:"name"`
	Group    string     `json:"group,omitempty"`
	Count    int        `json:"count,omitempty"`
	Bought   bool       `json:"bought,omitempty"`
	Size     [3]float64 `json:"size"`
	Min      [3]float64 `json:"min"`
	Max      [3]float64 `json:"max"`
	Volume   float64    `json:"volume"`
	Area     float64    `json:"area"`
	Pieces   int        `json:"pieces,omitempty"`
	Contact  *float64   `json:"bedContact,omitempty"`
	Overhang *float64   `json:"overhangArea,omitempty"`
}

// origin says which line made the triangles from a number on.
type origin struct {
	From int    `json:"from"`
	What string `json:"what"`
	Line int    `json:"line"`
}

type pair struct {
	A       string   `json:"a"`
	B       string   `json:"b"`
	Overlap *float64 `json:"overlap,omitempty"`
	Gap     *float64 `json:"gap,omitempty"`
}

type check struct {
	What   string `json:"what"`
	Actual any    `json:"actual"`
	Wanted any    `json:"wanted"`
	OK     bool   `json:"ok"`
	Line   int    `json:"line"`
}

type note struct {
	Kind, Text, Part string
	Line, Count      int
}

// run executes a model and reads its report.
func (m *Module) run(ctx context.Context, src canvas.Source) (*report, error) {
	code, ok := src.Files[mainFile]
	if !ok || strings.TrimSpace(code) == "" {
		return nil, &canvas.SourceError{Message: "a 3D canvas needs the file " + mainFile}
	}
	for name := range src.Files {
		if name != mainFile {
			return nil, &canvas.SourceError{Message: fmt.Sprintf("a 3D canvas has the one file %s, so %s does nothing: put its code in there", mainFile, name)}
		}
	}
	values, err := json.Marshal(src.Values)
	if err != nil {
		return nil, err
	}
	if src.Values == nil {
		values = []byte("{}")
	}
	sources := append(m.library[:len(m.library):len(m.library)],
		kernel.Source{Name: "values", Code: "globalThis.internal.values = " + string(values)},
		kernel.Source{Name: mainFile, Code: code},
		kernel.Source{Name: "finish", Code: "globalThis.internal.finish()"})
	answer, meshes, err := m.kernel.Run(ctx, sources...)
	if err != nil {
		return nil, explain(err, code)
	}
	var r report
	if err := json.Unmarshal([]byte(answer), &r); err != nil {
		return nil, fmt.Errorf("the model's report is unreadable: %w", err)
	}
	for i := range r.Parts {
		p := &r.Parts[i]
		if p.Mesh < 0 || p.Single < p.Mesh || p.Single >= len(meshes) || (p.Poses != nil && (r.Motion == nil || len(p.Poses) != r.Motion.Frames+1)) {
			return nil, errors.New("the model's report does not match its meshes")
		}
		p.mesh, p.single = meshes[p.Mesh], meshes[p.Single]
	}
	return &r, nil
}

func loadLibrary() []kernel.Source {
	out := make([]kernel.Source, len(libraryFiles))
	for i, name := range libraryFiles {
		code, err := library.ReadFile("lib/" + name)
		if err != nil {
			panic("cad: " + err.Error())
		}
		out[i] = kernel.Source{Name: "lib/" + name, Code: string(code)}
	}
	return out
}

var (
	modelFrame   = regexp.MustCompile(`\b` + regexp.QuoteMeta(mainFile) + `:(\d+)(?::(\d+))?`)
	libraryFrame = regexp.MustCompile(`at (\w+) \(lib/`)
	guideWord    = regexp.MustCompile("^- .*`\\.?(\\w+)\\(")
)

// explain turns an exception into a mistake its author can find: the line that
// was running, its text, and how the word it used is written.
func explain(err error, code string) error {
	if errors.Is(err, kernel.ErrTimeout) || errors.Is(err, kernel.ErrCrashed) {
		return &canvas.SourceError{
			Message: "the model was stopped: " + err.Error(),
			Hint:    "Look for an endless loop, very fine detail in field, bend or hollow, or thousands of cuts one by one: pass many tools to a single cut.",
		}
	}
	var thrown *kernel.ScriptError
	if !errors.As(err, &thrown) {
		return err
	}
	out := &canvas.SourceError{Message: thrown.Message}
	for _, frame := range strings.Split(thrown.Stack, "\n") {
		if at := modelFrame.FindStringSubmatch(frame); at != nil {
			out.Where = at[0]
			line, _ := strconv.Atoi(at[1])
			if lines := strings.Split(code, "\n"); line > 0 && line <= len(lines) {
				out.Line = strings.TrimSpace(lines[line-1])
			}
			break
		}
		if word := libraryFrame.FindStringSubmatch(frame); word != nil {
			out.Hint = usage(word[1])
		}
	}
	return out
}

// usage is the line of the guide that explains a word.
func usage(word string) string {
	for _, line := range strings.Split(guide, "\n") {
		if m := guideWord.FindStringSubmatch(line); m != nil && m[1] == word {
			return strings.TrimPrefix(line, "- ")
		}
	}
	return ""
}
