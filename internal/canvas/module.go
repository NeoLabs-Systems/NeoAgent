// Package canvas keeps what an agent builds beside the chat, such as a design
// or a 3D part: its sources, versions and control settings. It knows nothing
// about any kind of canvas; a Module does, and brings along everything that is
// special about its kind, from the guide for the agent to the viewer.
package canvas

import (
	"context"
	"encoding/json"
	"io/fs"
	"strings"
)

// Files are the sources of a canvas by file name.
type Files map[string]string

// Values are what the controls of a canvas are set to.
type Values map[string]any

// Source is everything a result is made from: the same source always gives the
// same result.
type Source struct {
	UserID int64
	Files  Files
	Values Values
	// Draft says that Files are still being written: what is there of them is to be
	// shown soon, and not to be judged.
	Draft bool
}

// Module is one kind of canvas.
type Module interface {
	Info() Info
	// Build checks a source and makes its result. A mistake in the source comes
	// back as a *SourceError.
	Build(ctx context.Context, src Source) (*Result, error)
	// Picture shows a result: to the agent, and to people in chats that have no
	// canvas. view is what the agent asked for, in the words of the guide; an
	// empty one gives the usual overview.
	Picture(ctx context.Context, src Source, built *Result, view json.RawMessage) (*Picture, error)
	// Export makes a file in one of the formats of Info.
	Export(ctx context.Context, src Source, built *Result, req ExportRequest) (*Output, error)
	// Viewer holds viewer.js, the module's side of the canvas page, and what it
	// loads.
	Viewer() fs.FS
}

// HandEditor is a module whose results the user can change directly, for
// example by typing into a text of a design.
type HandEditor interface {
	HandEdit(files Files, edit json.RawMessage) (Files, error)
}

// Adopter is a module whose sources can name files of the user that may change
// or go away. Adopt copies those into keeping and returns the sources with the
// names of the copies.
type Adopter interface {
	Adopt(ctx context.Context, userID int64, files Files) Files
}

// Info describes a module.
type Info struct {
	Kind, Title string
	// Purpose finishes the sentence "This kind of canvas is for ...".
	Purpose string
	// Guide teaches the agent to write this kind of source.
	Guide string
	// Check is what the agent reads after every build that worked: what to look at
	// before it calls a result of this kind done.
	Check string
	// Main is the file name a guide example is stored under.
	Main    string
	Exports []Export
	// IsPicture says that a result is a picture, and not a thing with pictures of it.
	IsPicture bool
}

// Export is a file format a result can be saved as; Format is also the ending of
// the file's name.
type Export struct {
	Format      string `json:"format"`
	Label       string `json:"label"`
	ContentType string `json:"contentType"`
	// ByPart says that one part alone can be saved too.
	ByPart bool `json:"byPart,omitempty"`
	// Rendered says that it takes a while to make, and much of the processor.
	Rendered bool `json:"rendered,omitempty"`
}

// ExportRequest asks for a file.
type ExportRequest struct {
	Format string
	// Part names one piece of the result, or is empty for all of it.
	Part string
	// Render is how a rendered file is to look, in the words of the guide.
	Render json.RawMessage
	// Progress is told how much is done, from 0 to 1. It may be nil.
	Progress func(done float64)
}

// Output is a file a module made.
type Output struct {
	Content []byte
	// Picture shows the agent what came out, as a PNG, if that is worth a look.
	Picture []byte
}

// Result is a built source.
type Result struct {
	Controls []Control
	// Facts are measured, not claimed; the agent works with them.
	Facts any
	// Findings are what looks wrong. They inform and never block.
	Findings []Finding
	// Scene and Assets are for the viewer.
	Scene  any
	Assets map[string]Asset
	// Kept is the module's own; Picture and Export get it back.
	Kept any
}

// Picture is a result as a PNG, with what only drawing it could find out.
type Picture struct {
	PNG      []byte
	Findings []Finding
	// Facts replace those of the result when a view asked for a closer look.
	Facts any
}

// Finding is something about a result that the author may want to change.
type Finding struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
	// Where is the place in the source, such as "model.js:12".
	Where string `json:"where,omitempty"`
	Count int    `json:"count,omitempty"`
}

// Asset is a file of a result that the viewer loads.
type Asset struct {
	ContentType string
	Content     []byte
	// Policy is a Content-Security-Policy for assets that run code.
	Policy string
}

// Control is a setting the user can change without the agent.
type Control struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Type    string `json:"type"` // number, switch, choice, color, text
	Group   string `json:"group,omitempty"`
	Value   any    `json:"value"`
	Default any    `json:"default"`

	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	Step    *float64 `json:"step,omitempty"`
	Unit    string   `json:"unit,omitempty"`
	Options []any    `json:"options,omitempty"`
}

// SourceError is a mistake in a source, told so that its author can fix it.
type SourceError struct {
	Message string
	// Where is the place, Line the text of that place, and Hint how it is done
	// right; each may be empty.
	Where, Line, Hint string
}

func (e *SourceError) Error() string {
	var b strings.Builder
	if e.Where != "" {
		b.WriteString(e.Where + ": ")
	}
	b.WriteString(e.Message)
	if e.Line != "" {
		b.WriteString("\n  " + e.Line)
	}
	if e.Hint != "" {
		b.WriteString("\n" + e.Hint)
	}
	return b.String()
}
