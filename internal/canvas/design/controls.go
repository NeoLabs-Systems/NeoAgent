package design

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
)

const controlsFile = "controls.json"

// control is a setting declared in controls.json. Every control reaches a page
// in three ways: as a CSS variable, as a data attribute of <html>, and as
// {{name}} in its texts.
type control struct {
	canvas.Control
}

var (
	controlName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	hexColor    = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
)

// readControls reads the declared controls and sets them to values.
func readControls(files canvas.Files, values canvas.Values) ([]control, error) {
	raw, ok := files[controlsFile]
	if !ok {
		return nil, nil
	}
	var declared []struct {
		Name, Label, Group, Unit string
		Value                    any
		Min, Max, Step           *float64
		Options                  []any
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&declared); err != nil {
		return nil, &canvas.SourceError{
			Message: err.Error(), Where: at(controlsFile, 1+bytes.Count([]byte(raw)[:min(int(dec.InputOffset()), len(raw))], []byte("\n"))),
			Hint: `It is a list like [{"name": "accent", "label": "Accent", "value": "#e4572e"}]; the fields are name, label, group, value, min, max, step, unit and options.`,
		}
	}
	out := make([]control, 0, len(declared))
	for _, d := range declared {
		c := control{canvas.Control{
			Name: d.Name, Label: d.Label, Group: d.Group, Unit: d.Unit, Default: d.Value, Min: d.Min, Max: d.Max, Step: d.Step, Options: d.Options,
		}}
		if err := c.settle(values[d.Name]); err != nil {
			return nil, &canvas.SourceError{Message: fmt.Sprintf("control %q: %v", d.Name, err), Where: controlsFile}
		}
		if slices.ContainsFunc(out, func(o control) bool { return o.Name == c.Name }) {
			return nil, &canvas.SourceError{Message: fmt.Sprintf("there are two controls named %q", c.Name), Where: controlsFile}
		}
		out = append(out, c)
	}
	return out, nil
}

// settle works out what kind of control it is and what it is set to. A setting
// that no longer fits, after the agent changed the control, is let go.
func (c *control) settle(set any) error {
	if !controlName.MatchString(c.Name) {
		return errors.New("a name has small letters, digits and -, and starts with a letter")
	}
	if c.Label == "" {
		c.Label = strings.ToUpper(c.Name[:1]) + strings.ReplaceAll(c.Name[1:], "-", " ")
	}
	c.Value = c.Default
	switch v := c.Default.(type) {
	case bool:
		c.Type = "switch"
		if on, ok := set.(bool); ok {
			c.Value = on
		}
	case float64:
		c.Type = "number"
		if len(c.Options) > 0 {
			return c.choose(set)
		}
		if n, ok := set.(float64); ok {
			c.Value = c.within(n)
		}
	case string:
		c.Type = "text"
		if len(c.Options) > 0 {
			return c.choose(set)
		}
		if hexColor.MatchString(v) {
			c.Type = "color"
		}
		if s, ok := set.(string); ok && (c.Type == "text" || hexColor.MatchString(s)) {
			c.Value = s
		}
	default:
		return errors.New("the value is a number, a text, a color like #e4572e, or true or false")
	}
	return nil
}

func (c *control) choose(set any) error {
	c.Type = "choice"
	if !slices.Contains(c.Options, c.Default) {
		return errors.New("its value is not one of its options")
	}
	if slices.Contains(c.Options, set) {
		c.Value = set
	}
	return nil
}

func (c *control) within(n float64) float64 {
	if c.Min != nil {
		n = math.Max(n, *c.Min)
	}
	if c.Max != nil {
		n = math.Min(n, *c.Max)
	}
	return n
}

// text is the setting as people read it.
func (c control) text() string {
	switch v := c.Value.(type) {
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return fmt.Sprint(c.Value)
}

// css is the setting as a CSS variable holds it.
func (c control) css() string {
	switch c.Type {
	case "number":
		return c.text() + c.Unit
	case "switch":
		if c.Value == true {
			return "1"
		}
		return "0"
	case "text":
		quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\a `, "<", `\3c `).Replace(c.text())
		return `"` + quoted + `"`
	}
	return c.text()
}

// settings are all controls as a page takes them.
type settings struct {
	Variables  map[string]string `json:"variables"`
	Attributes map[string]string `json:"attributes"`
}

func settingsOf(controls []control) settings {
	s := settings{Variables: map[string]string{}, Attributes: map[string]string{}}
	for _, c := range controls {
		s.Variables["--"+c.Name], s.Attributes["data-"+c.Name] = c.css(), c.text()
	}
	return s
}

var placeholder = regexp.MustCompile(`\{\{\s*([a-z][a-z0-9-]*)\s*\}\}`)

// fill puts the settings into a text of a page. missing gets the names that no
// control has.
func fill(text string, controls []control, missing func(name string)) string {
	return placeholder.ReplaceAllStringFunc(text, func(match string) string {
		name := placeholder.FindStringSubmatch(match)[1]
		for _, c := range controls {
			if c.Name == name {
				return html.EscapeString(c.text())
			}
		}
		missing(name)
		return match
	})
}
