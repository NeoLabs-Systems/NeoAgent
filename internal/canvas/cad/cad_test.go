package cad

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image/png"
	"io/fs"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

var module = New(kernel.New())

func source(code string) canvas.Source { return canvas.Source{Files: canvas.Files{mainFile: code}} }

func build(t *testing.T, code string) *canvas.Result {
	t.Helper()
	r, err := module.Build(t.Context(), source(code))
	if err != nil {
		t.Fatalf("%s\n%v", code, err)
	}
	return r
}

func measured(t *testing.T, code string) measures {
	t.Helper()
	return build(t, `part("it", `+code+`)`).Facts.(facts).Parts[0]
}

func near(a, b, within float64) bool { return math.Abs(a-b) <= within }

// TestVolumes compares bodies with what a formula says about them.
func TestVolumes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		code   string
		volume float64
		size   [3]float64
	}{
		{`box(20, 30, 10)`, 6000, [3]float64{20, 30, 10}},
		{`box(20, 30, 10, { r: 4 })`, 10 * (600 - (4-math.Pi)*16), [3]float64{20, 30, 10}},
		{`box(20, 20, 10, { top: { chamfer: 2 } })`, 8*400 + 2*(400+256+320)/3.0, [3]float64{20, 20, 10}},
		{`slot(30, 10).extrude(5, { top: { chamfer: 1 } })`, 4*(200+math.Pi*25) + (200+math.Pi*25+160+math.Pi*16+math.Sqrt((200+math.Pi*25)*(160+math.Pi*16)))/3, [3]float64{30, 10, 5}},
		{`cylinder(10, 20)`, math.Pi * 25 * 20, [3]float64{10, 10, 20}},
		{`cylinder(10, 12, { d2: 4 })`, math.Pi * 12 * (25 + 4 + 10) / 3, [3]float64{10, 10, 12}},
		{`sphere(20)`, math.Pi * 4000 / 3, [3]float64{20, 20, 20}},
		{`box(20, 20, 10).cut(cylinder(6, 30).move(0, 0, -5))`, 4000 - math.Pi*9*10, [3]float64{20, 20, 10}},
		{`box(10, 10, 10).add(box(10, 10, 10).move(5, 0, 0))`, 1500, [3]float64{15, 10, 10}},
		{`box(10, 10, 10).and(box(10, 10, 10).move(5, 0, 0))`, 500, [3]float64{5, 10, 10}},
		{`box(30, 20, 10).hollow(2)`, 6000 - 26*16*8, [3]float64{30, 20, 10}},
		{`circle(4).move(10, 0).revolve()`, 2 * math.Pi * 10 * math.Pi * 4, [3]float64{24, 24, 4}},
		{`rect(4, 4).sweep([[0, 0, 0], [0, 0, 30]])`, 480, [3]float64{4, 4, 30}},
		{`loft([[rect(20, 20), 0], [rect(10, 10), 12]])`, 12 * (400 + 100 + 200) / 3, [3]float64{20, 20, 12}},
		{`box(10, 10, 10).scale(2, 1, 0.5)`, 1000, [3]float64{20, 10, 5}},
		{`hull(box(10, 10, 1), box(10, 10, 1).move(0, 0, 9))`, 1000, [3]float64{10, 10, 10}},
	} {
		m := measured(t, c.code)
		within := 0.0002
		if regexp.MustCompile(`r:|cylinder|sphere|circle`).MatchString(c.code) {
			within = 0.014 // round things are made of flat faces
		}
		if !near(m.Volume, c.volume, within*c.volume) || m.Pieces != 1 {
			t.Errorf("%s: volume %.1f in %d pieces, want %.1f in one", c.code, m.Volume, m.Pieces, c.volume)
		}
		for i := range 3 {
			if !near(m.Size[i], c.size[i], 0.06) {
				t.Errorf("%s: size %v, want %v", c.code, m.Size, c.size)
				break
			}
		}
	}
}

