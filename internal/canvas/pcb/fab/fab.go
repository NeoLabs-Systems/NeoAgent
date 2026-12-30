// Package fab writes what a board maker needs: a Gerber file per layer, the drill
// files, the list of parts and where they go.
package fab

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/parts"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

// Files are the files a board is made from, by name.
func Files(d *board.Design, l *board.Layout, print *ink.Ink) map[string][]byte {
	name := cmp.Or(strings.Trim(plain(d.Name), "._"), "board")
	out := map[string][]byte{}
	for _, layer := range board.Layers {
		letter, side := "F", "Top"
		if layer == board.Back {
			letter, side = "B", "Bot"
		}
		out[name+"-"+letter+"_Cu.gbr"] = copper(d, l, layer, side)
		out[name+"-"+letter+"_Mask.gbr"] = mask(d, l, layer, side)
		out[name+"-"+letter+"_Silkscreen.gbr"] = legend(print, layer, side)
	}
	out[name+"-F_Paste.gbr"] = paste(d, l)
	edge := newGerber("Profile,NP", false)
	ring := l.Outline.Ring(0)
	edge.stroke(0.1, append(ring, ring[0])...)
	out[name+"-Edge_Cuts.gbr"] = edge.bytes()
	drills := l.Drills(d)
	for _, plated := range []bool{true, false} {
		of := slices.DeleteFunc(slices.Clone(drills), func(h board.Drill) bool { return h.Plated != plated })
		if len(of) == 0 {
			continue
		}
		if plated {
			out[name+"-PTH.drl"] = holes(of, "Plated,1,2,PTH")
		} else {
			out[name+"-NPTH.drl"] = holes(of, "NonPlated,1,2,NPTH")
		}
	}
	return out
}

func netName(d *board.Design, net int) string {
	if net == board.NoNet {
		return ""
	}
	return d.Nets[net].Name
}

func copper(d *board.Design, l *board.Layout, layer board.Layer, side string) []byte {
	g := newGerber(fmt.Sprintf("Copper,L%d,%s", layer+1, side), false)
	// Areas come first and the largest first: clearing a hole must not take away
	// something that is drawn into it.
	fills := slices.DeleteFunc(slices.Clone(l.Fills), func(f board.Fill) bool { return f.Layer != layer })
	slices.SortStableFunc(fills, func(a, b board.Fill) int { return cmp.Compare(geom.Area(b.Region[0]), geom.Area(a.Region[0])) })
	g.on(netName(d, l.FillNet))
	for _, f := range fills {
		g.area(f.Region)
	}
	for _, t := range l.Tracks {
		if t.Layer == layer {
			g.on(netName(d, t.Net))
			g.stroke(t.Width, t.A, t.B)
		}
	}
	for _, v := range l.Vias {
		g.on(netName(d, v.Net))
		g.disc(v.At, v.Diameter)
	}
	for i, c := range d.Comps {
		for _, p := range c.Footprint.Pads {
			if !p.Bare && (layer == board.Top || p.Drilled()) {
				g.on(netName(d, d.NetOf(board.Pin{Comp: i, Number: p.Pins()[0]})))
				g.pad(p, l.Places[i], 1, 0)
			}
		}
	}
	return g.bytes()
}

// mask shows the openings of the solder mask. Vias stay covered.
func mask(d *board.Design, l *board.Layout, layer board.Layer, side string) []byte {
	g := newGerber("Soldermask,"+side, true)
	for i, c := range d.Comps {
		for _, p := range c.Footprint.Pads {
			switch {
			case p.Bare:
				g.pad(p, l.Places[i], 1, board.MaskGrow+0.05)
			case layer == board.Top || p.Drilled():
				g.pad(p, l.Places[i], 1, board.MaskGrow)
			}
		}
	}
	return g.bytes()
}

func paste(d *board.Design, l *board.Layout) []byte {
	g := newGerber("Paste,Top", false)
	for i, c := range d.Comps {
		for _, p := range c.Footprint.Pads {
			if !p.Drilled() && p.Paste > 0 {
				g.pad(p, l.Places[i], math.Sqrt(p.Paste), 0)
			}
		}
	}
	return g.bytes()
}

