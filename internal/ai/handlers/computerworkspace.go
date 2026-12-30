package handlers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

// ComputerWorkspace is the file service of the user's computer: every call goes to the computer's
// own workspace through its agent. When Local and UseLocal are set, plain file operations can be
// served directly from the server's confined per-user workspace without booting or downloading a
// cloud VM runtime. Resolve maps a path for tools that read files on this server (media, SynthID).
type ComputerWorkspace struct {
	Request  func(ctx context.Context, userID int64, method, path string, body any, deviceTarget string) (dyn.Map, error)
	Resolve  func(userID int64, path, label string) (string, error)
	Local    *workspace.Manager
	UseLocal func(userID int64, deviceTarget string) bool
}

// UsesLocal reports whether file operations for this user and target are
// served directly from the server workspace without a computer VM.
func (w *ComputerWorkspace) UsesLocal(userID int64, deviceTarget string) bool {
	return w != nil && w.Local != nil && w.UseLocal != nil && w.UseLocal(userID, deviceTarget)
}

func isCloudRuntimeUnavailable(err error) bool {
	if err == nil {
		return false
	}
	var coded interface{ ErrorCode() string }
	if errors.As(err, &coded) {
		switch coded.ErrorCode() {
		case "COMPUTER_RUNTIME_DOWNLOAD_FAILED", "COMPUTER_RUNTIME_UNAVAILABLE":
			return true
		}
	}
	msg := err.Error()
	return strings.Contains(msg, "cloud computer runtime could not be downloaded") ||
		strings.Contains(msg, "cloud computer runtime is unavailable") ||
		strings.Contains(msg, "Computer runtime is unavailable")
}

// Do sends one file request to wherever the workspace of a computer is.
func (w *ComputerWorkspace) Do(ctx context.Context, userID int64, method, reqPath string, body any, deviceTarget string) (dyn.Map, error) {
	if w.UsesLocal(userID, deviceTarget) {
		return w.requestLocal(userID, method, reqPath, body)
	}
	res, err := w.Request(ctx, userID, method, reqPath, body, deviceTarget)
	if err != nil && w.Local != nil && (deviceTarget == "" || deviceTarget == "cloud") && isCloudRuntimeUnavailable(err) {
		return w.requestLocal(userID, method, reqPath, body)
	}
	return res, err
}

func (w *ComputerWorkspace) requestLocal(userID int64, method, reqPath string, body any) (dyn.Map, error) {
	u, err := url.Parse(reqPath)
	if err != nil {
		u = &url.URL{Path: reqPath}
	}
	key := strconv.FormatInt(userID, 10)
	method = strings.ToUpper(method)
	payload, _ := body.(dyn.Map)
	if payload == nil {
		if m, ok := body.(map[string]any); ok {
			payload = dyn.Map(m)
		} else {
			payload = dyn.Map{}
		}
	}
	q := u.Query()
	var raw workspace.Obj
	switch {
	case u.Path == "/workspace/files" && method == http.MethodGet:
		raw, err = w.Local.ListDirectory(key, workspace.Options{"path": guestproto.FromWorkspacePath(q.Get("path"), ".")})
	case u.Path == "/workspace/files/content" && method == http.MethodGet:
		raw, err = w.Local.ReadFile(key, workspace.Options{"path": guestproto.FromWorkspacePath(q.Get("path"), "")})
		if errors.Is(err, fs.ErrNotExist) {
			return nil, errors.New(guestproto.PathNotExists)
		}
	case u.Path == "/workspace/files/content" && method == http.MethodPut:
		raw, err = w.Local.WriteFile(key, workspace.Options{"path": guestproto.FromWorkspacePath(str(payload["path"]), ""), "content": payload["content"]})
	case u.Path == "/workspace/files/download" && method == http.MethodGet:
		raw, err = w.Local.ReadFile(key, workspace.Options{"path": guestproto.FromWorkspacePath(q.Get("path"), ""), "encoding": "base64"})
		if errors.Is(err, fs.ErrNotExist) {
			return nil, errors.New(guestproto.PathNotExists)
		}
	case u.Path == "/workspace/search" && method == http.MethodPost:
		opts := workspace.Options{}
		for k, v := range payload {
			opts[k] = v
		}
		opts["path"] = guestproto.FromWorkspacePath(str(payload["path"]), ".")
		raw, err = w.Local.SearchFiles(key, opts)
	default:
		return nil, errorf("Unsupported local workspace request: %s %s", method, u.Path)
	}
	if err != nil {
		return nil, err
	}
	norm, err := normalize(raw)
	if err != nil {
		return nil, err
	}
	if m, ok := norm.(dyn.Map); ok {
		return m, nil
	}
	if m, ok := norm.(map[string]any); ok {
		return dyn.Map(m), nil
	}
	return dyn.Map{}, nil
}

