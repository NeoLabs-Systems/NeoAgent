package cad

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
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

// shot is one view of the bodies.
type shot struct {
	bodies []body
	frame  []body // what has to fit into the picture, if not the bodies
	cam    camera
	cut    *section
	label  string
}

func (s shot) draw(width, height int, ground bool) *image.NRGBA {
	frame := s.frame
	if frame == nil {
		frame = s.bodies
	}
	v := aim(frame, s.cam, width, height)
	for i, b := range s.bodies {
		v.fill(b, int16(i+1), s.cam, s.cut)
	}
	if ground {
		v.ground(s.bodies, s.cam)
	}
	return v.shade(s.bodies, s.cam)
}

const tileWidth, tileHeight, columns = 470, 410, 3

// tiles puts small views side by side on one picture.
func tiles(shots []shot) *image.NRGBA {
	lines := (len(shots) + columns - 1) / columns
	out := image.NewNRGBA(image.Rect(0, 0, min(columns, len(shots))*tileWidth, lines*tileHeight))
	draw.Draw(out, out.Bounds(), image.NewUniform(paper), image.Point{}, draw.Src)
	var wait sync.WaitGroup
	for i, s := range shots {
		wait.Go(func() {
			tile := s.draw(tileWidth, tileHeight, false)
			draw.Draw(out, tile.Bounds().Add(image.Pt(i%columns*tileWidth, i/columns*tileHeight)), tile, image.Point{}, draw.Src)
		})
	}
	wait.Wait()
	rule := image.NewUniform(color.NRGBA{222, 218, 210, 255})
	for i, s := range shots {
		x, y := i%columns*tileWidth, i/columns*tileHeight
		draw.Draw(out, image.Rect(x, y, x+1, y+tileHeight), rule, image.Point{}, draw.Src)
		draw.Draw(out, image.Rect(x, y, x+tileWidth, y+1), rule, image.Point{}, draw.Src)
		write(out, x+14, y+24, s.label)
	}
	return out
}

// overview shows the model from several sides and cut open.
func overview(parts []part) *image.NRGBA {
	bodies := assembled(parts)
	lo, hi := extent(bodies)
	middle := lo.add(hi).scale(0.5)
	size := func(axis int) string { return number(hi[axis] - lo[axis]) }
	out := tiles([]shot{
		{bodies: bodies, cam: cameras["iso"], label: "from the front right"},
		{bodies: bodies, cam: cameras["iso-back"], label: "from the back left"},
		{bodies: bodies, cam: cameras["iso-below"], label: "from below"},
		{bodies: bodies, cam: cameras["front"], label: "front, x " + size(0) + " by z " + size(2)},
		{bodies: bodies, cam: cameras["top"], label: "top, x " + size(0) + " by y " + size(1)},
		{bodies: bodies, cam: cameras["iso-back"], cut: &section{axis: 0, at: middle[0]}, label: "cut open at x = " + number(middle[0])},
	})
	legend(out, parts, 14, tileHeight-14)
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
	cam, ok := cameras[req.From]
	if !ok {
		return nil, fmt.Errorf("there is no view from %q: use front, back, left, right, top, bottom, iso, iso-back or iso-below", req.From)
	}
	s := shot{bodies: assembled(shown), cam: cam, label: "from " + req.From}
	if req.Printed {
		shown = slices.DeleteFunc(slices.Clone(shown), func(p part) bool { return p.Bought })
		if len(shown) == 0 {
			return nil, errors.New("none of these parts is printed")
		}
		s.bodies, s.label = plate(shown), s.label+", as printed"
	}
	if cut := req.Section; cut != nil {
		axis := strings.Index("xyz", cut.Axis)
		if axis < 0 || cut.Axis == "" {
			return nil, fmt.Errorf("a section needs an axis of x, y or z, not %q", cut.Axis)
		}
		lo, hi := extent(s.bodies)
		if cut.At <= lo[axis] || cut.At >= hi[axis] {
			return nil, fmt.Errorf("a section at %s = %s misses the model, which reaches from %s to %s", cut.Axis, number(cut.At), number(lo[axis]), number(hi[axis]))
		}
		if math.Abs(cam.toward[axis]) < 1e-6 {
			return nil, fmt.Errorf("from %s a cut across %s is not visible: look from another side", req.From, cut.Axis)
		}
		s.cut = &section{axis: axis, at: cut.At}
		s.label += ", cut open at " + cut.Axis + " = " + number(cut.At)
	}
	if len(req.At) > 0 {
		return m.film(shown, s, req)
	}
	return s.large(shown), nil
}