func legend(print *ink.Ink, layer board.Layer, side string) []byte {
	g := newGerber("Legend,"+side, false)
	for _, s := range print.Strokes[layer] {
		g.stroke(s.Width, s.Points...)
	}
	for _, dot := range print.Dots[layer] {
		g.disc(dot.Core[0], 2*dot.Radius)
	}
	return g.bytes()
}

// holes writes an Excellon file. Long ones are milled from end to end.
func holes(drills []board.Drill, function string) []byte {
	size := func(h board.Drill) int { return int(math.Round(2000 * h.Shape.Radius)) } // in micrometres
	var tools []int
	for _, h := range drills {
		tools = append(tools, size(h))
	}
	slices.Sort(tools)
	tools = slices.Compact(tools)
	var out bytes.Buffer
	fmt.Fprintf(&out, "M48\n; #@! TF.FileFunction,%s\nFMAT,2\nMETRIC,TZ\n", function)
	for i, tool := range tools {
		fmt.Fprintf(&out, "T%dC%.3f\n", i+1, float64(tool)/1000)
	}
	out.WriteString("%\nG90\nG05\n")
	for i, tool := range tools {
		fmt.Fprintf(&out, "T%d\n", i+1)
		for _, h := range drills {
			if size(h) != tool {
				continue
			}
			a := h.Shape.Core[0]
			fmt.Fprintf(&out, "X%.4fY%.4f", a[0], a[1])
			if h.Long() {
				b := h.Shape.Core[1]
				fmt.Fprintf(&out, "G85X%.4fY%.4f", b[0], b[1])
			}
			out.WriteByte('\n')
		}
	}
	out.WriteString("T0\nM30\n")
	return out.Bytes()
}

// Zip packs files; the same ones always give the same archive.
func Zip(files map[string][]byte) ([]byte, error) {
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		file, err := archive.Create(name) // without a date
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// BOM lists the parts to buy, the same ones in one row, with the columns assembly
// services expect.
func BOM(d *board.Design) []byte {
	var rows [][]string
	refs := map[string][]string{}
	for _, c := range d.Comps {
		if !c.Bodied() {
			continue
		}
		row := []string{comment(&c), "", c.Package, "", "", "", ""}
		if r := c.Record; r != nil {
			row[4], row[5], row[6] = r.Manufacturer, r.MPN, r.Supply["lcsc"]
		}
		key := strings.Join(row, "\x00")
		if refs[key] == nil {
			rows = append(rows, row)
		}
		refs[key] = append(refs[key], c.Ref)
	}
	for _, row := range rows {
		same := refs[strings.Join(row, "\x00")]
		row[1], row[3] = strings.Join(same, ","), strconv.Itoa(len(same))
	}
	return table(append([][]string{{"Comment", "Designator", "Footprint", "Quantity", "Manufacturer", "MPN", "LCSC Part #"}}, rows...))
}

func comment(c *board.Comp) string {
	short := func(unit string) string { return strings.ReplaceAll(units.Write(c.Value, unit), " ", "") }
	switch {
	case c.Record != nil:
		return c.Record.MPN
	case c.Kind == board.Resistor:
		return short("Ohm") + " 1%"
	case c.Kind == board.Capacitor && c.Volts > 0:
		return fmt.Sprintf("%s %sV X7R or X5R", short("F"), units.Short(c.Volts))
	case c.Kind == board.Capacitor:
		return short("F") + " X7R or X5R"
	}
	return "pin " + c.Package + ", 2.54 mm"
}

// Placement lists where the soldered parts go, for the machine that places them.
func Placement(d *board.Design, l *board.Layout) []byte {
	rows := [][]string{{"Designator", "Mid X", "Mid Y", "Layer", "Rotation"}}
	for i, c := range d.Comps {
		if !c.Bodied() || !slices.ContainsFunc(c.Footprint.Pads, func(p parts.Pad) bool { return !p.Drilled() }) {
			continue
		}
		at := l.Places[i].Box(c.Footprint.Body).Middle()
		rows = append(rows, []string{c.Ref, fmt.Sprintf("%.4fmm", at[0]), fmt.Sprintf("%.4fmm", at[1]), "Top", strconv.Itoa(l.Places[i].Turn)})
	}
	return table(rows)
}

func table(rows [][]string) []byte {
	var out bytes.Buffer
	// Writing to a buffer cannot fail.
	_ = csv.NewWriter(&out).WriteAll(rows)
	return out.Bytes()
}
