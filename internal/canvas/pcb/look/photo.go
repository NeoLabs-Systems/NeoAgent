package look

import (
	"context"
	"image"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/photo"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/studio"
)

// The sides from which a board looks best. Seen from above is its front.
var front, back = studio.Angle{Around: -20, Above: 54}, studio.Angle{Around: 200, Above: -54}

// Thing is the board as it stands before a camera. What belongs to a component has its
// name, and scale is how many pixels a millimetre of the board's faces has.
func Thing(b Board, scale float64) photo.Thing {
	faces, bodies := plate(b)
	for layer := range faces {
		skin := sync.OnceValue(func() *skin { return newSkin(b, board.Layer(layer), scale) })
		faces[layer].Paint = func(p render.Vec) render.Look { return skin().at(flat(p)) }
		bodies = append(bodies, faces[layer])
	}
	for i := range bodies {
		bodies[i].Name = "board"
	}
	for _, part := range Bodies(b) {
		for _, body := range part.Bodies {
			body.Name = b.Design.Comps[part.Comp].Ref
			bodies = append(bodies, body)
		}
	}
	return photo.Thing{Bodies: bodies, From: front}
}

// quick is a small photo of the board from its front or its back; close to a component,
// or of all of it.
func quick(ctx context.Context, b Board, turned bool, near, width, height int) (*image.NRGBA, error) {
	scale, focus := float64(photoScale), []render.Vec(nil)
	if near != board.NoComp { // with some of what is around it
		scale *= 2
		court := b.Layout.Places[near].Box(b.Design.Comps[near].Footprint.Court).Grow(1.2)
		focus = level(court.Corners(), 0)
	}
	thing := Thing(b, scale)
	if turned {
		thing.From = back
	}
	return photo.Quick(ctx, thing, focus, image.Pt(width, height))
}
