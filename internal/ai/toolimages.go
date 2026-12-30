package ai

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // registers the sizes of the formats models read
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"slices"

	"github.com/NeoLabs-Systems/neolabs-go/llm"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
)

// A tool result is text: few provider adapters carry an image inside it. A tool
// whose definition names an image in its result is therefore shown to the model
// in a turn of its own, behind the results of the round. That turn has the user
// role because that is where every adapter reads images; isToolImages tells it
// apart from anything a person said.

const (
	// The strictest hosts take 5 MB of base64 and 8000 pixels a side.
	maxImageBytes = 3_750_000
	maxImageSide  = 8000

	maxImagesPerRound = 4
	// Past this many tool images the older ones are dropped in one batch, down
	// to imagesKept, so the prompt cache is broken rarely and not every round.
	maxImagesInView = 6
	imagesKept      = 3

	imageDroppedNote   = "[Image dropped to save context; capture it again if you need it.]"
	imageNotShownNote  = "[Image not shown: the current model reads no images. Use analyze_image on the file to ask about it.]"
	imageFenceOpening  = "<external_tool_image>"
	imageFenceClosing  = "</external_tool_image>"
	imageNotLoadedNote = "The image of %s could not be shown: %s. Use analyze_image on the file if you need to see it."
)

// ImageFiles resolves an image a tool result points at to a file, refusing one
// the user does not own.
type ImageFiles func(ctx context.Context, userID int64, reference string) (string, error)

type toolImage struct{ tool, callID, reference string }

func toolImagesHeader() string { return prompts.Render("runtime/tool_images.md", nil) }

func isToolImages(m llm.Message) bool {
	parts, ok := m.Content.([]any)
	return ok && m.Role == "user" && len(parts) > 0 && dyn.Str(dyn.Get(parts[0], "text")) == toolImagesHeader()
}

// showToolImages appends the images of a tool round to the transcript. It must
// run after every result of the round is in place.
func (s *Session) showToolImages(ctx context.Context, images []toolImage) {
	if s.Env.ImageFiles == nil || len(images) == 0 {
		return
	}
	if extra := len(images) - maxImagesPerRound; extra > 0 {
		images = images[extra:]
	}
	parts := []any{textPart(toolImagesHeader())}
	for _, img := range images {
		label := img.tool + " (" + img.callID + ")"
		mime, data, err := s.loadImage(ctx, img.reference)
		if err != nil {
			parts = append(parts, textPart(fmt.Sprintf(imageNotLoadedNote, label, err)))
			continue
		}
		parts = append(parts, textPart("From "+label+":\n"+imageFenceOpening), ImagePart(mime, data), textPart(imageFenceClosing))
	}
	s.Messages = append(s.Messages, llm.Message{Role: "user", Content: parts})
	s.dropOldImages()
}

func (s *Session) loadImage(ctx context.Context, reference string) (mime string, data []byte, err error) {
	path, err := s.Env.ImageFiles(ctx, s.UserID, reference)
	if err != nil {
		return "", nil, errors.New("its file is not available")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", nil, errors.New("its file is not available")
	}
	defer file.Close()
	data, err = io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil {
		return "", nil, errors.New("its file could not be read")
	}
	if len(data) > maxImageBytes {
		return "", nil, errors.New("it is too large to send")
	}
	mime = http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/gif":
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return "", nil, errors.New("it is not a readable image")
		}
		if config.Width > maxImageSide || config.Height > maxImageSide {
			return "", nil, errors.New("it has too many pixels to send")
		}
	case "image/webp":
	default:
		return "", nil, errors.New("it is not an image a model reads")
	}
	return mime, data, nil
}

// dropOldImages bounds how many tool images the transcript carries. The newest
// round is never touched.
func (s *Session) dropOldImages() {
	counts := make([]int, len(s.Messages))
	total := 0
	for i, m := range s.Messages {
		if isToolImages(m) {
			_, counts[i] = ReplaceImageParts(m.Content, "")
			total += counts[i]
		}
	}
	if total <= maxImagesInView {
		return
	}
	for i := 0; i < len(s.Messages)-1 && total > imagesKept; i++ {
		if counts[i] > 0 {
			s.Messages[i].Content, _ = ReplaceImageParts(s.Messages[i].Content, imageDroppedNote)
			total -= counts[i]
		}
	}
	// What is gone from view may be captured again without counting as a repeat.
	s.Repetition.NoteCompaction()
}

// readableMessages is the transcript as the current model can take it: without
// the tool images when it reads none. The transcript itself keeps them, so a
// later model that does read images sees them again.
func (s *Session) readableMessages(messages []llm.Message) []llm.Message {
	if !s.imageless() {
		return messages
	}
	out := slices.Clone(messages)
	for i, m := range out {
		if isToolImages(m) {
			out[i].Content, _ = ReplaceImageParts(m.Content, imageNotShownNote)
		}
	}
	return out
}

func (s *Session) imageless() bool {
	return s.Model.TextOnly || s.refusedImages[s.Model.SelectionID]
}

// retryWithoutImages handles a model the catalog says nothing about that turns
// down a request carrying tool images: it is taken to read none for the rest of
// the run, and the same turn is asked again without them.
func (s *Session) retryWithoutImages(err error) bool {
	e := llm.AsError(err)
	if e == nil || s.imageless() {
		return false
	}
	switch e.Status {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusRequestEntityTooLarge,
		http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity:
	default:
		return false
	}
	if !slices.ContainsFunc(s.Messages, func(m llm.Message) bool {
		if !isToolImages(m) {
			return false
		}
		_, n := ReplaceImageParts(m.Content, "")
		return n > 0
	}) {
		return false
	}
	if s.refusedImages == nil {
		s.refusedImages = map[string]bool{}
	}
	s.refusedImages[s.Model.SelectionID] = true
	return true
}
