package photo

import (
	"context"
	"image"
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/studio"
)

// scene is everything that stands ready to be taken.
type scene struct {
	thing    Thing
	set      *studio.Set
	light    studio.Light
	backdrop studio.Backdrop
	size     image.Point
	// The camera goes from one side to another, and looks at a point, at focus, at the
	// near bodies or, without any of them, at all there is.
	from, to studio.Angle
	lens     studio.Lens
	point    *render.Vec
	focus    []render.Vec
	near     []int
	at       float64
	seconds  float64
}

func (p Photographer) scene(ctx context.Context, userID int64, thing Thing, w Words, moving bool) (*scene, error) {
	usual, most := usualPicture, mostPicture
	if moving {
		usual, most = usualFilm, mostFilm
	}
	size, err := w.pixels(usual, most)
	if err != nil {
		return nil, err
	}
	m, err := w.mood()
	if err != nil {
		return nil, err
	}
	backdrop, err := w.backdrop(m, func(reference string) (image.Image, error) { return p.hang(ctx, userID, reference) })
	if err != nil {
		return nil, err
	}
	if moving && backdrop.Clear {
		return nil, wrong("a film cannot be transparent: give it a color as background")
	}
	switch {
	case thing.Motion == nil && w.At != 0:
		return nil, wrong("at is a moment of the motion, but nothing moves here")
	case thing.Motion != nil && (w.At < 0 || w.At > thing.Motion.Until):
		return nil, wrong("t runs from 0 to %s, so there is nothing at %s", render.Number(thing.Motion.Until), render.Number(w.At))
	}
	if thing, err = thing.only(w.Only); err != nil {
		return nil, err
	}
	s := &scene{thing: thing, light: m.light, backdrop: backdrop, size: size, from: thing.From, at: w.At, seconds: w.Seconds,
		lens: lens(w), point: w.Focus.point}
	if len(w.Focus.parts) > 0 {
		if s.near, err = thing.find(w.Focus.parts); err != nil {
			return nil, err
		}
	}
	if w.From != nil {
		s.from = studio.Angle(*w.From)
	}
	s.to = s.from
	switch {
	case w.To != nil:
		s.to = studio.Angle(*w.To)
	case thing.Motion == nil: // in a film something should happen
		s.to.Around += 360
	}
	s.set = studio.NewSet(thing.Bodies)
	return s, nil
}

// lens is the one that was asked for. A long one is usual: it does not bend what it shows.
func lens(w Words) studio.Lens {
	out := studio.Lens{Length: or(w.Lens, 70), Zoom: or(w.Zoom, 1), Place: [2]float64{0.5, 0.5}}
	if len(w.Place) == 2 {
		out.Place = [2]float64(w.Place)
	}
	return out
}

func or(v, usual float64) float64 {
	if v == 0 {
		return usual
	}
	return v
}

// take is one picture of a series: where the bodies are, and the camera.
type take struct {
	places []render.Place
	angle  studio.Angle
}

// still is the series of one picture.
func (s *scene) still() []take { return []take{{s.thing.places(s.at), s.from}} }

// series is a film of so many pictures. The camera starts and stops gently, unless it
// goes around and comes back to where it was: then the film can run in a circle.
func (s *scene) series(count int) []take {
	turns := (s.to.Around - s.from.Around) / 360
	circle := s.to.Above == s.from.Above && turns != 0 && turns == math.Trunc(turns)
	out := make([]take, count)
	for i := range out {
		part := float64(i) / float64(max(1, count-1))
		on := part * part * (3 - 2*part)
		if circle {
			on = float64(i) / float64(count)
		}
		out[i].angle = studio.Angle{Around: s.from.Around + on*(s.to.Around-s.from.Around), Above: s.from.Above + on*(s.to.Above-s.from.Above)}
		if s.thing.Motion != nil {
			out[i].places = s.thing.places(part * s.thing.Motion.Until)
		}
	}
	return out
}

// framedMoments is at how many moments of a film it is checked that everything fits in.
const framedMoments = 24

// cameras stand so that all there is to see fits into every picture of a series. Around
// a point they show as much as the whole thing is large.
func (s *scene) cameras(takes []take) []studio.Camera {
	angles := make([]studio.Angle, len(takes))
	for i, t := range takes {
		angles[i] = t.angle
	}
	if s.point != nil {
		lo, hi := render.Extent(s.thing.Bodies)
		return studio.Aimed(*s.point, hi.Sub(lo).Length()/2, angles, s.lens, s.size)
	}
	points := s.focus
	if points == nil {
		near := s.near
		if near == nil {
			near = make([]int, len(s.thing.Bodies))
			for i := range near {
				near[i] = i
			}
		}
		step := max(1, len(takes)/framedMoments)
		for _, i := range near {
			outside := studio.Outermost(s.thing.Bodies[i].Points)
			if s.thing.Motion == nil {
				points = append(points, outside...)
				continue
			}
			for k := 0; k < len(takes); k += step {
				for _, p := range outside {
					points = append(points, takes[k].places[i].Of(p))
				}
			}
		}
	}
	return studio.Framed(points, angles, s.lens, s.size)
}

func (s *scene) shot(t take, camera studio.Camera, quality studio.Quality) studio.Shot {
	return studio.Shot{Set: s.set, Places: t.places, Camera: camera, Light: s.light, Backdrop: s.backdrop, Size: s.size, Quality: quality}
}

func (s *scene) picture(ctx context.Context, crew studio.Crew, quality studio.Quality) ([]byte, error) {
	takes := s.still()
	img, err := crew.Take(ctx, s.shot(takes[0], s.cameras(takes)[0], quality))
	if err != nil {
		return nil, err
	}
	return render.PNG(img)
}
