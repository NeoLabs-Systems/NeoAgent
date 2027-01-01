// Package studio photographs bodies: with real light, which bounces, mirrors and throws
// soft shadows, on a floor or before a picture. It follows light paths on the
// processor and needs no graphics card and no other program.
package studio

import (
	"context"
	"image"
	"sync/atomic"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// Shot is one picture to take.
type Shot struct {
	Set *Set
	// Places is where the bodies are at this moment, nil for where they were made.
	Places   []render.Place
	Camera   Camera
	Light    Light
	Backdrop Backdrop
	Size     image.Point
	Quality  Quality
}

// Quality is how much work goes into a picture.
type Quality struct {
	// Least and Most are how many light paths every pixel gets, both powers of two. It
	// gets more than the least as long as the picture is less smooth than Smooth, and
	// the most where things meet.
	Least, Most int
	Smooth      float32
	Bounces     int
}

var (
	// Quick is for a look at it, Film for many pictures in a row, and Fine for one.
	Quick = Quality{Least: 4, Most: 4, Bounces: 2}
	Film  = Quality{Least: 4, Most: 16, Smooth: 0.04, Bounces: 2}
	Fine  = Quality{Least: 16, Most: 64, Smooth: 0.02, Bounces: 4}
)

// Crew does the work: on so many processors, telling how far it is.
type Crew struct {
	Workers  int
	Progress func(done float64)
}

// Take takes the picture. A large one is taken in bands, which keeps the memory small.
func (c Crew) Take(ctx context.Context, s Shot) (*image.NRGBA, error) {
	t := s.Set.tree(s.Places)
	eye := s.Set.view(s.Camera, s.Size)
	backdrop := s.Backdrop.behind(s.Size)
	// From below there is no floor, but light.
	floor := t.nodes[0].middle.z - t.nodes[0].half.z - skip
	above := eye.eye.z > floor+0.01
	st := &stage{tree: t, set: s.Set, solids: s.Set.solids, places: s.Places, lamps: s.Light.lamps(s.Camera.around, !above, backdrop),
		floor: floor, grounded: above,
		ground: backdrop.floor, polish: float32(s.Backdrop.Polish), bounces: s.Quality.Bounces,
		behind: func(toward vec) vec { return backdrop.at(eye.place(toward)) }}
	st.glow()
	out := image.NewNRGBA(image.Rectangle{Max: s.Size})
	high := max(tile, bandPixels/s.Size.X/tile*tile)
	for top := 0; top < s.Size.Y; top += high {
		band := image.Rect(0, top, s.Size.X, min(top+high, s.Size.Y))
		f := newNegative(s.Size, image.Rect(0, band.Min.Y-margin, s.Size.X, band.Max.Y+margin), eye, st.grounded && st.polish > 0)
		share := c
		if c.Progress != nil {
			share.Progress = func(done float64) {
				c.Progress((float64(band.Min.Y) + done*float64(band.Dy())) / float64(s.Size.Y))
			}
		}
		if err := f.expose(ctx, st, s.Quality, share); err != nil {
			return nil, err
		}
		if err := f.clean(ctx, c); err != nil {
			return nil, err
		}
		if err := f.develop(ctx, c, backdrop, out, band); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// bandPixels is how much of a picture is taken at once, and margin how many rows more
// on both sides, as cleaning looks that far.
const bandPixels, margin = 1 << 20, 3 * tile

// rows runs a function for every number below n, as long as anybody wants the result.
func (c Crew) rows(ctx context.Context, n int, each func(i int)) error {
	var next atomic.Int64
	var all parallel.Group
	for range min(max(1, c.Workers), n) {
		all.Go(func() {
			for ctx.Err() == nil {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				each(i)
			}
		})
	}
	all.Wait()
	return ctx.Err()
}