// TestSweepsChangeTheirSize checks sizes along a path against what they come to.
func TestSweepsChangeTheirSize(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		code   string
		volume float64
		size   [3]float64
	}{
		{`rect(10, 10).sweep([[0, 0, 0], [0, 0, 30]], { scale: [1, 0] })`, 1000, [3]float64{10, 10, 30}},
		{`rect(10, 10).sweep([[0, 0, 0], [0, 0, 30]], { scale: (t) => 1 - t / 2 })`, 30 * (100 + 25 + 50) / 3.0, [3]float64{10, 10, 30}},
		{`rect(10, 10).sweep([[0, 0, 0], [0, 0, 30]], { scale: [[1, 1], [1, 0.5]] })`, 30 * 75, [3]float64{10, 10, 30}},
		{`rect(10, 10).sweep([[0, 0, 0], [0, 0, 30]], { scale: 2 })`, 30 * 400, [3]float64{20, 20, 30}},
		{`rect(6, 6).sweep([[0, 0, 0], [0, 0, 30], [30, 0, 30]], { scale: (t) => 1 })`, 36 * 60, [3]float64{33, 6, 33}},
	} {
		m := measured(t, c.code)
		if !near(m.Volume, c.volume, 0.002*c.volume) || m.Pieces != 1 {
			t.Errorf("%s: volume %.1f in %d pieces, want %.1f in one", c.code, m.Volume, m.Pieces, c.volume)
		}
		for i := range 3 {
			if !near(m.Size[i], c.size[i], 0.06) {
				t.Errorf("%s: size %v, want %v", c.code, m.Size, c.size)
				break
			}
		}
	}
}

// TestBlends compares roundings with what a ball leaves in such a corner, and
// checks that nothing else changes.
func TestBlends(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	// around is the corner between a plane and an upright round wall, turned around
	// the axis; along is a corner of this many degrees, as long as it says.
	around := func(wall, r float64) float64 {
		return 2 * math.Pi * ((wall+r/2)*r*r - (wall+r-4*r/(3*math.Pi))*math.Pi*r*r/4)
	}
	along := func(degrees, r, long float64) float64 {
		half := degrees * math.Pi / 360
		return long * r * r * (1/math.Tan(half) - (math.Pi/2 - half))
	}
	for _, c := range []struct {
		name, plain, soft string
		more              float64
	}{
		{"a post on a plate", `box(40, 40, 8).add(cylinder(14, 30).move(0, 0, 7.9))`, `box(40, 40, 8).add(cylinder(14, 30).move(0, 0, 7.9), { blend: 6 })`, around(7, 6)},
		{"the rims of a hole", `box(40, 40, 16).cut(cylinder(16, 40).move(0, 0, -5))`, `box(40, 40, 16).cut(cylinder(16, 40).move(0, 0, -5), { blend: 4 })`, -2 * around(8, 4)},
		{"a wall from end to end", `union(box(60, 40, 5), box(4, 40, 30))`, `union(box(60, 40, 5), box(4, 40, 30), { blend: 5 })`, 2 * along(90, 5, 40)},
		{"a slanted wall", `box(80, 40, 5).add(box(4, 40, 60).rotate(0, 30, 0).move(-10, 0, 0).keep("above", 2))`,
			`box(80, 40, 5).add(box(4, 40, 60).rotate(0, 30, 0).move(-10, 0, 0).keep("above", 2), { blend: 6 })`, along(60, 6, 40) + along(120, 6, 40)},
		{"a wall thinner than its rounding", `box(50, 30, 1.2).add(box(1.2, 30, 20))`, `box(50, 30, 1.2).add(box(1.2, 30, 20), { blend: 4 })`, 2 * along(90, 4, 30)},
		{"strips that end together above and below", `box(40, 12, 0.6).add(box(12, 40, 0.6))`, `box(40, 12, 0.6).add(box(12, 40, 0.6), { blend: 6 })`, 4 * along(90, 6, 0.6)},
	} {
		plain, soft := measured(t, c.plain), measured(t, c.soft)
		if got := soft.Volume - plain.Volume; !near(got, c.more, 0.04*math.Abs(c.more)) {
			t.Errorf("%s: the rounding has %.1f mm³, want %.1f", c.name, got, c.more)
		}
		for i := range 3 {
			if !near(soft.Size[i], plain.Size[i], 0.001) {
				t.Errorf("%s: size %v, was %v", c.name, soft.Size, plain.Size)
				break
			}
		}
		if soft.Pieces != 1 {
			t.Errorf("%s: %d pieces", c.name, soft.Pieces)
		}
	}
	if r := build(t, `part("a", box(9, 9, 9).add(box(9, 9, 9).move(40), { blend: 2 }))`); len(r.Findings) == 0 || !strings.Contains(r.Findings[0].Text, "rounds nothing") {
		t.Errorf("bodies that do not meet: %+v", r.Findings)
	}
	for _, code := range []string{`box(9, 9, 9).add(box(5, 5, 20), { blend: -1 })`, `box(9, 9, 9).add(box(5, 5, 20), { fillet: 1 })`, `box(9, 9, 9).cut({ blend: 1 }, box(5, 5, 20))`, `box(900, 900, 900).add(box(800, 800, 950), { blend: 0.2 })`, `box(9, 9, 9).hollow(1, { open: ["top"] })`} {
		var mistake *canvas.SourceError
		if _, err := module.Build(t.Context(), source(`part("a", `+code+`)`)); !errors.As(err, &mistake) {
			t.Errorf("%s gave %v, want a mistake", code, err)
		}
	}
}

