package a2ui

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// pointerTokens splits an RFC 6901 JSON Pointer.
func pointerTokens(pointer string) []string {
	if pointer == "" || pointer == "/" {
		return nil
	}
	parts := strings.Split(strings.TrimPrefix(pointer, "/"), "/")
	for i, p := range parts {
		parts[i] = strings.ReplaceAll(strings.ReplaceAll(p, "~1", "/"), "~0", "~")
	}
	return parts
}

// Lookup reads the value at a JSON Pointer in a data model.
func Lookup(model any, pointer string) (any, bool) {
	cur := model
	for _, tok := range pointerTokens(pointer) {
		switch node := cur.(type) {
		case map[string]any:
			v, ok := node[tok]
			if !ok {
				return nil, false
			}
			cur = v
		case []any:
			i, err := strconv.Atoi(tok)
			if err != nil || i < 0 || i >= len(node) {
				return nil, false
			}
			cur = node[i]
		default:
			return nil, false
		}
	}
	return cur, true
}

// Assign writes a value at a JSON Pointer, creating missing objects but
// preserving existing arrays. Out-of-range array indices leave the model alone.
func Assign(model map[string]any, pointer string, value any) map[string]any {
	result, _ := assign(model, pointer, value)
	return result
}

func assign(model map[string]any, pointer string, value any) (map[string]any, bool) {
	if model == nil {
		model = map[string]any{}
	}
	toks := pointerTokens(pointer)
	if len(toks) == 0 {
		if m, ok := value.(map[string]any); ok {
			return m, true
		}
		return model, false
	}
	return model, assignAt(model, toks, value)
}

func assignAt(cur any, toks []string, value any) bool {
	key := toks[0]
	var child any
	var set func(any)
	switch node := cur.(type) {
	case map[string]any:
		if node == nil {
			return false
		}
		child, set = node[key], func(v any) { node[key] = v }
	case []any:
		index, err := strconv.Atoi(key)
		if err != nil || index < 0 || index >= len(node) {
			return false
		}
		child, set = node[index], func(v any) { node[index] = v }
	default:
		return false
	}
	if len(toks) == 1 {
		set(value)
		return true
	}
	switch next := child.(type) {
	case []any:
		return assignAt(next, toks[1:], value)
	case map[string]any:
		if next != nil {
			return assignAt(next, toks[1:], value)
		}
	}
	next := map[string]any{}
	if !assignAt(next, toks[1:], value) {
		return false
	}
	set(next)
	return true
}

// cloneModel deep-copies a JSON data model.
func cloneModel(model map[string]any) map[string]any {
	raw, err := json.Marshal(model)
	if err != nil {
		return map[string]any{}
	}
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out
}

// scope resolves data bindings: absolute paths against the model, relative
// ones against the current template item.
type scope struct {
	model map[string]any
	base  string
}

func (s scope) abs(path string) string {
	if strings.HasPrefix(path, "/") || s.base == "" {
		return path
	}
	return strings.TrimSuffix(s.base, "/") + "/" + path
}

var placeholder = regexp.MustCompile(`\$\{([^}]*)\}`)

// value resolves a dynamic value: a literal, {"@path": ...} or a formatString
// call. Other function calls run in the renderer and have no value here.
func (s scope) value(v any) (any, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return v, v != nil
	}
	if path, ok := m["@path"].(string); ok {
		return Lookup(s.model, s.abs(path))
	}
	if m["@call"] == "formatString" {
		args, _ := m["args"].(map[string]any)
		format, ok := s.value(args["value"])
		text, isText := format.(string)
		if !ok || !isText {
			return nil, false
		}
		return placeholder.ReplaceAllStringFunc(text, func(match string) string {
			expr := strings.TrimSpace(placeholder.FindStringSubmatch(match)[1])
			if v, ok := Lookup(s.model, s.abs(expr)); ok {
				return display(v)
			}
			return ""
		}), true
	}
	return nil, false
}

func (s scope) text(v any) string {
	r, ok := s.value(v)
	if !ok {
		return ""
	}
	return display(r)
}

// path is the absolute pointer a property is bound to, or "".
func (s scope) path(v any) string {
	if m, ok := v.(map[string]any); ok {
		if p, ok := m["@path"].(string); ok {
			return s.abs(p)
		}
	}
	return ""
}

// display renders a JSON value as text for a person.
func display(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case []any:
		parts := make([]string, 0, len(t))
		for _, item := range t {
			if s := display(item); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ", ")
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(raw)
}
