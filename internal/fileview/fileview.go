// Package fileview shows files of agents and chats to the user's browser and
// apps: what type a file has by its name, small pictures for lists, and headers
// that keep a file from acting as part of the app.
package fileview

import (
	"io"
	"mime"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// types are those that the system may not know, or names differently.
var types = map[string]string{
	".avif": "image/avif", ".bmp": "image/bmp", ".gif": "image/gif", ".heic": "image/heic", ".ico": "image/x-icon", ".jpeg": "image/jpeg", ".jpg": "image/jpeg",
	".png": "image/png", ".svg": "image/svg+xml", ".tif": "image/tiff", ".tiff": "image/tiff", ".webp": "image/webp",
	".aac": "audio/aac", ".flac": "audio/flac", ".m4a": "audio/mp4", ".mp3": "audio/mpeg", ".ogg": "audio/ogg", ".opus": "audio/ogg", ".wav": "audio/wav",
	".mkv": "video/x-matroska", ".mov": "video/quicktime", ".mp4": "video/mp4", ".webm": "video/webm",
	".csv": "text/csv; charset=utf-8", ".htm": "text/html; charset=utf-8", ".html": "text/html; charset=utf-8", ".json": "application/json",
	".log": plainText, ".md": "text/markdown; charset=utf-8", ".txt": plainText, ".xml": "text/xml; charset=utf-8",
	".pdf": "application/pdf", ".zip": "application/zip",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
}

// written are the endings of files that are text to read, whatever else the
// system takes them for.
var written = strings.Fields(`.bat .c .cc .cfg .conf .cpp .cs .css .dart .diff .env .go .h .hpp .ini .java .js .jsx .kt .lua .mjs .patch .php .pl .ps1 .py .r
	.rb .rs .scss .sh .sql .svelte .swift .tex .toml .ts .tsx .vue .yaml .yml`)

const (
	unknown   = "application/octet-stream"
	plainText = "text/plain; charset=utf-8"
)

// TypeOf is the content type a file's name stands for.
func TypeOf(name string) string {
	ending := strings.ToLower(path.Ext(name))
	if t := types[ending]; t != "" {
		return t
	}
	if slices.Contains(written, ending) {
		return plainText
	}
	if t := mime.TypeByExtension(ending); t != "" {
		return t
	}
	return unknown
}

// File is a file to show.
type File struct {
	Name        string
	ContentType string // empty goes by the name
	ModTime     time.Time
	Content     io.ReadSeeker
}

// Serve answers with a file. ?width= asks for a picture no wider than that, and
// ?download=1 for something to save rather than to look at.
func Serve(w http.ResponseWriter, r *http.Request, f File) {
	if f.ContentType == "" {
		f.ContentType = TypeOf(f.Name)
	}
	q := r.URL.Query()
	if width, err := strconv.Atoi(q.Get("width")); err == nil && width > 0 && strings.HasPrefix(f.ContentType, "image/") {
		if small, contentType := smaller(f.Content, width); small != nil {
			f.Content, f.ContentType = small, contentType
		}
	}
	h := w.Header()
	h.Set("Content-Type", f.ContentType)
	if q.Get("download") == "1" {
		h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
	}
	if !harmless(f.ContentType) {
		// An agent or a stranger wrote it. Opened on this address, it must not run
		// as the app: no scripts, and an origin of its own.
		h.Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'unsafe-inline'; sandbox")
	}
	http.ServeContent(w, r, f.Name, f.ModTime, f.Content)
}

// harmless types are those a browser shows without running anything in them.
func harmless(contentType string) bool {
	t, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	switch kind, _, _ := strings.Cut(t, "/"); kind {
	case "image":
		return t != "image/svg+xml"
	case "audio", "video":
		return true
	}
	return t == "application/pdf" || t == "text/plain"
}
