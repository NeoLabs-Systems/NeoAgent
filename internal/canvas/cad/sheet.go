package cad

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"reflect"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// overview shows the model from several sides and cut open, under the names that a
// view takes. Props are in the first two pictures: they hide what is behind them, and
// are not what is measured.
func overview(parts []part) *image.NRGBA {
	used, bodies := assembled(parts), assembled(without(parts, isProp))
	lo, hi := render.Extent(bodies)
	middle := lo.Add(hi).Scale(0.5)
	across := 0 // the cut runs the long way, where there is the most to see
	if hi[0]-lo[0] > hi[1]-lo[1] {
		across = 1
	}
	size := func(axis int) string { return render.Number(hi[axis] - lo[axis]) }
	out := render.Tiles([]render.Shot{
		{Bodies: used, Camera: render.Sides["iso"].Camera(), Label: "iso, from the front right"},
		{Bodies: used, Camera: render.Sides["iso-back"].Camera(), Label: "iso-back, from the back left"},
		{Bodies: bodies, Camera: render.Sides["iso-below"].Camera(), Label: "iso-below, from below"},
		{Bodies: bodies, Camera: render.Sides["front"].Camera(), Label: "front, x " + size(0) + " by z " + size(2)},
		{Bodies: bodies, Camera: render.Sides["top"].Camera(), Label: "top, x " + size(0) + " by y " + size(1)},
		{Bodies: bodies, Camera: render.Sides["iso-back"].Camera(), Cut: &render.Section{Axis: across, At: middle[across]}, Label: "cut open at " + "xyz"[across:across+1] + " = " + render.Number(middle[across])},
	})
	legend(out, parts, 14, out.Bounds().Dy()-14)
	return out
}

// chosen are the parts and groups of these names, or all of them.
func chosen(parts []part, only []string) ([]part, error) {
	if len(only) == 0 {
		return parts, nil
	}
	shown := slices.DeleteFunc(slices.Clone(parts), func(p part) bool {
		return !slices.Contains(only, p.Name) && (p.Group == "" || !slices.Contains(only, p.Group))
	})
	if len(shown) == 0 {
		return nil, fmt.Errorf("none of these parts exists: %s. There are: %s", strings.Join(only, ", "), partNames(parts))
	}
	return shown, nil
}

func partNames(parts []part) string {
	names := make([]string, len(parts))
	for i, p := range parts {
		names[i] = p.Name
	}
	return strings.Join(names, ", ")
}

// legend says which color is which part, as far as there is room.
func legend(on *image.NRGBA, parts []part, x, y int) {
	if len(parts) < 2 {
		return
	}
	for i, p := range parts {
		if x > on.Bounds().Dx()-160 {
			render.Write(on, x, y, fmt.Sprintf("and %d more", len(parts)-i))
			return
		}
		render.Patch(on, x, y, p.Color)
		x = render.Write(on, x+17, y, p.Name) + 14
	}
}

// asked reads the words of a view.
func asked(raw json.RawMessage) (viewRequest, error) {
	var req viewRequest
	if len(raw) == 0 {
		return req, nil
	}
	words := json.NewDecoder(bytes.NewReader(raw))
	words.DisallowUnknownFields()
	if err := words.Decode(&req); err != nil {
		return req, &canvas.SourceError{Message: "the view is not understood: " + err.Error()}
	}
	return req, nil
}

// picture draws what a view asks for; without one, the overview. Of a large model
// it also tells the measures of the parts that were asked for.
func picture(m model, req viewRequest) (*canvas.Picture, error) {
	if reflect.DeepEqual(req, viewRequest{}) {
		img, err := render.PNG(overview(m.parts))
		return &canvas.Picture{PNG: img}, err
	}
	shown, err := chosen(m.parts, req.Only)
	if err != nil {
		return nil, &canvas.SourceError{Message: err.Error()}
	}
	img, err := m.single(shown, req)
	if err != nil {
		return nil, &canvas.SourceError{Message: err.Error()}
	}
	out := &canvas.Picture{}
	if len(m.parts) > manyParts && len(req.Only) > 0 {
		out.Facts = facts{Unit: "mm", Parts: measuresOf(shown)}
	}
	out.PNG, err = render.PNG(img)
	return out, err
}
