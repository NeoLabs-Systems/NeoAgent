package readback_test

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/fab"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/readback"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

// byHand is a small board that is laid out by hand: a filter between two headers,
// with a via, a ground area on both layers, a screw hole and a slot.
func byHand(t *testing.T) (*board.Design, *board.Layout) {
	t.Helper()
	d := pcbtest.Read(t, `board("filter", { width: 24, height: 14, version: "1" });
		header("J1", ["IN", "GND"], { label: "IN" });
		res("R1", "1k", "IN", "OUT");
		cap("C1", "1uF", "OUT", "GND", { volts: 16 });
		header("J2", ["OUT", "GND"], { label: "OUT" });
		hole("H1", "M2");
		slot("SL1", { length: 4 });`)
	l := &board.Layout{Outline: board.Outline{W: 24, H: 14, Corner: d.Corner}, FillNet: d.Ground(), Places: []board.Place{
		{At: geom.Point{3, 7}}, {At: geom.Point{9, 8.27}}, {At: geom.Point{13, 7}, Turn: 270}, {At: geom.Point{21, 7}}, {At: geom.Point{17, 3}}, {At: geom.Point{9, 3}},
	}}
	in, _ := d.Net("IN")
	out, _ := d.Net("OUT")
	track := func(net int, layer board.Layer, points ...geom.Point) {
		for i := range points[1:] {
			l.Tracks = append(l.Tracks, board.Track{Net: net, Layer: layer, A: points[i], B: points[i+1], Width: board.TrackWidth})
		}
	}
	track(in, board.Top, geom.Point{3, 8.27}, geom.Point{8.2, 8.27})
	track(out, board.Top, geom.Point{9.8, 8.27}, geom.Point{13, 8.27}, geom.Point{13, 7.8})
	track(out, board.Top, geom.Point{13, 8.27}, geom.Point{15, 8.27})
	track(out, board.Back, geom.Point{15, 8.27}, geom.Point{17, 9.5}, geom.Point{21, 8.27})
	l.Vias = []board.Via{{Net: out, At: geom.Point{15, 8.27}, Diameter: board.ViaDiameter, Drill: board.ViaDrill}}
	for _, layer := range board.Layers {
		var cut [][]geom.Point
		for _, c := range l.Copper(d) {
			if c.On[layer] && c.Net != l.FillNet {
				cut = append(cut, c.Shape.Outline(board.FillClearance))
			}
		}
		for _, h := range d.Drills(l.Places) {
			if !h.Plated {
				cut = append(cut, h.Shape.Outline(board.EdgeSpace))
			}
		}
		for _, region := range geom.Subtract([]geom.Region{{l.Outline.Ring(board.EdgeSpace)}}, cut) {
			l.Fills = append(l.Fills, board.Fill{Layer: layer, Region: region})
		}
	}
	return d, l
}

func TestGoodFilesPass(t *testing.T) {
	t.Parallel()
	d, l := byHand(t)
	r := readback.Check(d, l, fab.Files(d, l, ink.Draw(d, l)))
	if len(r.Findings) != 0 || r.Judged < 40 {
		t.Errorf("judged %d, found %v", r.Judged, r.Findings)
	}
}

func TestExamplesPass(t *testing.T) {
	t.Parallel()
	for _, name := range []string{pcbtest.Small, pcbtest.Large} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := pcbtest.Example(t, name)
			l := pcbtest.Laid(d)
			files := fab.Files(d, l, ink.Draw(d, l))
			if r := readback.Check(d, l, files); len(r.Findings) != 0 {
				t.Errorf("found %v", r.Findings)
			}
			everyFlash(t, d, l, files, name+"-F_Cu.gbr")
		})
	}
}

// swap replaces a text that has to be there.
func swap(t *testing.T, in, old, with string) string {
	t.Helper()
	if !strings.Contains(in, old) {
		t.Fatalf("there is no %q to replace", old)
	}
	return strings.ReplaceAll(in, old, with)
}