// TestGuideTeachesWhatThereIs runs the guide's example, and checks that every
// word the guide explains exists.
func TestGuideTeachesWhatThereIs(t *testing.T) {
	t.Parallel()
	for _, example := range regexp.MustCompile("(?s)```js\n(.*?)```").FindAllStringSubmatch(guide, -1) {
		if r := build(t, example[1]); len(r.Findings) > 0 {
			t.Errorf("the example of the guide has findings: %+v", r.Findings)
		}
	}
	for _, m := range regexp.MustCompile("`(\\.?)([a-z]\\w*)\\(").FindAllStringSubmatch(guide, -1) {
		word := m[2]
		have := "globalThis." + word
		if m[1] == "." {
			have = "(box(1, 1, 1)." + word + " ?? rect(1, 1)." + word + ")"
		}
		build(t, `if (typeof `+have+` !== "function") throw new Error("the guide explains `+m[1]+word+`, which does not exist"); part("p", box(1, 1, 1))`)
	}
}

func TestMistakesSayWhereAndHow(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		code string
		says []string
	}{
		{"const a = 1;\nconst b = ;", []string{"model.js:2"}},
		{"const a = box(10, 10, 10);\npart('a', a.cutt(a));", []string{"model.js:2", "part('a', a.cutt(a));"}},
		{"part('a', box(10, 'wide', 10));", []string{"model.js:1", "box(x, y, z"}},
		{"const a = box(1, 1, 1);", []string{"part("}},
		{"part('a', box(10, 10, 10).cut(box(20, 20, 20).move(0, 0, -5)));", []string{"model.js:1"}},
		{"part('a', cylinder(5, 5));\npart('a', cylinder(5, 5));", []string{"model.js:2"}},
	} {
		_, err := module.Build(t.Context(), source(c.code))
		var mistake *canvas.SourceError
		if !errors.As(err, &mistake) {
			t.Errorf("%q gave %v, want a mistake in the source", c.code, err)
			continue
		}
		for _, want := range c.says {
			if !strings.Contains(mistake.Error(), want) {
				t.Errorf("%q: the message lacks %q:\n%s", c.code, want, mistake.Error())
			}
		}
	}
}

