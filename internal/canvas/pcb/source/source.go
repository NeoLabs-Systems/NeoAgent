// Package source reads boards written in JavaScript.
package source

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

// Main is the file a board is written in; PartFile is the end of the names of the
// files with part records.
const (
	Main     = "board.js"
	PartFile = ".part.json"
)

//go:embed lib/words.js
var words embed.FS

// Examples are boards that work, for the guide and for tests.
//
//go:embed examples/*.js
var Examples embed.FS

// Reader reads boards.
type Reader struct{ script *script.Runner }

// New makes a reader. The guide explains the words.
func New(k *kernel.Kernel, guide string) *Reader {
	return &Reader{script.New(k, script.Language{
		Main: Main, Words: words, Order: []string{"lib/words.js"}, Guide: guide,
		Slow: "Look for a loop that does not end.",
	})}
}

// Board is what a source says.
type Board struct {
	*board.Design
	Controls []canvas.Control
	Findings []canvas.Finding // broken expectations
}

// at is the line a statement stands on.
type at struct {
	Line int `json:"line"`
}

// report is what lib/words.js answers with.
type report struct {
	Board struct {
		Name            string  `json:"name"`
		W               float64 `json:"width"`
		H               float64 `json:"height"`
		Corner, Ambient float64
		Version, Color  string
	} `json:"board"`
	Comps []component `json:"comps"`
	Nets  []struct {
		at
		Net  string   `json:"net"`
		Pins []string `json:"pins"`
	} `json:"nets"`
	Supplies []struct {
		at
		Net                 string `json:"net"`
		Min, Nom, Max, Amps float64
		Why                 string
	} `json:"supplies"`
	Loads []struct {
		at
		Net  string `json:"net"`
		Amps float64
		Why  string
	} `json:"loads"`
	Unused []struct {
		at
		Pin, Why string
	} `json:"unused"`
	Widths []struct {
		at
		Net string  `json:"net"`
		MM  float64 `json:"mm"`
	} `json:"widths"`
	Pairs []struct {
		at
		A, B string
	} `json:"pairs"`
	Near []struct {
		at
		Ref, Pin string
		MM       float64 `json:"mm"`
	} `json:"near"`
	Away []struct {
		at
		Ref, From string
		MM        float64 `json:"mm"`
	} `json:"away"`
	Between []struct {
		at
		Ref, A, B string
	} `json:"between"`
	Edges []struct {
		at
		Ref    string
		Side   board.Side
		Turn   int
		At     *float64 `json:"at"`
		Center bool
		Over   float64
	} `json:"edges"`
	Fixed []struct {
		at
		Ref  string
		X, Y float64
		Turn int
	} `json:"fixed"`
	Waivers []struct {
		at
		Rule, Why string
		Where     string `json:"at"`
	} `json:"waivers"`
	Controls []canvas.Control `json:"controls"`
	Checks   []script.Check   `json:"checks"`
}

type component struct {
	at
	Ref    string      `json:"ref"`
	ID     string      `json:"id"`
	Kind   string      `json:"kind"`
	Text   string      `json:"text"`
	Size   string      `json:"size"`
	Volts  float64     `json:"volts"`
	Length float64     `json:"length"`
	Width  float64     `json:"width"`
	Pins   [][2]string `json:"pins"`
}

// Read runs the board of a source. A mistake of the author is a *canvas.SourceError.
func (r *Reader) Read(ctx context.Context, src canvas.Source) (*Board, error) {
	var said report
	if _, err := r.script.Run(ctx, src, &said); err != nil {
		return nil, err
	}
	b := &builder{Design: &board.Design{Edges: map[int]board.Edge{}, Fixed: map[int]board.Place{}}, files: src.Files}
	if src.Draft {
		b.sketch(&said)
	} else {
		b.build(&said)
	}
	if b.err != nil {
		lines := strings.Split(src.Files[Main], "\n")
		wrong := &canvas.SourceError{Message: b.err.Error(), Where: r.script.Where(b.line)}
		if b.line > 0 && b.line <= len(lines) {
			wrong.Line = strings.TrimSpace(lines[b.line-1])
		}
		return nil, wrong
	}
	return &Board{Design: b.Design, Controls: said.Controls, Findings: r.script.Broken(said.Checks)}, nil
}

