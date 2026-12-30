package cad

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// viewRequest is one picture the agent asked for, in the words of the guide.
type viewRequest struct {
	From    string `json:"from"`
	Section *struct {
		Axis string  `json:"axis"`
		At   float64 `json:"at"`
	} `json:"section"`
	Only    []string `json:"only"`
	Printed bool     `json:"printed"`
	At      moments  `json:"at"`
}

// moments are values of t: one, or a list of them.
type moments []float64

func (m *moments) UnmarshalJSON(raw []byte) error {
	var one float64
	if json.Unmarshal(raw, &one) == nil {
		*m = moments{one}
		return nil
	}
	return json.Unmarshal(raw, (*[]float64)(m))
}

// overview shows the model from several sides and cut open. Props are in the first
// two pictures: they hide what is behind them, and are not what is measured.
func overview(parts []part) *image.NRGBA {
	used, bodies := assembled(parts), assembled(without(parts, isProp))
	lo, hi := render.Extent(bodies)
	middle := lo.Add(hi).Scale(0.5)
	size := func(axis int) string { return render.Number(hi[axis] - lo[axis]) }
	out := render.Tiles([]render.Shot{
		{Bodies: used, Camera: render.Cameras["iso"], Label: "from the front right"},
		{Bodies: used, Camera: render.Cameras["iso-back"], Label: "from the back left"},
		{Bodies: bodies, Camera: render.Cameras["iso-below"], Label: "from below"},
		{Bodies: bodies, Camera: render.Cameras["front"], Label: "front, x " + size(0) + " by z " + size(2)},
		{Bodies: bodies, Camera: render.Cameras["top"], Label: "top, x " + size(0) + " by y " + size(1)},
		{Bodies: bodies, Camera: render.Cameras["iso-back"], Cut: &render.Section{Axis: 0, At: middle[0]}, Label: "cut open at x = " + render.Number(middle[0])},
	})
	legend(out, parts, 14, render.TileHeight-14)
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

// single draws what was asked for: one view, or one for each moment.
func (m model) single(shown []part, req viewRequest) (*image.NRGBA, error) {
	if req.From == "" {
		req.From = "iso"
	}
	cam, ok := render.Cameras[req.From]
	if !ok {
		return nil, fmt.Errorf("there is no view from %q: use front, back, left, right, top, bottom, iso, iso-back or iso-below", req.From)
	}
	s := render.Shot{Bodies: assembled(shown), Camera: cam, Label: "from " + req.From}
	if req.Printed {
		shown = without(shown, notPrinted)
		if len(shown) == 0 {
			return nil, errors.New("none of these parts is printed")
		}
		s.Bodies, s.Label = plate(shown), s.Label+", as printed"
	}
	if cut := req.Section; cut != nil {
		axis := strings.Index("xyz", cut.Axis)
		if axis < 0 || cut.Axis == "" {
			return nil, fmt.Errorf("a section needs an axis of x, y or z, not %q", cut.Axis)
		}
		lo, hi := render.Extent(s.Bodies)
		if cut.At <= lo[axis] || cut.At >= hi[axis] {
			return nil, fmt.Errorf("a section at %s = %s misses the model, which reaches from %s to %s", cut.Axis, render.Number(cut.At), render.Number(lo[axis]), render.Number(hi[axis]))
		}
		if math.Abs(cam.Sees(axis)) < 1e-6 {
			return nil, fmt.Errorf("from %s a cut across %s is not visible: look from another side", req.From, cut.Axis)
		}
		s.Cut = &render.Section{Axis: axis, At: cut.At}
		s.Label += ", cut open at " + cut.Axis + " = " + render.Number(cut.At)
	}
	if len(req.At) > 0 {
		return m.film(shown, s, req)
	}
	return large(s, shown), nil
}

func large(s render.Shot, parts []part) *image.NRGBA {
	out := s.Draw(1100, 820)
	render.Write(out, 16, 28, s.Label)
	legend(out, parts, 16, out.Bounds().Dy()-18)
	return out
}

// film shows a view at several moments of the motion, all in the same frame.
func (m model) film(parts []part, s render.Shot, req viewRequest) (*image.NRGBA, error) {
	switch {
	case m.motion == nil:
		return nil, errors.New("at is a moment of the motion, but nothing moves here: give a part a motion")
	case req.Printed:
		return nil, errors.New("at and printed do not go together: parts do not move on the print bed")
	case len(req.At) > 2*render.Columns:
		return nil, fmt.Errorf("at takes up to %d moments", 2*render.Columns)
	}
	shots, frame := make([]render.Shot, len(req.At)), []render.Body{}
	for i, t := range req.At {
		if t < 0 || t > m.motion.Until {
			return nil, fmt.Errorf("t runs from 0 to %s, so there is nothing at %s", render.Number(m.motion.Until), render.Number(t))
		}
		shots[i] = render.Shot{Bodies: slices.Clone(s.Bodies), Camera: s.Camera, Cut: s.Cut, Label: "t = " + render.Number(t)}
		for k, p := range parts {
			if p.Poses != nil {
				shots[i].Bodies[k] = posed(s.Bodies[k], p.Pivot, poseAt(p.Poses, t/m.motion.Until))
			}
		}
		frame = append(frame, shots[i].Bodies...)
	}
	if len(shots) == 1 {
		shots[0].Label = s.Label + ", t = " + render.Number(req.At[0])
		return large(shots[0], parts), nil
	}
	for i := range shots {
		shots[i].Frame = frame
	}
	return render.Tiles(shots), nil
}

// portrait is the picture for people.
func portrait(parts []part) *image.NRGBA {
	return render.Shot{Bodies: assembled(parts), Camera: render.Cameras["iso"], Ground: true}.Draw(1600, 1200)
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

// picture draws what a view asks for; without one, the overview. Of a large model
// it also tells the measures of the parts that were asked for.
func picture(m model, raw json.RawMessage) (*canvas.Picture, error) {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == "{}" {
		img, err := render.PNG(overview(m.parts))
		return &canvas.Picture{PNG: img}, err
	}
	var req viewRequest
	words := json.NewDecoder(bytes.NewReader(raw))
	words.DisallowUnknownFields()
	if err := words.Decode(&req); err != nil {
		return nil, &canvas.SourceError{Message: "the view is not understood: " + err.Error()}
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
