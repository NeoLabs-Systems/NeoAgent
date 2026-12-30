package look

import (
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// plate is the bare board: its two faces, and then the walls of its edge and holes.
func plate(b Board) (faces [2]render.Body, walls []render.Body) {
	ring := b.Layout.Outline.Ring(0)
	top, below := level(ring, 0), level(ring, -board.Thickness)
	faces[board.Top] = (&solid{}).lid(top).body("#ffffff", glossy)
	faces[board.Back] = (&solid{}).lid(reversed(below)).body("#ffffff", glossy)

	edge, bare, plated := (&solid{}).loft(below, top), &solid{}, &solid{}
	for _, h := range b.Layout.Drills(b.Design) {
		if h.Comp == board.NoComp {
			continue // the mask covers it
		}
		around := h.Shape.Outline(0)
		into := bare
		if h.Plated {
			into = plated
		}
		into.loft(level(around, 0), level(around, -board.Thickness))
	}
	color := epoxy
	if b.Design.Color == "black" {
		color = "#98906a"
	}
	walls = append(walls, edge.body(color, matte))
	if len(bare.points) > 0 {
		walls = append(walls, bare.body(shadedEpoxy, matte))
	}
	if len(plated.points) > 0 {
		walls = append(walls, plated.body(shadedGold, brushed))
	}
	return faces, walls
}

// flat drops the height of a point.
func flat(p render.Vec) geom.Point { return geom.Point{p[0], p[1]} }
