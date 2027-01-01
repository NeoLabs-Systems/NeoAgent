package photo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/studio"
)

// Words are how a picture or a film is to look, as the guides teach them. Every one can
// be left out.
type Words struct {
	// From is where the camera stands, and To where it ends in a film.
	From *side `json:"from"`
	To   *side `json:"to"`
	// Zoom 2 shows things twice as large. Lens is its length in millimetres.
	Zoom float64 `json:"zoom"`
	Lens float64 `json:"lens"`
	// Place is where in the picture the middle of the things lies, from 0 to 1.
	Place []float64 `json:"place"`
	// Size is the width and the height in pixels.
	Size []int `json:"size"`
	// Seconds is how long a film is.
	Seconds float64 `json:"seconds"`
	// At is the moment of the motion in a picture.
	At float64 `json:"at"`
	// Only shows nothing but these parts, and Focus goes close to something.
	Only  names `json:"only"`
	Focus spot  `json:"focus"`

	Background names  `json:"background"`
	Light      string `json:"light"`
}

// side is a name out of render.Sides, or degrees around and above.
type side studio.Angle

func (s *side) UnmarshalJSON(raw []byte) error {
	var name string
	if json.Unmarshal(raw, &name) == nil {
		at, ok := render.Sides[name]
		if !ok {
			return fmt.Errorf("there is no side %q: use %s, or [degrees around, degrees above]", name, strings.Join(slices.Sorted(maps.Keys(render.Sides)), ", "))
		}
		*s = side{at[0], at[1]}
		return nil
	}
	var at []float64
	if json.Unmarshal(raw, &at) != nil || len(at) != 2 {
		return fmt.Errorf("a side is a name such as \"iso\", or [degrees around, degrees above], not %s", raw)
	}
	if at[1] < -90 || at[1] > 90 {
		return fmt.Errorf("a camera stands from -90 to 90 degrees above, not %s", render.Number(at[1]))
	}
	*s = side{at[0], at[1]}
	return nil
}

// names are one, or a list of them.
type names []string

func (n *names) UnmarshalJSON(raw []byte) error {
	var one string
	if string(raw) != "null" && json.Unmarshal(raw, &one) == nil {
		*n = names{one}
		return nil
	}
	return json.Unmarshal(raw, (*[]string)(n))
}

// spot is what to look at: parts and groups by their names, or a point of the model.
type spot struct {
	parts names
	point *render.Vec
}

func (s *spot) UnmarshalJSON(raw []byte) error {
	var at []float64
	if json.Unmarshal(raw, &at) != nil || len(at) == 0 {
		return json.Unmarshal(raw, &s.parts)
	}
	if len(at) != 3 {
		return fmt.Errorf("a point is [x, y, z] in millimetres, not %s", raw)
	}
	s.point = &render.Vec{at[0], at[1], at[2]}
	return nil
}

func wrong(format string, args ...any) error {
	return &canvas.SourceError{Message: fmt.Sprintf(format, args...)}
}

// read understands the words.
func read(raw json.RawMessage) (Words, error) {
	var w Words
	if len(raw) == 0 {
		return w, nil
	}
	words := json.NewDecoder(bytes.NewReader(raw))
	words.DisallowUnknownFields()
	if err := words.Decode(&w); err != nil {
		return w, wrong("this is not understood for a render: %v. It takes from, to, zoom, lens, place, size, seconds, at, only, focus, background and light", err)
	}
	for _, v := range []struct {
		name     string
		value    float64
		from, to float64
	}{{"zoom", w.Zoom, 0.1, 20}, {"lens", w.Lens, 12, 400}, {"seconds", w.Seconds, 0.5, 60}} {
		if v.value != 0 && (v.value < v.from || v.value > v.to) {
			return w, wrong("%s goes from %s to %s, not %s", v.name, render.Number(v.from), render.Number(v.to), render.Number(v.value))
		}
	}
	if len(w.Place) > 0 && (len(w.Place) != 2 || min(w.Place[0], w.Place[1]) < 0 || max(w.Place[0], w.Place[1]) > 1) {
		return w, wrong("place is [to the right, down], each from 0 to 1, not %v", w.Place)
	}
	return w, nil
}

// moves says that these words are about a film.
func (w Words) moves() bool { return w.To != nil || w.Seconds != 0 }

// pixels is the size that was asked for, or this one.
func (w Words) pixels(usual image.Point, most int) (image.Point, error) {
	if len(w.Size) == 0 {
		return usual, nil
	}
	if len(w.Size) != 2 || min(w.Size[0], w.Size[1]) < 64 || max(w.Size[0], w.Size[1]) > most {
		return usual, wrong("size is [width, height], each from 64 to %d pixels, not %v", most, w.Size)
	}
	return image.Pt(w.Size[0], w.Size[1]), nil
}

// mood is a light and the background that suits it.
type mood struct {
	light       studio.Light
	top, bottom string
}

const usualMood = "soft"

var moods = map[string]mood{
	"soft": {studio.Soft, "#efedea", "#efedea"},
	"sun":  {studio.Sun, "#dde5ea", "#ece7dc"},
	"warm": {studio.Warm, "#dcc6a8", "#ead8bf"},
	"dark": {studio.Dark, "#1b1c20", "#2b2c31"},
}

// backdrop is the background that suits the light.
func (m mood) backdrop() studio.Backdrop { return between(m.top, m.bottom) }

func (w Words) mood() (mood, error) {
	if w.Light == "" {
		return moods[usualMood], nil
	}
	m, ok := moods[w.Light]
	if !ok {
		return m, wrong("there is no light %q: use %s", w.Light, strings.Join(slices.Sorted(maps.Keys(moods)), ", "))
	}
	return m, nil
}

var isColor = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// fades is how much darker a plain background gets to the corners.
const fades = 0.16

// between is a background from one color to another.
func between(top, bottom string) studio.Backdrop {
	return studio.Backdrop{Top: render.ParseColor(top), Bottom: render.ParseColor(bottom), Fades: fades}
}

// backdrop is the background. open reads a picture of the user.
func (w Words) backdrop(m mood, open func(reference string) (image.Image, error)) (studio.Backdrop, error) {
	colors := !slices.ContainsFunc(w.Background, func(name string) bool { return !isColor.MatchString(name) })
	switch {
	case len(w.Background) == 0:
		return m.backdrop(), nil
	case colors && len(w.Background) == 1:
		return between(w.Background[0], w.Background[0]), nil
	case colors && len(w.Background) == 2:
		return between(w.Background[0], w.Background[1]), nil
	case len(w.Background) > 1:
		return studio.Backdrop{}, wrong("a background of two is two colors, such as [\"#dfe8f0\", \"#ffffff\"] from top to bottom, not %v", []string(w.Background))
	}
	switch name := w.Background[0]; name {
	case "transparent":
		return studio.Backdrop{Clear: true}, nil
	case "studio":
		out := between("#d3d5d8", "#8d9096")
		out.Polish = 1
		return out, nil
	default:
		picture, err := open(name)
		return studio.Backdrop{Picture: picture}, err
	}
}
