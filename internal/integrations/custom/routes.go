package custom

import (
	"archive/zip"
	"bytes"
	"embed"
	"errors"
	"io"
	"net/http"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

//go:embed starter/integration.json starter/secrets.json starter/README.md
var starter embed.FS

// API serves /api/custom-integrations. Installed integrations are listed,
// connected and disconnected through /api/integrations like every other.
type API struct {
	Service *Service
	// Integrations signs requests in.
	Integrations *integrations.API
}

// Routes registers the routes behind sign-in.
func (a API) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/custom-integrations", a.Integrations.Scoped(a.status))
	mux.Handle("GET /api/custom-integrations/starter", a.Integrations.Scoped(a.starter))
	mux.Handle("POST /api/custom-integrations/inspect", a.Integrations.Scoped(a.inspect))
	mux.Handle("POST /api/custom-integrations", a.Integrations.Scoped(a.install))
	mux.Handle("DELETE /api/custom-integrations/{name}", a.Integrations.Scoped(a.remove))
	mux.Handle("PUT /api/custom-integrations/{name}/shared", a.Integrations.Scoped(a.share))
}

// status says whether people may add integrations here.
func (a API) status(w http.ResponseWriter, _ *http.Request, _ integrations.Scope, _ map[string]any) {
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"enabled": a.Service.Enabled()})
}

// starter is the example integration as a zip to edit and upload.
func (a API) starter(w http.ResponseWriter, _ *http.Request, _ integrations.Scope, _ map[string]any) {
	data, err := StarterArchive()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "The example could not be packed.")
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="neoagent-integration.zip"`)
	_, _ = w.Write(data)
}

// StarterArchive zips the example integration.
func StarterArchive() ([]byte, error) {
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for _, name := range []string{manifestFile, secretsFile, "README.md"} {
		data, err := starter.ReadFile("starter/" + name)
		if err != nil {
			return nil, err
		}
		file, err := archive.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(data); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// upload reads the zip in the multipart field "archive"; it answers the
// request itself when there is none.
func upload(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxArchive+64<<10)
	file, _, err := r.FormFile("archive")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Error(w, http.StatusRequestEntityTooLarge, "The zip is larger than 1 MB.")
		} else {
			httpx.Error(w, http.StatusBadRequest, "Attach a .zip in the archive field.")
		}
		return nil, false
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "The upload could not be read.")
		return nil, false
	}
	return data, true
}

func (a API) inspect(w http.ResponseWriter, r *http.Request, scope integrations.Scope, _ map[string]any) {
	if data, ok := upload(w, r); ok {
		review, err := a.Service.Inspect(r.Context(), scope.UserID, data)
		a.answer(w, review, err)
	}
}

func (a API) install(w http.ResponseWriter, r *http.Request, scope integrations.Scope, _ map[string]any) {
	if data, ok := upload(w, r); ok {
		review, err := a.Service.Install(r.Context(), scope.UserID, data)
		a.answer(w, review, err)
	}
}

func (a API) remove(w http.ResponseWriter, r *http.Request, scope integrations.Scope, _ map[string]any) {
	err := a.Service.Remove(r.Context(), scope.UserID, r.PathValue("name"))
	a.answer(w, map[string]bool{"removed": true}, err)
}

// share takes {"shared": true or false}.
func (a API) share(w http.ResponseWriter, r *http.Request, scope integrations.Scope, body map[string]any) {
	shared, ok := body["shared"].(bool)
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "shared must be true or false.")
		return
	}
	err := a.Service.Share(r.Context(), scope.UserID, r.PathValue("name"), shared)
	a.answer(w, map[string]bool{"shared": shared}, err)
}

func (a API) answer(w http.ResponseWriter, v any, err error) {
	switch {
	case errors.Is(err, errDisabled), errors.Is(err, errAdmins):
		a.Integrations.FailWithCode(w, http.StatusForbidden, err)
	case errors.Is(err, errNotFound):
		a.Integrations.FailWithCode(w, http.StatusNotFound, err)
	case err != nil:
		a.Integrations.FailWithCode(w, http.StatusBadRequest, err)
	default:
		httpx.WriteJSON(w, http.StatusOK, v)
	}
}
