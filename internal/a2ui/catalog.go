package a2ui

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Catalog is what NeoAgent reads from an A2UI catalog document. Everything a
// component is (its properties, which of them name children, whether a user
// interacts with it) comes from the document, never from a list kept here.
type Catalog struct {
	ID           string
	Instructions string
	Components   map[string]*ComponentSpec
}

// ComponentSpec is one catalog component.
type ComponentSpec struct {
	Name        string
	Description string
	Properties  []PropertySpec
	// ChildRefs are the paths of the properties that name other components:
	// "child", "children", or "tabs[].child" for a reference inside a list.
	ChildRefs []string
	// Interactive components take input or raise actions (in the catalog they
	// are the Checkable ones).
	Interactive bool
}

// PropertySpec is one property of a component.
type PropertySpec struct {
	Name        string
	Description string
	Required    bool
	Enum        []string
	// Kind is the shared type the property refers to (DynamicString,
	// ChildList, Action, ...) or its JSON type.
	Kind string
}

type schemaNode struct {
	Ref         string                 `json:"$ref"`
	Type        any                    `json:"type"`
	Description string                 `json:"description"`
	Enum        []any                  `json:"enum"`
	Const       any                    `json:"const"`
	AllOf       []schemaNode           `json:"allOf"`
	Properties  map[string]*schemaNode `json:"properties"`
	Required    []string               `json:"required"`
	Items       *schemaNode            `json:"items"`
}

func (n *schemaNode) refName() string {
	if i := strings.LastIndex(n.Ref, "/"); i >= 0 {
		return n.Ref[i+1:]
	}
	return ""
}

func parseCatalog(raw []byte) (*Catalog, error) {
	var doc struct {
		CatalogID    string                `json:"catalogId"`
		Instructions string                `json:"instructions"`
		Components   map[string]schemaNode `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("a2ui: catalog: %w", err)
	}
	if doc.CatalogID == "" || len(doc.Components) == 0 {
		return nil, fmt.Errorf("a2ui: catalog has no id or no components")
	}
	c := &Catalog{ID: doc.CatalogID, Instructions: doc.Instructions, Components: map[string]*ComponentSpec{}}
	for name, node := range doc.Components {
		c.Components[name] = componentSpec(name, node)
	}
	return c, nil
}

// componentSpec flattens a component schema: its own properties plus those of
// every allOf part, required from any part.
func componentSpec(name string, node schemaNode) *ComponentSpec {
	spec := &ComponentSpec{Name: name, Description: node.Description}
	props := map[string]*schemaNode{}
	required := map[string]bool{}
	var collect func(n schemaNode)
	collect = func(n schemaNode) {
		if n.refName() == "Checkable" {
			spec.Interactive = true
		}
		if spec.Description == "" {
			spec.Description = n.Description
		}
		for k, v := range n.Properties {
			props[k] = v
		}
		for _, r := range n.Required {
			required[r] = true
		}
		for _, part := range n.AllOf {
			collect(part)
		}
	}
	collect(node)
	names := make([]string, 0, len(props))
	for k := range props {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		p := props[k]
		if k == "component" {
			continue
		}
		spec.ChildRefs = append(spec.ChildRefs, childRefs(k, p)...)
		prop := PropertySpec{Name: k, Description: p.Description, Required: required[k], Kind: kindOf(p)}
		for _, e := range p.Enum {
			prop.Enum = append(prop.Enum, fmt.Sprint(e))
		}
		spec.Properties = append(spec.Properties, prop)
	}
	return spec
}

func isChildKind(name string) bool {
	return name == "Child" || name == "ChildList" || name == "ComponentId"
}

func childRefs(path string, n *schemaNode) []string {
	if n == nil {
		return nil
	}
	if isChildKind(n.refName()) {
		return []string{path}
	}
	var out []string
	if n.Items != nil {
		if isChildKind(n.Items.refName()) {
			return []string{path}
		}
		keys := make([]string, 0, len(n.Items.Properties))
		for k := range n.Items.Properties {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, childRefs(path+"[]."+k, n.Items.Properties[k])...)
		}
	}
	return out
}

func kindOf(n *schemaNode) string {
	if name := n.refName(); name != "" {
		return name
	}
	switch t := n.Type.(type) {
	case string:
		return t
	case []any:
		parts := make([]string, len(t))
		for i, v := range t {
			parts[i] = fmt.Sprint(v)
		}
		return strings.Join(parts, "|")
	}
	return ""
}

// Component is a catalog component by name, or nil.
func (c *Catalog) Component(name string) *ComponentSpec {
	if c == nil {
		return nil
	}
	return c.Components[name]
}

// Names are the component names, sorted.
func (c *Catalog) Names() []string {
	names := make([]string, 0, len(c.Components))
	for n := range c.Components {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Reference is a compact listing of the catalog for a model: each component
// with its properties, required ones marked, and allowed values.
func (c *Catalog) Reference() string {
	var b strings.Builder
	for _, name := range c.Names() {
		spec := c.Components[name]
		parts := make([]string, 0, len(spec.Properties))
		for _, p := range spec.Properties {
			if p.Name == "weight" || strings.HasPrefix(p.Name, "@") {
				continue
			}
			part := p.Name
			if p.Required {
				part += "*"
			}
			if len(p.Enum) > 0 {
				part += "=" + strings.Join(p.Enum, "|")
			} else if p.Kind != "" {
				part += ":" + p.Kind
			}
			parts = append(parts, part)
		}
		fmt.Fprintf(&b, "%s(%s)\n", name, strings.Join(parts, ", "))
	}
	return strings.TrimRight(b.String(), "\n")
}

// childIDs are the component ids a component's properties name, following the
// catalog's child references. A template list names its template component.
func (s *ComponentSpec) childIDs(c Component) []string {
	if s == nil {
		return nil
	}
	var ids []string
	for _, ref := range s.ChildRefs {
		ids = append(ids, refIDs(map[string]any(c), strings.Split(ref, "[]."))...)
	}
	return slices.Compact(ids)
}

func refIDs(obj map[string]any, path []string) []string {
	v, ok := obj[path[0]]
	if !ok {
		return nil
	}
	if len(path) > 1 {
		list, _ := v.([]any)
		var out []string
		for _, item := range list {
			if m, ok := item.(map[string]any); ok {
				out = append(out, refIDs(m, path[1:])...)
			}
		}
		return out
	}
	switch t := v.(type) {
	case string:
		return []string{t}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case map[string]any:
		// A template: {"path": ..., "componentId": ...}.
		if id, ok := t["componentId"].(string); ok {
			return []string{id}
		}
	}
	return nil
}

// suggest names the components whose properties best cover the keys of a
// component written without a type, for a model to pick from.
func (c *Catalog) suggest(comp Component) string {
	var keys []string
	for k := range comp {
		if k != "id" {
			keys = append(keys, k)
		}
	}
	best, bestCount := []string(nil), 0
	for _, name := range c.Names() {
		props := map[string]bool{}
		for _, p := range c.Components[name].Properties {
			props[p.Name] = true
		}
		count := 0
		for _, k := range keys {
			if props[k] {
				count++
			}
		}
		switch {
		case count > bestCount:
			best, bestCount = []string{name}, count
		case count == bestCount && count > 0:
			best = append(best, name)
		}
	}
	if len(best) == 0 {
		return ""
	}
	return "; its properties fit " + strings.Join(best, " or ")
}
