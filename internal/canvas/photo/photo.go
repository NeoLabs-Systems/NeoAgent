// Package photo takes the pictures and films of things that people get to see: it
// understands the words of the guides, sets up the studio and hands out files.
package photo

import (
	"context"
	_ "embed" // for the guide
	"encoding/json"
	"image"
	"runtime"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/studio"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/video"
)

// Guide teaches the words to the agent. It goes at the end of the guide of a kind.
//
//go:embed guide.md
var Guide string

// Exports are the formats a Photographer makes.
var Exports = []canvas.Export{
	{Format: "png", Label: "Picture", ContentType: "image/png", Rendered: true},
	{Format: film, Label: "Video", ContentType: video.Type, Rendered: true},
}

const film = "mp4"

// Takes says whether a format is one of the Exports.
func Takes(format string) bool {
	return slices.ContainsFunc(Exports, func(e canvas.Export) bool { return e.Format == format })
}

// Files reads the files of a user, as a background can be one.
type Files interface {
	Read(ctx context.Context, userID int64, reference string) ([]byte, error)
}

// Photographer takes pictures and films.
type Photographer struct{ Files Files }

// The sizes of what comes out if nobody asks for another one, and how large it can be.
var usualPicture, usualFilm = image.Pt(1600, 1200), image.Pt(1280, 720)

const mostPicture, mostFilm = 3840, 1920

// draftWidth is how wide a quick picture is at most.
const draftWidth = 960

// Export makes a picture or a film, as the format says.
func (p Photographer) Export(ctx context.Context, userID int64, thing Thing, req canvas.ExportRequest) (*canvas.Output, error) {
	w, err := read(req.Render)
	if err != nil {
		return nil, err
	}
	if req.Part != "" {
		w.Only = render.Names{req.Part}
	}
	if req.Format != film && w.moves() {
		return nil, wrong("to and seconds belong to a film: save it as mp4")
	}
	s, err := p.scene(ctx, userID, thing, w, req.Format == film)
	if err != nil {
		return nil, err
	}
	crew := studio.Crew{Workers: workers(), Progress: req.Progress}
	if req.Format == film {
		return s.film(ctx, crew)
	}
	png, err := s.picture(ctx, crew, studio.Fine)
	return &canvas.Output{Content: png, Picture: png}, err
}

// Draft shows quickly how it will look: a small picture or, of a film, some moments.
func (p Photographer) Draft(ctx context.Context, userID int64, thing Thing, words json.RawMessage) ([]byte, error) {
	w, err := read(words)
	if err != nil {
		return nil, err
	}
	s, err := p.scene(ctx, userID, thing, w, w.moves())
	if err != nil {
		return nil, err
	}
	crew := studio.Crew{Workers: workers()}
	if w.moves() {
		return s.moments(ctx, crew)
	}
	s.size = within(s.size, draftWidth)
	return s.picture(ctx, crew, studio.Quick)
}

// Quick is a small picture of a thing in the usual light. focus is what the camera looks
// at, all of it without any.
func Quick(ctx context.Context, thing Thing, focus []render.Vec, size image.Point) (*image.NRGBA, error) {
	s := scene{thing: thing, set: studio.NewSet(thing.Bodies), focus: focus, size: size, lens: lens(Words{}), from: thing.From, to: thing.From}
	s.light, s.backdrop = moods[usualMood].light, moods[usualMood].backdrop()
	takes := s.still()
	return studio.Crew{Workers: workers()}.Take(ctx, s.shot(takes[0], s.cameras(takes)[0], studio.Quick))
}

// workers leaves some of the processors to everybody else.
func workers() int {
	all := runtime.GOMAXPROCS(0)
	return max(1, min(all-1, all*3/4))
}

// within is a size no wider than this.
func within(size image.Point, wide int) image.Point {
	if size.X <= wide {
		return size
	}
	return image.Pt(wide, max(1, size.Y*wide/size.X))
}
