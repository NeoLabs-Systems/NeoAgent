package agent

import (
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func TestToolImagesReachTheModelAndStayOutOfTheDatabase(t *testing.T) {
	shot := filepath.Join(t.TempDir(), "shot.png")
	file, err := os.Create(shot)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	st := newStack(t,
		llm.Event{ToolCalls: []llm.ToolCall{toolCall("c1", "browser_screenshot", map[string]any{})}},
		llm.Event{Content: "Seen."},
	)
	st.backend.handle = map[string]func(context.Context, *ai.Session, ai.Call) (any, error){
		"browser_screenshot": func(context.Context, *ai.Session, ai.Call) (any, error) {
			return map[string]any{"screenshotPath": "/api/artifacts/a1/content"}, nil
		},
	}
	st.engine.deps.ImageFiles = func(context.Context, int64, string) (string, error) { return shot, nil }
	if _, err := st.engine.Run(context.Background(), 1, "Look", Options{RunID: "run-1", CaptureContent: true}); err != nil {
		t.Fatal(err)
	}

	images := 0
	for _, m := range st.provider.seen[1] {
		_, n := ai.ReplaceImageParts(m.Content, "")
		images += n
	}
	if images != 1 {
		t.Fatalf("images in the second request: %d", images)
	}
	captures := st.scalar(t, `SELECT group_concat(payload_json, '') FROM agent_run_captures WHERE run_id = 'run-1'`)
	if !strings.Contains(captures, "[image]") {
		t.Fatal("the image turn was not captured")
	}
	for name, stored := range map[string]string{
		"captures": captures,
		"steps":    st.scalar(t, `SELECT group_concat(COALESCE(result, ''), '') FROM agent_steps WHERE run_id = 'run-1'`),
		"events":   st.scalar(t, `SELECT group_concat(payload_json, '') FROM agent_run_events WHERE run_id = 'run-1'`),
	} {
		if strings.Contains(stored, ";base64,") {
			t.Errorf("base64 in %s", name)
		}
	}
}
