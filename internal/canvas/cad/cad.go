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
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/photo"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

// Module implements canvas.Module.
type Module struct {
	script *script.Runner
	photos photo.Photographer
}

// New creates the module. files are what backgrounds of pictures can be.
func New(k *kernel.Kernel, files photo.Files) *Module {
	return &Module{script: script.New(k, language), photos: photo.Photographer{Files: files}}
}

// check is what an agent forgets most easily once a model builds: to look at it.
const check = "You have seen this version only in small pictures, and a build without mistakes does not show that it looks right. " +
	"Before you call it done, compare it: canvas_read with view, from the side you know the real thing from, and close to each part that matters. " +
	"Count what can be counted, name the biggest difference to the real thing or to what was asked, fix that, and look again."

// Info describes the module.
func (m *Module) Info() canvas.Info {
	return canvas.Info{
		Kind: "cad", Title: "3D part", Main: mainFile, Guide: guide + photo.Guide, Check: check,
		Purpose: "real objects with exact measurements, such as brackets, cases, adapters and other parts to print",
		Exports: append([]canvas.Export{
			{Format: "stl", Label: "STL", ContentType: "model/stl", ByPart: true},
			{Format: "3mf", Label: "3MF", ContentType: "model/3mf", ByPart: true},
			{Format: "glb", Label: "GLB", ContentType: "model/gltf-binary"},
			{Format: "csv", Label: "Parts list", ContentType: "text/csv"},
		}, photo.Exports...),
	}
}

// facts are what the agent learns about a built model. Of a large one it learns
// the groups first, and the parts of those it looks at.
type facts struct {
	Unit         string         `json:"unit"`
	Parts        []measures     `json:"parts,omitempty"`
	Groups       []group        `json:"groups,omitempty"`
	Pairs        []pair         `json:"pairs,omitempty"`
	Motion       *motion        `json:"motion,omitempty"`
	Expectations []script.Check `json:"expectations,omitempty"`
}

// group is some of the parts of a large model.
type group struct {
	Name  string     `json:"group"`
	Parts []string   `json:"parts"`
	Min   render.Vec `json:"min"`
	Max   render.Vec `json:"max"`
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
		Findings: m.findings(r),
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

func (m *Module) findings(r *report) []canvas.Finding {
	out := m.script.Broken(r.Checks)
	for _, n := range r.Notes {
		out = append(out, canvas.Finding{Kind: n.Kind, Text: n.Text, Where: m.script.Where(n.Line), Count: n.Count})
	}
	return out
}

// Picture draws the model.
func (m *Module) Picture(ctx context.Context, src canvas.Source, built *canvas.Result, view json.RawMessage) (*canvas.Picture, error) {
	whole := built.Kept.(model)
	req, err := asked(view)
	if err != nil {
		return nil, err
	}
	if req.Render != nil {
		png, err := m.photos.Draft(ctx, src.UserID, whole.thing(), req.Render)
		return &canvas.Picture{PNG: png}, err
	}
	return picture(whole, req)
}

// without leaves out some of the parts.
func without(parts []part, which func(part) bool) []part {
	return slices.DeleteFunc(slices.Clone(parts), which)
}

func isProp(p part) bool { return p.Prop }

func notPrinted(p part) bool { return p.Bought || p.Prop }

// Export writes the model as a file. For printers the parts lie on the bed and
// bought ones are left out, for everything else they stay together. Only pictures and
// films have the props.
func (m *Module) Export(ctx context.Context, src canvas.Source, built *canvas.Result, req canvas.ExportRequest) (*canvas.Output, error) {
	whole := built.Kept.(model)
	if photo.Takes(req.Format) {
		return m.photos.Export(ctx, src.UserID, whole.thing(), req)
	}
	content, err := whole.file(req)
	if err != nil {
		return nil, err
	}
	return &canvas.Output{Content: content}, nil
}

func (m model) file(req canvas.ExportRequest) ([]byte, error) {
	parts := without(m.parts, isProp)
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
			parts = without(parts, notPrinted)
		}
		if len(parts) == 0 {
			return nil, &canvas.SourceError{Message: "there is nothing to print: every part is a bought one"}
		}
		if req.Format == "stl" {
			return stl(plate(parts)), nil
		}
		return threeMF(plate(parts))
	case "glb":
		return glb(model{parts: parts, motion: m.motion})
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
