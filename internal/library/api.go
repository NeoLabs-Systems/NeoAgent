package library

import (
	"bytes"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/fileview"
	"github.com/NeoLabs-Systems/neoagent/internal/jsonapi"
	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/publicerr"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

// API serves /api/library.
type API struct {
	Library   *Service
	Artifacts Artifacts
	Log       *slog.Logger
}

const (
	usualPage   = 40
	largestPage = 100
)

// Routes registers the library's routes on mux.
func (a *API) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/library", jsonapi.Handler(a.Log, a.list))
	mux.Handle("GET /api/library/series/{id}", jsonapi.Handler(a.Log, a.series))
	mux.Handle("GET /api/library/folder", jsonapi.Handler(a.Log, a.folder))
	mux.HandleFunc("GET /api/library/file", a.file)
}

func (a *API) list(r *http.Request, userID int64, _ map[string]any) (any, error) {
	q := r.URL.Query()
	after, err := position(q.Get("after"))
	if err != nil {
		return nil, err
	}
	kind := q.Get("kind")
	if kind != "" && !slices.Contains([]string{Image, Document, Link}, kind) {
		return nil, apperr.New(http.StatusBadRequest, "There is no such kind of entry.", "LIBRARY_KIND")
	}
	limit := usualPage
	if n, err := strconv.Atoi(q.Get("limit")); err == nil && n > 0 {
		limit = min(n, largestPage)
	}
	return a.Library.List(r.Context(), Query{UserID: userID, AgentID: q.Get("agentId"), ChatID: q.Get("conversationId"), Device: q.Get("device"),
		Kind: kind, Text: strings.TrimSpace(q.Get("q")), After: after, Limit: limit})
}

func (a *API) series(r *http.Request, userID int64, _ map[string]any) (any, error) {
	items, err := a.Artifacts.Series(r.Context(), userID, r.PathValue("id"))
	return map[string]any{"items": items}, err
}

// folder is what is in a folder of a workspace, folders first.
func (a *API) folder(r *http.Request, userID int64, _ map[string]any) (any, error) {
	device, at, err := inWorkspace(r)
	if err != nil {
		return nil, err
	}
	files, err := a.Library.cfg.Computers.Folder(r.Context(), userID, device, at)
	if err != nil {
		return nil, a.explain(r, err, place{userID, device, at})
	}
	items := make([]Item, 0, len(files))
	for _, f := range files {
		item := fileItem(device, f.Path, f.Folder, f.Size)
		item.At = iso(f.Changed)
		items = append(items, item)
	}
	slices.SortStableFunc(items, func(a, b Item) int {
		if (a.Type == "folder") != (b.Type == "folder") {
			if a.Type == "folder" {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	return map[string]any{"path": strings.TrimPrefix(at, "."), "items": items}, nil
}

// explain is why something of a workspace could not be read. What turns out to
// be gone is no longer listed.
func (a *API) explain(r *http.Request, err error, what place) *apperr.Error {
	if e, ok := apperr.As(err); ok {
		return e
	}
	if a.Library.gone(r.Context(), what) {
		if err := a.Library.forget(r.Context(), what.userID, what.computer, what.path); err != nil {
			a.Library.cfg.Log.Warn("Could not take a file off the library", "error", err)
		}
		a.Library.emit(what.userID)
		return ErrGone
	}
	return apperr.New(http.StatusUnprocessableEntity, publicerr.Sanitize(err.Error(), "", ""), "LIBRARY_UNREADABLE")
}

// file gives the bytes of a file of a workspace.
func (a *API) file(w http.ResponseWriter, r *http.Request) {
	var userID int64
	if session := sessionx.FromContext(r.Context()); session != nil {
		userID, _ = session.Int64("userId")
	}
	if userID <= 0 {
		httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"error": "Unauthorized"})
		return
	}
	device, at, err := inWorkspace(r)
	var content []byte
	if err == nil {
		content, err = a.Library.cfg.Computers.Read(r.Context(), userID, device, at)
	}
	if err != nil {
		e := a.explain(r, err, place{userID, device, at})
		httpx.WriteJSON(w, e.Status, map[string]any{"error": e.Message, "code": e.Code})
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	fileview.Serve(w, r, fileview.File{Name: path.Base(at), Content: bytes.NewReader(content)})
}

// inWorkspace is the computer and the path a request names. The computer keeps
// the path inside its workspace.
func inWorkspace(r *http.Request) (device, at string, err error) {
	device = r.URL.Query().Get("device")
	if device == "" {
		return "", "", apperr.New(http.StatusBadRequest, "Which computer?", "LIBRARY_COMPUTER")
	}
	return device, path.Clean(strings.TrimPrefix(r.URL.Query().Get("path"), "/")), nil
}
