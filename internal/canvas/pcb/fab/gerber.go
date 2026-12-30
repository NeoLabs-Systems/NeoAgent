package fab

import (
	"fmt"
	"math"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
)

// gerber is a drawing in the format of the photo plotters: apertures that are
// flashed or drawn along a line, and areas.
type gerber struct {
	head, body strings.Builder
	apertures  map[string]int // the number of each
	order      []string
	current    string
	net        string
}

// newGerber starts a file. function says what the layer is for; negative ones show
// where something is missing, as the openings of a solder mask.
func newGerber(function string, negative bool) *gerber {
	polarity := "Positive"
	if negative {
		polarity = "Negative"
	}
	g := &gerber{apertures: map[string]int{}}
	fmt.Fprintf(&g.head, "%%TF.GenerationSoftware,NeoLabs,NeoAgent*%%\n%%TF.SameCoordinates,Original*%%\n%%TF.FileFunction,%s*%%\n%%TF.FilePolarity,%s*%%\n%%FSLAX46Y46*%%\n%%MOMM*%%\n", function, polarity)
	g.body.WriteString("G01*\n%LPD*%\n")
	return g
}

func (g *gerber) line(format string, args ...any) { fmt.Fprintf(&g.body, format+"\n", args...) }

// use picks an aperture, which is made when it is new.
func (g *gerber) use(format string, args ...any) {
	aperture := fmt.Sprintf(format, args...)
	if aperture == g.current {
		return
	}
	if _, ok := g.apertures[aperture]; !ok {
		g.order = append(g.order, aperture)
		g.apertures[aperture] = len(g.order) + 9 // the numbers start at 10
	}
	g.current = aperture
	g.line("D%d*", g.apertures[aperture])
}

// on says which net the following copper belongs to.
func (g *gerber) on(net string) {
	net = plain(net)
	if net == g.net {
		return
	}
	if g.net != "" {
		g.line("%%TD*%%")
	}
	if net != "" {
		g.line("%%TO.N,%s*%%", net)
	}
	g.net = net
}

const (
	draw  = 1
	move  = 2
	flash = 3
)

// at does something at a point; the format counts in millionths of a millimetre.
func (g *gerber) at(p geom.Point, operation int) {
	g.line("X%dY%dD0%d*", int64(math.Round(p[0]*1e6)), int64(math.Round(p[1]*1e6)), operation)
}

func (g *gerber) path(points []geom.Point) {
	for i, p := range points {
		if i == 0 {
			g.at(p, move)
		} else {
			g.at(p, draw)
		}
	}
}

func (g *gerber) stroke(width float64, points ...geom.Point) {
	g.use("C,%.6f", width)
	g.path(points)
}

func (g *gerber) disc(p geom.Point, diameter float64) {
	g.use("C,%.6f", diameter)
	g.at(p, flash)
}

func (g *gerber) ring(ring []geom.Point) {
	g.line("G36*")
	g.path(append(ring[:len(ring):len(ring)], ring[0]))
	g.line("G37*")
}

// area fills a region and clears its holes.
func (g *gerber) area(r geom.Region) {
	g.ring(r[0])
	if len(r) == 1 {
		return
	}
	g.line("%%LPC*%%")
	for _, hole := range r[1:] {
		g.ring(hole)
	}
	g.line("%%LPD*%%")
}

// pad flashes a pad of a component, scaled and then grown.
func (g *gerber) pad(p parts.Pad, place board.Place, scale, grow float64) {
	w, h := p.W*scale+2*grow, p.H*scale+2*grow
	if place.Turn%180 != 0 {
		w, h = h, w
	}
	switch p.Form {
	case parts.Rect:
		g.use("R,%.6fX%.6f", w, h)
	case parts.Round:
		g.use("C,%.6f", w)
	case parts.Oval:
		g.use("O,%.6fX%.6f", w, h)
	}
	g.at(place.Point(p.At), flash)
}

func (g *gerber) bytes() []byte {
	for _, aperture := range g.order {
		fmt.Fprintf(&g.head, "%%ADD%d%s*%%\n", g.apertures[aperture], aperture)
	}
	return []byte(g.head.String() + g.body.String() + "M02*\n")
}

// plain keeps what every reader accepts in names.
func plain(s string) string {
	return strings.Map(func(c rune) rune {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("_+-.", c) {
			return c
		}
		return '_'
	}, s)
}
