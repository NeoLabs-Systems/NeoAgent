// Package acp serves the Agent Client Protocol (agentclientprotocol.com) on
// stdio, so an editor such as Zed can use a NeoAgent agent as its coding
// agent. It speaks only the protocol; what a turn does is the Agent's.
package acp

import "encoding/json"

// ProtocolVersion is the ACP major version this server speaks.
const ProtocolVersion = 1

// StopReason ends a prompt turn.
type StopReason string

const (
	StopEndTurn   StopReason = "end_turn"
	StopCancelled StopReason = "cancelled"
)

// ToolKind tells the editor which icon to show for a tool call.
type ToolKind string

const (
	KindEdit    ToolKind = "edit"
	KindExecute ToolKind = "execute"
	KindFetch   ToolKind = "fetch"
	KindOther   ToolKind = "other"
)

// ToolStatus is a tool call's progress.
type ToolStatus string

const (
	ToolPending    ToolStatus = "pending"
	ToolInProgress ToolStatus = "in_progress"
	ToolCompleted  ToolStatus = "completed"
	ToolFailed     ToolStatus = "failed"
)

// ToolCall is a tool call as the editor shows it.
type ToolCall struct {
	ID       string     `json:"toolCallId"`
	Title    string     `json:"title,omitempty"`
	Kind     ToolKind   `json:"kind,omitempty"`
	Status   ToolStatus `json:"status,omitempty"`
	RawInput any        `json:"rawInput,omitempty"`
}

// Permission is the editor's answer to a permission request.
type Permission int

const (
	Rejected Permission = iota
	AllowedOnce
	AllowedAlways
)

// The options offered with every permission request.
var permissionOptions = []map[string]string{
	{"optionId": "allow_once", "name": "Allow", "kind": "allow_once"},
	{"optionId": "allow_always", "name": "Always allow", "kind": "allow_always"},
	{"optionId": "reject_once", "name": "Reject", "kind": "reject_once"},
}

func permissionFor(optionID string) Permission {
	switch optionID {
	case "allow_once":
		return AllowedOnce
	case "allow_always":
		return AllowedAlways
	}
	return Rejected
}

// contentBlock is one block of a prompt. Only the kinds this agent
// advertises (text, links, embedded text resources) are read.
type contentBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	URI      string `json:"uri"`
	Name     string `json:"name"`
	Resource struct {
		URI  string `json:"uri"`
		Text string `json:"text"`
	} `json:"resource"`
}

// message is a JSON-RPC 2.0 request, notification or response.
type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *rpcError) Error() string { return e.Message }

var (
	errParse          = &rpcError{Code: -32700, Message: "Parse error"}
	errNotInitialized = &rpcError{Code: -32600, Message: "Call initialize first"}
	errNoMethod       = &rpcError{Code: -32601, Message: "Method not found"}
)

func invalidParams(text string) *rpcError { return &rpcError{Code: -32602, Message: text} }

func sessionNotFound(id string) *rpcError {
	return &rpcError{Code: -32002, Message: "Session not found", Data: map[string]string{"sessionId": id}}
}
