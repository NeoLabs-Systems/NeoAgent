package wiring

import (
	"context"
	"io"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/artifacts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/cad"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/design"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
	"github.com/NeoLabs-Systems/neoagent/internal/files"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// canvasModules are the kinds of canvas there are.
func canvasModules(owned canvasFiles, computers *runtime.Manager) []canvas.Module {
	scripts := kernel.New() // one for all, it takes a while to start
	return []canvas.Module{cad.New(scripts, owned), pcb.New(scripts, owned), design.New(owned, drawPage(computers))}
}

func newCanvases(db *dbx.DB, owned canvasFiles, emit func(userID int64, event string, payload any), link *engineLink, modules []canvas.Module) *canvas.Service {
	return canvas.New(canvas.Config{Store: &canvas.Store{DB: db}, Keep: keepCanvasFile(owned.artifacts), Open: owned.Open, Emit: emit, Working: link.going, Modules: modules})
}

// drawPage draws designs in the browser of the user's computer.
func drawPage(computers *runtime.Manager) design.Draw {
	return func(ctx context.Context, userID int64, req guestproto.RenderRequest) (*guestproto.Rendering, error) {
		if computers == nil {
			return nil, runtime.ErrNoRenderer
		}
		return computers.Render(ctx, userKey(userID), req)
	}
}

// canvasFiles are the files a canvas can name, such as the pictures of a design or the
// datasheets of a board: artifacts, and files of the workspace, which become artifacts.
type canvasFiles struct{ messageMedia }

func (c canvasFiles) Read(ctx context.Context, userID int64, reference string) ([]byte, error) {
	file, err := c.Resolve(ctx, userID, reference)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(file)
}

// Open is Read for a file that may be large.
func (c canvasFiles) Open(ctx context.Context, userID int64, reference string) (io.ReadSeekCloser, error) {
	file, err := c.Resolve(ctx, userID, reference)
	if err != nil {
		return nil, err
	}
	return os.Open(file)
}

func (c canvasFiles) Keep(ctx context.Context, userID int64, reference string) (string, error) {
	if id, err := files.ArtifactIDFromReference(reference); id != "" || err != nil {
		return reference, err
	}
	content, err := c.Read(ctx, userID, reference)
	if err != nil {
		return "", err
	}
	return keepCanvasFile(c.artifacts)(ctx, userID, canvas.File{Name: path.Base(reference), ContentType: http.DetectContentType(content), Content: content, Internal: true})
}

// keepCanvasFile stores pictures and exports of canvases as artifacts.
func keepCanvasFile(store *artifacts.Store) func(ctx context.Context, userID int64, f canvas.File) (string, error) {
	return func(ctx context.Context, userID int64, f canvas.File) (string, error) {
		ending := path.Ext(f.Name)
		stored, err := store.CreateBufferArtifact(ctx, userKey(userID), artifacts.File{
			Kind: "canvas", FilenameBase: strings.TrimSuffix(f.Name, ending), Extension: ending,
			OriginalFilename: f.Name, ContentType: f.ContentType, Content: f.Content, Internal: f.Internal,
		})
		return stored.URL, err
	}
}
