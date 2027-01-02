package canvas

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/fileview"
	"github.com/NeoLabs-Systems/neoagent/internal/jsonapi"
	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

//go:embed page
var pageFiles embed.FS

// pagePolicy keeps the page to this server. What a canvas brings along runs in
// frames of its own, under the policy of its Asset.
const pagePolicy = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
	"media-src 'self'; font-src 'self' data:; connect-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

const (
	heartbeat = 25 * time.Second
	// unchanging lets a browser keep what never changes under its address.
	unchanging = "private, max-age=3600, immutable"
)

// API serves the canvases to the apps, under /api/canvases, and the page that
// shows one, under /canvas.
type API struct {
	Service *Service
	Log     *slog.Logger
	// Secure marks the page's cookie for https only.
	Secure bool

	access access
}

// Routes registers the canvases. Everything the page of a canvas asks for lies
// under its own path, which is also as far as its cookie reaches.
func (a *API) Routes(mux *http.ServeMux) {
	h := func(fn jsonapi.Func) http.Handler { return jsonapi.Handler(a.Log, fn) }
	mux.Handle("GET /api/canvases", h(a.list))
	mux.Handle("DELETE /api/canvases/{id}", h(a.remove))
	mux.Handle("POST /api/canvases/{id}/ticket", h(a.ticket))

	mux.HandleFunc("GET /canvas-app/{path...}", a.static)
	mux.HandleFunc("GET /canvas/{id}/{$}", a.page)
	mux.HandleFunc("GET /canvas/{id}/state", a.as(a.state))
	mux.HandleFunc("GET /canvas/{id}/events", a.as(a.events))
	mux.HandleFunc("POST /canvas/{id}/preview", a.as(a.preview))
	mux.HandleFunc("POST /canvas/{id}/change", a.as(a.change))
	mux.HandleFunc("GET /canvas/{id}/build/{key}/{name}", a.as(a.asset))
	mux.HandleFunc("GET /canvas/{id}/export/{format}", a.as(a.export))
	mux.HandleFunc("POST /canvas/{id}/renders", a.as(a.startRender))
	mux.HandleFunc("DELETE /canvas/{id}/renders/{render}", a.as(a.stopRender))
}

func (a *API) list(r *http.Request, userID int64, _ map[string]any) (any, error) {
	q := r.URL.Query()
	canvases, err := a.Service.List(r.Context(), userID, Filter{AgentID: q.Get("agentId"), ConversationID: q.Get("conversationId")})
	out := make([]summary, len(canvases))
	for i, c := range canvases {
		out[i] = summarize(c)
	}
	return map[string]any{"canvases": out}, err
}

func (a *API) remove(r *http.Request, userID int64, _ map[string]any) (any, error) {
	return map[string]any{"success": true}, a.Service.Remove(r.Context(), userID, r.PathValue("id"))
}

func (a *API) ticket(r *http.Request, userID int64, _ map[string]any) (any, error) {
	c, err := a.Service.cfg.Store.get(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return map[string]any{"path": pagePath(c.ID) + "?ticket=" + a.access.issue(userID, c.ID, true)}, nil
}

type handler func(w http.ResponseWriter, r *http.Request, userID int64) error

// as finds out who asks, from their session or the cookie of the page.
func (a *API) as(serve handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := a.user(r)
		if !ok {
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"error": "Open this canvas again from the app."})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		err := serve(w, r, userID)
		if err == nil || r.Context().Err() != nil {
			return
		}
		var mistake *SourceError
		if errors.As(err, &mistake) {
			httpx.WriteJSON(w, http.StatusUnprocessableEntity, map[string]any{"problem": mistake.Error()})
			return
		}
		if e, ok := apperr.As(err); ok && e.Status < 500 {
			httpx.WriteJSON(w, e.Status, map[string]any{"error": e.Message, "code": e.Code})
			return
		}
		a.Log.Error("canvas request failed", "path", r.URL.Path, "err", err)
		httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"error": "Internal server error"})
	}
}

