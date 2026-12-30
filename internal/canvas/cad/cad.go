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
		},
	}
}

// facts are what the agent learns about a built model.
type facts struct {
	Unit         string     `json:"unit"`
	Parts        []measures `json:"parts"`
	Pairs        []pair     `json:"pairs,omitempty"`
	Expectations []check    `json:"expectations,omitempty"`
}

// scenePart is a part as the viewer gets it.
type scenePart struct {
	part
	Asset string `json:"asset"`
}

// Build runs the model.
func (m *Module) Build(ctx context.Context, src canvas.Source) (*canvas.Result, error) {
	r, err := m.run(ctx, src)
	if err != nil {
		return nil, err
	}
	known := facts{Unit: "mm", Parts: make([]measures, len(r.Parts)), Pairs: r.Pairs, Expectations: r.Checks}
	scene, assets := make([]scenePart, len(r.Parts)), make(map[string]canvas.Asset, len(r.Parts))
	for i, p := range r.Parts {
		name := "part-" + strconv.Itoa(i) + ".mesh"
		known.Parts[i], scene[i] = p.measures, scenePart{part: p, Asset: name}
		assets[name] = canvas.Asset{ContentType: "application/octet-stream", Content: meshAsset(p.mesh)}
	}
	return &canvas.Result{
		Controls: r.Controls,
		Facts:    known,
		Findings: findings(r),
		Scene:    map[string]any{"parts": scene, "expectations": r.Checks},
		Assets:   assets,
		Kept:     r.Parts,
	}, nil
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
	img, err := picture(built.Kept.([]part), view)
	return &canvas.Picture{PNG: img}, err
}

// Export writes the model as a file. For printers the parts lie on the bed, for
// everything else they stay together.
func (m *Module) Export(_ context.Context, _ canvas.Source, built *canvas.Result, req canvas.ExportRequest) ([]byte, error) {
	parts := built.Kept.([]part)
	if req.Part != "" {
		at := slices.IndexFunc(parts, func(p part) bool { return p.Name == req.Part })
		if at < 0 {
			return nil, &canvas.SourceError{Message: fmt.Sprintf("there is no part %q. There are: %s", req.Part, partNames(parts))}
		}
		parts = parts[at : at+1]
	}
	switch req.Format {
	case "stl":
		return stl(plate(parts)), nil
	case "3mf":
		return threeMF(plate(parts))
	case "glb":
		return glb(assembled(parts))
	case "png":
		return encodePNG(portrait(parts))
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
