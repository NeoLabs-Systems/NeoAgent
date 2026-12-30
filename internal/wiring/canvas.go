package wiring

import (
	"context"
	"path"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/artifacts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/cad"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// canvasModules are the kinds of canvas there are.
func canvasModules() []canvas.Module { return []canvas.Module{cad.New()} }

func newCanvases(db *dbx.DB, emit func(userID int64, event string, payload any)) *canvas.Service {
	return canvas.New(canvas.Config{Store: &canvas.Store{DB: db}, Emit: emit, Modules: canvasModules()})
}

// keepCanvasFile stores pictures and exports of canvases as artifacts.
func keepCanvasFile(store *artifacts.Store) func(ctx context.Context, userID int64, f canvas.File) (string, error) {
	return func(ctx context.Context, userID int64, f canvas.File) (string, error) {
		ending := path.Ext(f.Name)
		stored, err := store.CreateBufferArtifact(ctx, userKey(userID), artifacts.File{
			Kind: "canvas", FilenameBase: strings.TrimSuffix(f.Name, ending), Extension: ending,
			OriginalFilename: f.Name, ContentType: f.ContentType, Content: f.Content,
		})
		return stored.URL, err
	}
}