func (a *API) user(r *http.Request) (int64, bool) {
	if session := sessionx.FromContext(r.Context()); session != nil {
		if userID, ok := session.Int64("userId"); ok && userID > 0 {
			return userID, true
		}
	}
	return a.access.user(r, r.PathValue("id"))
}

func (a *API) page(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if ticket := r.URL.Query().Get("ticket"); ticket != "" {
		a.access.redeem(w, ticket, id, a.Secure) // a used one still leads to the page, which says what to do
		q := r.URL.Query()
		q.Del("ticket")
		http.Redirect(w, r, pagePath(id)+"?"+q.Encode(), http.StatusSeeOther)
		return
	}
	index, err := pageFiles.ReadFile("page/index.html")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Security-Policy", pagePolicy)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(index)
}

// static serves the page's own files and, by the kind they are for, those of
// the modules. They are the same for everybody.
func (a *API) static(w http.ResponseWriter, r *http.Request) {
	folder, name, _ := strings.Cut(r.PathValue("path"), "/")
	var files fs.FS
	if folder == "page" {
		files, _ = fs.Sub(pageFiles, "page")
	} else if m, err := a.Service.module(folder); err == nil {
		files = m.Viewer()
	}
	if files == nil {
		http.NotFound(w, r)
		return
	}
	content, err := fs.ReadFile(files, path.Clean(name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(content)))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(content))
}

// built is what the viewer needs to show a result.
type built struct {
	Key      string    `json:"key"`
	Controls []Control `json:"controls"`
	Findings []Finding `json:"findings"`
	Scene    any       `json:"scene"`
}

func newBuilt(key string, r *Result) *built {
	if r == nil {
		return nil
	}
	return &built{Key: key, Controls: r.Controls, Findings: r.Findings, Scene: r.Scene}
}

func (a *API) state(w http.ResponseWriter, r *http.Request, userID int64) error {
	id, ctx := r.PathValue("id"), r.Context()
	number, _ := strconv.Atoi(r.URL.Query().Get("version"))
	var state *State
	var err error
	if number > 0 {
		state, err = a.Service.Open(ctx, userID, id, number)
	} else {
		state, err = a.Service.OpenLive(ctx, userID, id)
	}
	if err != nil {
		return err
	}
	return a.writeState(w, state)
}

func (a *API) writeState(w http.ResponseWriter, state *State) error {
	m, err := a.Service.module(state.Canvas.Kind)
	if err != nil {
		return err
	}
	info := m.Info()
	_, byHand := m.(HandEditor)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"canvas": state.Canvas, "version": state.Version, "versions": state.Versions, "exports": info.Exports,
		"handEdit": byHand, "build": newBuilt(state.Key, state.Result), "making": a.Service.unfinished(state.Canvas.ID),
	})
	return nil
}

func (a *API) preview(w http.ResponseWriter, r *http.Request, userID int64) error {
	var body struct {
		Version int    `json:"version"`
		Values  Values `json:"values"`
	}
	if err := readBody(r, &body); err != nil {
		return err
	}
	key, result, err := a.Service.Preview(r.Context(), userID, r.PathValue("id"), body.Version, body.Values)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, newBuilt(key, result))
	return nil
}

func (a *API) change(w http.ResponseWriter, r *http.Request, userID int64) error {
	var body struct {
		Title   string          `json:"title"`
		Note    string          `json:"note"`
		Values  Values          `json:"values"`
		Hand    json.RawMessage `json:"hand"`
		Restore int             `json:"restore"`
	}
	if err := readBody(r, &body); err != nil {
		return err
	}
	state, err := a.Service.Change(r.Context(), userID, r.PathValue("id"), ByUser, Change{
		Title: body.Title, Note: body.Note, Values: body.Values, Hand: body.Hand, Restore: body.Restore,
	})
	if err != nil {
		return err
	}
	return a.writeState(w, state)
}

