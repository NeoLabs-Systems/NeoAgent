// Package tools is the registry of the tools a model can call: every built-in
// definition (name, description, JSON schema and the traits the harness reads),
// how a definition is shown to a provider, the metadata that scheduling, repeat
// detection and the security policy read, and the repair of near-miss
// arguments.
//
// definitions.json is the source of truth for every built-in definition;
// edit it by hand.
package tools

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
)

//go:embed definitions.json
var definitionsJSON []byte

// Traits is what the harness knows about a tool besides its schema. Scheduling,
// repeat detection, progress tracking, trust, result budgets and the security
// policy all read this instead of keeping their own lists of tool names.
type Traits struct {
	Group    string `json:"group"`
	StepType string `json:"stepType"`
	// Access is "read", "write", or how a call decides: "dynamic_shell" by
	// its command, "dynamic_http_method" by its method, "dynamic_action" by
	// whether its action is one of ReadActions.
	Access      string   `json:"access"`
	ReadActions []string `json:"readActions"`
	SideEffect  string   `json:"sideEffect"`
	StateScope  string   `json:"stateScope"`
	// LatencyClass is how long a call takes. "remote" means it calls a remote
	// service, which the repeat check reads: only a service fails the same way
	// whatever it is asked.
	LatencyClass string `json:"latencyClass"`
	Repeatable   bool   `json:"repeatable"`
	// Untrusted: the result can carry content the owner did not write.
	Untrusted bool `json:"untrusted"`
	Exclusive bool `json:"exclusive"`
	// EndsTurn: a successful call is the run's answer, the content of its
	// result what the user receives (a question the run waits on).
	EndsTurn bool `json:"endsTurn"`
	// ReadResult: a successful call can still have come to nothing, or to
	// something the answer needs, so its result has to be read first.
	ReadResult    bool           `json:"readResult"`
	Capabilities  []string       `json:"capabilities"`
	Prerequisites []string       `json:"prerequisites"`
	Policy        map[string]any `json:"policy"`
	WhenToUse     []string       `json:"whenToUse"`
	WhenNotToUse  []string       `json:"whenNotToUse"`
	// Selection is when the tool is on the first turn: "always", "default" or "coding".
	Selection string `json:"selection"`
	// Persistent tools outlast the run; Egress tools can carry an argument off the machine.
	Persistent bool `json:"persistent"`
	Egress     bool `json:"egress"`
	// RecipientArgs names the arguments that say who receives something, when
	// they differ from the usual ones.
	RecipientArgs []string `json:"recipientArgs"`
	// ResultShape says how the result is cut down; without one it gets a plain summary.
	ResultShape string `json:"resultShape"`
	// ImageResult names the field of the result that points at an image the
	// caller asked to see. A model that reads images is shown it.
	ImageResult string `json:"imageResult"`
	// FileArgs name a file in the agent's workspace for the tool to read.
	FileArgs []string `json:"fileArgs"`
}

func defaultTraits() Traits {
	return Traits{
		Group:        "external",
		SideEffect:   "none",
		StateScope:   "none",
		LatencyClass: "remote",
		Untrusted:    true,
	}
}

// Definition is one tool as the registry stores it. Built-in definitions come
// from definitions.json; skills, integrations and MCP servers supply theirs at
// run time.
type Definition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// FullDescription keeps Description intact instead of trimming it to 320
	// characters when building the provider-facing schema.
	FullDescription bool           `json:"fullDescription"`
	Parameters      map[string]any `json:"parameters"`
	Family          string         `json:"family"`
	// Integration is set on tools an integration provides.
	Integration any    `json:"integration"`
	ServerID    string `json:"serverId"`
	// AvailableWhen marks built-ins that are only offered in some situations;
	// Registry.Available holds the rule by tool name.
	AvailableWhen bool `json:"availableWhen"`
	Traits
}

// UnmarshalJSON starts from the trait defaults, so a definition only states
// what differs.
func (d *Definition) UnmarshalJSON(data []byte) error {
	type plain Definition
	value := plain{Traits: defaultTraits()}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*d = Definition(value)
	return nil
}

type definitionFile struct {
	Definitions []Definition       `json:"definitions"`
	Integrated  []IntegratedTraits `json:"integrated"`
}

// IntegratedTraits is the metadata of a tool whose schema lives with its
// implementation.
type IntegratedTraits struct {
	Name string
	Traits
}

// UnmarshalJSON starts from the trait defaults.
func (t *IntegratedTraits) UnmarshalJSON(data []byte) error {
	t.Traits = defaultTraits()
	if err := json.Unmarshal(data, &t.Traits); err != nil {
		return err
	}
	var named struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &named); err != nil {
		return err
	}
	t.Name = named.Name
	return nil
}

func parseDefinitionFile() (definitionFile, error) {
	var file definitionFile
	if err := json.Unmarshal(definitionsJSON, &file); err != nil {
		return definitionFile{}, fmt.Errorf("tools: definitions.json: %w", err)
	}
	for i := range file.Definitions {
		description, err := expandDescription(file.Definitions[i].Description)
		if err != nil {
			return definitionFile{}, fmt.Errorf("tools: %s: %w", file.Definitions[i].Name, err)
		}
		file.Definitions[i].Description = description
	}
	return file, nil
}

// descriptionParts are what a description's {{name}} stands for: text kept
// with the code it describes rather than copied into definitions.json.
var descriptionParts = map[string]func() (string, error){
	"a2ui.catalog": func() (string, error) {
		catalog, err := a2ui.BasicCatalog()
		if err != nil {
			return "", err
		}
		return catalog.Reference(), nil
	},
}

var descriptionPart = regexp.MustCompile(`\{\{([a-z0-9.]+)\}\}`)

func expandDescription(description string) (string, error) {
	var failed error
	out := descriptionPart.ReplaceAllStringFunc(description, func(m string) string {
		name := descriptionPart.FindStringSubmatch(m)[1]
		part, ok := descriptionParts[name]
		if !ok {
			failed = fmt.Errorf("unknown description part %q", name)
			return m
		}
		text, err := part()
		if err != nil {
			failed = err
		}
		return text
	})
	return out, failed
}