// TestRunawayModelsAreStopped checks that a model cannot hold up the server,
// and that the next one runs again.
func TestRunawayModelsAreStopped(t *testing.T) {
	t.Parallel()
	build(t, `part("p", box(1, 1, 1))`) // starting the kernel takes time of its own
	ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
	defer cancel()
	began := time.Now()
	if _, err := module.Build(ctx, source("while (true) {}")); err == nil || time.Since(began) > 10*time.Second {
		t.Fatalf("an endless loop ended with %v after %v", err, time.Since(began))
	}
	_, err := module.Build(t.Context(), source("const all = []; while (true) all.push(new Uint8Array(5e7));"))
	var mistake *canvas.SourceError
	if !errors.As(err, &mistake) {
		t.Fatalf("filling the memory gave %v", err)
	}
	build(t, `part("p", box(1, 1, 1))`)
}

// TestModelsSeeNothingOutside checks what a model could reach for.
func TestModelsSeeNothingOutside(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"kernel", "std", "os", "fetch", "require", "process", "Deno", "print"} {
		build(t, `if (typeof globalThis.`+name+` !== "undefined") throw new Error("there is `+name+`"); part("p", box(1, 1, 1))`)
	}
}

func TestControlsAndExpectations(t *testing.T) {
	t.Parallel()
	src := source(`
const w = param("width", 20, { label: "Width", min: 10, max: 40 });
const lid = param("lid", false);
const look = param("look", "plain", { options: ["plain", "round"] });
part("body", box(w, 10, 5, look === "round" ? { r: 3 } : {}));
if (lid) part("lid", box(w, 10, 1).move(0, 0, 8));
expect("width", w, 20);
expect("holds", w < 30);`)
	r, err := module.Build(t.Context(), src)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Controls) != 3 || r.Controls[0].Type != "number" || r.Controls[1].Type != "switch" || r.Controls[2].Type != "choice" || len(r.Findings) != 0 {
		t.Fatalf("controls %+v, findings %+v", r.Controls, r.Findings)
	}
	src.Values = canvas.Values{"width": 90.0, "lid": true}
	if r, err = module.Build(t.Context(), src); err != nil {
		t.Fatal(err)
	}
	known := r.Facts.(facts)
	if r.Controls[0].Value != 40.0 || known.Parts[0].Size[0] != 40 || len(known.Parts) != 2 {
		t.Errorf("the width was not kept in its range: control %v, size %v", r.Controls[0].Value, known.Parts[0].Size)
	}
	if len(known.Pairs) != 1 || known.Pairs[0].Gap == nil || !near(*known.Pairs[0].Gap, 3, 0.01) {
		t.Errorf("pairs = %+v, want a gap of 3", known.Pairs)
	}
	var missed []string
	for _, f := range r.Findings {
		if f.Kind == "expectation" {
			missed = append(missed, f.Where)
		}
	}
	if !slices.Equal(missed, []string{"model.js:7", "model.js:8"}) {
		t.Errorf("missed expectations at %v; findings %+v", missed, r.Findings)
	}
}

func TestExports(t *testing.T) {
	t.Parallel()
	src := source(`part("base & co", box(20, 10, 5)); part("lid", box(20, 10, 2).move(0, 0, 30), { print: [180, 0, 0] });`)
	r := build(t, src.Files[mainFile])
	export := func(format, part string) []byte {
		t.Helper()
		out, err := module.Export(t.Context(), src, r, canvas.ExportRequest{Format: format, Part: part})
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		return out
	}

	all := export("stl", "")
	if n := binary.LittleEndian.Uint32(all[80:]); n != 24 || len(all) != 84+50*24 {
		t.Errorf("STL has %d triangles in %d bytes", n, len(all))
	}
	for at := 84; at < len(all); at += 50 { // everything lies on the bed
		for corner := range 3 {
			if z := math.Float32frombits(binary.LittleEndian.Uint32(all[at+12+12*corner+8:])); z < 0 || z > 5 {
				t.Fatalf("a corner is at z = %v", z)
			}
		}
	}
	if one := export("stl", "lid"); binary.LittleEndian.Uint32(one[80:]) != 12 {
		t.Error("one part alone has the triangles of both")
	}

	packed, err := zip.NewReader(bytes.NewReader(export("3mf", "")), int64(len(export("3mf", ""))))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := fs.ReadFile(packed, "3D/3dmodel.model")
	if err != nil || !bytes.Contains(raw, []byte(`unit="millimeter"`)) || !bytes.Contains(raw, []byte("base &amp; co")) {
		t.Errorf("3MF model: %v %.300s", err, raw)
	}

	g := export("glb", "")
	var scene struct {
		Asset  struct{ Version string }
		Meshes []any
	}
	if string(g[:4]) != "glTF" || int(binary.LittleEndian.Uint32(g[8:])) != len(g) {
		t.Fatal("GLB header is wrong")
	}
	if err := json.Unmarshal(g[20:20+binary.LittleEndian.Uint32(g[12:])], &scene); err != nil || scene.Asset.Version != "2.0" || len(scene.Meshes) != 2 {
		t.Errorf("GLB scene %+v, %v", scene, err)
	}
	if _, err := png.Decode(bytes.NewReader(export("png", ""))); err != nil {
		t.Error(err)
	}
	if _, err := module.Export(t.Context(), src, r, canvas.ExportRequest{Format: "stl", Part: "nose"}); err == nil || !strings.Contains(err.Error(), "lid") {
		t.Errorf("a part that is not there gave %v", err)
	}
}

func TestPictures(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	src := source(`part("base", box(20, 10, 5)); part("lid", box(20, 10, 2).move(0, 0, 30));`)
	r := build(t, src.Files[mainFile])
	seen := map[string]bool{}
	for _, view := range []string{"", `{"from":"front"}`, `{"from":"iso","section":{"axis":"x","at":0}}`, `{"from":"top","only":["lid"]}`, `{"printed":true}`,
		`{"from":[20,-15]}`, `{"from":"front","around":"lid"}`, `{"from":"front","around":["base"],"size":8}`, `{"from":"front","around":[10,0,31]}`, `{"from":"front","around":[10,0,31],"size":4}`, `{"from":"front","size":12}`,
		`{"from":null,"around":null,"size":null,"section":null,"only":null,"printed":null,"at":null}`} {
		p, err := module.Picture(t.Context(), src, r, json.RawMessage(view))
		if err != nil {
			t.Fatalf("%s: %v", view, err)
		}
		if _, err := png.Decode(bytes.NewReader(p.PNG)); err != nil || seen[string(p.PNG)] {
			t.Errorf("%s: %v, or the same as another picture", view, err)
		}
		seen[string(p.PNG)] = true
	}
	for _, view := range []string{`{"from":"moon"}`, `{"only":["nose"]}`, `{"section":{"axis":"w"}}`, `{"form":"top"}`,
		`{"from":[20]}`, `{"from":[0,120]}`, `{"around":"nose"}`, `{"around":[1,2]}`, `{"around":[0,0,300]}`, `{"around":"lid","size":-2}`, `{"size":-5}`} {
		var mistake *canvas.SourceError
		if _, err := module.Picture(t.Context(), src, r, json.RawMessage(view)); !errors.As(err, &mistake) {
			t.Errorf("%s gave %v, want a mistake", view, err)
		}
	}
}

// TestCloseUpsShowWhatTheyAreAbout measures how large a small thing on a long model is.
func TestCloseUpsShowWhatTheyAreAbout(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	src := source(`part("mast", cylinder(20, 600), { color: "#2040ff" }); part("lamp", sphere(12).move(0, 0, 600), { color: "#ff2020" });`)
	r := build(t, src.Files[mainFile])
	red := func(view string) int {
		p, err := module.Picture(t.Context(), src, r, json.RawMessage(view))
		if err != nil {
			t.Fatalf("%s: %v", view, err)
		}
		img, err := png.Decode(bytes.NewReader(p.PNG))
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for y := 60; y < img.Bounds().Dy()-60; y++ { // between the label and the legend
			for x := range img.Bounds().Dx() {
				if r, _, b, _ := img.At(x, y).RGBA(); r > 2*b {
					count++
				}
			}
		}
		return count
	}
	whole := red(`{"from":"front"}`)
	for _, view := range []string{`{"from":"front","around":"lamp"}`, `{"from":"front","around":["lamp"],"size":20}`, `{"from":"front","around":[0,0,606],"size":20}`} {
		if near := red(view); near < 500*max(whole, 1) {
			t.Errorf("%s shows the lamp on %d pixels, the whole on %d", view, near, whole)
		}
	}
}

