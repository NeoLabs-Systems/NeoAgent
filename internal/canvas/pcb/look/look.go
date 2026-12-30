// Package look shows boards: as they will lie on a table, as copper and as a
// circuit; as pictures, for the viewer, and as a 3D file. Outlines, pads, copper and
// print are exact. Heights and colors of the parts are typical ones.
package look

import (
	"math"
	"strconv"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// Board is what there is to show.
type Board struct {
	Design  *board.Design
	Layout  *board.Layout
	Ink     *ink.Ink
	Reports []*verdict.Report
}

// What surfaces are like.
var (
	matte   = render.Finish{Gloss: 0.12}
	satin   = render.Finish{Gloss: 0.4}
	glossy  = render.Finish{Gloss: 0.85}
	metal   = render.Finish{Metal: 1, Gloss: 0.75}
	brushed = render.Finish{Metal: 1, Gloss: 0.45}
)

// The colors of what every board has.
const (
	gold  = "#d9b061"
	tin   = "#d2d4d8"
	steel = "#cfd2d8"
	epoxy = "#bcae78" // the edge of the board
	// Little light gets into a hole.
	shadedEpoxy = "#7d7350"
	shadedGold  = "#7f6130"
	molded      = "#212226" // chips
	marked      = "#a9acb3" // what a laser writes on them
)

// masks are the colors of the solder mask, over the bare board and over copper, and
// of the print on it.
var masks = map[string][3][3]uint8{
	"green":  {{12, 70, 42}, {24, 106, 63}, {246, 246, 242}},
	"black":  {{17, 18, 21}, {33, 35, 40}, {244, 244, 242}},
	"blue":   {{11, 40, 100}, {24, 68, 146}, {246, 246, 246}},
	"red":    {{122, 14, 18}, {166, 30, 32}, {250, 246, 244}},
	"purple": {{48, 19, 84}, {78, 38, 126}, {246, 244, 250}},
	"white":  {{234, 234, 230}, {220, 221, 218}, {30, 30, 32}},
	"yellow": {{192, 146, 12}, {218, 176, 32}, {28, 26, 20}},
}

func maskOf(d *board.Design) [3][3]uint8 {
	if m, ok := masks[d.Color]; ok {
		return m
	}
	return masks["green"]
}

// up puts a point of the plane at a height.
func up(p geom.Point, z float64) render.Vec { return render.Vec{p[0], p[1], z} }

// path is a line as the viewer gets it: x, y, x, y, ... in hundredths.
type path []geom.Point

func (p path) MarshalJSON() ([]byte, error) {
	out := []byte{'['}
	for i, q := range p {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(strconv.AppendFloat(out, short(q[0]), 'f', -1, 64), ',')
		out = strconv.AppendFloat(out, short(q[1]), 'f', -1, 64)
	}
	return append(out, ']'), nil
}

// short rounds to hundredths; the viewer cannot show more.
func short(v float64) float64 { return math.Round(v*100)/100 + 0 }
