package ai

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

// screenshotRig is a loop whose screenshot tools point at a real image file.
func screenshotRig(t *testing.T, script []turn) *rig {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shot.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	shot := fixedResult(dyn.Map{"screenshotPath": "/api/artifacts/a1/content"})
	r := newRig(t, script, map[string]func(dyn.Map) any{"browser_screenshot": shot, "browser_click": shot})
	r.session.Env.ImageFiles = func(_ context.Context, userID int64, reference string) (string, error) {
		if userID != 1 || reference != "/api/artifacts/a1/content" {
			return "", errors.New("not yours")
		}
		return path, nil
	}
	return r
}

func imagesIn(messages []llm.Message) int {
	total := 0
	for _, m := range messages {
		_, n := ReplaceImageParts(m.Content, "")
		total += n
	}
	return total
}

func screenshot() turn { return call("browser_screenshot", dyn.Map{}) }

func TestScreenshotReachesTheModelBehindAllResults(t *testing.T) {
	both := turn{tools: []scriptedCall{{"browser_screenshot", dyn.Map{}}, {"browser_click", dyn.Map{"selector": "#go"}}}}
	r := screenshotRig(t, []turn{both, say("done")})
	r.run(t)

	sent := r.provider.requests[1].messages
	at := -1
	for i, m := range sent {
		if isToolImages(m) {
			at = i
		}
	}
	// A click returns a screenshot too, but nobody asked to look at it.
	if at < 2 || imagesIn(sent) != 1 {
		t.Fatalf("expected one image, got %d at %d", imagesIn(sent), at)
	}
	if sent[at-1].Role != "tool" || sent[at-2].Role != "tool" {
		t.Fatalf("the image turn does not follow all results: %s, %s", sent[at-2].Role, sent[at-1].Role)
	}
	for _, m := range sent[:at] {
		if m.Role == "tool" && strings.Contains(dyn.Stringify(m.Content), "base64") {
			t.Fatal("base64 in a tool result")
		}
	}
	mime, _, ok := llm.ImagePart(sent[at].Content.([]any)[2])
	if !ok || mime != "image/png" {
		t.Fatalf("image part: %q %v", mime, ok)
	}
}

func TestTextOnlyModelGetsNoImage(t *testing.T) {
	r := screenshotRig(t, []turn{screenshot(), say("done")})
	r.session.Model.TextOnly = true
	r.run(t)

	sent := r.provider.requests[1].messages
	if imagesIn(sent) != 0 || !strings.Contains(dyn.Stringify(sent[len(sent)-1].Content), "analyze_image") {
		t.Fatalf("text-only request: %s", dyn.Stringify(sent[len(sent)-1].Content))
	}
	// The transcript keeps it for a model that can read it.
	if imagesIn(r.session.Messages) != 1 {
		t.Fatal("the image left the transcript")
	}
}

func TestModelThatRefusesImagesGoesOnWithoutThem(t *testing.T) {
	refusal := turn{err: &llm.Error{Status: 400, Message: "this model does not support image input"}}
	r := screenshotRig(t, []turn{screenshot(), refusal, say("done")})
	if got := r.run(t); got.Content != "done" {
		t.Fatalf("result: %+v", got)
	}
	if imagesIn(r.provider.requests[1].messages) != 1 || imagesIn(r.provider.requests[2].messages) != 0 {
		t.Fatal("the retry should drop the image")
	}
	if len(r.models.failed) != 0 {
		t.Fatalf("the refusal was counted against the model: %v", r.models.failed)
	}
}

func TestOldToolImagesAreDroppedInBatches(t *testing.T) {
	var script []turn
	for range maxImagesInView + 1 {
		script = append(script, screenshot())
	}
	r := screenshotRig(t, append(script, say("done")))
	r.run(t)

	requests := r.provider.requests
	if got := imagesIn(requests[maxImagesInView].messages); got != maxImagesInView {
		t.Fatalf("images before the limit: %d", got)
	}
	if got := imagesIn(requests[len(requests)-1].messages); got != imagesKept {
		t.Fatalf("images after the limit: %d", got)
	}
}

func TestImageThatCannotBeOpenedIsSaid(t *testing.T) {
	r := screenshotRig(t, []turn{screenshot(), say("done")})
	r.session.UserID = 2
	r.run(t)

	sent := r.provider.requests[1].messages
	if imagesIn(sent) != 0 || !strings.Contains(dyn.Stringify(sent[len(sent)-1].Content), "could not be shown") {
		t.Fatalf("request: %s", dyn.Stringify(sent[len(sent)-1].Content))
	}
}

func TestToolImagesAreNeitherTextNorAUserTurn(t *testing.T) {
	big := make([]byte, 200_000)
	images := llm.Message{Role: "user", Content: []any{textPart(toolImagesHeader()), ImagePart("image/png", big)}}

	if got := EstimateMessageTokens(images); got > imageTokens+200 {
		t.Fatalf("base64 counted as text: %d tokens", got)
	}
	if summary := SerializeForSummary([]llm.Message{images}); strings.Contains(summary, "base64") || !strings.HasPrefix(summary, "tool images") {
		t.Fatalf("summary: %.200s", summary)
	}
	messages := []llm.Message{
		{Role: "system", Content: "s"}, {Role: "user", Content: "old"}, {Role: "assistant", Content: "a"},
		{Role: "user", Content: "the request"}, {Role: "assistant", Content: "b"}, images, {Role: "assistant", Content: "c"},
	}
	cut := SelectTurnSafeCut(CutRequest{Messages: messages, TargetTokens: 100_000})
	for _, m := range cut.Retained {
		if m.Content == "the request" {
			return
		}
	}
	t.Fatalf("the cut lost the request: %+v", cut)
}
