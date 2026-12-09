package hub

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/agentscope"
	"github.com/NeoLabs-Systems/neoagent/internal/skills"
	"github.com/NeoLabs-Systems/neoagent/registry"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/sessionx"
)

const (
	jsonLimit   = 1 << 20
	uploadLimit = 32 << 20
)

// APIConfig wires the /api/hub routes.
type APIConfig struct {
	Service *Service
	Agents  agentscope.Resolver
	Log     *slog.Logger
	// UserID returns the signed-in account; nil reads "userId" from the session.
	UserID func(*http.Request) (int64, bool)
}

// API serves /api/hub.
type API struct {
	svc    *Service
	agents agentscope.Resolver
	log    *slog.Logger
	userID func(*http.Request) (int64, bool)
}

// NewAPI builds the API.
func NewAPI(cfg APIConfig) *API {
	userID := cfg.UserID
	if userID == nil {
		userID = func(r *http.Request) (int64, bool) {
			if sess := sessionx.FromContext(r.Context()); sess != nil {
				return sess.Int64("userId")
			}
			return 0, false
		}
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	return &API{svc: cfg.Service, agents: cfg.Agents, log: cfg.Log, userID: userID}
}

type handler func(w http.ResponseWriter, r *http.Request, userID int64)

// Routes registers the routes.
func (a *API) Routes(mux *http.ServeMux) {
	route := func(pattern string, fn handler) {
		mux.Handle(pattern, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := a.userID(r)
			if !ok {
				httpx.Error(w, http.StatusUnauthorized, "Unauthorized")
				return
			}
			fn(w, r, userID)
		}))
	}
	route("GET /api/hub/catalog", a.catalog)
	route("GET /api/hub/installed", a.installed)
	route("POST /api/hub/check", a.check)
	route("POST /api/hub/inspect", a.inspect)
	route("POST /api/hub/install", a.install)
	route("POST /api/hub/update-all", a.updateAll)
	route("PUT /api/hub/packages/{id}", a.patch)
	route("DELETE /api/hub/packages/{id}", a.remove)
	route("POST /api/hub/packages/{id}/update", a.update)
	route("GET /api/hub/packages/{id}/settings", a.settings)
	route("PUT /api/hub/packages/{id}/settings", a.saveSettings)
}

func (a *API) fail(w http.ResponseWriter, err error) {
	var he *Error
	var se *skills.StatusError
	switch {
	case errors.As(err, &he):
		httpx.WriteJSON(w, he.Status, map[string]any{"error": he.Message, "code": he.Code})
	case errors.As(err, &se):
		httpx.Error(w, se.Status, se.Message)
	default:
		a.log.Error("hub route failed", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong")
	}
}

func readJSON(r *http.Request) (map[string]json.RawMessage, error) {
	body := map[string]json.RawMessage{}
	raw, err := io.ReadAll(io.LimitReader(r.Body, jsonLimit))
	if err != nil || len(strings.TrimSpace(string(raw))) == 0 {
		return body, err
	}
	return body, json.Unmarshal(raw, &body)
}

func flag(b map[string]json.RawMessage, key string) *bool {
	raw, ok := b[key]
	if !ok {
		return nil
	}
	var v bool
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	return &v
}

// packageView is an installed package as the app shows it.
type packageView struct {
	Package
	UpdateAvailable bool `json:"updateAvailable"`
	Updatable       bool `json:"updatable"`
	HasSettings     bool `json:"hasSettings"`
}

func view(p Package) packageView {
	return packageView{Package: p, UpdateAvailable: p.UpdateAvailable(), Updatable: p.Source != "", HasSettings: p.Settings != nil}
}

func views(list []Package) []packageView {
	out := make([]packageView, len(list))
	for i, p := range list {
		out[i] = view(p)
	}
	return out
}

// catalogEntry is a registry package with the person's install marked.
type catalogEntry struct {
	registry.Package
	InstalledID string `json:"installedId,omitempty"`
}

func (a *API) catalog(w http.ResponseWriter, r *http.Request, userID int64) {
	installed, err := a.svc.store.forUser(r.Context(), userID)
	if err != nil {
		a.fail(w, err)
		return
	}
	byRegistry, bySource := map[string]string{}, map[string]string{}
	for _, p := range installed {
		byRegistry[p.RegistryID] = p.ID
		bySource[p.Source] = p.ID
	}
	packages := a.svc.catalog.Index(r.Context()).Packages
	out := make([]catalogEntry, len(packages))
	for i, p := range packages {
		out[i].Package = p
		out[i].InstalledID = byRegistry[p.ID]
		if out[i].InstalledID == "" {
			if src, err := ParseSource(p.Source); err == nil {
				out[i].InstalledID = bySource[src.String()]
			}
		}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"packages": out})
}

