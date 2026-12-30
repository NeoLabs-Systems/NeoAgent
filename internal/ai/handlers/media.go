package handlers

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/files"
)

var mediaHandlers = map[string]handler{
	"generate_image":   generateImage,
	"generate_table":   generateTable,
	"generate_graph":   generateGraph,
	"analyze_image":    analyzeImage,
	"transcribe_audio": transcribeAudio,
	"generate_speech":  generateSpeech,
	"ocr_extract":      ocrExtract,
}

func generateImage(ctx context.Context, c *call) (any, error) {
	if c.b.d.Artifacts == nil {
		return errResult("Artifact storage is unavailable."), nil
	}
	n := jsNumber(c.args["n"])
	if math.IsNaN(n) || n == 0 {
		n = 1
	}
	count := int(math.Min(n, 4))
	prompt := str(c.args["prompt"])
	var images []string
	served := false
	var err error
	if c.b.d.Router != nil {
		images, served, err = c.b.d.Router.GenerateImages(ctx, c.run.UserID, c.run.AgentID, prompt, count)
	}
	if err == nil && !served {
		if c.b.d.Media == nil {
			err = errors.New("Image generation is unavailable.")
		} else {
			images, err = c.b.d.Media.GenerateImagesXAI(ctx, prompt, count)
		}
	}
	if err != nil {
		return failure(ctx, err)
	}
	if len(images) == 0 {
		return errResult("The image provider returned no images."), nil
	}
	// Check the entire response before creating artifacts: a bad image in a
	// batch should not leave an unreported file behind.
	files := make([]NewArtifact, 0, len(images))
	for _, b64 := range images {
		content, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return failure(ctx, err)
		}
		mime := http.DetectContentType(content)
		var ext string
		switch mime {
		case "image/png":
			ext = "png"
		case "image/jpeg":
			ext = "jpg"
		case "image/webp":
			ext = "webp"
		case "image/gif":
			ext = "gif"
		default:
			return errResult("The image provider did not return a supported image."), nil
		}
		files = append(files, NewArtifact{Kind: "generated-image", Name: pictureName(prompt, ext), FilenameBase: "generated-image", Extension: ext, ContentType: mime, Content: content})
	}
	artifacts := []any{}
	paths := []any{}
	for _, file := range files {
		stored, err := c.b.d.Artifacts.CreateBuffer(ctx, c.run.UserID, file)
		if err != nil {
			return failure(ctx, err)
		}
		artifacts = append(artifacts, dyn.Ordered{{Key: "artifactId", Value: stored.ArtifactID}, {Key: "path", Value: stored.URL}})
		paths = append(paths, stored.URL)
	}
	return dyn.Ordered{
		{Key: "success", Value: true},
		{Key: "artifacts", Value: artifacts},
		{Key: "paths", Value: paths},
		{Key: "count", Value: len(artifacts)},
		{Key: "message", Value: fmt.Sprintf("Generated %d image(s). Use send_message with media_path to share.", len(artifacts))},
	}, nil
}

// pictureName is the beginning of what the picture was to show, so the user
// recognizes it in a list.
func pictureName(prompt, ext string) string {
	var name strings.Builder
	for _, word := range strings.FieldsFunc(prompt, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' }) {
		if lenUTF16(name.String())+lenUTF16(word) > 50 {
			break
		}
		if name.Len() > 0 {
			name.WriteByte(' ')
		}
		name.WriteString(word)
	}
	if name.Len() == 0 {
		return ""
	}
	return name.String() + "." + ext
}

func generateTable(_ context.Context, c *call) (any, error) {
	return dyn.Ordered{{Key: "result", Value: c.args["markdown_table"]}, {Key: "instruction", Value: "Table generated. Please output this table directly to the user in your next message."}}, nil
}

func generateGraph(_ context.Context, c *call) (any, error) {
	return dyn.Ordered{{Key: "result", Value: "```mermaid\n" + jsText(c.args["mermaid_code"]) + "\n```"}, {Key: "instruction", Value: "Graph generated. Please output this mermaid block directly to the user in your next message."}}, nil
}

func (c *call) resolveUserFile(ctx context.Context, reference any, label string) (string, error) {
	return ResolveUserFile(ctx, c.b.d.Artifacts, c.b.d.Workspace, c.run.UserID, reference, label)
}

