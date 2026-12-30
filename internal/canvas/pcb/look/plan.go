package look

import (
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
)

// mark is one line, area or text of the drawing.
type mark struct {
	Kind   string  `json:"kind"`
	Comp   int     `json:"comp"` // board.NoComp for none
	Net    int     `json:"net"`  // board.NoNet for none
	Points path    `json:"points"`
	Text   string  `json:"text,omitempty"`
	Size   float64 `json:"size,omitempty"`
	// Side is where a text goes from its point: 1 right, -1 left, 0 both ways.
	Side int `json:"side,omitempty"`
}

// The kinds of marks. Frames, bodies and solids are closed.
const (
	markFrame  = "frame"  // around a group
	markBody   = "body"   // of a part
	markSolid  = "solid"  // filled
	markWire   = "wire"   // of a net
	markLine   = "line"   // of a symbol
	markRef    = "ref"    // the name of a part
	markValue  = "value"  // and its value
	markPin    = "pin"    // the name of a pin
	markNumber = "number" // and its number
	markTag    = "tag"    // the name of a net
	markRail   = "rail"   // the name of a supply
)

// plan is a drawing, or a piece of one.
type plan struct {
	marks []mark
	box   geom.Box
	// What new marks belong to.
	comp, net int
}

func newPlan() *plan {
	return &plan{box: geom.Nothing(), comp: board.NoComp, net: board.NoNet}
}

func (p *plan) add(m mark) {
	m.Comp, m.Net = p.comp, p.net
	for _, q := range m.Points {
		p.box = p.box.Join(geom.Box{Lo: q, Hi: q})
	}
	if m.Text != "" {
		p.box = p.box.Join(m.room())
	}
	p.marks = append(p.marks, m)
}

// room is the space a text takes. The letters of a screen are a little wider than
// those that are printed on a board.
func (m *mark) room() geom.Box {
	long, at := 1.12*ink.Width(m.Text, m.Size), m.Points[0]
	return geom.Around(at.Add(geom.Point{float64(m.Side) * long / 2, 0}), long, m.Size)
}

func (p *plan) draw(kind string, points ...geom.Point) { p.add(mark{Kind: kind, Points: points}) }

func (p *plan) write(kind, text string, x, y, size float64, side int) {
	if text != "" {
		p.add(mark{Kind: kind, Points: path{{x, y}}, Text: text, Size: size, Side: side})
	}
}

// put adds another plan with its upper left corner at a point.
func (p *plan) put(other *plan, corner geom.Point) {
	by := corner.Sub(geom.Point{other.box.Lo[0], other.box.Hi[1]})
	for _, m := range other.marks {
		points := make(path, len(m.Points))
		for i, q := range m.Points {
			points[i] = q.Add(by)
		}
		m.Points = points
		p.marks = append(p.marks, m)
	}
	p.box = p.box.Join(geom.Box{Lo: other.box.Lo.Add(by), Hi: other.box.Hi.Add(by)})
}
