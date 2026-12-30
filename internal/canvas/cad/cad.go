// Package cad is the canvas for 3D parts: the agent writes a script, the kernel
// makes closed solids from it, and what comes out is measured.
package cad

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strconv"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/cad/kernel"
)

// Module implements canvas.Module.
type Module struct {
	kernel  *kernel.Kernel
	library []kernel.Source
}

// New creates the module.
func New() *Module { return &Module{kernel: kernel.New(), library: loadLibrary()} }

// Info describes the module.
func (m *Module) Info() canvas.Info {
	return canvas.Info{
		Kind: "cad", Title: "3D part", Main: mainFile, Guide: guide,
		Purpose: "real objects with exact measurements, such as brackets, cases, adapters and other parts to print",
		Exports: []canvas.Export{
			{Format: "stl", Label: "STL", ContentType: "model/stl", ByPart: true},
			{Format: "3mf", Label: "3MF", ContentType: "model/3mf", ByPart: true},
			{Format: "glb", Label: "GLB", ContentType: "model/gltf-binary"},
			{Format: "png", Label: "PNG", ContentType: "image/png"},
			{Format: "csv", Label: "Parts list", ContentType: "text/csv"},
		},
	}
}

// facts are what the agent learns about a built model. Of a large one it learns
// the groups first, and the parts of those it looks at.
type facts struct {
	Unit         string     `json:"unit"`
	Parts        []measures `json:"parts,omitempty"`
	Groups       []group    `json:"groups,omitempty"`
	Pairs        []pair     `json:"pairs,omitempty"`
	Motion       *motion    `json:"motion,omitempty"`
	Expectations []check    `json:"expectations,omitempty"`
}

// group is some of the parts of a large model.
type group struct {
	Name  string   `json:"group"`
	Parts []string `json:"parts"`
	Min   vec      `json:"min"`
	Max   vec      `json:"max"`
}

// manyParts is from where on parts are told by group.
const manyParts = 16

// scenePart is a part as the viewer gets it.
type scenePart struct {
	part
	Asset string `json:"asset"`
	// Path holds the poses of a part that moves.
	Path string `json:"path,omitempty"`
}

// Build runs the model.
func (m *Module) Build(ctx context.Context, src canvas.Source) (*canvas.Result, error) {
	r, err := m.run(ctx, src)
	if err != nil {
		return nil, err
	}
	known := facts{Unit: "mm", Pairs: r.Pairs, Motion: r.Motion, Expectations: r.Checks}
	if len(r.Parts) > manyParts {
		known.Groups = groups(r.Parts)
	} else {
		known.Parts = measuresOf(r.Parts)
	}
	scene, assets := make([]scenePart, len(r.Parts)), make(map[string]canvas.Asset, len(r.Parts))
	keep := func(name string, content []byte) string {
		assets[name] = canvas.Asset{ContentType: "application/octet-stream", Content: content}
		return name
	}
	for i, p := range r.Parts {
		scene[i] = scenePart{part: p, Asset: keep("part-"+strconv.Itoa(i)+".mesh", meshAsset(p.mesh))}
		if p.Poses != nil {
			scene[i].Poses, scene[i].Path = nil, keep("part-"+strconv.Itoa(i)+".path", pathAsset(p.Poses))
		}
	}
	return &canvas.Result{
		Controls: r.Controls,
		Facts:    known,
		Findings: findings(r),
		Scene:    map[string]any{"parts": scene, "motion": r.Motion, "expectations": r.Checks},
		Assets:   assets,
		Kept:     model{parts: r.Parts, motion: r.Motion},
	}, nil
}

// model is what pictures and files are made from.
type model struct {
	parts  []part
	motion *motion
}

func measuresOf(parts []part) []measures {
	out := make([]measures, len(parts))
	for i, p := range parts {
		out[i] = p.measures
	}
	return out
}

func groups(parts []part) []group {
	var out []group
	for _, p := range parts {
		at := slices.IndexFunc(out, func(g group) bool { return g.Name == p.Group })
		if at < 0 {
			at = len(out)
			out = append(out, group{Name: p.Group, Min: p.Min, Max: p.Max})
		}
		g, name := &out[at], p.Name
		if p.Count > 1 {
			name += " x" + strconv.Itoa(p.Count)
		}
		g.Parts = append(g.Parts, name)
		for k := range 3 {
			g.Min[k], g.Max[k] = min(g.Min[k], p.Min[k]), max(g.Max[k], p.Max[k])
		}
	}
	return out
}

func findings(r *report) []canvas.Finding {
	var out []canvas.Finding
	for _, c := range r.Checks {
		if !c.OK {
			out = append(out, canvas.Finding{Kind: "expectation", Text: c.What + ": " + c.difference(), Where: where(c.Line)})
		}
	}
	for _, n := range r.Notes {
		out = append(out, canvas.Finding{Kind: n.Kind, Text: n.Text, Where: where(n.Line), Count: n.Count})
	}
	return out
}

// difference says what was wanted and what came out.
func (c check) difference() string {
	if c.Wanted == true {
		return fmt.Sprintf("does not hold, it is %v", c.Actual)
	}
	return fmt.Sprintf("is %v, wanted %v", c.Actual, c.Wanted)
}

func where(line int) string {
	if line == 0 {
		return ""
	}
	return mainFile + ":" + strconv.Itoa(line)
}

// Picture draws the model.
func (m *Module) Picture(_ context.Context, _ canvas.Source, built *canvas.Result, view json.RawMessage) (*canvas.Picture, error) {
	return picture(built.Kept.(model), view)
}

// Export writes the model as a file. For printers the parts lie on the bed and
// bought ones are left out, for everything else they stay together.
func (m *Module) Export(_ context.Context, _ canvas.Source, built *canvas.Result, req canvas.ExportRequest) ([]byte, error) {
	whole := built.Kept.(model)
	parts := whole.parts
	if req.Part != "" {
		at := slices.IndexFunc(parts, func(p part) bool { return p.Name == req.Part })
		if at < 0 {
			return nil, &canvas.SourceError{Message: fmt.Sprintf("there is no part %q. There are: %s", req.Part, partNames(parts))}
		}
		parts = parts[at : at+1]
	}
	switch req.Format {
	case "stl", "3mf":
		if req.Part == "" {
			parts = slices.DeleteFunc(slices.Clone(parts), func(p part) bool { return p.Bought })
		}
		if len(parts) == 0 {
			return nil, &canvas.SourceError{Message: "there is nothing to print: every part is a bought one"}
		}
		if req.Format == "stl" {
			return stl(plate(parts)), nil
		}
		return threeMF(plate(parts))
	case "glb":
		return glb(whole)
	case "png":
		return encodePNG(portrait(parts))
	case "csv":
		return partsList(parts)
	}
	return nil, &canvas.SourceError{Message: "a 3D part cannot be saved as " + req.Format}
}

//go:embed viewer
var viewerFiles embed.FS

// Viewer holds the 3D side of the canvas page.
func (m *Module) Viewer() fs.FS {
	sub, err := fs.Sub(viewerFiles, "viewer")
	if err != nil {
		panic("cad: " + err.Error()) // the folder is compiled in
	}
	return sub
}
