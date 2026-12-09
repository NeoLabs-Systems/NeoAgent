package a2ui

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func mustSurface(t *testing.T, raw string) Surface {
	t.Helper()
	s, err := ParseSurface([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if s.CatalogID == "" {
		s.CatalogID = BasicCatalogID()
	}
	return s
}

const choiceSurface = `{"surfaceId":"s1","components":[
 {"id":"root","component":"Column","children":["q","pick","go"]},
 {"id":"q","component":"Text","text":"When should I book the table?"},
 {"id":"pick","component":"ChoicePicker","label":"Time","value":{"@path":"/time"},"options":[{"label":"Friday 19:00","value":"fri"},{"label":"Saturday 20:00","value":"sat"}]},
 {"id":"go","component":"Button","child":"goLabel","action":{"event":{"name":"submit","context":{"time":{"@path":"/time"}}}}},
 {"id":"goLabel","component":"Text","text":"Book it"}
],"dataModel":{"time":["fri"]}}`

func TestValidSurface(t *testing.T) {
	s := mustSurface(t, choiceSurface)
	if err := s.Validate(DefaultLimits); err != nil {
		t.Fatalf("valid surface rejected: %v", err)
	}
}

func TestInvalidSurfaces(t *testing.T) {
	cases := map[string]string{
		"unknown component": `{"surfaceId":"s","components":[{"id":"root","component":"Spreadsheet"}]}`,
		"missing required":  `{"surfaceId":"s","components":[{"id":"root","component":"ChoicePicker","value":["a"]}]}`,
		"no root":           `{"surfaceId":"s","components":[{"id":"top","component":"Text","text":"hi"}]}`,
		"dangling child":    `{"surfaceId":"s","components":[{"id":"root","component":"Column","children":["gone"]}]}`,
		"cycle":             `{"surfaceId":"s","components":[{"id":"root","component":"Card","child":"a"},{"id":"a","component":"Card","child":"root"}]}`,
		"orphan":            `{"surfaceId":"s","components":[{"id":"root","component":"Text","text":"a"},{"id":"x","component":"Text","text":"b"}]}`,
		"duplicate id":      `{"surfaceId":"s","components":[{"id":"root","component":"Column","children":["a"]},{"id":"a","component":"Text","text":"b"},{"id":"a","component":"Text","text":"c"}]}`,
		"hyphenated id":     `{"surfaceId":"s","components":[{"id":"root","component":"Column","children":["choice-1"]},{"id":"choice-1","component":"Text","text":"b"}]}`,
		"bad enum":          `{"surfaceId":"s","components":[{"id":"root","component":"Text","text":"a","variant":"huge"}]}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			err := mustSurface(t, raw).Validate(DefaultLimits)
			if err == nil {
				t.Fatal("accepted")
			}
			t.Log(err)
		})
	}
}

func TestCatalogFromDocument(t *testing.T) {
	c, err := BasicCatalog()
	if err != nil {
		t.Fatal(err)
	}
	col := c.Component("Column")
	if col == nil || len(col.ChildRefs) != 1 || col.ChildRefs[0] != "children" || col.Interactive {
		t.Fatalf("Column: %+v", col)
	}
	if tabs := c.Component("Tabs"); tabs == nil || !strings.Contains(strings.Join(tabs.ChildRefs, ","), "tabs[].child") {
		t.Fatalf("Tabs: %+v", tabs)
	}
	if !c.Component("ChoicePicker").Interactive || !c.Component("Button").Interactive || c.Component("Text").Interactive {
		t.Fatal("interactive components come from Checkable")
	}
	if ref := c.Reference(); !strings.Contains(ref, "ChoicePicker(") || !strings.Contains(ref, "options*") {
		t.Fatalf("reference: %s", ref)
	}
}

func TestParseAction(t *testing.T) {
	msg := map[string]any{"version": "1.0", "action": map[string]any{"name": "submit", "surfaceId": "s1", "sourceComponentId": "go",
		"timestamp": "2026-11-29T10:00:00Z", "context": map[string]any{"time": []any{"sat"}}}}
	a, err := ParseAction(msg)
	if err != nil || a.Name != "submit" || a.SourceComponentID != "go" {
		t.Fatalf("%+v %v", a, err)
	}
	raw, _ := json.Marshal(map[string]any{"version": "1.0", "action": map[string]any{"name": "x"}})
	var bad any
	_ = json.Unmarshal(raw, &bad)
	if _, err := ParseAction(bad); err == nil {
		t.Fatal("incomplete action accepted")
	}
}

func TestProjectChoice(t *testing.T) {
	s := mustSurface(t, choiceSurface)
	f, err := s.Project()
	if err != nil {
		t.Fatal(err)
	}
	if f.Prompt() != "When should I book the table?" || len(f.Fields) != 1 || len(f.Buttons) != 1 || f.Buttons[0].Label != "Book it" {
		t.Fatalf("%+v", f)
	}
	c, ok := f.Choice()
	if !ok || len(c.Options) != 2 || c.Multi {
		t.Fatalf("choice %+v %v", c, ok)
	}
	a, err := f.Pick(c, []string{"sat"}, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if a.Action.Name != "submit" || a.Text != "Time: Saturday 20:00" || display(a.Action.Context["time"]) != "sat" {
		t.Fatalf("%+v", a)
	}
	if _, err := f.Pick(c, []string{"sun"}, time.Now()); err == nil {
		t.Fatal("unknown option accepted")
	}
}

func TestProjectButtonsAndTemplates(t *testing.T) {
	s := mustSurface(t, `{"surfaceId":"s2","components":[
 {"id":"root","component":"Column","children":["intro","items","row"]},
 {"id":"intro","component":"Text","text":{"@call":"formatString","args":{"value":"Delete ${/count} files?"}}},
 {"id":"items","component":"List","children":{"path":"/files","componentId":"file"}},
 {"id":"file","component":"Text","text":{"@path":"name"}},
 {"id":"row","component":"Row","children":["yes","no"]},
 {"id":"yes","component":"Button","child":"yesL","action":{"event":{"name":"delete"}}},
 {"id":"yesL","component":"Text","text":"Delete"},
 {"id":"no","component":"Button","child":"noL","action":{"event":{"name":"keep"}}},
 {"id":"noL","component":"Text","text":"Keep"}
],"dataModel":{"count":2,"files":[{"name":"a.txt"},{"name":"b.txt"}]}}`)
	if err := s.Validate(DefaultLimits); err != nil {
		t.Fatal(err)
	}
	f, _ := s.Project()
	if got := f.Prompt(); got != "Delete 2 files?\na.txt\nb.txt" {
		t.Fatalf("prompt %q", got)
	}
	c, ok := f.Choice()
	if !ok || len(c.Options) != 2 || c.Options[1].Label != "Keep" {
		t.Fatalf("%+v", c)
	}
	a, _ := f.Pick(c, []string{"no"}, time.Now())
	if a.Action.Name != "keep" || a.Text != "Keep" {
		t.Fatalf("%+v", a)
	}
}

func TestProjectFormIsNotAChoice(t *testing.T) {
	s := mustSurface(t, `{"surfaceId":"s3","components":[
 {"id":"root","component":"Column","children":["name","pw","send"]},
 {"id":"name","component":"TextField","label":"Name","value":{"@path":"/name"}},
 {"id":"pw","component":"TextField","label":"Password","value":{"@path":"/pw"},"variant":"obscured"},
 {"id":"send","component":"Button","child":"l","action":{"event":{"name":"send"}}},
 {"id":"l","component":"Text","text":"Send"}
]}`)
	f, _ := s.Project()
	if f.Supported() {
		t.Fatal("a password field is never asked in a chat")
	}
	if _, ok := f.Choice(); ok {
		t.Fatal("not a choice")
	}
	a, err := f.Received(Action{Name: "send", SurfaceID: "s3", SourceComponentID: "send", Timestamp: "2026-11-29T10:00:00Z"}, map[string]any{"name": "Ada"})
	if err != nil || a.Text != "Name: Ada" {
		t.Fatalf("%+v %v", a, err)
	}
}

func TestMissingTypeSuggestsComponents(t *testing.T) {
	s := mustSurface(t, `{"surfaceId":"s","components":[{"id":"root","label":"Which?","options":[{"label":"A","value":"a"}],"type":"choice"}]}`)
	err := s.Validate(DefaultLimits)
	if err == nil || !strings.Contains(err.Error(), `no "component"`) || !strings.Contains(err.Error(), "fit ChoicePicker") {
		t.Fatalf("%v", err)
	}
}

func TestChoiceQuestionIsValid(t *testing.T) {
	surface, err := Choices{Question: "Which table?", Options: []string{"Window", "Bar"}}.Surface()
	if err != nil {
		t.Fatal(err)
	}
	surface.ID, surface.CatalogID = "s", BasicCatalogID()
	if err := surface.Validate(DefaultLimits); err != nil {
		t.Fatal(err)
	}
}

func TestMultipleChoiceQuestionPicksSeveral(t *testing.T) {
	if _, err := (Choices{Question: "Which?", Options: []string{"A", "B"}, Multi: true}).Surface(); err == nil {
		t.Fatal("a multiple choice without a send label must be refused")
	}
	surface, err := Choices{Question: "Which toppings?", Options: []string{"Cheese", "Olives", "Basil"}, Multi: true, SendLabel: "Order"}.Surface()
	if err != nil {
		t.Fatal(err)
	}
	surface.ID, surface.CatalogID = "s", BasicCatalogID()
	if err := surface.Validate(DefaultLimits); err != nil {
		t.Fatal(err)
	}
	form, err := surface.Project()
	if err != nil {
		t.Fatal(err)
	}
	choice, ok := form.Choice()
	if !ok || !choice.Multi || len(choice.Options) != 3 {
		t.Fatalf("not a multiple choice: %+v %v", choice, ok)
	}
	answer, err := form.Pick(choice, []string{"choice_1", "choice_3"}, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if answer.Text != "Cheese, Basil" {
		t.Fatalf("answer text %q", answer.Text)
	}
	if got := answer.Action.Context["answer"]; !reflect.DeepEqual(got, []any{"choice_1", "choice_3"}) {
		t.Fatalf("context %v", got)
	}
}