// ResolveUserFile maps a workspace path, owned artifact id or artifact URL to
// a host file (files/user_file_access.js).
func ResolveUserFile(ctx context.Context, store Artifacts, ws Workspace, userID int64, reference any, label string) (string, error) {
	var refs files.ArtifactStore
	if store != nil {
		refs = artifactRefs{ctx: ctx, store: store}
	}
	var paths files.Workspace
	if ws != nil {
		paths = workspaceRefs{ws: ws}
	}
	return files.ResolveReference(userID, dyn.Str(reference), refs, paths, label)
}

type artifactRefs struct {
	ctx   context.Context
	store Artifacts
}

func (a artifactRefs) StoragePath(userID int64, id string) (string, bool) {
	path, _, ok, err := a.store.StoragePath(a.ctx, userID, id)
	return path, ok && err == nil
}

func (a artifactRefs) StoragePathByFile(userID int64, reference string) (string, bool) {
	path, ok, err := a.store.ByStoragePath(a.ctx, userID, reference)
	return path, ok && err == nil
}

type workspaceRefs struct{ ws Workspace }

func (w workspaceRefs) ResolvePath(userKey, candidate, label string) (string, error) {
	id, err := strconv.ParseInt(userKey, 10, 64)
	if err != nil {
		return "", err
	}
	return w.ws.ResolvePath(id, candidate, label)
}

func analyzeImage(ctx context.Context, c *call) (any, error) {
	path, err := c.resolveUserFile(ctx, c.args["image_path"], "Image")
	if err != nil {
		return failure(ctx, err)
	}
	if c.b.d.Media == nil {
		return errResult("No vision-capable model is currently available in the live provider catalogs."), nil
	}
	question := orString(c.args["question"], "Describe this image in detail.")
	result, err := c.b.d.Media.AnalyzeImage(ctx, c.run.UserID, c.run.AgentID, path, question)
	if err != nil {
		return failure(ctx, err)
	}
	return result, nil
}

func transcribeAudio(ctx context.Context, c *call) (any, error) {
	path, err := c.resolveUserFile(ctx, c.args["audio_path"], "Audio")
	if err != nil {
		return failure(ctx, err)
	}
	if c.b.d.Media == nil {
		return errResult("Speech-to-text is unavailable."), nil
	}
	transcript, err := c.b.d.Media.Transcribe(ctx, c.run.UserID, c.run.AgentID, path)
	if err != nil {
		return failure(ctx, err)
	}
	return dyn.Map{"transcript": transcript}, nil
}

// generateSpeech stores spoken text as an audio file. Sending it is
// send_message's job, as for generated images.
func generateSpeech(ctx context.Context, c *call) (any, error) {
	text := strings.TrimSpace(str(c.args["text"]))
	if text == "" {
		return errResult("text is required."), nil
	}
	if c.b.d.Artifacts == nil {
		return errResult("Artifact storage is unavailable."), nil
	}
	if c.b.d.Media == nil {
		return errResult("Text-to-speech is unavailable."), nil
	}
	clip, err := c.b.d.Media.Speak(ctx, c.run.UserID, c.run.AgentID, text, strings.TrimSpace(str(c.args["voice"])))
	if err != nil {
		return failure(ctx, err)
	}
	stored, err := c.b.d.Artifacts.CreateBuffer(ctx, c.run.UserID, NewArtifact{
		Kind: "generated-speech", FilenameBase: "voice-message", Extension: clip.Extension, ContentType: clip.ContentType, Content: clip.Audio,
	})
	if err != nil {
		return failure(ctx, err)
	}
	return dyn.Ordered{
		{Key: "success", Value: true},
		{Key: "artifactId", Value: stored.ArtifactID},
		{Key: "path", Value: stored.URL},
		{Key: "message", Value: "Generated the voice message. Use send_message with media_path to send it."},
	}, nil
}

func ocrExtract(ctx context.Context, c *call) (any, error) {
	path, err := c.resolveUserFile(ctx, c.args["image_path"], "OCR image")
	if err != nil {
		return failure(ctx, err)
	}
	if c.b.d.Media == nil {
		return errResult("OCR is unavailable."), nil
	}
	text, confidence, err := c.b.d.Media.OCR(ctx, path)
	if err != nil {
		return failure(ctx, err)
	}
	return dyn.Ordered{{Key: "text", Value: text}, {Key: "confidence", Value: confidence}}, nil
}
