package wiring

import (
	"cmp"
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/handlers"
	"github.com/NeoLabs-Systems/neoagent/internal/artifacts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/library"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neoagent/internal/webshares"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

// newLibrary lists what agents make, with everything that has something to list.
func newLibrary(d Deps, computers *computer, workspaces *workspace.Manager, canvases []canvas.Module, emit func(userID int64, event string, payload any)) *library.Service {
	var pictures []string
	for _, m := range canvases {
		if info := m.Info(); info.IsPicture {
			pictures = append(pictures, info.Kind)
		}
	}
	return library.New(library.Config{
		DB: d.DB, Emit: emit, Log: d.Log,
		Computers: libraryComputers{m: computers.Manager, devices: computers.Devices, files: computerWorkspace(computers.Manager, workspaces)},
		Sources: []library.Source{
			library.Artifacts{DB: d.DB},
			library.Canvases{DB: d.DB, Pictures: pictures},
			library.Transcript(d.DB),
			library.Messengers(d.DB),
			library.Files{DB: d.DB},
			library.Pages{List: sharedPages(d)},
		},
	})
}

// sharedPages are the apps shared from the user's cloud computer, which is where
// they run.
func sharedPages(d Deps) func(ctx context.Context, userID int64) ([]library.SharedPage, error) {
	store := &webshares.Store{DB: d.DB}
	return func(ctx context.Context, userID int64) ([]library.SharedPage, error) {
		shares, err := store.List(ctx, userID, publicBaseURL(d))
		pages := make([]library.SharedPage, 0, len(shares))
		for _, s := range shares {
			pages = append(pages, library.SharedPage{ID: s.ID, Title: s.Name, URL: s.URL, AgentID: s.AgentID, Device: runtime.ProviderCloud, CreatedAt: s.CreatedAt})
		}
		return pages, err
	}
}

// traceRun marks what a tool stores with the run it is from, and lets the library
// know which computers the run uses.
func traceRun(l *library.Service) func(ctx context.Context, run *handlers.Run, device string) context.Context {
	return func(ctx context.Context, run *handlers.Run, device string) context.Context {
		l.Working(library.Run{ID: run.RunID, AgentID: run.AgentID, UserID: run.UserID}, device)
		return artifacts.WithOrigin(ctx, artifacts.Origin{AgentID: run.AgentID, RunID: run.RunID, Device: device})
	}
}

// libraryComputers are the workspaces of the user's computers.
type libraryComputers struct {
	m       *runtime.Manager
	devices *desktop.Registry
	files   *handlers.ComputerWorkspace
}

// List leaves out a sandbox that is not running: its files went with it.
func (c libraryComputers) List(ctx context.Context, userID int64) []library.Computer {
	key := userKey(userID)
	cloud := library.Computer{ID: runtime.ProviderCloud, State: library.Off}
	if c.reachable(userID, runtime.ProviderCloud) {
		cloud.State = library.On
	}
	out := []library.Computer{cloud}
	if state, _ := c.m.Sandbox().Status(ctx, key).Get("state"); state == runtime.StateReady {
		out = append(out, library.Computer{ID: runtime.ProviderSandbox, State: library.On})
	}
	for _, d := range c.devices.ListDevices(ctx, userID) {
		if d.RevokedAt != nil {
			continue
		}
		device := library.Computer{ID: runtime.ProviderLocal + ":" + d.DeviceID, State: library.Away, Private: !d.Can("files")}
		if d.Online && !d.Paused {
			device.State = library.On
		}
		out = append(out, device)
	}
	return out
}

// Meant leaves a target as it is when its computer is out of reach, so that
// asking it says so.
func (c libraryComputers) Meant(ctx context.Context, userID int64, target string) string {
	if computer, _, err := (toolDeviceResolver{m: c.m}).ResolveDeviceArg(ctx, userID, "", target, ""); err == nil {
		return computer
	}
	return target
}

// reachable says that asking a computer for a file does not start it.
func (c libraryComputers) reachable(userID int64, computer string) bool {
	return c.files.UsesLocal(userID, computer) || c.m.FilesReachable(userKey(userID), computer)
}

func (c libraryComputers) ask(ctx context.Context, userID int64, computer, method, path string, body any) (dyn.Map, error) {
	if !c.reachable(userID, computer) {
		return nil, library.ErrNotOn
	}
	return c.files.Do(ctx, userID, method, path, body, computer)
}

func (c libraryComputers) Changed(ctx context.Context, userID int64, computer string, within time.Duration) ([]library.File, error) {
	answer, err := c.ask(ctx, userID, computer, http.MethodPost, "/workspace/search", map[string]any{"path": ".", "changedWithin": within.Seconds(), "maxResults": 500.0})
	return libraryFiles(answer["results"]), err
}

func (c libraryComputers) Folder(ctx context.Context, userID int64, computer, path string) ([]library.File, error) {
	answer, err := c.ask(ctx, userID, computer, http.MethodGet, "/workspace/files?path="+url.QueryEscape(path), nil)
	return libraryFiles(answer["entries"]), err
}

func (c libraryComputers) Read(ctx context.Context, userID int64, computer, path string) ([]byte, error) {
	answer, err := c.ask(ctx, userID, computer, http.MethodGet, "/workspace/files/download?path="+url.QueryEscape(path), nil)
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(dyn.Str(answer["content"]))
}

// libraryFiles reads a list of files. An app from before computers could be asked
// for changes answers with all files and no times; those are left out. A machine
// without a screen calls the time mtime when it lists a folder.
func libraryFiles(list any) []library.File {
	var files []library.File
	for _, entry := range dyn.List(list) {
		f := dyn.Obj(entry)
		changed, err := time.Parse(time.RFC3339, cmp.Or(dyn.Str(f["modifiedAt"]), dyn.Str(f["mtime"])))
		if err != nil {
			continue
		}
		size, _ := dyn.Float(f["size"])
		files = append(files, library.File{Path: guestproto.FromWorkspacePath(dyn.Str(f["path"]), ""), Folder: f["type"] == "directory", Size: int64(size), Changed: changed})
	}
	return files
}
