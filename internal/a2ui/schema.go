package a2ui

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"strings"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
)

// The spec directory is the A2UI v1.0 JSON Schemas as published in
// github.com/a2ui-project/a2ui (specification/v1_0/json and
// catalogs/basic/v1). Upgrading A2UI means replacing these files.
//
//go:embed spec/v1_0/*.json
var specFS embed.FS

const specDir = "spec/v1_0/"

// Each schema refers to the others by file name; the catalog is "catalog.json"
// to the envelope schemas whatever catalog is in use.
var specFiles = map[string]string{
	"agent_to_renderer.json": "agent_to_renderer.json",
	"renderer_to_agent.json": "renderer_to_agent.json",
	"common_types.json":      "common_types.json",
	"catalog.json":           "basic_catalog.json",
}

type spec struct {
	toRenderer *jsonschema.Resolved
	toAgent    *jsonschema.Resolved
	catalog    *Catalog
	// components are each catalog component's schema with the envelope's
	// common properties, resolved on first use, so a failure names the
	// property instead of a oneOf over every component.
	componentsMu sync.Mutex
	components   map[string]*jsonschema.Resolved
}

// componentSchema is the schema a component of one catalog type must meet:
// what agent_to_renderer.json's Component says, narrowed to that type.
func (s *spec) componentSchema(name string) (*jsonschema.Resolved, error) {
	s.componentsMu.Lock()
	defer s.componentsMu.Unlock()
	if r, ok := s.components[name]; ok {
		return r, nil
	}
	raw, err := json.Marshal(map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"allOf": []any{
			map[string]any{"$ref": "common_types.json#/$defs/ComponentCommon"},
			map[string]any{"$ref": "catalog.json#/$defs/" + name},
		},
		"unevaluatedProperties": false,
	})
	if err != nil {
		return nil, err
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, err
	}
	r, err := schema.Resolve(&jsonschema.ResolveOptions{Loader: loader, BaseURI: "https://a2ui.org/specification/v1_0/component.json"})
	if err != nil {
		return nil, fmt.Errorf("a2ui: resolve component %s: %w", name, err)
	}
	if s.components == nil {
		s.components = map[string]*jsonschema.Resolved{}
	}
	s.components[name] = r
	return r, nil
}

var (
	loadOnce   sync.Once
	loaded     *spec
	loadFailed error
)

func load() (*spec, error) {
	loadOnce.Do(func() {
		loaded, loadFailed = loadSpec()
	})
	return loaded, loadFailed
}

// Go's regexp has no UAX #31 identifier classes, which the spec's name
// pattern uses; these are their general-category definitions.
var identifierClasses = strings.NewReplacer(
	`\\p{XID_Start}`, `\\p{L}\\p{Nl}`,
	`\\p{XID_Continue}`, `\\p{L}\\p{Nl}\\p{Mn}\\p{Mc}\\p{Nd}\\p{Pc}`,
)

func readSpec(name string) ([]byte, error) {
	file, ok := specFiles[name]
	if !ok {
		return nil, fmt.Errorf("a2ui: no schema named %q", name)
	}
	raw, err := specFS.ReadFile(specDir + file)
	if err != nil {
		return nil, err
	}
	return []byte(identifierClasses.Replace(string(raw))), nil
}

// catalogSections are the catalog document's own maps of schemas. They are
// not JSON Schema keywords, so for validation they are merged into $defs and
// the references into them follow.
var catalogSections = []string{"components", "functions"}

func asSchemaDocument(raw []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	defs, _ := doc["$defs"].(map[string]any)
	moved := false
	for _, section := range catalogSections {
		entries, ok := doc[section].(map[string]any)
		if !ok {
			continue
		}
		if defs == nil {
			defs = map[string]any{}
		}
		for k, v := range entries {
			if _, taken := defs[k]; taken {
				return nil, fmt.Errorf("a2ui: catalog %s %q collides with a $defs entry", section, k)
			}
			defs[k] = v
		}
		delete(doc, section)
		moved = true
	}
	if !moved {
		return raw, nil
	}
	doc["$defs"] = defs
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	text := string(out)
	for _, section := range catalogSections {
		text = strings.ReplaceAll(text, `"#/`+section+`/`, `"#/$defs/`)
	}
	return []byte(text), nil
}

func parseSchema(name string) (*jsonschema.Schema, error) {
	raw, err := readSpec(name)
	if err != nil {
		return nil, err
	}
	if raw, err = asSchemaDocument(raw); err != nil {
		return nil, err
	}
	var s jsonschema.Schema
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("a2ui: %s: %w", name, err)
	}
	return &s, nil
}

// loader resolves a cross-file $ref by its file name: the published $id URLs
// do not all share one directory.
func loader(uri *url.URL) (*jsonschema.Schema, error) {
	return parseSchema(path.Base(uri.Path))
}

func resolve(name string) (*jsonschema.Resolved, error) {
	s, err := parseSchema(name)
	if err != nil {
		return nil, err
	}
	r, err := s.Resolve(&jsonschema.ResolveOptions{Loader: loader})
	if err != nil {
		return nil, fmt.Errorf("a2ui: resolve %s: %w", name, err)
	}
	return r, nil
}

func loadSpec() (*spec, error) {
	toRenderer, err := resolve("agent_to_renderer.json")
	if err != nil {
		return nil, err
	}
	toAgent, err := resolve("renderer_to_agent.json")
	if err != nil {
		return nil, err
	}
	raw, err := readSpec("catalog.json")
	if err != nil {
		return nil, err
	}
	catalog, err := parseCatalog(raw)
	if err != nil {
		return nil, err
	}
	return &spec{toRenderer: toRenderer, toAgent: toAgent, catalog: catalog}, nil
}

// validateJSON checks a decoded JSON value against a resolved schema.
func validateJSON(r *jsonschema.Resolved, value any) error {
	// The validator wants plain JSON values: round-trip anything typed.
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	var plain any
	if err := json.Unmarshal(raw, &plain); err != nil {
		return err
	}
	return r.Validate(plain)
}