var _ Workspace = (*ComputerWorkspace)(nil)

const workspaceReadCap = 20000

func (w *ComputerWorkspace) readContent(ctx context.Context, r FileRequest, path any) (dyn.Map, error) {
	result, err := w.Do(ctx, r.UserID, "GET", "/workspace/files/content?path="+url.QueryEscape(str(path)), nil, r.DeviceTarget)
	if err != nil {
		return nil, err
	}
	out := dyn.Map{}
	for k, v := range result {
		out[k] = v
	}
	out["content"] = guestproto.CoerceWritableText(result["content"])
	return out, nil
}

// readExact returns a file's text byte for byte, for a change that writes it
// back: the content route is for showing a file and is not exact for one that
// is not UTF-8.
func (w *ComputerWorkspace) readExact(ctx context.Context, r FileRequest) (string, error) {
	result, err := w.Do(ctx, r.UserID, "GET", "/workspace/files/download?path="+url.QueryEscape(str(r.Args["path"])), nil, r.DeviceTarget)
	if err != nil {
		return "", err
	}
	encoded, ok := result["content"].(string)
	if !ok {
		return "", errorf("The computer returned no content for this file.")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", errorf("The computer returned unreadable content for this file.")
	}
	if !utf8.Valid(data) {
		return "", errorf("This file is not UTF-8 text, so it cannot be changed as text.")
	}
	return string(data), nil
}

func pathOrNil(v any) any {
	if dyn.Truthy(v) {
		return v
	}
	return nil
}

func toGuestPath(v any) string { return guestproto.ToWorkspacePath(str(v)) }

func (w *ComputerWorkspace) ReadFile(ctx context.Context, r FileRequest) (dyn.Map, error) {
	result, err := w.readContent(ctx, r, r.Args["path"])
	if err != nil {
		return dyn.Map{"error": err.Error(), "path": pathOrNil(r.Args["path"])}, nil
	}
	content := dyn.String(result["content"])
	lines := strings.Split(content, "\n")
	start, end := 1.0, float64(len(lines))
	if v, ok := r.Args["start_line"]; ok && v != nil {
		start = jsNumber(v)
	}
	if v, ok := r.Args["end_line"]; ok && v != nil {
		end = jsNumber(v)
	}
	if !isInteger(start) || start < 1 || !isInteger(end) || end < start {
		return dyn.Map{"error": "Invalid line range.", "path": result["path"]}, nil
	}
	from, to := min(int(start)-1, len(lines)), min(int(end), len(lines))
	text := strings.Join(lines[from:to], "\n")
	if lenUTF16(text) > workspaceReadCap {
		text = sliceUTF16(text, workspaceReadCap) + "\n...[truncated]"
	}
	size := jsNumber(result["size"])
	if math.IsNaN(size) || size == 0 {
		size = float64(len(strings.Join(lines[from:to], "\n")))
	}
	return dyn.Map{
		"path":       toGuestPath(result["path"]),
		"content":    text,
		"byteSize":   size,
		"totalLines": len(lines),
		"rangeShown": []any{start, math.Min(end, float64(len(lines)))},
	}, nil
}

func (w *ComputerWorkspace) write(ctx context.Context, r FileRequest, path any, content string) (dyn.Map, error) {
	result, err := w.Do(ctx, r.UserID, "PUT", "/workspace/files/content", dyn.Map{"path": path, "content": content}, r.DeviceTarget)
	if err != nil {
		return dyn.Map{"success": false, "error": err.Error(), "path": pathOrNil(path)}, nil
	}
	out := dyn.Map{}
	for k, v := range result {
		out[k] = v
	}
	out["path"] = toGuestPath(result["path"])
	return out, nil
}

