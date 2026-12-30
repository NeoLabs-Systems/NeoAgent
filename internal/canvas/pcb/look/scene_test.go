package look

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/board"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/geom"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/situations"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/verdict"
)

func TestSceneIsCompleteAndSmall(t *testing.T) {
	onBoth(t, func(t *testing.T, b Board) {
		b.Reports = []*verdict.Report{{Stage: "circuit", Judged: 3, Findings: []verdict.Finding{}}}
		out, assets, err := Scene(b, []situations.Curve{})
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		if len(data) > 1e6 {
			t.Errorf("the scene has %d bytes", len(data))
		}
		if at := strings.Index(string(data), ":null"); at >= 0 {
			t.Errorf("a list is missing: %s", data[max(0, at-40):at+5])
		}
		s := out.(*scene)
		d, l := b.Design, b.Layout
		if len(s.Components) != len(d.Comps) || len(s.Nets) != len(d.Nets) || len(s.Tracks) != len(l.Tracks) || len(s.Vias) != len(l.Vias) || len(s.Reports) != 1 {
			t.Errorf("the scene has %d components, %d nets, %d tracks and %d vias", len(s.Components), len(s.Nets), len(s.Tracks), len(s.Vias))
		}
		if s.Nets[d.Ground()].Kind != "ground" {
			t.Errorf("the ground is %+v", s.Nets[d.Ground()])
		}
		if supply, _ := d.Net("3V3"); s.Nets[supply].Kind != "supply" {
			t.Errorf("the supply is %+v", s.Nets[supply])
		}
		if signal, _ := d.Net("SDA"); s.Nets[signal].Kind != "signal" {
			t.Errorf("a signal is %+v", s.Nets[signal])
		}
		pads := d.Pads(l.Places)
		for _, c := range s.Components {
			for _, p := range c.Pads {
				if p.Net != pads[0].Net {
					t.Errorf("%s pad %s is on net %d, not %d", c.Ref, p.Pin, p.Net, pads[0].Net)
				}
				pads = pads[1:]
			}
		}
		if len(pads) > 0 {
			t.Errorf("%d pads are missing", len(pads))
		}
		if len(s.Open) != 0 {
			t.Errorf("a finished board has open connections: %v", s.Open)
		}
		for _, name := range faceNames {
			for _, end := range []string{"", "-finish", "-relief"} {
				if _, err := png.Decode(bytes.NewReader(assets[name+end+".png"].Content)); err != nil {
					t.Errorf("%s%s.png: %v", name, end, err)
				}
			}
		}
		size := 0
		for _, solid := range s.Solids {
			index := 2
			if solid.Points > 65535 {
				index = 4
			}
			size += (6*solid.Points+3)/4*4 + 4*solid.Points + (3*index*solid.Triangles+3)/4*4
		}
		if size != len(assets["solids.bin"].Content) {
			t.Errorf("solids.bin has %d bytes, its list says %d", len(assets["solids.bin"].Content), size)
		}
	})
}

func TestSolidsReachToTheEdge(t *testing.T) {
	b := example(t, "climate-breakout")
	for _, wide := range []float64{b.Layout.Outline.W, 250} {
		b.Layout.Outline.W = wide
		solids, grain, file := b.solids()
		right := 0.0
		for i := range solids[0].Points { // the upper face
			right = max(right, grain*float64(int16(binary.LittleEndian.Uint16(file[6*i:]))))
		}
		if math.Abs(right-wide) > grain {
			t.Errorf("a board of %.2f mm is shown with %.2f mm", wide, right)
		}
	}
}

func TestSceneShowsWhatIsNotConnected(t *testing.T) {
	b := example(t, "climate-breakout")
	sda, _ := b.Design.Net("SDA")
	var kept []board.Track
	for _, track := range b.Layout.Tracks {
		if track.Net != sda {
			kept = append(kept, track)
		}
	}
	b.Layout.Tracks = kept
	open := b.unconnected()
	if len(open) == 0 {
		t.Fatal("nothing is open")
	}
	for _, o := range open {
		if o.Net != sda || len(o.Points) != 2 {
			t.Errorf("open: %+v", o)
		}
	}
}

func TestCircuitShowsEveryPart(t *testing.T) {
	onBoth(t, func(t *testing.T, b Board) {
		drawn, named := map[int]bool{}, map[string]bool{}
		groups := b.groups()
		for _, g := range groups {
			for _, m := range g.marks {
				drawn[m.Comp] = true
				if m.Kind == markRef {
					named[m.Text] = true
				}
			}
		}
		for i, c := range b.Design.Comps {
			if c.Bodied() && (!drawn[i] || !named[c.Ref]) {
				t.Errorf("%s is not in the circuit", c.Ref)
			}
		}
		for _, shape := range []float64{wide, tall} {
			at, all := spread(groups, shape)
			boxes := make([]geom.Box, len(groups))
			for i, g := range groups {
				corner := at[i]
				boxes[i] = geom.Box{Lo: geom.Point{corner[0], corner[1] - g.box.H()}, Hi: geom.Point{corner[0] + g.box.W(), corner[1]}}
				if !all.Grow(1e-6).Has(boxes[i].Lo) || !all.Grow(1e-6).Has(boxes[i].Hi) {
					t.Errorf("group %d lies outside of the sheet", i)
				}
				for j, other := range boxes[:i] {
					if boxes[i].Gap(other) < 0 {
						t.Errorf("groups %d and %d overlap", i, j)
					}
				}
			}
		}
	})
}
