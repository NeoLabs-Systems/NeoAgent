package custom

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"
)

// Review is what a person sees before an integration goes in: whom it
// contacts, what it asks for and what it lets the agent do.
type Review struct {
	Key         string   `json:"id"`
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Version     string   `json:"version,omitempty"`
	Hosts       []string `json:"hosts"`
	Fields      []Field  `json:"fields"`
	// Secrets are the names of what secrets.json holds, never the values.
	Secrets  []string      `json:"secrets"`
	Tools    []ToolView    `json:"tools"`
	Triggers []TriggerView `json:"triggers"`
	// Replaces is the label of the installed integration this one updates.
	Replaces string `json:"replaces,omitempty"`
	// Reconnect says connected accounts have to sign in again afterwards.
	Reconnect bool `json:"reconnect"`
	// Shared says the update reaches everybody on the server.
	Shared bool `json:"shared"`

	manifest *Manifest
	previous *row
}

// ToolView is a tool in the review.
type ToolView struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Access      string `json:"access"`
	Method      string `json:"method"`
}

// TriggerView is a trigger as the task editor offers it.
type TriggerView struct {
	ID              string          `json:"id"`
	Label           string          `json:"label"`
	Description     string          `json:"description"`
	IntervalMinutes int             `json:"intervalMinutes"`
	Parameters      []ParameterView `json:"parameters"`
}

// ParameterView is one setting of a trigger.
type ParameterView struct {
	ID string `json:"id"`
	// Label is the schema's title, or the id.
	Label       string `json:"label"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	// Choices are the values to pick from, when the schema lists texts.
	Choices []string `json:"choices,omitempty"`
}

func (m *Manifest) review() *Review {
	r := &Review{
		Key: m.Key(), Name: m.Name, Label: m.Label, Description: m.Description, Version: m.Version,
		Hosts: []string{}, Secrets: append([]string{}, slices.Sorted(maps.Keys(m.secrets))...), Fields: append([]Field{}, m.Fields...), Tools: []ToolView{}, Triggers: m.triggerViews(), manifest: m,
	}
	for _, o := range m.Origins() {
		r.Hosts = append(r.Hosts, o[len("https://"):])
	}
	for _, t := range m.Tools {
		r.Tools = append(r.Tools, ToolView{Name: t.Name, Description: t.Description, Access: t.Access, Method: t.Request.Method})
	}
	return r
}

func (m *Manifest) triggerViews() []TriggerView {
	out := []TriggerView{}
	for _, t := range m.Triggers {
		view := TriggerView{ID: t.ID, Label: t.Label, Description: t.Description, IntervalMinutes: t.IntervalMinutes, Parameters: []ParameterView{}}
		props, _ := t.Parameters["properties"].(map[string]any)
		required, _ := t.Parameters["required"].([]any)
		for _, name := range parameterNames(t.Parameters) {
			prop, _ := props[name].(map[string]any)
			kind, _ := prop["type"].(string)
			description, _ := prop["description"].(string)
			label, _ := prop["title"].(string)
			view.Parameters = append(view.Parameters, ParameterView{
				ID: name, Label: cmp.Or(label, name), Type: kind, Description: description, Required: slices.Contains(required, any(name)), Choices: choices(prop),
			})
		}
		out = append(out, view)
	}
	return out
}

func choices(prop map[string]any) []string {
	var out []string
	values, _ := prop["enum"].([]any)
	for _, v := range values {
		text, ok := v.(string)
		if !ok {
			return nil
		}
		out = append(out, text)
	}
	return out
}

// encode is the checked manifest as it is stored.
func (m *Manifest) encode() string {
	raw, _ := json.Marshal(m)
	return string(raw)
}
