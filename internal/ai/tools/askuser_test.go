package tools

import (
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
)

// The example in ask_user's description is what models copy; it has to reach
// the model intact through Compact and be a surface the server accepts and a
// chat can ask.
func TestAskUserExampleIsValid(t *testing.T) {
	r := newRegistry(t)
	var def Definition
	for _, d := range r.Definitions() {
		if d.Name == "ask_user" {
			def = d
		}
	}
	compact, ok := Compact(def, true)
	if !ok {
		t.Fatal("ask_user did not compact")
	}
	description := compact.Description
	_, rest, ok := strings.Cut(description, "Example (one choice, your pick filled in):\n")
	example, _, _ := strings.Cut(rest, "\n")
	if !ok || example == "" {
		t.Fatal("ask_user's compacted description has no example")
	}
	if !strings.Contains(description, "Components (* required):\n") || strings.Contains(description, "{{a2ui.catalog}}") {
		t.Fatal("ask_user's compacted description is missing the expanded A2UI catalog")
	}
	surface, err := a2ui.ParseSurface([]byte(example))
	if err != nil {
		t.Fatal(err)
	}
	surface.ID, surface.CatalogID = "example", a2ui.BasicCatalogID()
	if err := surface.Validate(a2ui.DefaultLimits); err != nil {
		t.Fatalf("the example is not valid A2UI: %v", err)
	}
	form, err := surface.Project()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := form.Choice(); !ok || !form.Supported() {
		t.Fatal("the example should be one choice a chat can ask")
	}
}
