package look

import (
	"image"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// photo takes a picture of the board on a table, from the front or turned over; close
// to a component, or of all of it.
func photo(b Board, turned bool, near, width, height int) *image.NRGBA {
	scale := float64(photoScale)
	if near != board.NoComp {
		scale *= 2
	}
	faces, bodies := plate(b)
	layer, facing := board.Top, 1.0 // the other face lies on the table
	if turned {
		layer, facing = board.Back, -1
	}
	skin := newSkin(b, layer, scale)
	faces[layer].Paint = func(p render.Vec) render.Look { return skin.at(flat(p), facing) }
	bodies = append(bodies, faces[layer])

	var frame []render.Body
	for _, part := range Bodies(b) {
		bodies = append(bodies, part.Bodies...)
		if part.Comp == near {
			frame = slices.Clone(part.Bodies)
		}
	}
	if near == board.NoComp {
		frame = slices.Clone(bodies)
	} else { // with some of what is around it
		court := b.Layout.Places[near].Box(b.Design.Comps[near].Footprint.Court).Grow(1.2)
		frame = append(frame, render.Body{Points: level(court.Corners(), 0)})
	}
	if turned {
		for _, some := range [][]render.Body{bodies, frame} {
			for i := range some {
				some[i] = over(some[i])
			}
		}
	}
	lo, hi := render.Extent(frame)
	size, middle := hi.Sub(lo).Length(), lo.Add(hi).Scale(0.5)
	camera := render.LookFrom(-20, 54).Close(middle, 3.6*size)
	return render.Shot{Bodies: bodies, Frame: frame, Camera: camera}.Photo(width, height)
}

// over turns a body around y, as a hand turns a board.
func over(b render.Body) render.Body {
	turn := func(p render.Vec) render.Vec { return render.Vec{-p[0], p[1], -p[2]} }
	points := make([]render.Vec, len(b.Points))
	for i, p := range b.Points {
		points[i] = turn(p)
	}
	b.Points = points
	if paint := b.Paint; paint != nil {
		b.Paint = func(p render.Vec) render.Look {
			out := paint(turn(p))
			out.Tilt = turn(out.Tilt)
			return out
		}
	}
	return b
}
