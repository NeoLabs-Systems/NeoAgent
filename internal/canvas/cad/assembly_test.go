package cad

import (
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

func kinds(r *canvas.Result) []string {
	var out []string
	for _, f := range r.Findings {
		out = append(out, f.Kind)
	}
	return out
}

// TestBoughtParts compares sizes with those of the standards.
func TestBoughtParts(t *testing.T) {
	t.Parallel()
	for code, size := range map[string][3]float64{
		`screw("M3", 10, { head: "cap" })`:         {5.5, 5.5, 13},
		`screw("M5", 16)`:                          {8.5, 8.5, 21},
		`screw("M4", 12, { head: "countersunk" })`: {8, 8, 12},
		`nut("M3")`:                         {5.5, 6.35, 2.4},
		`bearing("608")`:                    {22, 22, 7},
		`bearing(6001)`:                     {28, 28, 8},
		`profile("2020", 100)`:              {20, 20, 100},
		`profile("2040", 50)`:               {20, 40, 50},
		`profile("4080", 50)`:               {40, 80, 50},
		`stepper("NEMA17")`:                 {42.3, 42.3, 64},
		`stepper("NEMA23", { length: 76 })`: {57, 57, 97},
	} {
		got := build(t, `part("it", `+code+`, { print: false })`).Facts.(facts).Parts[0]
		for k := range 3 {
			if !near(got.Size[k], size[k], 0.5) {
				t.Errorf("%s: size %v, want about %v", code, got.Size, size)
				break
			}
		}
	}
	for _, code := range []string{`bearing("609")`, `profile("50", 10)`, `stepper("NEMA99")`, `nut("M7")`, `screw("M3", 5, { head: "round" })`} {
		var mistake *canvas.SourceError
		if _, err := module.Build(t.Context(), source(`part("it", `+code+`)`)); !errors.As(err, &mistake) || !strings.Contains(err.Error(), "M") && !strings.Contains(err.Error(), "use ") {
			t.Errorf("%s gave %v, want what there is", code, err)
		}
	}
}

// TestBoughtPartsFitTheirHoles puts screws, nuts and bearings where they belong.
func TestBoughtPartsFitTheirHoles(t *testing.T) {
	t.Parallel()
	r := build(t, `
for (const [i, size] of ["M3", "M5", "M8"].entries()) for (const [k, head] of ["cap", "countersunk"].entries()) {
  const at = [i * 40, k * 40, 20];
  part(size + head, box(30, 30, 20).move(at[0], at[1], 0).cut(screwHole(size, 21, { head }).move(...at)), { group: "plates" });
  part(size + head + " screw", screw(size, 10, { head }).move(...at), { print: false, group: "screws" });
}
part("block", box(40, 40, 10).move(0, 100, 0).cut(cylinder(22, 7.1).move(0, 100, 3)), { group: "plates" });
part("bearing", bearing("608").move(0, 100, 3), { print: false });
part("axle", cylinder(8, 30).move(0, 100, 5), { print: false });`)
	if slices.Contains(kinds(r), "overlap") {
		t.Errorf("findings %+v", r.Findings)
	}
}

func TestSeveralPiecesOfOnePart(t *testing.T) {
	t.Parallel()
	src := source(`
const foot = cylinder(20, 8);
part("foot", [foot, foot.move(50), foot.move(100)]);
part("rail", box(140, 20, 5).move(50, 0, 8), { print: false });`)
	r := build(t, src.Files[mainFile])
	foot := r.Facts.(facts).Parts[0]
	if foot.Count != 3 || !near(foot.Volume, math.Pi*100*8, 40) || foot.Size[0] > 20.1 || foot.Pieces != 1 || foot.Max[0] < 109 {
		t.Errorf("feet are %+v", foot)
	}
	if len(r.Findings) > 0 {
		t.Errorf("findings %+v", r.Findings)
	}
	one, two := r.Kept.(model).parts[0], plate(r.Kept.(model).parts[:1])
	if len(two) != 3 || len(two[0].Triangles) != len(one.single.Triangles) {
		t.Errorf("the print bed holds %d bodies", len(two))
	}
	// The bought rail is not printed, but can be saved when it is asked for.
	export := func(part string) uint32 {
		t.Helper()
		out, err := module.Export(t.Context(), src, r, canvas.ExportRequest{Format: "stl", Part: part})
		if err != nil {
			t.Fatal(err)
		}
		return binary.LittleEndian.Uint32(out[80:])
	}
	if all, feet, rail := export(""), export("foot"), export("rail"); all != feet || rail != 12 {
		t.Errorf("triangles: all %d, feet %d, rail %d", all, feet, rail)
	}

	list, err := module.Export(t.Context(), src, r, canvas.ExportRequest{Format: "csv"})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(list))).ReadAll()
	if err != nil || len(rows) != 3 || !slices.Equal(rows[1][:4], []string{"foot", "", "3", "printed"}) || rows[2][3] != "bought" {
		t.Errorf("the parts list is %v, %v", rows, err)
	}

	if _, err := module.Build(t.Context(), source(`part("foot", [cylinder(20, 8), cylinder(20, 9).move(50)])`)); err == nil || !strings.Contains(err.Error(), "same thing") {
		t.Errorf("pieces that differ gave %v", err)
	}
	if r := build(t, `part("foot", [cylinder(20, 8), cylinder(20, 8).move(5)])`); !slices.Contains(kinds(r), "overlap") {
		t.Error("pieces inside each other are not found")
	}
}

