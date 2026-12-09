package daytona

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// Toolbox runs commands and moves files inside one sandbox.
type Toolbox struct {
	c    *Client
	base string
}

func (t *Toolbox) url(p string, query url.Values) string {
	u := t.base + p
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return u
}

// ExecResult is a finished command: its exit code and combined output.
type ExecResult struct {
	ExitCode int    `json:"exitCode"`
	Output   string `json:"result"`
}

// Execute runs a shell command and waits for it. timeout is whole seconds;
// zero leaves Daytona's default.
func (t *Toolbox) Execute(ctx context.Context, command, cwd string, timeout time.Duration, env map[string]string) (ExecResult, error) {
	body := map[string]any{"command": command}
	if cwd != "" {
		body["cwd"] = cwd
	}
	if timeout > 0 {
		body["timeout"] = max(1, int(timeout.Seconds()))
	}
	if len(env) > 0 {
		body["envs"] = env
	}
	var out ExecResult
	err := t.c.do(ctx, http.MethodPost, t.url("/process/execute", nil), body, &out)
	return out, err
}

// FileInfo is one directory entry.
type FileInfo struct {
	Name       string  `json:"name"`
	IsDir      bool    `json:"isDir"`
	Size       float64 `json:"size"`
	ModifiedAt string  `json:"modifiedAt"`
	ModTime    string  `json:"modTime"`
}

// Modified is the entry's change time, whichever field Daytona filled.
func (f FileInfo) Modified() string {
	if f.ModifiedAt != "" {
		return f.ModifiedAt
	}
	return f.ModTime
}

// List lists a directory.
func (t *Toolbox) List(ctx context.Context, dir string) ([]FileInfo, error) {
	var out []FileInfo
	err := t.c.do(ctx, http.MethodGet, t.url("/files", url.Values{"path": {dir}}), nil, &out)
	return out, err
}

// Download reads a file.
func (t *Toolbox) Download(ctx context.Context, file string) ([]byte, error) {
	return t.c.send(ctx, http.MethodGet, t.url("/files/download", url.Values{"path": {file}}), nil)
}

// Upload writes a file, creating its folders and replacing what was there.
func (t *Toolbox) Upload(ctx context.Context, file string, data []byte) error {
	_, err := t.c.send(ctx, http.MethodPost, t.url("/files/upload", url.Values{"path": {file}}), &upload{name: path.Base(file), data: data})
	return err
}

// Background commands run in sessions: one session per process, so killing
// the process is deleting its session.

// StartSession creates a session.
func (t *Toolbox) StartSession(ctx context.Context, id string) error {
	return t.c.do(ctx, http.MethodPost, t.url("/process/session", nil), map[string]any{"sessionId": id}, nil)
}

// RunAsync starts a command in a session without waiting; it returns the
// command's id.
func (t *Toolbox) RunAsync(ctx context.Context, session, command string) (string, error) {
	var out struct {
		CmdID     string `json:"cmdId"`
		CommandID string `json:"commandId"`
	}
	err := t.c.do(ctx, http.MethodPost, t.url("/process/session/"+url.PathEscape(session)+"/exec", nil),
		map[string]any{"command": command, "runAsync": true}, &out)
	if out.CmdID == "" {
		out.CmdID = out.CommandID
	}
	return out.CmdID, err
}

// CommandState is a session command; ExitCode is nil while it runs.
type CommandState struct {
	ExitCode *int `json:"exitCode"`
}

// Command reads a session command's state.
func (t *Toolbox) Command(ctx context.Context, session, cmd string) (CommandState, error) {
	var out CommandState
	err := t.c.do(ctx, http.MethodGet, t.url("/process/session/"+url.PathEscape(session)+"/command/"+url.PathEscape(cmd), nil), nil, &out)
	return out, err
}

// Logs is everything a session command printed so far.
func (t *Toolbox) Logs(ctx context.Context, session, cmd string) (string, error) {
	data, err := t.c.send(ctx, http.MethodGet, t.url("/process/session/"+url.PathEscape(session)+"/command/"+url.PathEscape(cmd)+"/logs", nil), nil)
	if err != nil {
		return "", err
	}
	// Newer toolboxes answer {output, stdout, stderr}; older ones plain text.
	var parsed struct {
		Output *string `json:"output"`
		Stdout string  `json:"stdout"`
		Stderr string  `json:"stderr"`
	}
	if trimmed := strings.TrimSpace(string(data)); strings.HasPrefix(trimmed, "{") && json.Unmarshal(data, &parsed) == nil {
		if parsed.Output != nil {
			return *parsed.Output, nil
		}
		return parsed.Stdout + parsed.Stderr, nil
	}
	return string(data), nil
}

// Input types into a running session command.
func (t *Toolbox) Input(ctx context.Context, session, cmd, data string) error {
	return t.c.do(ctx, http.MethodPost, t.url("/process/session/"+url.PathEscape(session)+"/command/"+url.PathEscape(cmd)+"/input", nil), map[string]any{"data": data}, nil)
}

// EndSession deletes a session, stopping what runs in it.
func (t *Toolbox) EndSession(ctx context.Context, session string) error {
	err := t.c.do(ctx, http.MethodDelete, t.url("/process/session/"+url.PathEscape(session), nil), nil, nil)
	if IsNotFound(err) {
		return nil
	}
	return err
}
