// Package readback is the second opinion on the finished files. It reads them the way
// a board maker does, paints them as pixels, finds the connected copper and compares
// it with the design. It shares no code with what lays boards out and writes the
// files.
package readback

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// reader collects what the files say.
type reader struct {
	d     *board.Design
	l     *board.Layout
	files map[string][]byte
	*verdict.Report
}

// contents are the files after reading.
type contents struct {
	copper, mask, print [2]*raster
	paste               *raster
	edge                *plot
	plated, bare        []hole
}

// Check reads the files of a board and compares them with its design. The layout says
// only where things stand.
func Check(d *board.Design, l *board.Layout, files map[string][]byte) *verdict.Report {
	r := &reader{d, l, files, &verdict.Report{Stage: "files"}}
	if c := r.read(); r.Open() == 0 { // the rest would complain about the same thing again
		r.edge(c.edge)
		r.print(c)
		r.copper(c)
	}
	return r.Report
}

// file finds the one that ends in a certain way.
func (r *reader) file(ending string) (string, error) {
	var found []string
	for name := range r.files {
		if strings.HasSuffix(name, ending) {
			found = append(found, name)
		}
	}
	if len(found) != 1 {
		return "", fmt.Errorf("%d files end with %s, there has to be one", len(found), ending)
	}
	return string(r.files[found[0]]), nil
}

// gerber reads the file of a layer. function is what it must say it is for.
func (r *reader) gerber(ending, function string) *plot {
	r.Judged++
	text, err := r.file(ending)
	var p *plot
	if err == nil {
		p, err = readGerber(text)
	}
	if err == nil && p.function != function {
		err = fmt.Errorf("the file says that it is for %q, not for %q", p.function, function)
	}
	if err != nil {
		r.Fault("F-READ", ending, "%s", err)
		return &plot{}
	}
	return p
}

func (r *reader) read() *contents {
	c := &contents{}
	expose := func(ending, function string) *raster {
		return r.gerber(ending, function).expose(r.l.Outline.W, r.l.Outline.H)
	}
	for i, side := range []struct{ letter, name string }{{"F", "Top"}, {"B", "Bot"}} {
		c.copper[i] = expose("-"+side.letter+"_Cu.gbr", fmt.Sprintf("Copper,L%d,%s", i+1, side.name))
		c.mask[i] = expose("-"+side.letter+"_Mask.gbr", "Soldermask,"+side.name)
		c.print[i] = expose("-"+side.letter+"_Silkscreen.gbr", "Legend,"+side.name)
	}
	c.paste = expose("-F_Paste.gbr", "Paste,Top")
	c.edge = r.gerber("-Edge_Cuts.gbr", "Profile,NP")
	c.plated, c.bare = r.holes("-PTH.drl", true), r.holes("-NPTH.drl", false)
	return c
}

// holes reads a drill file and compares it with the holes the board needs. A board
// without such holes needs no file.
func (r *reader) holes(ending string, plated bool) []hole {
	wanted := slices.DeleteFunc(r.l.Drills(r.d), func(h board.Drill) bool { return h.Plated != plated })
	text, err := r.file(ending)
	if err != nil && len(wanted) == 0 {
		return nil
	}
	var found []hole
	if err == nil {
		found, err = readDrills(text)
	}
	if err != nil {
		r.Fault("F-READ", ending, "%s", err)
		return nil
	}
	spare := slices.Clone(found)
	for _, w := range wanted {
		r.Judged++
		a, b := w.Shape.Core[0], w.Shape.Core[len(w.Shape.Core)-1]
		same := func(h hole) bool {
			const within = 0.005
			off := min(max(h.a.To(a), h.b.To(b)), max(h.a.To(b), h.b.To(a)))
			return off < within && math.Abs(h.diameter-2*w.Shape.Radius) < within
		}
		if i := slices.IndexFunc(spare, same); i >= 0 {
			spare = slices.Delete(spare, i, i+1)
			continue
		}
		at := "via"
		if w.Comp != board.NoComp {
			at = r.d.Comps[w.Comp].Ref
		}
		r.Fault("F-DRILL", at, "%s has no hole of %.2f mm at (%.2f, %.2f)", ending, 2*w.Shape.Radius, a[0], a[1]).On(a)
	}
	for _, h := range spare {
		r.Fault("F-DRILL", ending, "there is a hole at (%.2f, %.2f) that the design does not have", h.a[0], h.a[1]).On(h.a)
	}
	return found
}

// edge checks that the outline is one closed line around exactly the area of the
// board.
func (r *reader) edge(p *plot) {
	r.Judged++
	ring, err := p.ring()
	if err != nil {
		r.Fault("F-EDGE", "outline", "%s", err)
		return
	}
	o := r.l.Outline
	for _, at := range ring {
		if off := math.Abs(o.Gap(at)); off > 0.002 {
			r.Fault("F-EDGE", "outline", "the outline runs through (%.3f, %.3f), %.3f mm away from the edge of the board", at[0], at[1], off).On(at)
			return
		}
	}
	wanted := o.W*o.H - (4-math.Pi)*o.Corner*o.Corner
	if got := math.Abs(geom.Area(ring)); math.Abs(got-wanted) > 0.01*o.Corner*o.Corner+0.001 {
		r.Fault("F-EDGE", "outline", "the outline has an area of %.2f mm², the board one of %.2f mm²", got, wanted)
	}
}

// ring is a plot that draws one closed line.
func (p *plot) ring() ([]geom.Point, error) {
	open := errors.New("the outline is not one closed line")
	if len(p.objects) < 3 {
		return nil, open
	}
	var out []geom.Point
	for i, o := range p.objects {
		next := p.objects[(i+1)%len(p.objects)]
		if o.kind != line || next.kind != line || !o.dark || o.reach[1] != next.reach[0] {
			return nil, open
		}
		out = append(out, o.reach[0])
	}
	return out, nil
}

// print checks the ink and the paste.
func (r *reader) print(c *contents) {
	for i, side := range []string{"front", "back"} {
		r.Judged++
		if c.print[i].blank() {
			r.Add(verdict.Warning, "F-EMPTY", side, "nothing is printed on the %s", side)
		}
		// A few pixels can be a matter of rounding.
		if n := c.print[i].overlap(c.mask[i]); n > 4 {
			r.Fault("F-SILK", side, "%.2f mm² of the print lie on places to be soldered", float64(n)*pixel*pixel)
		}
	}
	r.Judged++
	pasted := func(p parts.Pad) bool { return !p.Drilled() && p.Paste > 0 }
	needed := slices.ContainsFunc(r.d.Comps, func(c board.Comp) bool { return slices.ContainsFunc(c.Footprint.Pads, pasted) })
	if needed && c.paste.blank() {
		r.Add(verdict.Warning, "F-EMPTY", "paste", "the file for the solder paste is empty")
	}
}
