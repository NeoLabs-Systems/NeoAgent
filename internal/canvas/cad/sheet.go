package cad

import (
	"bytes"
	"encoding/json"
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
}

const tileWidth, tileHeight = 470, 410

// overview shows the model from several sides and cut open.
func overview(parts []part) *image.NRGBA {
	bodies := assembled(parts)
	lo, hi := extent(bodies)
	middle := lo.add(hi).scale(0.5)
	tiles := []struct {
		camera string
		cut    *section
		label  string
	}{
		{"iso", nil, "from the front right"},
		{"iso-back", nil, "from the back left"},
		{"iso-below", nil, "from below"},
		{"front", nil, "front, x " + number(hi[0]-lo[0]) + " by z " + number(hi[2]-lo[2])},
		{"top", nil, "top, x " + number(hi[0]-lo[0]) + " by y " + number(hi[1]-lo[1])},
		{"iso-back", &section{axis: 0, at: middle[0]}, "cut open at x = " + number(middle[0])},
	}
	const columns = 3
	out := image.NewNRGBA(image.Rect(0, 0, columns*tileWidth, (len(tiles)/columns)*tileHeight))
	var wait sync.WaitGroup
	for i, t := range tiles {
		wait.Go(func() {
			at := image.Pt(i%columns*tileWidth, i/columns*tileHeight)
			cam := cameras[t.camera]
			tile := draw3D(bodies, cam, t.cut, tileWidth, tileHeight, false)
			draw.Draw(out, tile.Bounds().Add(at), tile, image.Point{}, draw.Src)
		})
	}
	wait.Wait()
	rule := image.NewUniform(color.NRGBA{222, 218, 210, 255})
	for i := 1; i < columns; i++ {
		draw.Draw(out, image.Rect(i*tileWidth, 0, i*tileWidth+1, out.Bounds().Dy()), rule, image.Point{}, draw.Src)
	}
	draw.Draw(out, image.Rect(0, tileHeight, out.Bounds().Dx(), tileHeight+1), rule, image.Point{}, draw.Src)
	for i, t := range tiles {
		write(out, i%columns*tileWidth+14, i/columns*tileHeight+24, t.label)
	}
	if len(parts) > 1 {
		legend(out, parts, 14, tileHeight-14)
	}
	return out
}

// single draws the one view that was asked for.
func single(parts []part, req viewRequest) (*image.NRGBA, error) {
	if req.From == "" {
		req.From = "iso"
	}
	cam, ok := cameras[req.From]
	if !ok {
		return nil, fmt.Errorf("there is no view from %q: use front, back, left, right, top, bottom, iso, iso-back or iso-below", req.From)
	}
	shown := slices.Clone(parts)
	if len(req.Only) > 0 {
		shown = slices.DeleteFunc(shown, func(p part) bool { return !slices.Contains(req.Only, p.Name) })
		if len(shown) == 0 {
			return nil, fmt.Errorf("none of these parts exists: %s. There are: %s", strings.Join(req.Only, ", "), partNames(parts))
		}
	}
	bodies, label := assembled(shown), "from "+req.From
	if req.Printed {
		bodies, label = plate(shown), label+", as printed"
	}
	var cut *section
	if s := req.Section; s != nil {
		axis := strings.Index("xyz", s.Axis)
		if axis < 0 || s.Axis == "" {
			return nil, fmt.Errorf("a section needs an axis of x, y or z, not %q", s.Axis)
		}
		lo, hi := extent(bodies)
		if s.At <= lo[axis] || s.At >= hi[axis] {
			return nil, fmt.Errorf("a section at %s = %s misses the model, which reaches from %s to %s", s.Axis, number(s.At), number(lo[axis]), number(hi[axis]))
		}
		if math.Abs(cam.toward[axis]) < 1e-6 {
			return nil, fmt.Errorf("from %s a cut across %s is not visible: look from another side", req.From, s.Axis)
		}
		cut = &section{axis: axis, at: s.At}
		label += ", cut open at " + s.Axis + " = " + number(s.At)
	}
	out := draw3D(bodies, cam, cut, 1100, 820, false)
	write(out, 16, 28, label)
	if len(shown) > 1 {
		legend(out, shown, 16, out.Bounds().Dy()-18)
	}
	return out, nil
}

// portrait is the picture for people.
func portrait(parts []part) *image.NRGBA {
	return draw3D(assembled(parts), cameras["iso"], nil, 1600, 1200, true)
}

func draw3D(bodies []body, cam camera, cut *section, width, height int, ground bool) *image.NRGBA {
	v := look(bodies, cam, cut, width, height)
	if ground {
		v.ground(bodies, cam)
	}
	return v.shade(bodies, cam)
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

// legend says which color is which part.
func legend(on *image.NRGBA, parts []part, x, y int) {
	for _, p := range parts {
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

// picture draws what a view asks for; without one, the overview.
func picture(parts []part, raw json.RawMessage) ([]byte, error) {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == "{}" {
		return encodePNG(overview(parts))
	}
	var req viewRequest
	words := json.NewDecoder(bytes.NewReader(raw))
	words.DisallowUnknownFields()
	if err := words.Decode(&req); err != nil {
		return nil, &canvas.SourceError{Message: "the view is not understood: " + err.Error()}
	}
	img, err := single(parts, req)
	if err != nil {
		return nil, &canvas.SourceError{Message: err.Error()}
	}
	return encodePNG(img)
}