// scratch adds a line to a Gerber file.
func scratch(t *testing.T, text string, a, b geom.Point) string {
	at := func(p geom.Point) string { return fmt.Sprintf("X%.0fY%.0f", p[0]*1e6, p[1]*1e6) }
	return swap(t, text, "M02*", "%ADD99C,0.200000*%\nD99*\n"+at(a)+"D02*\n"+at(b)+"D01*\nM02*")
}

// without leaves out the lines of a file that something applies to.
func without(text string, leave func(i int, line string) bool) string {
	var out []string
	for i, line := range strings.Split(text, "\n") {
		if !leave(i, line) {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func shifted(t *testing.T, drills string, by float64) string {
	lines := strings.Split(drills, "\n")
	moved := 0
	for i, line := range lines {
		x, rest, ok := strings.Cut(strings.TrimPrefix(line, "X"), "Y")
		if !ok || !strings.HasPrefix(line, "X") {
			continue
		}
		v, err := strconv.ParseFloat(x, 64)
		if err != nil {
			t.Fatal(err)
		}
		lines[i] = fmt.Sprintf("X%.4fY%s", v+by, rest)
		moved++
	}
	if moved == 0 {
		t.Fatal("there are no holes to move")
	}
	return strings.Join(lines, "\n")
}

func TestFaultsInFiles(t *testing.T) {
	t.Parallel()
	d, l := byHand(t)
	good := fab.Files(d, l, ink.Draw(d, l))
	const front, back = "filter-F_Cu.gbr", "filter-B_Cu.gbr"
	edit := func(name string, change func(string) string) map[string][]byte {
		files := maps.Clone(good)
		text := change(string(files[name]))
		if text == string(files[name]) {
			t.Fatalf("%s is unchanged", name)
		}
		files[name] = []byte(text)
		return files
	}
	replace := func(name, old, with string) map[string][]byte {
		return edit(name, func(s string) string { return swap(t, s, old, with) })
	}
	isFlash := func(_ int, line string) bool { return strings.HasSuffix(line, "D03*") }
	missing := maps.Clone(good)
	delete(missing, "filter-PTH.drl")
	switched := maps.Clone(good)
	switched[front], switched[back] = good[back], good[front]
	renamed := maps.Clone(good) // the layers are mixed up, but the files say what is expected
	renamed[front] = []byte(swap(t, string(good[back]), "Copper,L2,Bot", "Copper,L1,Top"))
	renamed[back] = []byte(swap(t, string(good[front]), "Copper,L1,Top", "Copper,L2,Bot"))

	for _, c := range []struct {
		name, rule string
		files      map[string][]byte
	}{
		{"a line across the front", "F-SHORT", edit(front, func(s string) string { return scratch(t, s, geom.Point{1, 8.27}, geom.Point{23, 8.27}) })},
		{"a line through the pins of J1", "F-SHORT", edit(back, func(s string) string { return scratch(t, s, geom.Point{3, 5.73}, geom.Point{3, 8.27}) })},
		{"a line close to a track", "F-GAP", edit(front, func(s string) string { return scratch(t, s, geom.Point{5, 8.55}, geom.Point{7, 8.55}) })},
		{"holes in the ground area not cleared", "F-SHORT", replace(front, "%LPC*%", "%LPD*%")},
		{"copper cleared instead of drawn", "F-PAD", replace(front, "%LPD*%", "%LPC*%")},
		{"inches", "F-READ", replace(front, "%MOMM*%", "%MOIN*%")},
		{"cut off", "F-READ", edit(back, func(s string) string { return s[:len(s)/2] })},
		{"cut off behind a line", "F-READ", replace(back, "M02*\n", "")},
		{"an unknown command", "F-READ", replace(front, "G01*", "G02*")},
		{"an empty mask", "F-MASK", edit("filter-F_Mask.gbr", func(s string) string { return without(s, isFlash) })},
		{"a mask that is too small", "F-MASK", replace("filter-B_Mask.gbr", "%ADD11C,1.800000*%", "%ADD11C,1.500000*%")},
		{"no print", "F-EMPTY", replace("filter-F_Silkscreen.gbr", "%LPD*%", "%LPC*%")},
		{"no paste", "F-EMPTY", edit("filter-F_Paste.gbr", func(s string) string { return without(s, isFlash) })},
		{"print on pads", "F-SILK", edit("filter-B_Silkscreen.gbr", func(s string) string { return scratch(t, s, geom.Point{21, 5.73}, geom.Point{21, 8.27}) })},
		{"the layers swapped", "F-READ", switched},
		{"the layers mixed up", "F-SHORT", renamed},
		{"no drill file", "F-READ", missing},
		{"the drills shifted", "F-DRILL", edit("filter-PTH.drl", func(s string) string { return shifted(t, s, 0.4) })},
		{"the screw hole shifted", "F-DRILL", edit("filter-NPTH.drl", func(s string) string { return shifted(t, s, 0.4) })},
		{"a wrong drill", "F-DRILL", replace("filter-PTH.drl", "C1.000", "C1.200")},
		{"a hole missing", "F-DRILL", edit("filter-PTH.drl", func(s string) string {
			return without(s, func(_ int, line string) bool { return line == "X15.0000Y8.2700" })
		})},
		{"the slot missing", "F-DRILL", edit("filter-NPTH.drl", func(s string) string {
			return without(s, func(_ int, line string) bool { return strings.Contains(line, "G85") })
		})},
		{"the outline too wide", "F-EDGE", replace("filter-Edge_Cuts.gbr", "X24000000Y", "X34000000Y")},
		{"the outline open", "F-EDGE", edit("filter-Edge_Cuts.gbr", func(s string) string {
			last := strings.LastIndex(s, "X")
			return s[:last] + "M02*\n"
		})},
		{"the corners cut off", "F-EDGE", edit("filter-Edge_Cuts.gbr", func(s string) string {
			points := 0
			return without(s, func(_ int, line string) bool {
				if !strings.HasPrefix(line, "X") {
					return false
				}
				points++
				return points > 1 && points%17 > 1
			})
		})},
		{"a neck", "F-NECK", replace(front, "C,0.200000*", "C,0.100000*")},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := readback.Check(d, l, c.files)
			if !slices.ContainsFunc(r.Findings, func(f verdict.Finding) bool { return f.Rule == c.rule }) {
				t.Errorf("wanted %s, found %v", c.rule, r.Findings)
			}
		})
	}
}

// Every pad and via is left out once.
func TestMissingFlashes(t *testing.T) {
	t.Parallel()
	d, l := byHand(t)
	good := fab.Files(d, l, ink.Draw(d, l))
	everyFlash(t, d, l, good, "filter-F_Cu.gbr")
	everyFlash(t, d, l, good, "filter-B_Cu.gbr")
}

// everyFlash leaves out each flash of a layer that is not covered by the ground area
// anyway, and expects a fault.
func everyFlash(t *testing.T, d *board.Design, l *board.Layout, good map[string][]byte, name string) {
	t.Helper()
	net, tried := "", 0
	for i, line := range strings.Split(string(good[name]), "\n") {
		if of, ok := strings.CutPrefix(line, "%TO.N,"); ok {
			net = strings.TrimSuffix(of, "*%")
		}
		if !strings.HasSuffix(line, "D03*") || net == "GND" {
			continue
		}
		tried++
		files := maps.Clone(good)
		files[name] = []byte(without(string(good[name]), func(at int, _ string) bool { return at == i }))
		if r := readback.Check(d, l, files); r.Open() == 0 {
			t.Errorf("%s: %s of the net %s is missing and nobody notices", name, line, net)
		}
	}
	if tried == 0 {
		t.Errorf("%s has no flashes", name)
	}
}