// TestPrintAdvice checks that what cannot be printed is found, and that sound
// parts are left alone.
func TestPrintAdvice(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]string{
		`box(20, 20, 10)`: "",
		`cylinder(20, 10, { bottom: { chamfer: 1 } })`:                           "",
		`box(20, 20, 10).hollow(2)`:                                              "",
		`box(20, 20, 0.4)`:                                                       "thick",
		`box(4, 4, 20).add(box(40, 40, 3).move(0, 0, 19.9))`:                     "hanging",
		`box(10, 10, 10).add(box(10, 10, 10).move(30, 0, 0))`:                    "piece",
		`box(20, 20, 10).cut(screwHole("M3", 12, { head: "cap" }).move(0,0,10))`: "",
	} {
		var said []string
		for _, f := range build(t, `part("it", `+code+`)`).Findings {
			said = append(said, f.Text)
		}
		all := strings.Join(said, "; ")
		if (want == "") != (all == "") || !strings.Contains(all, want) {
			t.Errorf("%s: findings %q, want one about %q", code, all, want)
		}
	}
}

func TestViewerIsThere(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"viewer.js", "mesh.js"} {
		if _, err := fs.Stat(module.Viewer(), name); err != nil {
			t.Error(err)
		}
	}
}

// TestPrintingTroubleDependsOnThePrinter has parts that one printer can make
// and another cannot.
func TestPrintingTroubleDependsOnThePrinter(t *testing.T) {
	t.Parallel()
	const roof = `part("it", box(20, 20, 20).add(hull(box(20, 20, 1).move(0, 0, 10), box(40, 20, 1).move(0, 0, 16))))` // leans by 59 degrees
	for name, c := range map[string]struct{ code, want string }{
		"two lines":            {`part("it", box(0.9, 30, 10))`, ""},
		"one line":             {`part("it", box(0.45, 30, 10))`, ""},
		"between the two":      {`part("it", box(0.65, 30, 10))`, "thin-wall"},
		"less than a line":     {`part("it", box(0.3, 60, 10))`, "thin-wall"},
		"fine nozzle":          {`printer({ nozzle: 0.25 }); part("it", box(0.65, 30, 10))`, ""},
		"coarse nozzle":        {`printer({ nozzle: 0.8 }); part("it", box(1.2, 30, 10))`, "thin-wall"},
		"leaning far":          {roof, "overhang"},
		"leaning, well cooled": {`printer({ overhang: 65 }); ` + roof, ""},
		"long":                 {`part("it", box(250, 200, 5))`, ""},
		"too long for it":      {`printer({ bed: [180, 180, 180] }); part("it", box(250, 100, 5))`, "too-big"},
		"across the bed":       {`printer({ bed: [250, 210, 220] }); part("it", box(200, 240, 5))`, ""},
		"bought":               {`part("it", box(0.3, 30, 10), { print: false })`, ""},
	} {
		var kinds []string
		for _, f := range build(t, c.code).Findings {
			kinds = append(kinds, f.Kind)
		}
		if got := strings.Join(kinds, " "); got != c.want {
			t.Errorf("%s: found %q, want %q", name, got, c.want)
		}
	}
	for _, wrong := range []string{`{ nozzle: 4 }`, `{ overhang: 90 }`, `{ bed: 220 }`} {
		_, err := module.Build(t.Context(), source(`printer(`+wrong+`); part("it", box(9, 9, 9))`))
		if source := (*canvas.SourceError)(nil); !errors.As(err, &source) {
			t.Errorf("printer(%s): %v, want a mistake in the source", wrong, err)
		}
	}
}
