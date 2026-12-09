// Package daytona is a small client for Daytona (daytona.io): cloud sandboxes
// a user connects with their own API key and NeoAgent then runs commands and
// file work on, like any other computer.
//
// Two APIs are involved: the main API creates, starts, stops and deletes
// sandboxes; each sandbox's toolbox API runs commands and moves files.
package daytona

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultAPIURL is Daytona's hosted API.
const DefaultAPIURL = "https://app.daytona.io/api"

// defaultToolboxURL serves sandboxes whose answer names no toolbox proxy.
const defaultToolboxURL = "https://proxy.app.daytona.io/toolbox"

// maxResponse bounds what one answer may hold (file downloads included).
const maxResponse = 32 << 20

// Sandbox states the backend acts on; Daytona has more, all transitional or
// final failures.
const (
	StateStarted  = "started"
	StateStopped  = "stopped"
	StateArchived = "archived"
	StateError    = "error"
)

// Error is a failed Daytona request.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

// StatusCode is the HTTP status to answer NeoAgent's own client with. A
// rejected Daytona key is a bad setting, not an expired NeoAgent session, so
// it never goes out as 401/403; Daytona's own outages read as a bad gateway.
func (e *Error) StatusCode() int {
	switch {
	case e.AuthFailed():
		return http.StatusUnprocessableEntity
	case e.Status >= 500:
		return http.StatusBadGateway
	}
	return e.Status
}

// AuthFailed reports that Daytona rejected the API key.
func (e *Error) AuthFailed() bool {
	return e.Status == http.StatusUnauthorized || e.Status == http.StatusForbidden
}

// Code names the failure for clients.
func (e *Error) Code() string {
	if e.AuthFailed() {
		return "DAYTONA_KEY_REJECTED"
	}
	return "DAYTONA_ERROR"
}

// IsNotFound reports a sandbox or file that does not exist.
func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}

// Client talks to one Daytona account.
type Client struct {
	APIURL string
	APIKey string
	HTTP   *http.Client
}

// Sandbox is the part of Daytona's sandbox record NeoAgent uses.
type Sandbox struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	State           string  `json:"state"`
	Snapshot        string  `json:"snapshot"`
	Target          string  `json:"target"`
	CPU             float64 `json:"cpu"`
	Memory          float64 `json:"memory"`
	Disk            float64 `json:"disk"`
	ErrorReason     string  `json:"errorReason"`
	ToolboxProxyURL string  `json:"toolboxProxyUrl"`
}

// CreateRequest is a new sandbox. Zero fields take Daytona's defaults.
type CreateRequest struct {
	Name     string            `json:"name,omitempty"`
	Snapshot string            `json:"snapshot,omitempty"`
	Target   string            `json:"target,omitempty"`
	Labels   map[string]string `json:"labels,omitempty"`
	// AutoStopInterval stops an idle sandbox after this many minutes.
	AutoStopInterval int `json:"autoStopInterval,omitempty"`
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *Client) apiURL() string {
	if u := strings.TrimRight(strings.TrimSpace(c.APIURL), "/"); u != "" {
		return u
	}
	return DefaultAPIURL
}

// do sends one request and decodes a JSON answer into out (when not nil).
// body is JSON unless it is an *upload.
func (c *Client) do(ctx context.Context, method, rawURL string, body any, out any) error {
	data, err := c.send(ctx, method, rawURL, body)
	if err != nil || out == nil || len(data) == 0 {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return &Error{Status: http.StatusBadGateway, Message: "Daytona sent an answer NeoAgent could not read."}
	}
	return nil
}

type upload struct {
	name string
	data []byte
}

func (c *Client) send(ctx context.Context, method, rawURL string, body any) ([]byte, error) {
	var reader io.Reader
	contentType := ""
	switch b := body.(type) {
	case nil:
	case *upload:
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		part, err := form.CreateFormFile("file", b.name)
		if err != nil {
			return nil, err
		}
		if _, err := part.Write(b.data); err != nil {
			return nil, err
		}
		if err := form.Close(); err != nil {
			return nil, err
		}
		reader, contentType = &buf, form.FormDataContentType()
	default:
		payload, err := json.Marshal(b)
		if err != nil {
			return nil, err
		}
		reader, contentType = bytes.NewReader(payload), "application/json"
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.APIKey))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &Error{Status: http.StatusBadGateway, Message: "Daytona could not be reached."}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return nil, &Error{Status: http.StatusBadGateway, Message: "Daytona's answer was cut off."}
	}
	if len(data) > maxResponse {
		return nil, &Error{Status: http.StatusRequestEntityTooLarge, Message: "Daytona's answer is too large."}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, statusError(resp.StatusCode, data)
	}
	return data, nil
}

