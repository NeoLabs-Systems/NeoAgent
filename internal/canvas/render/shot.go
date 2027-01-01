package render

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
)

// Shot is one view of some bodies.
type Shot struct {
	Bodies []Body
	Frame  []Body // what has to fit into the picture, if not the bodies
	Camera Camera
	Cut    *Section
	Label  string
	// Ground puts the shadow of the bodies on the plane they stand on.
	Ground bool
}

func (s Shot) frame() []Body {
	if s.Frame != nil {
		return s.Frame
	}
	return s.Bodies
}

// Draw makes a picture of this size.
func (s Shot) Draw(width, height int) *image.NRGBA {
	v := aim(s.frame(), s.Camera, width, height)
	v.see(s.Bodies, s.Camera, s.Cut)
	if s.Ground {
		v.ground(s.Bodies, s.Camera, [2]float64{0.35, 0.2})
	}
	return v.shade(s.Bodies, s.Camera)
}

// A sheet of small views has the room of tiles of this size, Columns side by side.
const tileWidth, tileHeight, Columns = 470, 410, 3

// columns is how many views side by side show the most on a sheet of this size:
// upright ones for what is tall, wide ones for what is long.
func columns(shots []Shot, width, height int) int {
	const narrowest, lowest = 230, 200 // smaller views have no room for their label
	best, most := min(Columns, len(shots)), 0.0
	for n := 1; n <= len(shots); n++ {
		lines, size := (len(shots)+n-1)/n, 0.0
		if width/n < narrowest || height/lines < lowest {
			continue
		}
		for _, s := range shots {
			lo, hi := s.Camera.span(s.frame())
			size += fit(lo, hi, width/n, height/lines)
		}
		if size > most {
			best, most = n, size
		}
	}
	return best
}

// Tiles puts small views side by side on one picture.
func Tiles(shots []Shot) *image.NRGBA {
	width, height := min(Columns, len(shots))*tileWidth, (len(shots)+Columns-1)/Columns*tileHeight
	across := columns(shots, width, height)
	wide, high := width/across, height/((len(shots)+across-1)/across)
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	Clear(out, out.Bounds())
	corner := func(i int) image.Point { return image.Pt(i%across*wide, i/across*high) }
	var wait parallel.Group
	for i, s := range shots {
		wait.Go(func() {
			tile := s.Draw(wide, high)
			draw.Draw(out, tile.Bounds().Add(corner(i)), tile, image.Point{}, draw.Src)
		})
	}
	wait.Wait()
	rule := image.NewUniform(color.NRGBA{222, 218, 210, 255})
	for i, s := range shots {
		at := corner(i)
		draw.Draw(out, image.Rect(at.X, at.Y, at.X+1, at.Y+high), rule, image.Point{}, draw.Src)
		draw.Draw(out, image.Rect(at.X, at.Y, at.X+wide, at.Y+1), rule, image.Point{}, draw.Src)
		Write(out, at.X+14, at.Y+24, s.Label)
	}
	return out
}

// Extent is the box around all of the bodies.
func Extent(bodies []Body) (lo, hi Vec) {
	lo, hi = bodies[0].Bounds()
	for _, b := range bodies[1:] {
		l, h := b.Bounds()
		for k := range 3 {
			lo[k], hi[k] = min(lo[k], l[k]), max(hi[k], h[k])
		}
	}
	return lo, hi
}

// Face is the typeface of pictures at a size in pixels. It is not safe for concurrent
// use.
func Face(size float64) (font.Face, error) {
	parsed, err := opentype.Parse(gomedium.TTF)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(parsed, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}

var face = sync.OnceValues(func() (font.Face, error) { return Face(15) })

// writing guards the face, which is not safe for concurrent use.
var writing sync.Mutex

// Write puts a line of text on a picture and returns where it ends.
func Write(on *image.NRGBA, x, y int, text string) int {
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

// Clear makes room for text on a picture.
func Clear(on *image.NRGBA, where image.Rectangle) {
	draw.Draw(on, where, image.NewUniform(paper), image.Point{}, draw.Src)
}

// Patch is a small square of a color, for a legend. It stands on the line y.
func Patch(on *image.NRGBA, x, y int, color string) {
	draw.Draw(on, image.Rect(x, y-11, x+12, y+1), image.NewUniform(ParseColor(color).NRGBA()), image.Point{}, draw.Src)
}

// Number writes a length without needless digits.
func Number(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// PNG encodes a picture.
func PNG(img image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := png.Encode(&out, img)
	return out.Bytes(), err
}
