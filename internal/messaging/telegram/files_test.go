package telegram

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

func writePNG(t *testing.T, name string, width, height int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSendFileSendsImagesAsPhotosAndTheRestAsDocuments(t *testing.T) {
	report := filepath.Join(t.TempDir(), "report.pdf")
	if err := os.WriteFile(report, []byte("%PDF"), 0o600); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("é", captionLimit+1)
	for _, c := range []struct {
		name, file, text, method, field, caption string
		texts                                    int
	}{
		{"image", writePNG(t, "chart.png", 40, 30), "look", "sendPhoto", "photo", "look", 0},
		{"document", report, "the report", "sendDocument", "document", "the report", 0},
		{"full page screenshot", writePNG(t, "page.png", 100, 4000), "", "sendDocument", "document", "", 0},
		{"text past the caption limit", writePNG(t, "long.png", 40, 30), long, "sendPhoto", "photo", "", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFakeAPI(t)
			p, _ := connect(t, f, openPolicy())
			res, err := p.SendFile(context.Background(), "dm_7", c.text, c.file, messaging.SendOptions{})
			if err != nil || res.MessageID != "4242" {
				t.Fatalf("send %+v %v", res, err)
			}
			files := f.called(c.method)
			if len(files) != 1 || files[0][c.field] != filepath.Base(c.file) || files[0]["chat_id"] != "7" {
				t.Fatalf("%s: %+v", c.method, files)
			}
			if got, _ := files[0]["caption"].(string); got != c.caption {
				t.Fatalf("caption %q", got)
			}
			texts := f.called("sendMessage")
			if len(texts) != c.texts || c.texts == 1 && texts[0]["text"] != c.text {
				t.Fatalf("texts %+v", texts)
			}
		})
	}
}

func TestSendFileWhoseTextFailsIsAmbiguous(t *testing.T) {
	f := newFakeAPI(t)
	p, _ := connect(t, f, openPolicy())
	f.refuseText = true
	_, err := p.SendFile(context.Background(), "dm_7", strings.Repeat("a", captionLimit+1), writePNG(t, "a.png", 4, 4), messaging.SendOptions{})
	var partial *messaging.SendError
	if !errors.As(err, &partial) || !partial.Ambiguous {
		t.Fatalf("%v", err)
	}
}
