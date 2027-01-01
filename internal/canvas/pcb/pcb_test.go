package pcb

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	gobuild "go/build"
	"image/png"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/source"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/script/kernel"
)

// desk is the workspace of a user. Kept files are named "kept:...".
type desk map[string][]byte

func (d desk) Read(_ context.Context, _ int64, reference string) ([]byte, error) {
	content, ok := d[strings.TrimPrefix(reference, "kept:")]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return content, nil
}

func (d desk) Keep(ctx context.Context, userID int64, reference string) (string, error) {
	_, err := d.Read(ctx, userID, reference)
	return "kept:" + reference, err
}

var module = New(kernel.New(), desk{"nl755.pdf": pcbtest.Datasheet()})

func build(t *testing.T, files canvas.Files) *canvas.Result {
	t.Helper()
	built, err := module.Build(t.Context(), canvas.Source{Files: files})
	if err != nil {
		t.Fatal(err)
	}
	return built
}

// small is a board that takes no time to lay out, with a part of its own.
const small = `board("supply");
supply("5V", { min: 4.75, nom: 5, max: 5.25, amps: 0.5, why: "assumption: a laboratory supply set to 5 V" });
header("J1", ["5V", "GND"]);
part("U1", "nl755", { IN: "5V", EN: "5V", GND: "GND", OUT: "3V3" });
nc("U1.NC", "page 2: not connected inside");
cap("C1", "1uF", "5V", "GND", { volts: 16 });
cap("C2", "4.7uF", "3V3", "GND", { volts: 10 });
header("J2", ["3V3", "GND"]);
load("3V3", { amps: 0.05, why: "what is plugged into J2" });
edge("J1", "left");
edge("J2", "right");
`

func ownPart(t *testing.T, swaps ...string) canvas.Files {
	return canvas.Files{source.Main: small, "nl755" + source.PartFile: pcbtest.Record(t, swaps...)}
}

func stages(built *canvas.Result) map[string]string {
	out := map[string]string{}
	for _, c := range built.Facts.(facts).Checks {
		out[c.Stage] = c.Verdict
	}
	return out
}

func TestBoardWithAPartOfItsOwn(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	src := canvas.Source{Files: ownPart(t)}
	built := build(t, src.Files)
	for _, stage := range []string{"datasheet", "circuit", "situations", "layout", "files"} {
		if got := stages(built)[stage]; got != "passed" {
			t.Errorf("%s: %q", stage, got)
		}
	}
	if t.Failed() {
		t.Fatalf("findings: %+v", built.Findings)
	}
	archive, err := module.Export(t.Context(), src, built, canvas.ExportRequest{Format: "gerber.zip"})
	if err != nil {
		t.Fatal(err)
	}
	files, err := zip.NewReader(bytes.NewReader(archive.Content), int64(len(archive.Content)))
	if err != nil || len(files.File) < 9 {
		t.Errorf("the archive has %d files: %v", len(files.File), err)
	}
	for _, e := range module.Info().Exports {
		req := canvas.ExportRequest{Format: e.Format}
		if e.Rendered {
			req.Render = json.RawMessage(`{"size": [96, 64]}`)
		}
		if e.Format == "mp4" {
			req.Render = json.RawMessage(`{"size": [96, 64], "seconds": 0.5}`)
		}
		if out, err := module.Export(t.Context(), src, built, req); err != nil || len(out.Content) < 40 {
			t.Errorf("%s: %v", e.Format, err)
		}
	}
	if _, err := json.Marshal(built.Scene); err != nil {
		t.Error(err)
	}
}

// A number nobody can find in the datasheet keeps the board from being made.
func TestInventedValueStopsManufacturing(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	src := canvas.Source{Files: ownPart(t, `"IN.v_max": {"value": 5.5`, `"IN.v_max": {"value": 6.0`)}
	built := build(t, src.Files)
	if got := stages(built)["datasheet"]; got != "failed" {
		t.Errorf("the datasheet check says %q", got)
	}
	if !slices.ContainsFunc(built.Findings, func(f canvas.Finding) bool { return f.Kind == "fault" && strings.Contains(f.Where, "IN.v_max") }) {
		t.Errorf("the agent is not told: %+v", built.Findings)
	}
	for _, format := range []string{"gerber.zip", "bom.csv", "placement.csv"} {
		var refused *canvas.SourceError
		if _, err := module.Export(t.Context(), src, built, canvas.ExportRequest{Format: format}); !errors.As(err, &refused) || !strings.Contains(err.Error(), "IN.v_max") {
			t.Errorf("%s: %v", format, err)
		}
	}
	if picture, err := module.Picture(t.Context(), src, built, json.RawMessage(`{"show": "copper"}`)); err != nil || len(picture.PNG) == 0 {
		t.Errorf("an unfinished board cannot be looked at: %v", err)
	}
}

