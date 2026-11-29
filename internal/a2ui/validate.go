package a2ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Limits bound what one surface may hold.
type Limits struct {
	MaxComponents int
	MaxDepth      int
	MaxBytes      int
}

// DefaultLimits keep a surface to something a chat can show.
var DefaultLimits = Limits{MaxComponents: 60, MaxDepth: 8, MaxBytes: 32 << 10}

// Validate checks a surface against the protocol schema and the catalog,
// then what a schema cannot say: unique ids, a root, references that resolve,
// no cycles and no components left unreachable.
func (s Surface) Validate(limits Limits) error {
	sp, err := load()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(s.CreateMessage())
	if err != nil {
		return err
	}
	if limits.MaxBytes > 0 && len(raw) > limits.MaxBytes {
		return fmt.Errorf("the surface is %d bytes; keep it under %d", len(raw), limits.MaxBytes)
	}
	if limits.MaxComponents > 0 && len(s.Components) > limits.MaxComponents {
		return fmt.Errorf("the surface has %d components; keep it under %d", len(s.Components), limits.MaxComponents)
	}
	if s.CatalogID != sp.catalog.ID {
		return fmt.Errorf("catalogId must be %q", sp.catalog.ID)
	}
	// The schema validator reports one failure at a time and, inside oneOf,
	// often not the useful one; checking component by component names it.
	var problems errorList
	for i, c := range s.Components {
		if err := validateComponent(sp, c); err != nil {
			problems = append(problems, fmt.Sprintf("components[%d] (id %q): %v", i, c.ID(), err))
		}
	}
	if err := problems.err(); err != nil {
		return err
	}
	if err := validateJSON(sp.toRenderer, s.CreateMessage()); err != nil {
		return fmt.Errorf("createSurface: %v", err)
	}
	return s.checkTree(sp.catalog, limits)
}

func validateComponent(sp *spec, c Component) error {
	name := c.Type()
	if name == "" {
		return fmt.Errorf(`no "component": each component is {"id": ..., "component": <type>, ...that type's properties}, with the type one of %s%s`,
			strings.Join(sp.catalog.Names(), ", "), sp.catalog.suggest(c))
	}
	if sp.catalog.Component(name) == nil {
		return fmt.Errorf("unknown component %q; the catalog has %s", name, strings.Join(sp.catalog.Names(), ", "))
	}
	schema, err := sp.componentSchema(name)
	if err != nil {
		return err
	}
	if err := validateJSON(schema, c); err != nil {
		return tidy(err)
	}
	return nil
}

var schemaPath = regexp.MustCompile(`^/\$defs/[^:/]+(?:/allOf/\d+)?(?:/properties/([^:]+))?: `)

// tidy keeps the innermost failure of a validator error and names the
// property it is about.
func tidy(err error) error {
	msg := err.Error()
	if i := strings.LastIndex(msg, "validating "); i >= 0 {
		msg = msg[i+len("validating "):]
	}
	msg = schemaPath.ReplaceAllStringFunc(msg, func(m string) string {
		if prop := schemaPath.FindStringSubmatch(m)[1]; prop != "" {
			return prop + ": "
		}
		return ""
	})
	return errors.New(msg)
}

// identifier is a UAX #31 identifier, the form renderers require of component
// ids (the same classes the schema's identifier patterns are read with).
var identifier = regexp.MustCompile(`^[\p{L}\p{Nl}_][\p{L}\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}]*$`)

func (s Surface) checkTree(catalog *Catalog, limits Limits) error {
	byID := map[string]Component{}
	var problems errorList
	for _, c := range s.Components {
		id := c.ID()
		if !identifier.MatchString(id) {
			problems = append(problems, fmt.Sprintf("component id %q is not an identifier: use letters, digits and _ only (no - or spaces), not starting with a digit", id))
		}
		if _, dup := byID[id]; dup {
			problems = append(problems, fmt.Sprintf("component id %q is used twice", id))
		}
		byID[id] = c
	}
	if _, ok := byID[RootID]; !ok {
		problems = append(problems, `no component has id "root"`)
	}
	for _, c := range s.Components {
		for _, child := range catalog.Component(c.Type()).childIDs(c) {
			if _, ok := byID[child]; !ok {
				problems = append(problems, fmt.Sprintf("%q refers to missing component %q", c.ID(), child))
			}
		}
	}
	if err := problems.err(); err != nil {
		return err
	}
	seen := map[string]bool{}
	var walk func(id string, depth int, path map[string]bool) error
	walk = func(id string, depth int, path map[string]bool) error {
		if path[id] {
			return fmt.Errorf("component %q contains itself", id)
		}
		if limits.MaxDepth > 0 && depth > limits.MaxDepth {
			return fmt.Errorf("the tree is deeper than %d levels", limits.MaxDepth)
		}
		seen[id] = true
		path[id] = true
		defer delete(path, id)
		c := byID[id]
		for _, child := range catalog.Component(c.Type()).childIDs(c) {
			if err := walk(child, depth+1, path); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(RootID, 1, map[string]bool{}); err != nil {
		return err
	}
	for _, c := range s.Components {
		if !seen[c.ID()] {
			problems = append(problems, fmt.Sprintf("component %q is not reachable from root", c.ID()))
		}
	}
	return problems.err()
}
