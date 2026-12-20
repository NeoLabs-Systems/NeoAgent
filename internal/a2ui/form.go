package a2ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// FieldKind is what a form field asks for.
type FieldKind string

const (
	FieldChoice FieldKind = "choice"
	FieldText   FieldKind = "text"
	FieldNumber FieldKind = "number"
	FieldToggle FieldKind = "toggle"
	FieldDate   FieldKind = "date"
)

// Option is one choice of a choice field.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Field is one input of a surface.
type Field struct {
	ComponentID string    `json:"componentId"`
	Kind        FieldKind `json:"kind"`
	Label       string    `json:"label,omitempty"`
	// Path is where the input writes in the data model; "" when unbound.
	Path    string   `json:"path,omitempty"`
	Options []Option `json:"options,omitempty"`
	Multi   bool     `json:"multi,omitempty"`
}

// Button is a control that sends an action to the agent.
type Button struct {
	ComponentID string `json:"componentId"`
	Label       string `json:"label"`
	Action      string `json:"action"`
	// Primary is the button the surface suggests ("variant": "primary").
	Primary     bool           `json:"primary,omitempty"`
	Context     map[string]any `json:"-"`
	UserMessage any            `json:"-"`
}

// Form is a surface reduced to what a person is asked: the text it shows, the
// inputs it takes and the buttons that answer it.
type Form struct {
	SurfaceID string   `json:"surfaceId"`
	Text      []string `json:"text,omitempty"`
	Fields    []Field  `json:"fields,omitempty"`
	Buttons   []Button `json:"buttons,omitempty"`
	// Unsupported names interactive components no projector reduces: the
	// surface can only be answered where it renders.
	Unsupported []string `json:"unsupported,omitempty"`

	model map[string]any
}

// projector reduces one component of the catalog to form parts. Components
// without one are walked for their children; an interactive component
// without one makes the form unsupported outside a renderer.
type projector func(p *projection, c Component, sc scope)

// projectors map the basic catalog's components to their meaning in a form.
// They are filled in init: a button reads its label through the walk that
// reads them.
var projectors map[string]projector

func init() {
	projectors = map[string]projector{
		"Text": func(p *projection, c Component, sc scope) {
			if t := strings.TrimSpace(sc.text(c["text"])); t != "" {
				p.form.Text = append(p.form.Text, t)
			}
		},
		"ChoicePicker": func(p *projection, c Component, sc scope) {
			f := Field{ComponentID: c.ID(), Kind: FieldChoice, Label: sc.text(c["label"]), Path: sc.path(c["value"]),
				Multi: c["variant"] == "multipleSelection"}
			options, _ := c["options"].([]any)
			for _, raw := range options {
				o, _ := raw.(map[string]any)
				value, _ := o["value"].(string)
				f.Options = append(f.Options, Option{Value: value, Label: sc.text(o["label"])})
			}
			p.form.Fields = append(p.form.Fields, f)
		},
		"TextField": func(p *projection, c Component, sc scope) {
			// A hidden entry (a password) is never asked for in a chat.
			if c["variant"] == "obscured" {
				p.unsupported(c)
				return
			}
			kind := FieldText
			if c["variant"] == "number" {
				kind = FieldNumber
			}
			p.form.Fields = append(p.form.Fields, Field{ComponentID: c.ID(), Kind: kind, Label: sc.text(c["label"]), Path: sc.path(c["value"])})
		},
		"CheckBox": func(p *projection, c Component, sc scope) {
			p.form.Fields = append(p.form.Fields, Field{ComponentID: c.ID(), Kind: FieldToggle, Label: sc.text(c["label"]), Path: sc.path(c["value"])})
		},
		"Slider": func(p *projection, c Component, sc scope) {
			p.form.Fields = append(p.form.Fields, Field{ComponentID: c.ID(), Kind: FieldNumber, Label: sc.text(c["label"]), Path: sc.path(c["value"])})
		},
		"DateTimeInput": func(p *projection, c Component, sc scope) {
			p.form.Fields = append(p.form.Fields, Field{ComponentID: c.ID(), Kind: FieldDate, Label: sc.text(c["label"]), Path: sc.path(c["value"])})
		},
		"Button": func(p *projection, c Component, sc scope) {
			action, _ := c["action"].(map[string]any)
			event, ok := action["event"].(map[string]any)
			if !ok {
				// A renderer-side function (openUrl): nothing reaches the agent.
				return
			}
			name, _ := event["name"].(string)
			context, _ := event["context"].(map[string]any)
			label := strings.Join(p.textOf(fmt.Sprint(c["child"]), sc), " ")
			p.form.Buttons = append(p.form.Buttons, Button{ComponentID: c.ID(), Label: label, Action: name, Context: context,
				UserMessage: event["userMessage"], Primary: c["variant"] == "primary"})
		},
	}
}