// WriteFile creates a file, adds to it or replaces it. Replacing content takes
// an explicit mode: a forgotten "append" would otherwise wipe the file and
// report the same success.
func (w *ComputerWorkspace) WriteFile(ctx context.Context, r FileRequest) (dyn.Map, error) {
	refuse := func(reason string) (dyn.Map, error) {
		return dyn.Map{"success": false, "error": reason, "path": pathOrNil(r.Args["path"])}, nil
	}
	content := guestproto.CoerceWritableText(r.Args["content"])
	if mode := strings.ToLower(str(r.Args["mode"])); mode != "write" {
		current, err := w.readExact(ctx, r)
		switch {
		case err != nil && strings.Contains(err.Error(), guestproto.PathNotExists):
			// Either mode creates a file that is not there yet.
		case err != nil:
			return refuse(err.Error())
		case mode == "append":
			content = current + content
		case current != "":
			return refuse(fmt.Sprintf(`Nothing was written: this file already holds %d bytes. Set mode to "append" to add to its end, or to "write" to replace all of it.`, len(current)))
		}
	}
	result, err := w.write(ctx, r, r.Args["path"], content)
	if err == nil && result["success"] == true {
		result["byteSize"] = len(content)
	}
	return result, err
}

func (w *ComputerWorkspace) EditFile(ctx context.Context, r FileRequest) (dyn.Map, error) {
	current, err := w.readExact(ctx, r)
	if err != nil {
		return dyn.Map{"success": false, "error": err.Error(), "path": pathOrNil(r.Args["path"])}, nil
	}
	var edits []workspace.Edit
	raw, _ := json.Marshal(r.Args["edits"])
	_ = json.Unmarshal(raw, &edits)
	res := workspace.ApplyEdits(current, edits)
	report, _ := normalize(res.Report)
	if !res.Modified {
		return dyn.Map{"success": false, "report": report, "path": toGuestPath(r.Args["path"])}, nil
	}
	result, err := w.write(ctx, r, r.Args["path"], res.Content)
	if err != nil {
		return nil, err
	}
	result["report"] = report
	return result, nil
}

func (w *ComputerWorkspace) ReplaceFileRange(ctx context.Context, r FileRequest) (dyn.Map, error) {
	fail := func(message string) (dyn.Map, error) {
		return dyn.Map{"success": false, "error": message, "path": pathOrNil(r.Args["path"])}, nil
	}
	start := jsNumber(r.Args["start_line"])
	endArg := r.Args["end_line"]
	if endArg == nil {
		endArg = r.Args["start_line"]
	}
	end := jsNumber(endArg)
	if !isInteger(start) || !isInteger(end) || start < 1 || end < start {
		return fail("Invalid line range.")
	}
	// A call without content is a mistake, not a request to delete lines.
	if r.Args["content"] == nil {
		return fail("content is required; use an empty string to delete the lines.")
	}
	current, err := w.readExact(ctx, r)
	if err != nil {
		return fail(err.Error())
	}
	next, err := workspace.ReplaceLines(current, int(start), int(end), guestproto.CoerceWritableText(r.Args["content"]))
	if err != nil {
		return fail(err.Error())
	}
	result, err := w.write(ctx, r, r.Args["path"], next.Content)
	if err != nil || result["success"] == false {
		return result, err
	}
	result["startLine"], result["endLine"] = int(start), int(end)
	result["replacedLines"], result["insertedLines"], result["totalLines"] = next.ReplacedLines, next.InsertedLines, next.TotalLines
	return result, nil
}

func (w *ComputerWorkspace) ListDirectory(ctx context.Context, r FileRequest) (dyn.Map, error) {
	result, err := w.Do(ctx, r.UserID, "GET", "/workspace/files?path="+url.QueryEscape(orString(r.Args["path"], ".")), nil, r.DeviceTarget)
	if err != nil {
		return dyn.Map{"error": err.Error(), "entries": []any{}}, nil
	}
	return dyn.Map{"path": toGuestPath(orString(result["path"], "")), "entries": result["entries"]}, nil
}

func (w *ComputerWorkspace) SearchFiles(ctx context.Context, r FileRequest) (dyn.Map, error) {
	a := r.Args
	result, err := w.Do(ctx, r.UserID, "POST", "/workspace/search", dyn.Map{
		"path":       orAny(a["path"], "."),
		"glob":       orAny(a["glob"], orAny(a["pattern"], "")),
		"query":      orAny(a["query"], ""),
		"maxResults": orAny(a["max_results"], orAny(a["maxResults"], 100)),
	}, r.DeviceTarget)
	if err != nil {
		return dyn.Map{"error": err.Error(), "results": []any{}}, nil
	}
	return result, nil
}

func (w *ComputerWorkspace) ResolvePath(userID int64, path, label string) (string, error) {
	if w.Resolve == nil {
		return "", errorf("Workspace file access is unavailable.")
	}
	return w.Resolve(userID, path, label)
}