func (a *API) asset(w http.ResponseWriter, r *http.Request, userID int64) error {
	asset, err := a.Service.Asset(r.Context(), userID, r.PathValue("id"), r.PathValue("key"), r.PathValue("name"))
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", asset.ContentType)
	w.Header().Set("Cache-Control", unchanging)
	policy := asset.Policy
	if policy == "" {
		policy = "default-src 'none'; sandbox"
	}
	w.Header().Set("Content-Security-Policy", policy)
	_, err = w.Write(asset.Content)
	return err
}

// export sends a file of a canvas: one that is made now, or a finished render.
func (a *API) export(w http.ResponseWriter, r *http.Request, userID int64) error {
	q := r.URL.Query()
	if render := q.Get("render"); render != "" {
		return a.showRender(w, r, userID, render)
	}
	number, _ := strconv.Atoi(q.Get("version"))
	state, err := a.Service.Open(r.Context(), userID, r.PathValue("id"), number)
	if err != nil {
		return err
	}
	file, err := a.Service.Export(r.Context(), state, ExportRequest{Format: r.PathValue("format"), Part: q.Get("part")})
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	_, err = w.Write(file.Content)
	return err
}

// showRender sends a finished render, to look at or to save.
func (a *API) showRender(w http.ResponseWriter, r *http.Request, userID int64, render string) error {
	name, file, err := a.Service.Rendered(r.Context(), userID, r.PathValue("id"), render)
	if err != nil {
		return err
	}
	defer file.Close()
	w.Header().Set("Cache-Control", unchanging)
	fileview.Serve(w, r, fileview.File{Name: name, Content: file})
	return nil
}

func (a *API) startRender(w http.ResponseWriter, r *http.Request, userID int64) error {
	var body struct {
		Version int             `json:"version"`
		Format  string          `json:"format"`
		Render  json.RawMessage `json:"render"`
	}
	if err := readBody(r, &body); err != nil {
		return err
	}
	id, err := a.Service.StartRender(r.Context(), userID, r.PathValue("id"), body.Version, ExportRequest{Format: body.Format, Render: body.Render})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"id": id})
	return nil
}

func (a *API) stopRender(w http.ResponseWriter, r *http.Request, userID int64) error {
	if err := a.Service.StopRender(r.Context(), userID, r.PathValue("id"), r.PathValue("render")); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
	return nil
}

// events tells the page when to load the state again, and which renders there are.
func (a *API) events(w http.ResponseWriter, r *http.Request, userID int64) error {
	id := r.PathValue("id")
	if _, err := a.Service.cfg.Store.get(r.Context(), userID, id); err != nil {
		return err
	}
	changes, stop := a.Service.watch.add(id)
	defer stop()
	progress, done := a.Service.renders.watch.add(id)
	defer done()
	renders := func() (string, error) {
		all, err := a.Service.Renders(r.Context(), id)
		raw, _ := json.Marshal(all) // only numbers and texts
		return "event: renders\ndata: " + string(raw) + "\n\n", err
	}
	line, err := renders()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	out := http.NewResponseController(w)
	beat := time.NewTicker(heartbeat)
	defer beat.Stop()
	for {
		if _, err := io.WriteString(w, line); err != nil {
			return nil // the page is gone
		}
		if err := out.Flush(); err != nil {
			return nil
		}
		select {
		case <-changes:
			line = "data: changed\n\n"
		case <-progress:
			if line, err = renders(); err != nil {
				return err // the page comes back and asks again
			}
		case <-beat.C:
			line = ": still here\n\n"
		case <-r.Context().Done():
			return nil
		}
	}
}

func readBody(r *http.Request, into any) error {
	if err := json.NewDecoder(io.LimitReader(r.Body, 2*maxFileBytes)).Decode(into); err != nil {
		return apperr.New(http.StatusBadRequest, fmt.Sprintf("The request is not readable: %v.", err), "CANVAS_REQUEST")
	}
	return nil
}
