// Package design is the canvas for flat things: the agent writes artboards as
// HTML and CSS, and they come out as pictures, PDF pages or a page to click
// through.
package design

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

// Images are the pictures a design can show.
type Images interface {
	// Read returns a picture by the path a tool gave for it.
	Read(ctx context.Context, userID int64, path string) ([]byte, error)
	// Keep copies a picture that may change or go away, such as one in the
	// workspace, and returns the path of the copy.
	Keep(ctx context.Context, userID int64, path string) (string, error)
}

// Draw draws a page in a browser.
type Draw func(ctx context.Context, userID int64, req guestproto.RenderRequest) (*guestproto.Rendering, error)

// Module implements canvas.Module, canvas.HandEditor and canvas.Adopter.
type Module struct {
	images Images
	draw   Draw
}

// New creates the module.
func New(images Images, draw Draw) *Module { return &Module{images: images, draw: draw} }

//go:embed guide.md
var guide string

// Info describes the module.
func (m *Module) Info() canvas.Info {
	return canvas.Info{
		Kind: "design", Title: "Design", Main: mainFile, Guide: guide, IsPicture: true,
		Purpose: "anything flat, such as posters, cards, slides, social media posts, app screens, web pages and prototypes to click through",
		Exports: []canvas.Export{
			{Format: "png", Label: "PNG", ContentType: "image/png", ByPart: true},
			{Format: "pdf", Label: "PDF", ContentType: "application/pdf", ByPart: true},
			{Format: "html", Label: "HTML", ContentType: "text/html; charset=utf-8", ByPart: true},
		},
	}
}

// design is a built source.
type design struct {
	files    canvas.Files
	boards   []artboard
	controls []control
	pictures map[string]string // data addresses by the path in the source
}

// fact is what the agent learns about an artboard.
type fact struct {
	Name string `json:"name"`
	File string `json:"file"`
	Size string `json:"size"`
}

// sceneBoard is an artboard as the viewer gets it.
type sceneBoard struct {
	Name   string  `json:"name"`
	File   string  `json:"file"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	// Follows says that the height is only a start and follows the content.
	Follows bool   `json:"follows,omitempty"`
	Asset   string `json:"asset,omitempty"`
	// Look is the same as long as only control settings differ, which the
	// viewer passes on without loading the page again.
	Look string `json:"look,omitempty"`
}

func sceneOf(b artboard) sceneBoard {
	return sceneBoard{Name: b.name, File: b.file, Width: b.width, Height: b.stage(), Follows: b.height == 0}
}

// Build puts the artboards together.
func (m *Module) Build(ctx context.Context, src canvas.Source) (*canvas.Result, error) {
	controls, err := readControls(src.Files, src.Values)
	if err != nil {
		return nil, err
	}
	boards, err := readArtboards(src.Files)
	if err != nil {
		return nil, err
	}
	d := &design{files: src.Files, boards: boards, controls: controls}
	findings, err := m.collect(ctx, src.UserID, d)
	if err != nil {
		return nil, err
	}
	result := &canvas.Result{Findings: findings, Assets: map[string]canvas.Asset{}, Kept: d}
	facts, scene := make([]fact, len(boards)), make([]sceneBoard, len(boards))
	for i, b := range boards {
		page := d.compose(b, live)
		facts[i] = fact{Name: b.name, File: b.file, Size: b.size}
		scene[i] = sceneOf(b)
		scene[i].Asset, scene[i].Look = b.file, page.look
		result.Assets[b.file] = canvas.Asset{ContentType: "text/html; charset=utf-8", Content: []byte(page.html), Policy: "sandbox allow-scripts; " + pagePolicy}
	}
	for _, c := range controls {
		result.Controls = append(result.Controls, c.Control)
	}
	result.Facts = map[string]any{"artboards": facts}
	result.Scene = map[string]any{"parts": scene, "settings": settingsOf(controls)}
	return result, nil
}

// Picture draws the artboards and looks for mistakes that only show when drawn.
func (m *Module) Picture(ctx context.Context, src canvas.Source, built *canvas.Result, view json.RawMessage) (*canvas.Picture, error) {
	return m.picture(ctx, src.UserID, built.Kept.(*design), view)
}

// Export saves the artboards, or one of them.
func (m *Module) Export(ctx context.Context, src canvas.Source, built *canvas.Result, req canvas.ExportRequest) (*canvas.Output, error) {
	d := built.Kept.(*design)
	boards := d.boards
	if req.Part != "" {
		one, err := d.board(req.Part)
		if err != nil {
			return nil, err
		}
		boards = []artboard{one}
	}
	var content []byte
	var err error
	switch req.Format {
	case "png":
		content, err = m.png(ctx, src.UserID, d, boards)
	case "pdf":
		content, err = m.pdf(ctx, src.UserID, d, boards)
	case "html":
		content = d.export(boards)
	default:
		err = &canvas.SourceError{Message: "a design cannot be saved as " + req.Format}
	}
	if err != nil {
		return nil, err
	}
	return &canvas.Output{Content: content}, nil
}

//go:embed viewer
var viewerFiles embed.FS

func viewerFile(name string) string { return mustRead(viewerFiles, "viewer/"+name) }

// mustRead reads a file that is compiled in.
func mustRead(files embed.FS, name string) string {
	content, err := files.ReadFile(name)
	if err != nil {
		panic("design: " + err.Error())
	}
	return string(content)
}

// Viewer holds the design side of the canvas page.
func (m *Module) Viewer() fs.FS {
	sub, err := fs.Sub(viewerFiles, "viewer")
	if err != nil {
		panic("design: " + err.Error()) // the folder is compiled in
	}
	return sub
}
