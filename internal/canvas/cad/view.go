package cad

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// viewRequest is one picture the agent asked for, in the words of the guide.
type viewRequest struct {
	From    direction `json:"from"`
	Around  spot      `json:"around"`
	Size    float64   `json:"size"`
	Section *struct {
		Axis string  `json:"axis"`
		At   float64 `json:"at"`
	} `json:"section"`
	Only    []string `json:"only"`
	Printed bool     `json:"printed"`
	At      moments  `json:"at"`
	// Render asks for a draft of a picture or film, in the words of photo.
	Render json.RawMessage `json:"render"`
}

// direction is where the camera stands: on a usual side, or so many degrees
// around to the right and up.
type direction struct {
	camera render.Camera
	words  string
}

// leftOut says that a word is there without a value, which means the same as not there.
func leftOut(raw []byte) bool { return string(raw) == "null" }

func usual(side string) direction { return direction{render.Cameras[side], "from " + side} }

func (d *direction) UnmarshalJSON(raw []byte) error {
	var side string
	var angles []float64
	switch {
	case leftOut(raw):
	case json.Unmarshal(raw, &side) == nil && render.Cameras[side] != render.Camera{}:
		*d = usual(side)
	case json.Unmarshal(raw, &angles) == nil && len(angles) == 2 && math.Abs(angles[1]) <= 90:
		*d = direction{render.LookFrom(angles[0], angles[1]), fmt.Sprintf("from %s° right, %s° up", render.Number(angles[0]), render.Number(angles[1]))}
	default:
		return fmt.Errorf("there is no view from %s: use front, back, left, right, top, bottom, iso, iso-back, iso-below, or [degrees to the right of the front, degrees up]", raw)
	}
	return nil
}

// spot is what a close picture is about: parts and groups by name, or a point.
type spot struct {
	names []string
	point *render.Vec
}

func (s *spot) UnmarshalJSON(raw []byte) error {
	if leftOut(raw) {
		return nil
	}
	var name string
	if json.Unmarshal(raw, &name) == nil {
		s.names = []string{name}
		return nil
	}
	if json.Unmarshal(raw, &s.names) == nil {
		return nil
	}
	s.names = nil
	var at []float64
	if json.Unmarshal(raw, &at) != nil || len(at) != 3 {
		return fmt.Errorf("around takes the name of a part or a group, or a point [x, y, z], not %s", raw)
	}
	s.point = (*render.Vec)(at)
	return nil
}

// moments are values of t: one, or a list of them.
type moments []float64

func (m *moments) UnmarshalJSON(raw []byte) error {
	if leftOut(raw) {
		return nil
	}
	var one float64
	if json.Unmarshal(raw, &one) == nil {
		*m = moments{one}
		return nil
	}
	return json.Unmarshal(raw, (*[]float64)(m))
}

// closeUp is what has to be in the picture of these bodies and how to say so,
// nothing for all of them.
func (req viewRequest) closeUp(parts []part, bodies []render.Body) ([]render.Body, string, error) {
	if req.Size < 0 {
		return nil, "", errors.New("size is in millimetres, more than 0")
	}
	if req.Around.point != nil {
		return req.closeTo(*req.Around.point, bodies)
	}
	words := ""
	if names := req.Around.names; len(names) > 0 {
		near, err := chosen(parts, names)
		if err != nil {
			return nil, "", err
		}
		words = ", around " + strings.Join(names, ", ")
		bodies = slices.DeleteFunc(slices.Clone(bodies), func(b render.Body) bool {
			return !slices.ContainsFunc(near, func(p part) bool { return p.Name == b.Name })
		})
	} else if req.Size == 0 {
		return nil, "", nil
	}
	if req.Size == 0 {
		return bodies, words, nil
	}
	lo, hi := render.Extent(bodies)
	return []render.Body{req.From.camera.Window(lo.Add(hi).Scale(0.5), req.Size)}, words, nil
}

func (req viewRequest) closeTo(at render.Vec, bodies []render.Body) ([]render.Body, string, error) {
	lo, hi := render.Extent(bodies)
	size := req.Size
	if size == 0 {
		size = hi.Sub(lo).Length() / 6
	}
	for k := range 3 {
		if at[k] < lo[k]-size/2 || at[k] > hi[k]+size/2 {
			return nil, "", fmt.Errorf("there is nothing around %s: the model reaches from %s to %s", place(at), place(lo), place(hi))
		}
	}
	return []render.Body{req.From.camera.Window(at, size)}, ", around " + place(at), nil
}

func place(p render.Vec) string {
	return "[" + render.Number(p[0]) + ", " + render.Number(p[1]) + ", " + render.Number(p[2]) + "]"
}

// single draws what was asked for: one view, or one for each moment.
func (m model) single(shown []part, req viewRequest) (*image.NRGBA, error) {
	if req.From == (direction{}) {
		req.From = usual("iso")
	}
	s := render.Shot{Bodies: assembled(shown), Camera: req.From.camera, Label: req.From.words}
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
		if math.Abs(s.Camera.Sees(axis)) < 1e-6 {
			return nil, fmt.Errorf("%s a cut across %s is not visible: look from another side", req.From.words, cut.Axis)
		}
		s.Cut = &render.Section{Axis: axis, At: cut.At}
		s.Label += ", cut open at " + cut.Axis + " = " + render.Number(cut.At)
	}
	if len(req.At) > 0 {
		return m.film(shown, s, req)
	}
	frame, words, err := req.closeUp(shown, s.Bodies)
	if err != nil {
		return nil, err
	}
	s.Frame, s.Label = frame, s.Label+words
	return large(s, shown), nil
}

func large(s render.Shot, parts []part) *image.NRGBA {
	const width, height, line = 1100, 820, 42
	out := s.Draw(width, height)
	render.Clear(out, image.Rect(0, 0, width, line))
	render.Write(out, 16, 28, s.Label)
	if len(parts) > 1 {
		render.Clear(out, image.Rect(0, height-line, width, height))
		legend(out, parts, 16, height-15)
	}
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
				shots[i].Bodies[k] = s.Bodies[k].Placed(placeOf(p.Pivot, poseAt(p.Poses, t/m.motion.Until)))
			}
		}
		near, words, err := req.closeUp(parts, shots[i].Bodies)
		if err != nil {
			return nil, err
		}
		if near == nil {
			near = shots[i].Bodies
		}
		if len(shots) == 1 {
			shots[i].Frame, shots[i].Label = near, s.Label+words+", t = "+render.Number(t)
			return large(shots[i], parts), nil
		}
		frame = append(frame, near...)
	}
	for i := range shots {
		shots[i].Frame = frame
	}
	return render.Tiles(shots), nil
}