// ownsChildren are the projectors that read their children themselves.
var ownsChildren = map[string]bool{"Button": true}

type projection struct {
	catalog *Catalog
	byID    map[string]Component
	form    *Form
}

func (p *projection) unsupported(c Component) {
	p.form.Unsupported = append(p.form.Unsupported, c.Type())
}

func (p *projection) visit(id string, sc scope) {
	c, ok := p.byID[id]
	if !ok {
		return
	}
	spec := p.catalog.Component(c.Type())
	if proj, ok := projectors[c.Type()]; ok {
		proj(p, c, sc)
		if ownsChildren[c.Type()] {
			return
		}
	} else if spec != nil && spec.Interactive {
		p.unsupported(c)
	}
	if spec == nil {
		return
	}
	for _, ref := range spec.ChildRefs {
		p.visitRef(c, strings.Split(ref, "[]."), sc)
	}
}

// visitRef follows one child reference; a template repeats its component
// once per item of the list it is bound to.
func (p *projection) visitRef(obj map[string]any, path []string, sc scope) {
	v := obj[path[0]]
	if len(path) > 1 {
		list, _ := v.([]any)
		for _, item := range list {
			if m, ok := item.(map[string]any); ok {
				p.visitRef(m, path[1:], sc)
			}
		}
		return
	}
	switch t := v.(type) {
	case string:
		p.visit(t, sc)
	case []any:
		for _, item := range t {
			if id, ok := item.(string); ok {
				p.visit(id, sc)
			}
		}
	case map[string]any:
		id, _ := t["componentId"].(string)
		listPath, _ := t["path"].(string)
		items, _ := Lookup(sc.model, sc.abs(listPath))
		list, _ := items.([]any)
		for i := range list {
			p.visit(id, scope{model: sc.model, base: sc.abs(listPath) + "/" + strconv.Itoa(i)})
		}
	}
}

// textOf is the text a subtree shows (a button's label).
func (p *projection) textOf(id string, sc scope) []string {
	sub := &projection{catalog: p.catalog, byID: p.byID, form: &Form{}}
	sub.visit(id, sc)
	return sub.form.Text
}

// Project reduces a surface to its form.
func (s Surface) Project() (*Form, error) {
	catalog, err := BasicCatalog()
	if err != nil {
		return nil, err
	}
	p := &projection{catalog: catalog, byID: map[string]Component{}, form: &Form{SurfaceID: s.ID, model: cloneModel(s.DataModel)}}
	for _, c := range s.Components {
		p.byID[c.ID()] = c
	}
	p.visit(RootID, scope{model: p.form.model})
	return p.form, nil
}

// Prompt is the text the surface shows, in order.
func (f *Form) Prompt() string { return strings.Join(f.Text, "\n") }

// Answerable reports whether anything on the surface sends an answer.
func (f *Form) Answerable() bool { return len(f.Buttons) > 0 }

// Supported reports whether the form can be asked outside a renderer.
func (f *Form) Supported() bool { return len(f.Unsupported) == 0 }

// Choice is a form that is one pick from a list: one choice field with one
// button to send it, or a set of buttons and no fields.
type Choice struct {
	Options []Option
	Multi   bool
	field   *Field
	button  *Button
}

// Choice is the form as a single choice, when it is one.
func (f *Form) Choice() (Choice, bool) {
	if !f.Supported() {
		return Choice{}, false
	}
	switch {
	case len(f.Fields) == 0 && len(f.Buttons) > 0:
		c := Choice{}
		for _, b := range f.Buttons {
			c.Options = append(c.Options, Option{Value: b.ComponentID, Label: b.Label})
		}
		return c, true
	case len(f.Fields) == 1 && f.Fields[0].Kind == FieldChoice && f.Fields[0].Path != "" && len(f.Buttons) == 1 && len(f.Fields[0].Options) > 0:
		return Choice{Options: f.Fields[0].Options, Multi: f.Fields[0].Multi, field: &f.Fields[0], button: &f.Buttons[0]}, true
	}
	return Choice{}, false
}

// Answer is a submitted form: the action a renderer would have sent, the data
// model it was sent with, and the answer as the person's message.
type Answer struct {
	Action    Action
	DataModel map[string]any
	Text      string
}

// ErrNoSuchChoice is a choice that is not one of the options.
var ErrNoSuchChoice = errors.New("a2ui: no such choice")

