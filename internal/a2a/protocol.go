// Package a2a speaks the Agent2Agent protocol (v1.0, JSON-RPC binding): it
// serves an agent card and a JSON-RPC endpoint so other agents can give work
// to one of the account's agents, and it calls the remote agents an account
// connected.
package a2a

import (
	"encoding/json"
	"strings"
	"time"
)

// ProtocolVersion is the A2A version served and spoken.
const ProtocolVersion = "1.0"

// Task states.
const (
	StateWorking       = "TASK_STATE_WORKING"
	StateCompleted     = "TASK_STATE_COMPLETED"
	StateFailed        = "TASK_STATE_FAILED"
	StateCanceled      = "TASK_STATE_CANCELED"
	StateInputRequired = "TASK_STATE_INPUT_REQUIRED"
	StateRejected      = "TASK_STATE_REJECTED"
	StateAuthRequired  = "TASK_STATE_AUTH_REQUIRED"
)

// Terminal says whether a task in this state is over.
func Terminal(state string) bool {
	switch state {
	case StateCompleted, StateFailed, StateCanceled, StateRejected:
		return true
	}
	return false
}

// Roles.
const (
	RoleUser  = "ROLE_USER"
	RoleAgent = "ROLE_AGENT"
)

// Part is one piece of a message: text, a file by URL or inline, or data.
type Part struct {
	Text      string `json:"text,omitempty"`
	URL       string `json:"url,omitempty"`
	Raw       string `json:"raw,omitempty"`
	Data      any    `json:"data,omitempty"`
	Filename  string `json:"filename,omitempty"`
	MediaType string `json:"mediaType,omitempty"`
}

// Message is one turn.
type Message struct {
	MessageID string `json:"messageId"`
	ContextID string `json:"contextId,omitempty"`
	TaskID    string `json:"taskId,omitempty"`
	Role      string `json:"role"`
	Parts     []Part `json:"parts"`
}

// Text joins the message's text parts and names the rest.
func (m Message) Text() string {
	var out []string
	for _, p := range m.Parts {
		switch {
		case strings.TrimSpace(p.Text) != "":
			out = append(out, p.Text)
		case p.Data != nil:
			encoded, _ := json.Marshal(p.Data)
			out = append(out, string(encoded))
		case p.URL != "":
			out = append(out, "[File: "+strings.TrimSpace(p.Filename+" "+p.URL)+"]")
		case p.Filename != "":
			out = append(out, "[File: "+p.Filename+"]")
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n\n"))
}

// TaskStatus is where a task stands.
type TaskStatus struct {
	State     string   `json:"state"`
	Message   *Message `json:"message,omitempty"`
	Timestamp string   `json:"timestamp,omitempty"`
}

// Artifact is something a task produced.
type Artifact struct {
	ArtifactID string `json:"artifactId"`
	Name       string `json:"name,omitempty"`
	Parts      []Part `json:"parts"`
}

// Task is one unit of work: here, one agent run.
type Task struct {
	ID        string     `json:"id"`
	ContextID string     `json:"contextId,omitempty"`
	Status    TaskStatus `json:"status"`
	Artifacts []Artifact `json:"artifacts,omitempty"`
}

// Text is the task's answer: its artifacts' text, else its status message's.
func (t Task) Text() string {
	var out []string
	for _, a := range t.Artifacts {
		if text := (Message{Parts: a.Parts}).Text(); text != "" {
			out = append(out, text)
		}
	}
	if len(out) == 0 && t.Status.Message != nil {
		return t.Status.Message.Text()
	}
	return strings.Join(out, "\n\n")
}

// StatusUpdate is a streamed change of a task's status.
type StatusUpdate struct {
	TaskID    string     `json:"taskId"`
	ContextID string     `json:"contextId,omitempty"`
	Status    TaskStatus `json:"status"`
}

// ArtifactUpdate is a streamed piece of an artifact.
type ArtifactUpdate struct {
	TaskID    string   `json:"taskId"`
	ContextID string   `json:"contextId,omitempty"`
	Artifact  Artifact `json:"artifact"`
	LastChunk bool     `json:"lastChunk,omitempty"`
}

// StreamResponse is one streamed event: exactly one field is set.
type StreamResponse struct {
	Task           *Task           `json:"task,omitempty"`
	StatusUpdate   *StatusUpdate   `json:"statusUpdate,omitempty"`
	ArtifactUpdate *ArtifactUpdate `json:"artifactUpdate,omitempty"`
}

// SendMessageRequest is SendMessage's and SendStreamingMessage's params.
type SendMessageRequest struct {
	Message       Message `json:"message"`
	Configuration struct {
		ReturnImmediately bool `json:"returnImmediately"`
	} `json:"configuration"`
}

// SendMessageResponse holds a task or, from some agents, a direct message.
type SendMessageResponse struct {
	Task    *Task    `json:"task,omitempty"`
	Message *Message `json:"message,omitempty"`
}

// TaskRequest is GetTask's and CancelTask's params.
type TaskRequest struct {
	ID string `json:"id"`
}

// AgentInterface is where and how an agent is reached.
type AgentInterface struct {
	URL             string `json:"url"`
	ProtocolBinding string `json:"protocolBinding"`
	ProtocolVersion string `json:"protocolVersion"`
}

// AgentSkill is something an agent offers to do.
type AgentSkill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Examples    []string `json:"examples,omitempty"`
}

// AgentCard describes an agent to other agents.
type AgentCard struct {
	Name                 string                    `json:"name"`
	Description          string                    `json:"description"`
	Version              string                    `json:"version"`
	SupportedInterfaces  []AgentInterface          `json:"supportedInterfaces"`
	Capabilities         map[string]any            `json:"capabilities"`
	SecuritySchemes      map[string]map[string]any `json:"securitySchemes,omitempty"`
	SecurityRequirements []map[string]any          `json:"securityRequirements,omitempty"`
	DefaultInputModes    []string                  `json:"defaultInputModes"`
	DefaultOutputModes   []string                  `json:"defaultOutputModes"`
	Skills               []AgentSkill              `json:"skills"`
}

// JSONRPCEndpoint is the card's JSON-RPC address, or "" when it has none.
func (c AgentCard) JSONRPCEndpoint() string {
	for _, i := range c.SupportedInterfaces {
		if strings.EqualFold(i.ProtocolBinding, "JSONRPC") && i.URL != "" {
			return i.URL
		}
	}
	return ""
}

// APIKeyHeader is the header the card asks an API key in, or "" for a
// bearer token.
func (c AgentCard) APIKeyHeader() string {
	for _, scheme := range c.SecuritySchemes {
		if key, ok := scheme["apiKeySecurityScheme"].(map[string]any); ok && key["location"] == "header" {
			if name, _ := key["name"].(string); name != "" {
				return name
			}
		}
	}
	return ""
}

// JSON-RPC envelope.
type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string { return e.Message }

// JSON-RPC and A2A error codes.
var (
	errParse          = &rpcError{-32700, "Invalid JSON"}
	errInvalidRequest = &rpcError{-32600, "Invalid request"}
	errNoMethod       = &rpcError{-32601, "Method not found"}
	errTaskNotFound   = &rpcError{-32001, "Task not found"}
	errNotCancelable  = &rpcError{-32002, "Task cannot be canceled"}
)

func invalidParams(msg string) *rpcError { return &rpcError{-32602, msg} }

func timestamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }
