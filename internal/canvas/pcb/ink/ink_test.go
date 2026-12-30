package ink_test

import (
	"math"
	"slices"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
)

// texts are the labels of a layer.
func texts(i *ink.Ink, layer board.Layer) []ink.Label {
	return slices.DeleteFunc(slices.Clone(i.Labels), func(l ink.Label) bool { return l.Layer != layer })
}

func TestPrintIsReadable(t *testing.T) {
	t.Parallel()
	for _, name := range []string{pcbtest.Small, pcbtest.Large} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := pcbtest.Example(t, name)
			l := pcbtest.Laid(d)
			got := ink.Draw(d, l)
			if len(got.Nameless) > 0 || len(got.Unmarked) > 0 {
				t.Errorf("no pin names at %v, no marks at %v", got.Nameless, got.Unmarked)
			}
			clean(t, d, l, got)
			for _, layer := range board.Layers {
				labels := texts(got, layer)
				for i, a := range labels {
					if a.Height < 0.8 || layer == board.Top && a.Height != labels[0].Height {
						t.Errorf("%q is %.1f mm high, %q %.1f mm", a.Text, a.Height, labels[0].Text, labels[0].Height)
					}
					for _, b := range labels[i+1:] {
						if a.Comp != board.NoComp && a.Box.Gap(b.Box) < 0 {
							t.Errorf("%q and %q overlap", a.Text, b.Text)
						}
					}
				}
			}
			complete(t, d, got)
		})
	}
}

// clean checks that no ink lies on a pad, a hole or the edge.
func clean(t *testing.T, d *board.Design, l *board.Layout, got *ink.Ink) {
	t.Helper()
	pads, holes := d.Pads(l.Places), d.Drills(l.Places)
	for _, layer := range board.Layers {
		shapes := slices.Clone(got.Dots[layer])
		for _, s := range got.Strokes[layer] {
			for i := range s.Points[1:] {
				shapes = append(shapes, geom.Line(s.Points[i], s.Points[i+1], s.Width))
			}
		}
		for _, s := range shapes {
			if l.Outline.GapTo(s) < 0.1 {
				t.Errorf("ink at %v is on the edge", s.Core[0])
			}
			for _, p := range pads {
				if p.On[layer] && p.Shape.Gap(s) < board.MaskGrow {
					t.Errorf("ink at %v is on a pad of %s", s.Core[0], d.Comps[p.Comp].Ref)
				}
			}
			for _, h := range holes {
				if h.Shape.Gap(s) < 0 {
					t.Errorf("ink at %v is on a hole", s.Core[0])
				}
			}
		}
	}
}

// complete checks that the names of each group of components are all there or all
// listed as left out, and that the back names every pin of the headers.
func complete(t *testing.T, d *board.Design, got *ink.Ink) {
	t.Helper()
	named := map[int]bool{}
	for _, l := range texts(got, board.Top) {
		if l.Pin == "" {
			named[l.Comp] = true
		}
	}
	small := map[bool]bool{}
	for i, c := range d.Comps {
		if c.Kind == board.Hole || c.Kind == board.Slot {
			continue
		}
		if left := slices.Contains(got.Left, c.Ref); left == named[i] {
			t.Errorf("%s has a name: %v, is listed as left out: %v", c.Ref, named[i], left)
		}
		if c.Two() {
			small[named[i]] = true
		}
	}
	if len(small) > 1 {
		t.Error("some resistors and capacitors have a name and some have none")
	}
	pins := map[string]bool{}
	for _, l := range texts(got, board.Back) {
		pins[d.Label(board.Pin{Comp: max(l.Comp, 0), Number: l.Pin})] = true
	}
	for i, c := range d.Comps {
		for _, pin := range c.Pins() {
			if c.Kind == board.Header && !pins[d.Label(board.Pin{Comp: i, Number: pin})] {
				t.Errorf("the back does not name %s.%s", c.Ref, pin)
			}
		}
	}
}

func TestTitleAndPurpose(t *testing.T) {
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Small)
	var all []string
	for _, l := range texts(ink.Draw(d, pcbtest.Laid(d)), board.Back) {
		all = append(all, l.Text)
	}
	for _, wanted := range []string{"climate", "breakout", "V1.0", "5V IN", "I2C", "SDA"} {
		if !slices.Contains(all, wanted) {
			t.Errorf("the back says %v, not %q", all, wanted)
		}
	}
}

// two is a board with a diode and a resistor on a place of its own.
func two(t *testing.T, w, h float64, places ...board.Place) (*board.Design, *board.Layout) {
	t.Helper()
	d := pcbtest.Read(t, `board("two"); part("D1", "vlmt3100", { A: "A", C: "K" }); res("R1", "1k", "K", "B");`)
	return d, &board.Layout{Outline: board.Outline{W: w, H: h, Corner: 1}, Places: places, FillNet: board.NoNet}
}

func TestCathodeHasABar(t *testing.T) {
	t.Parallel()
	for _, turn := range []int{0, 90, 180, 270} {
		d, l := two(t, 20, 12, board.Place{At: geom.Point{6, 6}, Turn: turn}, board.Place{At: geom.Point{15, 6}})
		got := ink.Draw(d, l)
		at := slices.IndexFunc(got.Strokes[board.Top], func(s ink.Stroke) bool { return s.Width == 0.25 })
		if at < 0 || len(got.Unmarked) > 0 {
			t.Fatalf("turned by %d there is no bar, unmarked: %v", turn, got.Unmarked)
		}
		bar := got.Strokes[board.Top][at]
		middle := bar.Points[0].Mid(bar.Points[1])
		cathode, _ := d.Named(0, "C")
		anode, _ := d.Named(0, "A")
		if near, far := middle.To(d.PinAt(l.Places, cathode[0])), middle.To(d.PinAt(l.Places, anode[0])); near >= far {
			t.Errorf("turned by %d the bar is %.1f mm from the cathode and %.1f mm from the anode", turn, near, far)
		}
	}
}

func TestWithoutRoom(t *testing.T) {
	t.Parallel()
	// The two fill a board that is hardly larger than they are.
	d, l := two(t, 5.4, 5.2, board.Place{At: geom.Point{2.7, 1.6}}, board.Place{At: geom.Point{2.7, 4.3}})
	got := ink.Draw(d, l)
	if !slices.Contains(got.Left, "R1") {
		t.Errorf("left out are %v", got.Left)
	}
	clean(t, d, l, got)
}

func TestText(t *testing.T) {
	t.Parallel()
	strokes := ink.Text("Übung 3", geom.Point{10, 5}, 1.2, 0.15)
	plain := ink.Text("UBUNG 3", geom.Point{10, 5}, 1.2, 0.15)
	if len(strokes) != len(plain) {
		t.Errorf("an accent changes the text: %d strokes, %d without", len(strokes), len(plain))
	}
	box := geom.Nothing()
	for _, s := range strokes {
		box = box.Join(geom.Shape{Core: s.Points}.Box())
	}
	if math.Abs(box.H()-1.2) > 1e-9 || math.Abs(box.W()-ink.Width("Übung 3", 1.2)) > 1e-9 || box.Middle().To(geom.Point{10, 5}) > 1e-9 {
		t.Errorf("the text fills %v", box)
	}
	if ink.Width("", 1) != 0 || ink.Width("AB", 1) <= ink.Width("A", 1) || len(ink.Text("A€", geom.Point{}, 1, 0.1)) != len(ink.Text("A", geom.Point{}, 1, 0.1)) {
		t.Error("the width of a text is wrong")
	}
	for _, c := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-+.,/_:=()#~*&" {
		if len(ink.Text(string(c), geom.Point{}, 1, 0.1)) == 0 {
			t.Errorf("the font has no %c", c)
		}
	}
}
