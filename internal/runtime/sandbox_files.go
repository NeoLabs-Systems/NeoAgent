package runtime

import (
	"context"
	"encoding/base64"
	"math"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
)

const (
	sandboxMaxEntries = 1000
	// noFolder is what the file scripts print for a folder that is not there.
	noFolder = "neoagent-no-folder"
)

// RequestGuest implements computer by mapping the guest's workspace endpoints
// onto the sandbox, as the local backend maps them onto the companion.
func (b *SandboxBackend) RequestGuest(ctx context.Context, key, method, rawPath string, body any, _ RequestOptions) (*Object, error) {
	u, err := url.Parse(rawPath)
	if err != nil {
		u = &url.URL{Path: rawPath}
	}
	payload, _ := body.(map[string]any)
	q := u.Query()
	var do func(box sandboxBox) (*Object, error)
	switch method = strings.ToUpper(method); {
	case u.Path == "/health":
		return obj("status", "ok", "provider", ProviderSandbox), nil
	case u.Path == "/workspace/files" && method == http.MethodGet:
		do = func(box sandboxBox) (*Object, error) { return box.list(ctx, q.Get("path")) }
	case u.Path == "/workspace/files/content" && method == http.MethodGet:
		do = func(box sandboxBox) (*Object, error) { return box.read(ctx, q.Get("path"), false) }
	case u.Path == "/workspace/files/download" && method == http.MethodGet:
		do = func(box sandboxBox) (*Object, error) { return box.read(ctx, q.Get("path"), true) }
	case u.Path == "/workspace/files/content" && method == http.MethodPut:
		do = func(box sandboxBox) (*Object, error) { return box.write(ctx, payload) }
	case u.Path == "/workspace/search" && method == http.MethodPost:
		do = func(box sandboxBox) (*Object, error) { return box.search(ctx, payload) }
	default:
		return nil, &CodedError{Message: "Unsupported sandbox request: " + method + " " + u.Path, Code: "SANDBOX_REQUEST_UNSUPPORTED", Status: 400}
	}
	var out *Object
	err = b.use(ctx, key, func(box sandboxBox) (err error) {
		out, err = do(box)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// inFolder runs script in dir and returns the lines it printed.
func (s sandboxBox) inFolder(ctx context.Context, dir, script string) ([]string, error) {
	out, err := s.sh(ctx, "cd "+shellQuote(dir)+" 2>/dev/null || { echo "+noFolder+"; exit; }\n"+script, time.Minute)
	if err != nil {
		return nil, err
	}
	if out = strings.TrimRight(out, "\n"); out == "" {
		return nil, nil
	}
	if out == noFolder {
		return nil, neorouter.ErrSandboxFileNotFound
	}
	return strings.Split(out, "\n"), nil
}

func (s sandboxBox) list(ctx context.Context, dir string) (*Object, error) {
	abs := s.abs(dir)
	// Kind, size, change time and name of every entry.
	lines, err := s.inFolder(ctx, abs, `find . -mindepth 1 -maxdepth 1 -exec stat -L -c '%F|%s|%Y|%n' {} + 2>/dev/null`)
	if err != nil {
		return nil, err
	}
	type file struct {
		name     string
		dir      bool
		size     int64
		modified time.Time
	}
	files := make([]file, 0, len(lines))
	for _, line := range lines {
		f := strings.SplitN(line, "|", 4)
		if len(f) != 4 {
			continue
		}
		size, _ := strconv.ParseInt(f[1], 10, 64)
		changed, _ := strconv.ParseInt(f[2], 10, 64)
		files = append(files, file{strings.TrimPrefix(f[3], "./"), f[0] == "directory", size, time.Unix(changed, 0)})
	}
	sort.Slice(files, func(i, j int) bool {
		if files[i].dir != files[j].dir {
			return files[i].dir
		}
		return files[i].name < files[j].name
	})
	entries := make([]any, 0, len(files))
	for _, f := range files[:min(len(files), sandboxMaxEntries)] {
		kind := "file"
		if f.dir {
			kind = "directory"
		}
		entry := obj("name", f.name, "path", s.rel(path.Join(abs, f.name)), "type", kind, "modifiedAt", isoTime(f.modified))
		if !f.dir {
			entry.Set("size", f.size)
		}
		entries = append(entries, entry)
	}
	return obj("path", s.rel(abs), "entries", entries), nil
}

func (s sandboxBox) read(ctx context.Context, file string, binary bool) (*Object, error) {
	abs := s.abs(file)
	data, err := s.client.ReadFile(ctx, s.id, abs)
	if err != nil {
		return nil, err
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
	content := []byte(guestproto.CoerceWritableText(payload["content"]))
	if enc, _ := payload["encoding"].(string); enc == "base64" {
		text, _ := payload["content"].(string)
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
		if err != nil {
			return nil, &CodedError{Message: "content is not valid base64.", Code: "INVALID_CONTENT", Status: 400}
		}
		content = decoded
	}
	abs := s.abs(file)
	// Not every sandbox provider makes the folders of a new file.
	if dir := path.Dir(abs); dir != s.workspace {
		if _, err := s.sh(ctx, "mkdir -p "+shellQuote(dir), 30*time.Second); err != nil {
			return nil, err
		}
	}
	if err := s.client.WriteFile(ctx, s.id, abs, content); err != nil {
		return nil, err
	}
	return obj("success", true, "path", s.rel(abs)), nil
}

// search answers the guest's search with grep or find run in the sandbox:
// a content query gives matching lines, a file name matching files.
func (s sandboxBox) search(ctx context.Context, payload map[string]any) (*Object, error) {
	start, _ := payload["path"].(string)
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
	if within, ok := payload["changedWithin"].(float64); ok && within > 0 {
		return s.changed(ctx, root, within, limit)
	}
	files := `find . -type f -not -path '*/.git/*' -not -path '*/node_modules/*' -not -path '*/.cache/*'`
	if name != "" {
		files += " -iname " + shellQuote("*"+name+"*")
	}
	first := " 2>/dev/null | head -n " + strconv.Itoa(limit)
	script := files + " -size -2048k -exec grep -nIHF -e " + shellQuote(query) + " -- {} +" + first
	if query == "" {
		script = files + first + ` | while IFS= read -r f; do printf '%s:%s\n' "$(wc -c <"$f" | tr -d ' ')" "$f"; done`
	}
	lines, err := s.inFolder(ctx, root, script)
	if err != nil {
		return nil, err
	}
	found := func(file string) string { return s.rel(path.Join(root, file)) }
	results := []any{}
	for _, line := range lines {
		if query == "" {
			size, file, _ := strings.Cut(line, ":")
			if n, err := strconv.ParseInt(size, 10, 64); err == nil {
				results = append(results, obj("path", found(file), "size", n))
			}
			continue
		}
		file, rest, _ := strings.Cut(line, ":")
		at, text, ok := strings.Cut(rest, ":")
		n, err := strconv.Atoi(at)
		if !ok || err != nil {
			continue
		}
		if len(text) > 500 {
			text = strings.ToValidUTF8(text[:500], "")
		}
		results = append(results, obj("path", found(file), "line", n, "text", text))
	}
	return obj("results", results, "truncated", len(results) >= limit), nil
}

// changed lists the files under root that changed in the last so many seconds,
// by the clock of the sandbox. find only knows whole minutes, so it gives some
// more to choose from.
func (s sandboxBox) changed(ctx context.Context, root string, within float64, limit int) (*Object, error) {
	lines, err := s.inFolder(ctx, root, `date +%s; find . -type f -not -path '*/.*' -not -path '*/node_modules/*' -cmin -`+strconv.Itoa(int(math.Ceil(within/60))+1)+
		` -exec stat -c '%Z|%s|%n' {} + 2>/dev/null`)
	if err != nil || len(lines) == 0 {
		return nil, err
	}
	now, _ := strconv.ParseFloat(lines[0], 64)
	results := []any{}
	for _, line := range lines[1:] {
		f := strings.SplitN(line, "|", 3)
		if len(f) != 3 || len(results) == limit {
			continue
		}
		at, _ := strconv.ParseInt(f[0], 10, 64)
		size, _ := strconv.ParseInt(f[1], 10, 64)
		if float64(at) >= now-within {
			results = append(results, obj("path", s.rel(path.Join(root, f[2])), "size", size, "modifiedAt", isoTime(time.Unix(at, 0))))
		}
	}
	return obj("results", results, "truncated", len(results) == limit), nil
}
