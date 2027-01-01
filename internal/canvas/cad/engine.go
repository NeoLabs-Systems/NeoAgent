package cad

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

// mainFile is the one source of a 3D canvas.
const mainFile = "model.js"

//go:embed lib/*.js
var words embed.FS

//go:embed guide.md
var guide string

var language = script.Language{
	Main: mainFile, Guide: guide, Words: words,
	Order: []string{"lib/shapes.js", "lib/placing.js", "lib/solids.js", "lib/motion.js", "lib/printing.js", "lib/parts.js", "lib/draft.js", "lib/hardware.js", "lib/bought.js"},
	Slow:  "Look for an endless loop, very fine detail in field, bend or hollow, or thousands of cuts one by one: pass many tools to a single cut.",
}

// report is what finish answers.
type report struct {
	Controls []canvas.Control `json:"controls"`
	Parts    []part           `json:"parts"`
	Pairs    []pair           `json:"pairs"`
	Motion   *motion          `json:"motion"`
	Checks   []script.Check   `json:"checks"`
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
	Color string `json:"color"`
	// Material is one of render.Materials.
	Material string     `json:"material"`
	Line     int        `json:"line"`
	Print    [3]float64 `json:"print"`
	Origins  []origin   `json:"origins"`
	Pivot    render.Vec `json:"pivot,omitzero"`
	Poses    []pose     `json:"poses,omitempty"`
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
	Prop     bool       `json:"prop,omitempty"` // only shows the use, and is in no 3D file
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

type note struct {
	Kind, Text, Part string
	Line, Count      int
}

// run executes a model and reads its report.
func (m *Module) run(ctx context.Context, src canvas.Source) (*report, error) {
	if strings.TrimSpace(src.Files[mainFile]) == "" {
		return nil, &canvas.SourceError{Message: "a 3D canvas needs the file " + mainFile}
	}
	for name := range src.Files {
		if name != mainFile {
			return nil, &canvas.SourceError{Message: fmt.Sprintf("a 3D canvas has the one file %s, so %s does nothing: put its code in there", mainFile, name)}
		}
	}
	var r report
	meshes, err := m.script.Run(ctx, src, &r)
	if err != nil {
		return nil, err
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