func statusError(status int, body []byte) error {
	var parsed struct {
		Message any `json:"message"`
	}
	message := ""
	if json.Unmarshal(body, &parsed) == nil {
		switch m := parsed.Message.(type) {
		case string:
			message = m
		case []any:
			parts := make([]string, 0, len(m))
			for _, p := range m {
				parts = append(parts, fmt.Sprint(p))
			}
			message = strings.Join(parts, "; ")
		}
	}
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		message = "Daytona did not accept the API key."
	case status == http.StatusTooManyRequests:
		message = "Daytona is rate limiting requests; try again shortly."
	case message == "":
		message = fmt.Sprintf("Daytona answered with status %d.", status)
	default:
		message = "Daytona: " + message
	}
	return &Error{Status: status, Message: message}
}

// Create makes a sandbox.
func (c *Client) Create(ctx context.Context, req CreateRequest) (Sandbox, error) {
	var sb Sandbox
	err := c.do(ctx, http.MethodPost, c.apiURL()+"/sandbox", req, &sb)
	return sb, err
}

// Get reads a sandbox.
func (c *Client) Get(ctx context.Context, id string) (Sandbox, error) {
	var sb Sandbox
	err := c.do(ctx, http.MethodGet, c.apiURL()+"/sandbox/"+url.PathEscape(id), nil, &sb)
	return sb, err
}

// Start starts a stopped or archived sandbox.
func (c *Client) Start(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, c.apiURL()+"/sandbox/"+url.PathEscape(id)+"/start", nil, nil)
}

// Stop stops a running sandbox; its files stay.
func (c *Client) Stop(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, c.apiURL()+"/sandbox/"+url.PathEscape(id)+"/stop", nil, nil)
}

// Delete removes a sandbox and its files.
func (c *Client) Delete(ctx context.Context, id string) error {
	err := c.do(ctx, http.MethodDelete, c.apiURL()+"/sandbox/"+url.PathEscape(id), nil, nil)
	if IsNotFound(err) {
		return nil
	}
	return err
}

// Check proves the key works: it lists at most one sandbox.
func (c *Client) Check(ctx context.Context) error {
	return c.do(ctx, http.MethodGet, c.apiURL()+"/sandbox?limit=1", nil, nil)
}

// WaitStarted polls until the sandbox runs, fails or ctx ends.
func (c *Client) WaitStarted(ctx context.Context, id string) (Sandbox, error) {
	delay := 500 * time.Millisecond
	for {
		sb, err := c.Get(ctx, id)
		if err != nil {
			return sb, err
		}
		switch sb.State {
		case StateStarted:
			return sb, nil
		case StateError, "build_failed", "destroyed", "destroying":
			reason := sb.ErrorReason
			if reason == "" {
				reason = "the sandbox is " + strings.ReplaceAll(sb.State, "_", " ")
			}
			return sb, &Error{Status: http.StatusBadGateway, Message: "Daytona sandbox failed to start: " + reason + "."}
		}
		select {
		case <-ctx.Done():
			return sb, &Error{Status: http.StatusGatewayTimeout, Message: "The Daytona sandbox did not start in time."}
		case <-time.After(delay):
		}
		delay = min(delay*2, 3*time.Second)
	}
}

// Quote is s as one POSIX shell word.
func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'" }

// Toolbox is the command and file API of one sandbox.
func (c *Client) Toolbox(sb Sandbox) *Toolbox {
	base := strings.TrimRight(sb.ToolboxProxyURL, "/")
	if base == "" {
		base = defaultToolboxURL
	}
	return &Toolbox{c: c, base: base + "/" + url.PathEscape(sb.ID)}
}
