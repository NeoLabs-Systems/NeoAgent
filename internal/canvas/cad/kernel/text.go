package kernel

import (
	"context"
	"encoding/binary"
	"math"
	"strings"
	"sync"

	"github.com/tetratelabs/wazero/api"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// curveSteps is how many straight pieces a curve of a letter becomes.
const curveSteps = 6

var fonts = [2]func() (*sfnt.Font, error){
	sync.OnceValues(func() (*sfnt.Font, error) { return sfnt.Parse(goregular.TTF) }),
	sync.OnceValues(func() (*sfnt.Font, error) { return sfnt.Parse(gobold.TTF) }),
}

type point struct{ x, y float64 }

// textOutline is what the kernel calls for text(): it stores the outline as
// pairs of numbers, contours separated by NaN, and returns their count, or -1
// when the font lacks a character.
func textOutline(ctx context.Context, m api.Module, at, length uint32, size float64, bold, out uint32) int32 {
	raw, ok := m.Memory().Read(at, length)
	if !ok {
		return -1
	}
	contours, ok := outline(string(raw), size, bold != 0)
	if !ok {
		return -1
	}
	var data []byte
	put := func(p point) {
		data = binary.LittleEndian.AppendUint64(data, math.Float64bits(p.x))
		data = binary.LittleEndian.AppendUint64(data, math.Float64bits(p.y))
	}
	for i, contour := range contours {
		if i > 0 {
			put(point{math.NaN(), math.NaN()})
		}
		for _, p := range contour {
			put(p)
		}
	}
	stored, err := write(ctx, m, append(data, 0))
	if err != nil || !m.Memory().WriteUint32Le(out, stored) {
		return -1
	}
	return int32(len(data) / 16)
}

// outline draws a line of text whose capital letters are size high.
func outline(text string, size float64, bold bool) ([][]point, bool) {
	load := fonts[0]
	if bold {
		load = fonts[1]
	}
	font, err := load()
	if err != nil {
		return nil, false
	}
	var buffer sfnt.Buffer
	units := fixed.I(int(font.UnitsPerEm()))
	metrics, err := font.Metrics(&buffer, units, 0)
	if err != nil {
		return nil, false
	}
	scale := size / float64(metrics.CapHeight)
	var contours [][]point
	var pen float64
	var last sfnt.GlyphIndex
	for _, r := range strings.TrimSpace(text) {
		glyph, err := font.GlyphIndex(&buffer, r)
		if err != nil || glyph == 0 {
			return nil, false
		}
		if kern, err := font.Kern(&buffer, last, glyph, units, 0); err == nil && last != 0 {
			pen += float64(kern) * scale
		}
		segments, err := font.LoadGlyph(&buffer, glyph, units, nil)
		if err != nil {
			return nil, false
		}
		at := func(p fixed.Point26_6) point { return point{pen + float64(p.X)*scale, -float64(p.Y) * scale} }
		for _, s := range segments {
			if s.Op == sfnt.SegmentOpMoveTo {
				contours = append(contours, []point{at(s.Args[0])})
				continue
			}
			contour := &contours[len(contours)-1]
			from := (*contour)[len(*contour)-1]
			switch s.Op {
			case sfnt.SegmentOpLineTo:
				*contour = append(*contour, at(s.Args[0]))
			case sfnt.SegmentOpQuadTo:
				*contour = append(*contour, bezier(from, at(s.Args[0]), at(s.Args[0]), at(s.Args[1]), 2)...)
			case sfnt.SegmentOpCubeTo:
				*contour = append(*contour, bezier(from, at(s.Args[0]), at(s.Args[1]), at(s.Args[2]), 3)...)
			}
		}
		advance, err := font.GlyphAdvance(&buffer, glyph, units, 0)
		if err != nil {
			return nil, false
		}
		pen += float64(advance) * scale
		last = glyph
	}
	return contours, true
}

func bezier(a, b, c, d point, degree int) []point {
	out := make([]point, 0, curveSteps)
	for i := 1; i <= curveSteps; i++ {
		t := float64(i) / curveSteps
		u := 1 - t
		if degree == 2 {
			out = append(out, point{u*u*a.x + 2*u*t*b.x + t*t*d.x, u*u*a.y + 2*u*t*b.y + t*t*d.y})
			continue
		}
		out = append(out, point{
			u*u*u*a.x + 3*u*u*t*b.x + 3*u*t*t*c.x + t*t*t*d.x,
			u*u*u*a.y + 3*u*u*t*b.y + 3*u*t*t*c.y + t*t*t*d.y,
		})
	}
	return out
}