// builder looks names up. The first mistake stays, with its line.
type builder struct {
	*board.Design
	files canvas.Files
	line  int
	err   error
}

func (b *builder) fail(line int, err error) {
	if b.err == nil && err != nil {
		b.line, b.err = line, err
	}
}

func (b *builder) build(said *report) {
	d := b.Design
	b.board(said)
	for _, side := range []float64{d.Width, d.Height} {
		if side > 0 && 2*d.Corner > side {
			b.fail(0, fmt.Errorf("a corner radius of %v mm does not fit a side of %v mm", d.Corner, side))
		}
	}
	for _, c := range said.Comps {
		b.fail(c.Line, b.component(c))
		if b.err != nil {
			return // what follows would only complain about the missing component
		}
	}
	b.nets(said)
	for _, s := range said.Supplies {
		d.Supplies = append(d.Supplies, board.Supply{Net: b.net(s.Line, s.Net), Min: s.Min, Nom: s.Nom, Max: s.Max, Amps: s.Amps, Why: s.Why})
	}
	for _, l := range said.Loads {
		d.Loads = append(d.Loads, board.Load{Net: b.net(l.Line, l.Net), Amps: l.Amps, Why: l.Why})
	}
	for _, w := range said.Widths {
		if net := b.net(w.Line, w.Net); net >= 0 {
			d.Nets[net].Width = w.MM
		}
	}
	for _, p := range said.Pairs {
		d.Pairs = append(d.Pairs, [2]int{b.net(p.Line, p.A), b.net(p.Line, p.B)})
	}
	b.wishes(said)
	for _, u := range said.Unused {
		for _, pin := range b.pins(u.Line, u.Pin) {
			d.Unused = append(d.Unused, board.Unused{Pin: pin, Why: u.Why})
		}
	}
	for _, w := range said.Waivers {
		d.Waivers = append(d.Waivers, board.Waiver{Rule: w.Rule, At: w.Where, Why: w.Why})
	}
}

// sketch takes over what a board that is still being described says already: which
// components there are, how they are connected, and which have a place of their own.
func (b *builder) sketch(said *report) {
	b.board(said)
	for _, c := range said.Comps {
		_ = b.component(c) // its record may be written later
	}
	b.nets(said)
	b.places(said)
	delete(b.Edges, -1) // those of components that are not there yet
	delete(b.Fixed, -1)
	if b.err = nil; len(b.Comps) == 0 {
		b.err = errEmpty
	}
}

var errEmpty = errors.New("the board has no components")

func (b *builder) board(said *report) {
	d := b.Design
	d.Name, d.Version, d.Color = said.Board.Name, said.Board.Version, said.Board.Color
	d.Width, d.Height, d.Corner, d.Ambient = said.Board.W, said.Board.H, said.Board.Corner, said.Board.Ambient
}

func (b *builder) nets(said *report) {
	if len(b.Comps) == 0 {
		b.fail(0, errEmpty)
	}
	for _, n := range said.Nets {
		for _, name := range n.Pins {
			b.fail(n.Line, b.Connect(n.Net, b.pins(n.Line, name)...))
		}
	}
}

// wishes takes over where things should stand.
func (b *builder) wishes(said *report) {
	d := b.Design
	for _, n := range said.Near {
		if pins := b.pins(n.Line, n.Pin); pins != nil {
			d.Near = append(d.Near, board.Near{Comp: b.comp(n.Line, n.Ref), To: pins[0], MM: n.MM})
		}
	}
	for _, a := range said.Away {
		d.Away = append(d.Away, board.Away{Comp: b.comp(a.Line, a.Ref), From: b.comp(a.Line, a.From), MM: a.MM})
	}
	for _, s := range said.Between {
		if s.A == s.B {
			b.fail(s.Line, fmt.Errorf("%s has to stand between two different components", s.Ref))
		}
		d.Between = append(d.Between, board.Between{Slot: b.comp(s.Line, s.Ref), A: b.comp(s.Line, s.A), B: b.comp(s.Line, s.B)})
	}
	b.places(said)
}

