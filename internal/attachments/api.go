package attachments

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"

	"github.com/NeoLabs-Systems/neoagent/internal/jsonapi"
)

// API serves /api/attachments.
type API struct {
	Attachments *Service
	Log         *slog.Logger
}

// Routes registers the upload route.
func (a *API) Routes(mux *http.ServeMux) {
	mux.Handle("POST /api/attachments", http.MaxBytesHandler(jsonapi.WithStatus(a.Log, http.StatusCreated, a.add), maxBytes+1<<20))
}

// add takes one file in the multipart field "file".
func (a *API) add(r *http.Request, userID int64, _ map[string]any) (any, error) {
	file, header, err := r.FormFile("file")
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) || err == nil && header.Size > maxBytes {
		return nil, apperr.New(http.StatusRequestEntityTooLarge, "The file is larger than 25 MB.", "")
	}
	if err != nil {
		return nil, apperr.New(http.StatusBadRequest, "Attach a file in the file field.", "")
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	return a.Attachments.Add(r.Context(), userID, header.Filename, content)
}