// Pick answers a Choice with option values, as pressing the button would.
func (f *Form) Pick(c Choice, values []string, at time.Time) (Answer, error) {
	if len(values) == 0 || (!c.Multi && len(values) > 1) {
		return Answer{}, ErrNoSuchChoice
	}
	for _, v := range values {
		if !slices.ContainsFunc(c.Options, func(o Option) bool { return o.Value == v }) {
			return Answer{}, ErrNoSuchChoice
		}
	}
	model := cloneModel(f.model)
	button := c.button
	if c.field == nil {
		for i := range f.Buttons {
			if f.Buttons[i].ComponentID == values[0] {
				button = &f.Buttons[i]
			}
		}
	} else {
		picked := make([]any, len(values))
		for i, v := range values {
			picked[i] = v
		}
		var ok bool
		model, ok = assign(model, c.field.Path, picked)
		if !ok {
			return Answer{}, ErrNoSuchChoice
		}
	}
	return f.submit(button, model, at), nil
}

// Received is an action a renderer sent, with the data model it had.
func (f *Form) Received(a Action, model map[string]any) (Answer, error) {
	if model == nil {
		model = cloneModel(f.model)
	}
	for i := range f.Buttons {
		b := &f.Buttons[i]
		if b.ComponentID == a.SourceComponentID && b.Action == a.Name {
			answer := f.submit(b, model, at(a.Timestamp))
			// The renderer resolved the context; it is what the action says.
			answer.Action.Context = a.Context
			return answer, nil
		}
	}
	return Answer{}, fmt.Errorf("a2ui: no button %q sends %q", a.SourceComponentID, a.Name)
}

func at(ts string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Now()
	}
	return t
}

func (f *Form) submit(b *Button, model map[string]any, when time.Time) Answer {
	sc := scope{model: model}
	context := map[string]any{}
	for k, v := range b.Context {
		if r, ok := sc.value(v); ok {
			context[k] = r
		}
	}
	action := Action{Name: b.Action, SurfaceID: f.SurfaceID, SourceComponentID: b.ComponentID,
		Timestamp: when.UTC().Format(time.RFC3339Nano), Context: context, UserMessage: sc.text(b.UserMessage)}
	return Answer{Action: action, DataModel: model, Text: f.describe(b, model, action.UserMessage)}
}

// describe writes an answer as the person would say it: the button they
// pressed, when it is a choice among several, and each field's value in the
// surface's own words.
func (f *Form) describe(b *Button, model map[string]any, userMessage string) string {
	var lines []string
	switch {
	case userMessage != "":
		lines = append(lines, userMessage)
	case len(f.Buttons) > 1 || len(f.Fields) == 0:
		lines = append(lines, b.Label)
	}
	for _, field := range f.Fields {
		v, ok := Lookup(model, field.Path)
		if field.Path == "" || !ok {
			continue
		}
		value := field.valueText(v)
		if value == "" {
			continue
		}
		if field.Label != "" {
			value = field.Label + ": " + value
		}
		lines = append(lines, value)
	}
	return strings.Join(lines, "\n")
}

func (field Field) valueText(v any) string {
	if field.Kind != FieldChoice {
		return display(v)
	}
	var picked []string
	switch t := v.(type) {
	case []any:
		for _, item := range t {
			picked = append(picked, display(item))
		}
	default:
		picked = append(picked, display(t))
	}
	labels := make([]string, 0, len(picked))
	for _, value := range picked {
		label := value
		for _, o := range field.Options {
			if o.Value == value {
				label = o.Label
			}
		}
		labels = append(labels, label)
	}
	return strings.Join(labels, ", ")
}

// Initial is the data model the surface started with.
func (f *Form) Initial() map[string]any { return cloneModel(f.model) }

// KeptSuggestion reports whether an answer is what the surface suggested: the
// inputs left at the values the agent filled in, or the one primary button
// pressed. Nil means the surface suggested nothing to keep.
func (f *Form) KeptSuggestion(a Answer) *bool {
	if len(f.Fields) == 0 {
		var primary *Button
		for i := range f.Buttons {
			if f.Buttons[i].Primary {
				if primary != nil {
					return nil
				}
				primary = &f.Buttons[i]
			}
		}
		if primary == nil {
			return nil
		}
		kept := primary.ComponentID == a.Action.SourceComponentID
		return &kept
	}
	suggested := false
	kept := true
	for _, field := range f.Fields {
		initial, ok := Lookup(f.model, field.Path)
		if field.Path == "" || !ok || initial == nil {
			continue
		}
		suggested = true
		now, _ := Lookup(a.DataModel, field.Path)
		kept = kept && display(now) == display(initial)
	}
	if !suggested {
		return nil
	}
	return &kept
}
