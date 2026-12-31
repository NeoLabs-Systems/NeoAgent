// Package attachments takes the files people send in the app's chats. A file is
// kept twice: as an artifact, which the app and the model are shown, and in the
// user's workspace on this server, where the agent's file tools open it.
package attachments

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/artifacts"
	"github.com/NeoLabs-Systems/neoagent/internal/fileview"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

const (
	artifactKind = "chat-attachment"
	// maxBytes is the largest file taken, and maxPerMessage how many go with
	// one message.
	maxBytes      = 25 << 20
	maxPerMessage = 20
	// maxPictureBytes is what every provider takes of a picture: 5 MB, which
	// Base64 makes of this.
	maxPictureBytes = 5_000_000 / 4 * 3
)

// pictures are the image types models look at, with the extension of each.
var pictures = map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp"}

// Attachment is a file of a chat message, stored with it as the app reads it.
type Attachment struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MIMEType string `json:"mimeType"`
	Size     int64  `json:"sizeBytes"`
	// URL is where the app loads it.
	URL string `json:"uri"`
	// Path is where it is in the workspace on this server.
	Path string `json:"path"`

	stored string
}

// Picture is the file to show the model, or "" when it is not a picture.
func (a Attachment) Picture() string {
	if pictures[a.MIMEType] == "" {
		return ""
	}
	return a.stored
}

// Service keeps the files.
type Service struct {
	Artifacts  *artifacts.Store
	Workspaces *workspace.Manager
}

// Add keeps a file a user sends.
func (s *Service) Add(ctx context.Context, userID int64, name string, content []byte) (Attachment, error) {
	if len(content) == 0 {
		return Attachment{}, apperr.New(http.StatusBadRequest, "The file is empty.", "")
	}
	name = cmp.Or(path.Base(strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")), "attachment")
	// What a picture is called may be wrong, and a model refuses one whose
	// type is.
	contentType, extension := fileview.TypeOf(name), path.Ext(name)
	shown := content
	if found := http.DetectContentType(content); pictures[found] != "" {
		contentType = found
		if len(content) > maxPictureBytes {
			shown, contentType = fileview.Reduced(content, contentType, maxPictureBytes)
		}
		extension = pictures[contentType]
	} else if pictures[contentType] != "" {
		contentType = "application/octet-stream"
	}
	user := strconv.FormatInt(userID, 10)
	inWorkspace, err := s.Workspaces.Receive(user, name, content)
	if err != nil {
		return Attachment{}, err
	}
	stored, err := s.Artifacts.CreateBufferArtifact(ctx, user, artifacts.File{Kind: artifactKind, FilenameBase: strings.TrimSuffix(name, path.Ext(name)),
		Extension: extension, OriginalFilename: name, ContentType: contentType, Content: shown, Metadata: map[string]any{"path": inWorkspace}})
	if err != nil {
		return Attachment{}, err
	}
	return Attachment{ID: stored.ID, Name: name, MIMEType: contentType, Size: stored.ByteSize, URL: stored.URL, Path: inWorkspace, stored: stored.StoragePath}, nil
}

// Of are the files a message names by the ids Add gave them, in that order.
// ids is what the app sent.
func (s *Service) Of(ctx context.Context, userID int64, ids any) ([]Attachment, error) {
	list, _ := ids.([]any)
	if len(list) > maxPerMessage {
		return nil, apperr.New(http.StatusBadRequest, fmt.Sprintf("A message takes up to %d files.", maxPerMessage), "")
	}
	var found []Attachment
	for _, item := range list {
		id, _ := item.(string)
		a := Attachment{ID: id, URL: artifacts.URL(id)}
		err := s.Artifacts.DB.R.QueryRowContext(ctx, `SELECT original_filename, content_type, byte_size, storage_path, json_extract(metadata_json, '$.path')
			FROM artifacts WHERE id = ? AND user_id = ? AND kind = ?`, id, userID, artifactKind).Scan(&a.Name, &a.MIMEType, &a.Size, &a.stored, &a.Path)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(http.StatusNotFound, "An attached file is no longer there. Attach it again.", "")
		}
		if err != nil {
			return nil, err
		}
		found = append(found, a)
	}
	return found, nil
}

// Subject is what a message is about: what was written, or the file that came
// without a word.
func Subject(message string, files []Attachment) string {
	if message == "" && len(files) > 0 {
		return files[0].Name
	}
	return message
}

// Prompt is a message as the agent reads it: what was written, and where the
// files are that came with it.
func Prompt(message string, files []Attachment) string {
	if len(files) == 0 {
		return message
	}
	lines := make([]string, len(files))
	for i, f := range files {
		lines[i] = fmt.Sprintf("- %s (%s)", f.Path, f.MIMEType)
	}
	note := prompts.Render("runtime/attachments.md", map[string]string{"files": strings.Join(lines, "\n")})
	return strings.TrimSpace(message + "\n\n" + note)
}
