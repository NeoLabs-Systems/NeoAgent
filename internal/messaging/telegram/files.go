package telegram

import (
	"context"
	"image"
	_ "image/jpeg" // photo dimensions
	_ "image/png"  // photo dimensions
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// Telegram's limits on a caption and on what it accepts as a photo.
const (
	captionLimit   = 1024
	photoMaxBytes  = 10 << 20
	photoMaxSides  = 10000 // width plus height
	photoMaxAspect = 20
)

var _ messaging.FileSender = (*Platform)(nil)

// SendFile sends an image as a photo and anything else as a document. A text
// too long for a caption follows as its own message.
func (p *Platform) SendFile(ctx context.Context, to, content, file string, opts messaging.SendOptions) (messaging.SendResult, error) {
	b, err := p.sender()
	if err != nil {
		return messaging.SendResult{}, err
	}
	f, err := os.Open(file)
	if err != nil {
		return messaging.SendResult{}, err
	}
	defer f.Close()
	photo, err := fitsPhoto(f)
	if err != nil {
		return messaging.SendResult{}, err
	}
	caption, rest := content, ""
	if len(utf16.Encode([]rune(content))) > captionLimit {
		caption, rest = "", content
	}
	chat, topic := address(to)
	upload := &models.InputFileUpload{Filename: filepath.Base(file), Data: f}
	var sent *models.Message
	if photo {
		sent, err = b.SendPhoto(ctx, &bot.SendPhotoParams{ChatID: chat, MessageThreadID: topic, Photo: upload, Caption: caption})
	} else {
		sent, err = b.SendDocument(ctx, &bot.SendDocumentParams{ChatID: chat, MessageThreadID: topic, Document: upload, Caption: caption})
	}
	if err != nil {
		return messaging.SendResult{}, err
	}
	label := caption
	if label == "" {
		label = "[file: " + filepath.Base(file) + "]"
	}
	result := p.delivered(to, label, sent)
	if rest != "" {
		if _, err := p.SendMessage(ctx, to, rest, opts); err != nil {
			return messaging.SendResult{}, &messaging.SendError{Msg: "The file arrived, but its text did not: " + err.Error(), Ambiguous: true}
		}
	}
	return result, nil
}

// fitsPhoto reports whether Telegram takes the file as a photo; a larger or
// very long image, such as a full-page screenshot, only goes as a document.
// It leaves the file at its start.
func fitsPhoto(f *os.File) (bool, error) {
	switch strings.ToLower(filepath.Ext(f.Name())) {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return false, nil
	}
	info, err := f.Stat()
	if err != nil {
		return false, err
	}
	if info.Size() > photoMaxBytes {
		return false, nil
	}
	// A format the standard library cannot measure (WebP) is left to Telegram.
	size, _, err := image.DecodeConfig(f)
	if _, seek := f.Seek(0, io.SeekStart); seek != nil {
		return false, seek
	}
	if err != nil {
		return true, nil
	}
	short, long := min(size.Width, size.Height), max(size.Width, size.Height)
	return size.Width+size.Height <= photoMaxSides && long <= photoMaxAspect*short, nil
}
