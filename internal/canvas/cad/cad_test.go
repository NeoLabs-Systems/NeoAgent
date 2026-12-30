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
	for _, view := range []string{"", `{"from":"front"}`, `{"from":"iso","section":{"axis":"x","at":0}}`, `{"from":"top","only":["lid"]}`, `{"printed":true}`} {
		p, err := module.Picture(t.Context(), src, r, json.RawMessage(view))
		if err != nil {
			t.Fatalf("%s: %v", view, err)
		}
		if _, err := png.Decode(bytes.NewReader(p.PNG)); err != nil || seen[string(p.PNG)] {
			t.Errorf("%s: %v, or the same as another picture", view, err)
		}
		seen[string(p.PNG)] = true
	}
	for _, view := range []string{`{"from":"moon"}`, `{"only":["nose"]}`, `{"section":{"axis":"w"}}`, `{"form":"top"}`} {
		var mistake *canvas.SourceError
		if _, err := module.Picture(t.Context(), src, r, json.RawMessage(view)); !errors.As(err, &mistake) {
			t.Errorf("%s gave %v, want a mistake", view, err)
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