func (b *builder) places(said *report) {
	d := b.Design
	for _, e := range said.Edges {
		along := -1.0
		if e.At != nil {
			along = *e.At
		}
		d.Edges[b.comp(e.Line, e.Ref)] = board.Edge{Side: e.Side, Turn: e.Turn, At: along, Center: e.Center, Over: e.Over}
	}
	for _, f := range said.Fixed {
		d.Fixed[b.comp(f.Line, f.Ref)] = board.Place{At: geom.Point{f.X, f.Y}, Turn: f.Turn}
	}
}

func (b *builder) net(line int, name string) int {
	i, ok := b.Net(name)
	if !ok {
		b.fail(line, fmt.Errorf("there is no net %q", name))
	}
	return i
}

func (b *builder) comp(line int, ref string) int {
	i, ok := b.Comp(ref)
	if !ok {
		b.fail(line, fmt.Errorf("there is no component %q", ref))
	}
	return i
}

// pins finds "U1.GND", which can be several, or "U1.9".
func (b *builder) pins(line int, name string) []board.Pin {
	ref, pin, ok := strings.Cut(name, ".")
	if !ok {
		b.fail(line, fmt.Errorf("a pin is written as \"U1.GND\", not %q", name))
		return nil
	}
	i := b.comp(line, ref)
	if i < 0 {
		return nil
	}
	found, err := b.Named(i, pin)
	b.fail(line, err)
	return found
}

func (b *builder) component(c component) error {
	out := board.Comp{Ref: c.Ref, Kind: c.Kind, Text: c.Text, Volts: c.Volts, Package: c.Size, Line: c.Line}
	switch c.Kind {
	case board.Resistor, board.Capacitor:
		of := units.Ohm
		if c.Kind == board.Capacitor {
			of = units.Farad
		}
		var ok bool
		if out.Value, ok = units.Value(c.Text, of); !ok || out.Value <= 0 && of == units.Farad || out.Value < 0 {
			return fmt.Errorf("cannot read the value %q of %s; write it as \"4.7k\" or \"100nF\"", c.Text, c.Ref)
		}
		out.Footprint, _ = parts.Chip(c.Size) // the words allow only sizes there are
	case board.Header:
		out.Package, out.Footprint = fmt.Sprintf("header 1x%d", len(c.Pins)), parts.Header(len(c.Pins))
	case board.TestPoint:
		out.Footprint = parts.TestPoint()
	case board.Hole:
		out.Footprint, _ = parts.ScrewHole(c.Size)
	case board.Slot:
		out.Footprint = parts.Slot(c.Length, c.Width)
	default:
		record, err := Part(b.files, c.ID)
		if err != nil {
			return err
		}
		out.Record, out.ID, out.Kind, out.Text, out.Package = record, c.ID, record.Kind, record.MPN, record.Package.Name
		if out.Footprint, err = record.Package.Footprint(); err != nil {
			return fmt.Errorf("the pads of the part %s: %w", c.ID, err)
		}
	}
	b.Comps = append(b.Comps, out)
	for _, p := range c.Pins {
		pins, err := b.Named(len(b.Comps)-1, p[0])
		if err != nil {
			return err
		}
		if p[1] == "" {
			continue
		}
		if err := b.Connect(p[1], pins...); err != nil {
			return err
		}
	}
	return nil
}

// Part finds a part record: a file of the canvas, or one of the library.
func Part(files canvas.Files, id string) (*parts.Record, error) {
	if text, ok := files[id+PartFile]; ok {
		record, err := parts.Parse(text)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", id+PartFile, err)
		}
		return record, nil
	}
	if record, ok := parts.Library()[id]; ok {
		return record, nil
	}
	have := make([]string, 0, len(parts.Library()))
	for name := range parts.Library() {
		have = append(have, name)
	}
	sort.Strings(have)
	return nil, fmt.Errorf("there is no part %q. The library has %s; any other one needs a record in %s", id, strings.Join(have, ", "), id+PartFile)
}
