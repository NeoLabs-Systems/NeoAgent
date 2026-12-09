package runtime

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/daytona"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

// RequestGuest implements computer by mapping the guest's workspace endpoints
// onto the sandbox's toolbox, as the local backend maps them onto the
// companion.
func (b *DaytonaBackend) RequestGuest(ctx context.Context, key, method, rawPath string, body any, _ RequestOptions) (*Object, error) {
	u, err := url.Parse(rawPath)
	if err != nil {
		u = &url.URL{Path: rawPath}
	}
	method = strings.ToUpper(method)
	if u.Path == "/health" {
		return obj("status", "ok", "provider", ProviderDaytona), nil
	}
	box, err := b.ready(ctx, key)
	if err != nil {
		return nil, err
	}
	payload, _ := body.(map[string]any)
	q := u.Query()
	switch {
	case u.Path == "/workspace/files" && method == http.MethodGet:
		return box.list(ctx, q.Get("path"))
	case u.Path == "/workspace/files/content" && method == http.MethodGet:
		return box.read(ctx, q.Get("path"), false)
	case u.Path == "/workspace/files/download" && method == http.MethodGet:
		return box.read(ctx, q.Get("path"), true)
	case u.Path == "/workspace/files/content" && method == http.MethodPut:
		return box.write(ctx, payload)
	case u.Path == "/workspace/search" && method == http.MethodPost:
		return box.search(ctx, payload)
	}
	return nil, &CodedError{Message: "Unsupported Daytona sandbox request: " + method + " " + u.Path, Code: "DAYTONA_REQUEST_UNSUPPORTED", Status: 400}
}

func notExists(err error) error {
	if daytona.IsNotFound(err) {
		return &CodedError{Message: guestproto.PathNotExists, Code: "PATH_NOT_FOUND", Status: 404}
	}
	return err
}

func (s sandboxBox) list(ctx context.Context, dir string) (*Object, error) {
	abs := s.abs(dir)
	files, err := s.tb.List(ctx, abs)
	if err != nil {
		return nil, notExists(err)
	}
	sort.SliceStable(files, func(i, j int) bool {
		if files[i].IsDir != files[j].IsDir {
			return files[i].IsDir
		}
		return files[i].Name < files[j].Name
	})
	if len(files) > 1000 {
		files = files[:1000]
	}
	entries := make([]any, 0, len(files))
	for _, f := range files {
		kind := "file"
		if f.IsDir {
			kind = "directory"
		}
		entry := obj("name", f.Name, "path", s.rel(path.Join(abs, f.Name)), "type", kind, "modifiedAt", f.Modified())
		if !f.IsDir {
			entry.Set("size", int64(f.Size))
		}
		entries = append(entries, entry)
	}
	return obj("path", s.rel(abs), "entries", entries), nil
}

func (s sandboxBox) read(ctx context.Context, file string, binary bool) (*Object, error) {
	abs := s.abs(file)
	data, err := s.tb.Download(ctx, abs)
	if err != nil {
		return nil, notExists(err)
	}
	if binary {
		return obj("path", s.rel(abs), "filename", path.Base(abs), "contentType", "application/octet-stream",
			"encoding", "base64", "content", base64.StdEncoding.EncodeToString(data), "size", len(data)), nil
	}
	return obj("path", s.rel(abs), "content", string(data), "size", len(data)), nil
}

func (s sandboxBox) write(ctx context.Context, payload map[string]any) (*Object, error) {
	file, _ := payload["path"].(string)
	if strings.TrimSpace(file) == "" {
		return nil, &CodedError{Message: "path is required.", Code: "INVALID_PATH", Status: 400}
	}
	var content []byte
	if enc, _ := payload["encoding"].(string); enc == "base64" {
		text, _ := payload["content"].(string)
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
		if err != nil {
			return nil, &CodedError{Message: "content is not valid base64.", Code: "INVALID_CONTENT", Status: 400}
		}
		content = decoded
	} else {
		content = []byte(guestproto.CoerceWritableText(payload["content"]))
	}
	abs := s.abs(file)
	if err := s.tb.Upload(ctx, abs, content); err != nil {
		return nil, err
	}
	return obj("success", true, "path", s.rel(abs)), nil
}

// search answers the guest's search with grep or find run in the sandbox:
// a content query gives matching lines, a file name matching files.
func (s sandboxBox) search(ctx context.Context, payload map[string]any) (*Object, error) {
	start, _ := payload["path"].(string)
	if start == "" {
		start = "."
	}
	root := s.abs(start)
	query, _ := payload["query"].(string)
	query = strings.TrimSpace(query)
	name, _ := payload["glob"].(string)
	if name == "" {
		name, _ = payload["filename"].(string)
	}
	name = strings.ReplaceAll(strings.TrimSpace(name), "*", "")
	limit := 100
	if n, ok := payload["maxResults"].(float64); ok && n >= 1 {
		limit = min(500, int(n))
	}
	const skip = `-not -path '*/.git/*' -not -path '*/node_modules/*' -not -path '*/.cache/*'`
	files := "find . -type f " + skip
	if name != "" {
		files += " -iname " + daytona.Quote("*"+name+"*")
	}
	var script string
	if query == "" {
		script = files + " | head -n " + strconv.Itoa(limit) + ` | while IFS= read -r f; do printf '%s\t%s\n' "$(wc -c < "$f" | tr -d ' ')" "$f"; done`
	} else {
		script = files + " -size -2M -exec grep -nIHF -e " + daytona.Quote(query) + " -- {} + | head -n " + strconv.Itoa(limit)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	res, err := s.tb.Execute(ctx, "sh -c "+daytona.Quote(script), root, time.Minute, nil)
	if err != nil {
		return nil, err
	}
	results := []any{}
	for _, line := range strings.Split(strings.TrimRight(res.Output, "\n"), "\n") {
		if line == "" {
			continue
		}
		if query == "" {
			size, file, ok := strings.Cut(line, "\t")
			if !ok {
				continue
			}
			n, _ := strconv.ParseInt(size, 10, 64)
			results = append(results, obj("path", s.rel(path.Join(root, strings.TrimPrefix(file, "./"))), "size", n))
			continue
		}
		file, rest, ok := strings.Cut(line, ":")
		lineNo, text, ok2 := strings.Cut(rest, ":")
		n, err := strconv.Atoi(lineNo)
		if !ok || !ok2 || err != nil {
			continue
		}
		if len(text) > 500 {
			text = text[:500]
		}
		results = append(results, obj("path", s.rel(path.Join(root, strings.TrimPrefix(file, "./"))), "line", n, "text", text))
	}
	return obj("results", results, "truncated", len(results) >= limit), nil
}
