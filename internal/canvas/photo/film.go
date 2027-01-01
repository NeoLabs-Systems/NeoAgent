package photo

import (
	"context"
	"image"
	"math"
	"time"

	"golang.org/x/image/draw"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/studio"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/video"
)

const (
	// rate is how many pictures a second has.
	rate = 24
	// usualSeconds is how long a film is in which nothing moves but the camera.
	usualSeconds = 6
	// tried is after how many pictures one knows how long the others take.
	tried = 3
)

// film takes picture after picture. Beside the film it returns some moments of it.
func (s *scene) film(ctx context.Context, crew studio.Crew) (*canvas.Output, error) {
	s.size = image.Pt(s.size.X&^1, s.size.Y&^1)
	film, err := video.New(ctx, s.size, rate)
	if err != nil {
		return nil, err
	}
	defer film.Close(context.WithoutCancel(ctx))
	takes := s.series(max(2, int(math.Round(s.length()*rate))))
	cameras, page := s.cameras(takes), newContact(s.size)
	started, progress := time.Now(), crew.Progress
	for i, t := range takes {
		if progress != nil {
			crew.Progress = func(done float64) { progress((float64(i) + done) / float64(len(takes))) }
		}
		if i == tried {
			if err := inTime(ctx, time.Since(started)*time.Duration(len(takes)-i)/time.Duration(i)); err != nil {
				return nil, err
			}
		}
		img, err := crew.Take(ctx, s.shot(t, cameras[i], studio.Film))
		if err != nil {
			return nil, err
		}
		if err := film.Add(ctx, img); err != nil {
			return nil, err
		}
		page.add(img, i, len(takes))
	}
	content, err := film.File()
	if err != nil {
		return nil, err
	}
	picture, err := render.PNG(page.NRGBA)
	return &canvas.Output{Content: content, Picture: picture}, err
}

// length is how long the film is, in seconds.
func (s *scene) length() float64 {
	if s.thing.Motion != nil {
		return or(s.seconds, s.thing.Motion.Seconds)
	}
	return or(s.seconds, usualSeconds)
}

// inTime fails early if a film will not be done before its time is up.
func inTime(ctx context.Context, left time.Duration) error {
	end, ok := ctx.Deadline()
	if !ok || time.Until(end) > left {
		return nil
	}
	return wrong("this film would take this server about %d minutes more, which is too long: make it shorter or smaller, such as {\"seconds\": 3, \"size\": [854, 480]}", int(math.Ceil(left.Minutes())))
}

// moments shows quickly how a film will look.
func (s *scene) moments(ctx context.Context, crew studio.Crew) ([]byte, error) {
	page := newContact(s.size)
	s.size = page.tile
	takes := s.series(contactTiles)
	for i, camera := range s.cameras(takes) {
		img, err := crew.Take(ctx, s.shot(takes[i], camera, studio.Quick))
		if err != nil {
			return nil, err
		}
		page.add(img, i, len(takes))
	}
	return render.PNG(page.NRGBA)
}

// contact is a sheet with some moments of a film, in rows.
type contact struct {
	*image.NRGBA
	tile image.Point
}

const contactTiles, contactColumns, contactWidth = 6, 3, 1440

func newContact(size image.Point) contact {
	tile := within(size, contactWidth/contactColumns)
	return contact{image.NewNRGBA(image.Rect(0, 0, contactColumns*tile.X, contactTiles/contactColumns*tile.Y)), tile}
}

// add puts a picture on the sheet if it is one of the moments to show.
func (c contact) add(img *image.NRGBA, at, count int) {
	for k := range contactTiles {
		if k*(count-1)/(contactTiles-1) != at {
			continue
		}
		place := image.Rectangle{Max: c.tile}.Add(image.Pt(k%contactColumns*c.tile.X, k/contactColumns*c.tile.Y))
		draw.ApproxBiLinear.Scale(c.NRGBA, place, img, img.Bounds(), draw.Src, nil)
	}
}