func (s shot) large(parts []part) *image.NRGBA {
	out := s.draw(1100, 820, false)
	write(out, 16, 28, s.label)
	legend(out, parts, 16, out.Bounds().Dy()-18)
	return out
}

// film shows a view at several moments of the motion, all in the same frame.
func (m model) film(parts []part, s shot, req viewRequest) (*image.NRGBA, error) {
	switch {
	case m.motion == nil:
		return nil, errors.New("at is a moment of the motion, but nothing moves here: give a part a motion")
	case req.Printed:
		return nil, errors.New("at and printed do not go together: parts do not move on the print bed")
	case len(req.At) > 2*columns:
		return nil, fmt.Errorf("at takes up to %d moments", 2*columns)
	}
	shots, frame := make([]shot, len(req.At)), []body{}
	for i, t := range req.At {
		if t < 0 || t > m.motion.Until {
			return nil, fmt.Errorf("t runs from 0 to %s, so there is nothing at %s", number(m.motion.Until), number(t))
		}
		shots[i] = shot{bodies: slices.Clone(s.bodies), cam: s.cam, cut: s.cut, label: "t = " + number(t)}
		for k, p := range parts {
			if p.Poses != nil {
				shots[i].bodies[k] = s.bodies[k].posed(p.Pivot, poseAt(p.Poses, t/m.motion.Until))
			}
		}
		frame = append(frame, shots[i].bodies...)
	}
	if len(shots) == 1 {
		shots[0].label = s.label + ", t = " + number(req.At[0])
		return shots[0].large(parts), nil
	}
	for i := range shots {
		shots[i].frame = frame
	}
	return tiles(shots), nil
}

// portrait is the picture for people.
func portrait(parts []part) *image.NRGBA {
	return shot{bodies: assembled(parts), cam: cameras["iso"]}.draw(1600, 1200, true)
}

func extent(bodies []body) (lo, hi vec) {
	lo, hi = bodies[0].bounds()
	for _, b := range bodies[1:] {
		l, h := b.bounds()
		for k := range 3 {
			lo[k], hi[k] = min(lo[k], l[k]), max(hi[k], h[k])
		}
	}
	return lo, hi
}

func partNames(parts []part) string {
	names := make([]string, len(parts))
	for i, p := range parts {
		names[i] = p.Name
	}
	return strings.Join(names, ", ")
}

var face = sync.OnceValues(func() (font.Face, error) {
	parsed, err := opentype.Parse(gomedium.TTF)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(parsed, &opentype.FaceOptions{Size: 15, DPI: 72, Hinting: font.HintingFull})
})

// writing guards the face, which is not safe for concurrent use.
var writing sync.Mutex

// write puts a line of text on a picture and returns where it ends.
func write(on *image.NRGBA, x, y int, text string) int {
	f, err := face()
	if err != nil {
		return x
	}
	writing.Lock()
	defer writing.Unlock()
	d := font.Drawer{Dst: on, Src: image.NewUniform(color.NRGBA{58, 54, 48, 255}), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(text)
	return d.Dot.X.Ceil()
}

// legend says which color is which part, as far as there is room.
func legend(on *image.NRGBA, parts []part, x, y int) {
	if len(parts) < 2 {
		return
	}
	for i, p := range parts {
		if x > on.Bounds().Dx()-160 {
			write(on, x, y, fmt.Sprintf("and %d more", len(parts)-i))
			return
		}
		c := parseColor(p.Color)
		patch := image.NewUniform(color.NRGBA{encode(c[0]), encode(c[1]), encode(c[2]), 255})
		draw.Draw(on, image.Rect(x, y-11, x+12, y+1), patch, image.Point{}, draw.Src)
		x = write(on, x+17, y, p.Name) + 14
	}
}

// number writes a length without needless digits.
func number(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

func encodePNG(img image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := png.Encode(&out, img)
	return out.Bytes(), err
}

// picture draws what a view asks for; without one, the overview. Of a large model
// it also tells the measures of the parts that were asked for.
func picture(m model, raw json.RawMessage) (*canvas.Picture, error) {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == "{}" {
		img, err := encodePNG(overview(m.parts))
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
	out.PNG, err = encodePNG(img)
	return out, err
}