// Before there is a record worth the name, its author has to be able to read.
func TestDatasheetCanBeReadFirst(t *testing.T) {
	t.Parallel()
	src := canvas.Source{Files: canvas.Files{"nl755.part.json": `{"mpn": "NL75533PDBVR", "kind": "ldo", "datasheet": "nl755.pdf"}`}}
	built := build(t, src.Files)
	if got := stages(built)["datasheet"]; got == "passed" || got == "" {
		t.Errorf("an empty record is %q", got)
	}
	look := func(view string) *canvas.Picture {
		t.Helper()
		picture, err := module.Picture(t.Context(), src, built, json.RawMessage(view))
		if err != nil {
			t.Fatalf("%s: %v", view, err)
		}
		if _, err := png.DecodeConfig(bytes.NewReader(picture.PNG)); err != nil {
			t.Errorf("%s: %v", view, err)
		}
		return picture
	}
	if got := look(`{"record": "nl755", "page": 3}`).Facts.(recordFacts); !strings.Contains(got.Text, "Input voltage") || got.Pages != 6 {
		t.Errorf("page 3 is %+v", got)
	}
	if got := look(`{"record": "nl755", "find": "junction-to-ambient thermal"}`).Facts.(recordFacts); len(got.Found) == 0 || got.Page != 4 {
		t.Errorf("found %+v", got)
	}
	look(`{"record": "nl755", "page": 6, "area": [0, 0, 1, 0.5]}`)
	for view, want := range map[string]string{
		`{}`:                                 "no board",
		`{"record": "nl755", "page": 9}`:     "no page 9",
		`{"record": "nl756", "page": 1}`:     "no part",
		`{"record": "tmp102", "page": 1}`:    "library",
		`{"record": "nl755", "area": [1]}`:   "area",
		`{"record": "nl755", "page": "one"}`: "view",
	} {
		var mistake *canvas.SourceError
		if _, err := module.Picture(t.Context(), src, built, json.RawMessage(view)); !errors.As(err, &mistake) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", view, err)
		}
	}
}

// A board whose own record is unfinished waits for it; one with a mistake of its own
// says where.
func TestWhatKeepsABoardFromStanding(t *testing.T) {
	t.Parallel()
	waiting := ownPart(t)
	waiting["nl755.part.json"] = `{"mpn": "NL75533PDBVR", "kind": "ldo", "datasheet": "nl755.pdf"}`
	if built := build(t, waiting); !strings.Contains(built.Findings[0].Text, "no board yet") {
		t.Errorf("first finding: %+v", built.Findings[0])
	}
	wrong := ownPart(t)
	wrong[source.Main] = strings.Replace(small, `edge("J2"`, `edge("J3"`, 1)
	var mistake *canvas.SourceError
	if _, err := module.Build(t.Context(), canvas.Source{Files: wrong}); !errors.As(err, &mistake) || mistake.Where != "board.js:11" {
		t.Errorf("got %v", err)
	}
	if _, err := module.Build(t.Context(), canvas.Source{Files: canvas.Files{"notes.txt": "x"}}); !errors.As(err, &mistake) {
		t.Errorf("without anything: %v", err)
	}
}

func TestAdoptKeepsDatasheets(t *testing.T) {
	files := canvas.Files{
		source.Main:      `// "datasheet": "nl755.pdf"`,
		"a.part.json":    `{ "datasheet" : "nl755.pdf", "mpn": "x" }`,
		"b.part.json":    `{"datasheet": "gone.pdf"}`,
		"c.part.json":    `{"datasheet": "https://example.com/c.pdf"}`,
		"notes.txt.json": `{"datasheet": "nl755.pdf"}`,
	}
	got := module.Adopt(t.Context(), 1, files)
	for name, content := range files {
		want := content
		if name == "a.part.json" {
			want = strings.Replace(content, "nl755.pdf", "kept:nl755.pdf", 1)
		}
		if got[name] != want {
			t.Errorf("%s became %s", name, got[name])
		}
	}
}

// What changes nothing about the layout does not make it again.
func TestLayoutsAreRemembered(t *testing.T) {
	d := pcbtest.Example(t, pcbtest.Small)
	first, err := layoutKey(d)
	if err != nil {
		t.Fatal(err)
	}
	same, _ := layoutKey(pcbtest.Example(t, pcbtest.Small, "// 5 V input and 3.3 V regulator", "// moved\n\n", `color: "blue"`, `color: "red"`))
	other, _ := layoutKey(pcbtest.Example(t, pcbtest.Small, `edge("J2", "right")`, `edge("J2", "top")`))
	if first != same || first == other {
		t.Errorf("a comment changes it: %v, an edge: %v", first != same, first != other)
	}
}

func TestGuide(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	if left := regexp.MustCompile(`\{\{.*?\}\}`).FindString(guide); left != "" {
		t.Errorf("%s was not filled in", left)
	}
	blocks := regexp.MustCompile("(?s)```(js|json)\n(.*?)```").FindAllStringSubmatch(guide, -1)
	if len(blocks) != 3 {
		t.Fatalf("%d examples", len(blocks))
	}
	built := build(t, canvas.Files{source.Main: blocks[0][2]})
	for stage, verdict := range stages(built) {
		if verdict != "passed" {
			t.Errorf("the first example, %s: %s: %+v", stage, verdict, built.Findings)
		}
	}
	for _, record := range blocks[1:] {
		if _, err := source.Part(canvas.Files{"x.part.json": record[2]}, "x"); err != nil {
			t.Errorf("%v in %s", err, record[2])
		}
	}
}

// The checks have to come to their own result, so they must not use what they check.
func TestChecksAreIndependent(t *testing.T) {
	const here = "github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/"
	var reached func(name string, seen map[string]bool)
	reached = func(name string, seen map[string]bool) {
		pkg, err := imports(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range pkg.Imports {
			if used, ok := strings.CutPrefix(path, here); ok && !seen[used] {
				seen[used] = true
				reached(used, seen)
			}
		}
	}
	for check, makers := range map[string][]string{
		"drc": {"layout"}, "readback": {"layout", "fab"}, "circuit": {"layout", "situations"}, "datasheet": {"layout", "circuit"},
	} {
		seen := map[string]bool{}
		reached(check, seen)
		for _, maker := range makers {
			if seen[maker] {
				t.Errorf("%s uses %s", check, maker)
			}
		}
	}
}

func imports(name string) (*gobuild.Package, error) { return gobuild.ImportDir(name, 0) }