func (a *API) installed(w http.ResponseWriter, r *http.Request, userID int64) {
	list, err := a.svc.Installed(r.Context(), userID)
	if err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"packages": views(list)})
}

func (a *API) check(w http.ResponseWriter, r *http.Request, userID int64) {
	list, err := a.svc.Check(r.Context(), userID)
	if err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"packages": views(list)})
}

// inspect takes {source} as JSON, or a zip in the multipart field "archive".
func (a *API) inspect(w http.ResponseWriter, r *http.Request, userID int64) {
	var req InspectRequest
	var body map[string]json.RawMessage
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		r.Body = http.MaxBytesReader(w, r.Body, uploadLimit+1<<20)
		file, header, err := r.FormFile("archive")
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "Attach a .zip in the archive field")
			return
		}
		defer file.Close()
		if req.Archive, err = io.ReadAll(io.LimitReader(file, uploadLimit+1)); err != nil || len(req.Archive) > uploadLimit {
			httpx.Error(w, http.StatusRequestEntityTooLarge, "The archive is larger than 32 MB")
			return
		}
		req.Filename = header.Filename
	} else {
		var err error
		if body, err = readJSON(r); err != nil {
			httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		_ = json.Unmarshal(body["source"], &req.Source)
		if strings.TrimSpace(req.Source) == "" {
			httpx.Error(w, http.StatusBadRequest, "source is required")
			return
		}
	}
	agentID, err := a.agents.Resolve(r.Context(), userID, agentscope.Candidate(r, body))
	if err != nil {
		a.fail(w, err)
		return
	}
	out, err := a.svc.Inspect(r.Context(), userID, agentID, req)
	if err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (a *API) install(w http.ResponseWriter, r *http.Request, userID int64) {
	b, err := readJSON(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	var token string
	_ = json.Unmarshal(b["token"], &token)
	accept := flag(b, "accept")
	p, skipped, err := a.svc.Install(r.Context(), userID, token, accept != nil && *accept)
	if err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"package": view(p), "skipped": skipped})
}

func (a *API) update(w http.ResponseWriter, r *http.Request, userID int64) {
	b, err := readJSON(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	accept := flag(b, "accept")
	res, err := a.svc.Update(r.Context(), userID, r.PathValue("id"), accept != nil && *accept)
	if err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updateView(res))
}

func updateView(res UpdateResult) map[string]any {
	return map[string]any{"status": res.Status, "package": view(res.Package), "skipped": res.Skipped, "error": res.Error}
}

func (a *API) updateAll(w http.ResponseWriter, r *http.Request, userID int64) {
	results, err := a.svc.UpdateAll(r.Context(), userID)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]map[string]any, len(results))
	for i, res := range results {
		out[i] = updateView(res)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"results": out})
}

func (a *API) patch(w http.ResponseWriter, r *http.Request, userID int64) {
	b, err := readJSON(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	p, err := a.svc.SetSwitches(r.Context(), userID, r.PathValue("id"), Patch{Enabled: flag(b, "enabled"), AutoUpdate: flag(b, "autoUpdate")})
	if err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, view(p))
}

func (a *API) remove(w http.ResponseWriter, r *http.Request, userID int64) {
	if err := a.svc.Remove(r.Context(), userID, r.PathValue("id")); err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (a *API) settings(w http.ResponseWriter, r *http.Request, userID int64) {
	out, err := a.svc.Settings(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (a *API) saveSettings(w http.ResponseWriter, r *http.Request, userID int64) {
	b, err := readJSON(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	var values map[string]any
	if json.Unmarshal(b["values"], &values) != nil || values == nil {
		httpx.Error(w, http.StatusBadRequest, "values must be an object")
		return
	}
	out, err := a.svc.SaveSettings(r.Context(), userID, r.PathValue("id"), values)
	if err != nil {
		a.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}
