// Package pcb is the canvas for circuit boards: the agent describes parts and
// connections, and the module proves the parts with their datasheets, checks the
// circuit, tries it out, lays the board out, and checks what it would send to a
// manufacturer. Each step has a package of its own; the checks know nothing about how
// the layout and the files were made.
package pcb

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/datasheet"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/fab"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/look"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/source"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/photo"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

// Files gives access to files of a user. Keep copies one that may change, and returns
// the name of the copy.
type Files interface {
	Read(ctx context.Context, userID int64, reference string) ([]byte, error)
	Keep(ctx context.Context, userID int64, reference string) (string, error)
}

// Module implements canvas.Module.
type Module struct {
	files      Files
	source     *source.Reader
	datasheets *datasheet.Reader
	layouts    layouts
	photos     photo.Photographer
}

// New creates the module.
func New(k *kernel.Kernel, files Files) *Module {
	return &Module{files: files, source: source.New(k, guide), datasheets: datasheet.New(), photos: photo.Photographer{Files: files}}
}

// Info describes the module.
func (m *Module) Info() canvas.Info {
	return canvas.Info{
		Kind: "pcb", Title: "Circuit board", Main: source.Main, Guide: guide + photo.Guide,
		Purpose: "circuit boards, from the idea to checked files for a manufacturer: parts proven with their datasheets, circuit, layout and tests",
		Exports: append([]canvas.Export{
			{Format: "gerber.zip", Label: "Manufacturing files", ContentType: "application/zip"},
			{Format: "bom.csv", Label: "Parts list", ContentType: "text/csv"},
			{Format: "placement.csv", Label: "Placement", ContentType: "text/csv"},
			{Format: "glb", Label: "GLB", ContentType: "model/gltf-binary"},
		}, photo.Exports...),
	}
}

// Build checks the records and, once there is one, makes and checks the board.
func (m *Module) Build(ctx context.Context, src canvas.Source) (*canvas.Result, error) {
	if src.Draft {
		return m.sketch(ctx, src)
	}
	made := &work{}
	mistake := error(&canvas.SourceError{Message: "there is no " + source.Main, Hint: "Start it with board(\"name\"). Records of parts alone can be proven before."})
	if _, ok := src.Files[source.Main]; ok {
		made.board, mistake = m.source.Read(ctx, src)
	}
	var wrong *canvas.SourceError
	if mistake != nil && !errors.As(mistake, &wrong) {
		return nil, mistake
	}
	var used []string
	if made.board != nil {
		for _, c := range made.board.Comps {
			if c.Record != nil {
				used = append(used, c.ID)
			}
		}
	}
	proof, records, err := m.evidence(ctx, src, used)
	if err != nil {
		return nil, err
	}
	made.records = records
	if made.board == nil {
		// While a record is unfinished the board cannot stand, but its author has to
		// see the datasheet.
		if len(records) == 0 || proof.Open() == 0 && src.Files[source.Main] != "" {
			return nil, mistake
		}
		made.waits = wrong
		made.add(proof)
		return made.result()
	}
	made.add(proof)
	if err := m.make(ctx, made); err != nil {
		return nil, err
	}
	return made.result()
}

// Picture draws the board, or a page of a datasheet.
func (m *Module) Picture(ctx context.Context, src canvas.Source, built *canvas.Result, view json.RawMessage) (*canvas.Picture, error) {
	picture, err := m.picture(ctx, src, built.Kept.(*work), view)
	if err != nil && ctx.Err() == nil {
		return nil, &canvas.SourceError{Message: err.Error()}
	}
	return picture, err
}

func (m *Module) picture(ctx context.Context, src canvas.Source, made *work, view json.RawMessage) (*canvas.Picture, error) {
	var page struct {
		recordView
		Render json.RawMessage `json:"render"` // a draft of a picture or film, in the words of photo
	}
	if len(view) > 0 {
		if err := json.Unmarshal(view, &page); err != nil {
			return nil, fmt.Errorf("the view cannot be read: %w", err)
		}
	}
	if page.Record != "" {
		return m.page(ctx, src, page.recordView)
	}
	if made.layout == nil {
		return nil, errors.New(`there is no board to show yet; {"record": "...", "page": 1} shows a page of a datasheet`)
	}
	var png []byte
	var err error
	if page.Render != nil {
		png, err = m.photos.Draft(ctx, src.UserID, look.Thing(made.shown(), look.FineScale), page.Render)
	} else {
		png, err = look.Picture(ctx, made.shown(), view)
	}
	return &canvas.Picture{PNG: png}, err
}

// Export writes the board as a file. Files for a manufacturer exist only of a board
// with nothing open.
func (m *Module) Export(ctx context.Context, src canvas.Source, built *canvas.Result, req canvas.ExportRequest) (*canvas.Output, error) {
	made := built.Kept.(*work)
	if made.layout == nil {
		return nil, &canvas.SourceError{Message: "there is no board yet"}
	}
	if photo.Takes(req.Format) {
		return m.photos.Export(ctx, src.UserID, look.Thing(made.shown(), look.FineScale), req)
	}
	content, err := made.file(req.Format)
	if err != nil {
		return nil, err
	}
	return &canvas.Output{Content: content}, nil
}

func (made *work) file(format string) ([]byte, error) {
	if format == "glb" {
		return look.GLB(made.shown())
	}
	if open := made.open(); len(open) > 0 {
		return nil, &canvas.SourceError{Message: fmt.Sprintf("this board is not finished, so there are no files to make it from. Still open: %s", strings.Join(open, "; "))}
	}
	switch format {
	case "gerber.zip":
		return fab.Zip(made.files)
	case "bom.csv":
		return fab.BOM(made.board.Design), nil
	case "placement.csv":
		return fab.Placement(made.board.Design, made.layout), nil
	}
	return nil, &canvas.SourceError{Message: "a circuit board cannot be saved as " + format}
}

//go:embed viewer
var viewerFiles embed.FS

// Viewer holds the board's side of the canvas page.
func (m *Module) Viewer() fs.FS {
	sub, err := fs.Sub(viewerFiles, "viewer")
	if err != nil {
		panic("pcb: " + err.Error()) // the folder is compiled in
	}
	return sub
}
