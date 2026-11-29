// Package a2ui is NeoAgent's side of the A2UI protocol (a2ui.org): the v1.0
// messages an agent sends to a renderer and back, validation against the
// published JSON Schemas and the catalog, and the reduction of a surface to a
// Form that a channel without an A2UI renderer can ask with.
//
// The package knows the protocol only: no runs, chats or databases.
package a2ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Version is the protocol version every message carries.
const Version = "1.0"

// RootID is the component a surface renders first.
const RootID = "root"

// Component is one flat A2UI component: "id", "component" and its properties.
type Component map[string]any

// ID is the component's id.
func (c Component) ID() string { s, _ := c["id"].(string); return s }

// Type is the component's catalog name.
func (c Component) Type() string { s, _ := c["component"].(string); return s }

// Surface is the body of a createSurface message carrying its whole tree.
type Surface struct {
	ID        string `json:"surfaceId"`
	CatalogID string `json:"catalogId"`
	// SendDataModel asks the renderer to send the data model with each action.
	SendDataModel bool           `json:"sendDataModel,omitempty"`
	Components    []Component    `json:"components"`
	DataModel     map[string]any `json:"dataModel,omitempty"`
}

// CreateMessage is the surface as a createSurface message.
func (s Surface) CreateMessage() map[string]any {
	return map[string]any{"version": Version, "createSurface": s}
}

// DeleteMessage is the deleteSurface message for a surface id.
func DeleteMessage(surfaceID string) map[string]any {
	return map[string]any{"version": Version, "deleteSurface": map[string]any{"surfaceId": surfaceID}}
}

// BasicCatalogID is the id of the catalog shipped with the protocol.
func BasicCatalogID() string {
	s, err := load()
	if err != nil {
		return ""
	}
	return s.catalog.ID
}

// BasicCatalog is the catalog shipped with the protocol.
func BasicCatalog() (*Catalog, error) {
	s, err := load()
	if err != nil {
		return nil, err
	}
	return s.catalog, nil
}

// Action is a renderer-to-agent action: a user pressed something.
type Action struct {
	Name              string         `json:"name"`
	SurfaceID         string         `json:"surfaceId"`
	SourceComponentID string         `json:"sourceComponentId"`
	Timestamp         string         `json:"timestamp"`
	Context           map[string]any `json:"context"`
	UserMessage       string         `json:"userMessage,omitempty"`
}

// ParseAction reads a renderer-to-agent message that carries an action and
// checks it against the protocol schema.
func ParseAction(message any) (Action, error) {
	s, err := load()
	if err != nil {
		return Action{}, err
	}
	if err := validateJSON(s.toAgent, message); err != nil {
		return Action{}, fmt.Errorf("a2ui: invalid renderer message: %w", err)
	}
	raw, _ := json.Marshal(message)
	var envelope struct {
		Action *Action `json:"action"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return Action{}, err
	}
	if envelope.Action == nil {
		return Action{}, errors.New("a2ui: the message is not an action")
	}
	if _, err := time.Parse(time.RFC3339Nano, envelope.Action.Timestamp); err != nil {
		return Action{}, fmt.Errorf("a2ui: action timestamp: %w", err)
	}
	return *envelope.Action, nil
}

// ParseSurface reads a createSurface body (or the whole message) from JSON.
func ParseSurface(raw []byte) (Surface, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return Surface{}, err
	}
	if body, ok := probe["createSurface"]; ok {
		raw = body
	}
	var s Surface
	err := json.Unmarshal(raw, &s)
	return s, err
}

// errorList joins validation problems into one model-readable error.
type errorList []string

func (e errorList) err() error {
	if len(e) == 0 {
		return nil
	}
	return errors.New(strings.Join(e, "; "))
}