func TestLargeModelsAreToldByGroup(t *testing.T) {
	t.Parallel()
	src := source(`
for (let i = 0; i < 20; i++) part("post " + i, box(5, 5, 30).move(i * 10), { group: i < 12 ? "left" : "right" });
part("base", box(200, 20, 5).move(95, 0, -5));`)
	r := build(t, src.Files[mainFile])
	known := r.Facts.(facts)
	if known.Parts != nil || len(known.Groups) != 3 || len(known.Groups[0].Parts) != 12 || known.Groups[1].Min[0] != 117.5 {
		t.Errorf("facts %+v", known)
	}
	p, err := module.Picture(t.Context(), src, r, json.RawMessage(`{"only":["right","base"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if shown, ok := p.Facts.(facts); !ok || len(shown.Parts) != 9 || shown.Parts[0].Name != "post 12" {
		t.Errorf("the closer look tells %+v", p.Facts)
	}
	if small := build(t, `part("a", box(1, 1, 1))`).Facts.(facts); small.Groups != nil || len(small.Parts) != 1 {
		t.Errorf("a small model tells %+v", small)
	}
}

// gears are two that run together, the second one turning with a ratio.
func gears(ratio string) string {
	return `
const at = [module(24, 12), 0, 0];
function module(a, b) { return 2 * (a + b) / 2; }
part("wheel", gear({ teeth: 24, module: 2, width: 6 }).rotate(0, 0, 7), { motion: (p, t) => p.turn("z", 360 * t) });
part("pinion", gear({ teeth: 12, module: 2, width: 6 }).rotate(0, 0, meshing(24, 12, 0, 7)).move(...at), { motion: (p, t) => p.turn("z", 360 * ` + ratio + ` * t, at) });`
}

func TestMotion(t *testing.T) {
	t.Parallel()
	if r := build(t, gears("-2")); len(r.Findings) > 0 {
		t.Errorf("gears that fit: %+v", r.Findings)
	}
	if r := build(t, gears("2")); !slices.Contains(kinds(r), "clash") || slices.Contains(kinds(r), "overlap") {
		t.Errorf("gears that turn the wrong way: %+v", r.Findings)
	}
	r := build(t, `
part("arm", box(40, 4, 4).move(20), { motion: (p, t) => p.turn("z", 90 + 360 * t) });
part("tip", box(4, 4, 4).move(100), { motion: (p, t) => p.turn("z", 360 * t) });
part("post", box(4, 4, 20).move(-30));
cycle({ until: 2, seconds: 3 });`)
	m := r.Kept.(model)
	if m.motion.Until != 2 || m.motion.Seconds != 3 || m.motion.Checked < 5 || m.parts[2].Poses != nil {
		t.Errorf("motion %+v", m.motion)
	}
	if got := m.parts[0].Min; !near(got[1], 0, 0.01) || !near(got[0], -2, 0.01) {
		t.Errorf("the arm rests at %v, want it where its motion starts", got)
	}
	if clash := r.Findings; len(clash) != 1 || !strings.Contains(clash[0].Text, `"arm" and "post"`) {
		t.Errorf("findings %+v", clash)
	}
	// Between two frames, too, the tip stays on its circle.
	tip := m.parts[1]
	for i := range 101 {
		share := float64(i) / 100
		c := posed(render.Body{Points: []render.Vec{tip.Pivot}}, tip.Pivot, poseAt(tip.Poses, share)).Points[0]
		sin, cos := math.Sincos(4 * math.Pi * share)
		if want := (render.Vec{100 * cos, 100 * sin, 2}); c.Sub(want).Length() > 0.35 {
			t.Fatalf("at %v of the cycle the tip is at %v, want %v", share, c, want)
		}
	}
	for _, code := range []string{`"z"`, `(p, t) => t`, `() => undefined`, `(p, t) => p.turn("w", t)`} {
		var mistake *canvas.SourceError
		if _, err := module.Build(t.Context(), source(`part("a", box(1, 1, 1), { motion: `+code+` })`)); !errors.As(err, &mistake) {
			t.Errorf("motion %s gave %v", code, err)
		}
	}
}

func TestFilm(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	src := source(gears("-2"))
	r := build(t, src.Files[mainFile])
	look := func(view string) (*canvas.Picture, error) {
		return module.Picture(t.Context(), src, r, json.RawMessage(view))
	}
	one, err := look(`{"from":"top","at":0.02}`)
	if err != nil {
		t.Fatal(err)
	}
	if still, err := look(`{"from":"top","at":0}`); err != nil || string(still.PNG) == string(one.PNG) {
		t.Errorf("nothing moved, %v", err)
	}
	if _, err := look(`{"at":[0,0.2,0.4,0.6,0.8,1]}`); err != nil {
		t.Error(err)
	}
	for _, view := range []string{`{"at":0.2,"around":"pinion"}`, `{"at":[0,0.5],"around":"pinion","from":[10,80]}`} {
		if _, err := look(view); err != nil {
			t.Errorf("%s: %v", view, err)
		}
	}
	for _, view := range []string{`{"at":0.2,"around":"moon"}`, `{"at":2}`, `{"at":[0,0,0,0,0,0,0]}`, `{"at":0.5,"printed":true}`, `{"at":"now"}`} {
		var mistake *canvas.SourceError
		if _, err := look(view); !errors.As(err, &mistake) {
			t.Errorf("%s gave %v, want a mistake", view, err)
		}
	}
	src = source(`part("a", box(1, 1, 1))`)
	if _, err := module.Picture(t.Context(), src, build(t, src.Files[mainFile]), json.RawMessage(`{"at":0}`)); err == nil {
		t.Error("a model without motion has moments")
	}
}

// TestGLBMoves reads the animation back and follows a point of the model.
func TestGLBMoves(t *testing.T) {
	t.Parallel()
	src := source(`part("still", box(5, 5, 5)); part("hand", box(4, 4, 4).move(50), { motion: (p, t) => p.turn("z", 90 * t) }); cycle({ seconds: 2 });`)
	raw, err := module.Export(t.Context(), src, build(t, src.Files[mainFile]), canvas.ExportRequest{Format: "glb"})
	if err != nil {
		t.Fatal(err)
	}
	size := binary.LittleEndian.Uint32(raw[12:])
	var scene struct {
		Nodes       []struct{ Translation []float64 }
		BufferViews []struct{ ByteOffset, ByteLength int }
		Accessors   []struct {
			BufferView, Count int
			Type              string
		}
		Animations []struct {
			Samplers []struct{ Input, Output int }
			Channels []struct {
				Sampler int
				Target  struct {
					Node int
					Path string
				}
			}
		}
	}
	if err := json.Unmarshal(raw[20:20+size], &scene); err != nil {
		t.Fatal(err)
	}
	last := func(accessor, wide int) []float64 {
		view := scene.BufferViews[scene.Accessors[accessor].BufferView]
		data, out := raw[28+int(size)+view.ByteOffset:][:view.ByteLength], make([]float64, wide)
		for k := range out {
			out[k] = float64(math.Float32frombits(binary.LittleEndian.Uint32(data[len(data)-4*(wide-k):])))
		}
		return out
	}
	if len(scene.Animations) != 1 || len(scene.Animations[0].Channels) != 2 || scene.Nodes[1].Translation[0] != 50 {
		t.Fatalf("scene %+v", scene)
	}
	for _, c := range scene.Animations[0].Channels {
		s := scene.Animations[0].Samplers[c.Sampler]
		want := map[string][]float64{"translation": {0, 50, 2}, "rotation": {0, 0, math.Sqrt2 / 2, math.Sqrt2 / 2}}[c.Target.Path]
		if got := last(s.Output, len(want)); c.Target.Node != 1 || last(s.Input, 1)[0] != 2 || slices.ContainsFunc(want, func(v float64) bool { return !near(v, got[slices.Index(want, v)], 1e-4) }) {
			t.Errorf("%s ends at %v, want %v", c.Target.Path, got, want)
		}
	}
}

// TestEndFacesLieFlat looks for triangles that fold over: an edge treatment
// draws an outline in, and the end face has to be divided for that outline.
func TestEndFacesLieFlat(t *testing.T) {
	t.Parallel()
	for _, code := range []string{
		`rect(120, 150, { r: 12 }).cut(circle(22.2).move(0, -27), circle(22.2).move(0, 15), circle(5.5).move(-50, -55), circle(5.5).move(50, -55)).extrude(8, { chamfer: 0.6 })`,
		`text("Bg8").extrude(4, { top: { round: 0.2 } })`,
		`loft([[ngon(3, 20), 0], [circle(30), 8]])`,
	} {
		p := build(t, `part("it", `+code+`)`).Kept.(model).parts[0]
		b := newBody(p, p.mesh)
		_, hi := b.Bounds()
		for i := 0; i < len(b.Triangles); i += 3 {
			a, u, v := b.Corner(i), b.Corner(i+1), b.Corner(i+2)
			if a[2] != hi[2] || u[2] != hi[2] || v[2] != hi[2] {
				continue
			}
			if up := u.Sub(a).Cross(v.Sub(a))[2]; up < -1e-4 {
				t.Errorf("%s: a triangle of the top face looks down, by %v mm²", code, -up/2)
				break
			}
		}
	}
}
