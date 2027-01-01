package cad

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
)

func draft(t *testing.T, code string) ([]part, error) {
	t.Helper()
	src := source(code)
	src.Draft = true
	r, err := module.Build(t.Context(), src)
	if err != nil {
		return nil, err
	}
	if len(r.Findings) > 0 {
		t.Errorf("a draft is judged: %v", r.Findings)
	}
	return r.Kept.(model).parts, nil
}

func TestDraftsShowWhatIsThereAlready(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		code string
		want [][3]float64 // the sizes of what is on show
	}{
		"the last statement may go on": {"const a = box(10, 20, 30);\nconst b = box(1, 1, 1", [][3]float64{{10, 20, 30}}},
		"what is moved is one body":    {"const a = box(10, 20, 30).move(5).rotate(0, 0, 90);\n//", [][3]float64{{20, 10, 30}}},
		"tools stand by until they cut": {
			"const a = box(10, 20, 30);\nconst hole = cylinder(4, 50, { d2: 4 });\n//", [][3]float64{{10, 20, 30}, {4, 4, 50}}},
		"tools that cut are gone": {
			"const a = box(10, 20, 30);\nconst hole = box(4, 4, 50);\nconst b = a.cut(hole);\n//", [][3]float64{{10, 20, 30}}},
		"a hollow is one body":   {"const a = box(30, 20, 10).hollow(2);\n//", [][3]float64{{30, 20, 10}}},
		"seams are not rounded":  {"const a = box(900, 900, 900).add(box(800, 800, 950), { blend: 0.2 });\n//", [][3]float64{{900, 900, 950}}},
		"parts are shown once":   {"const a = box(10, 20, 30);\npart(\"a\", a);\npart(\"b\", [a.move(20), a.move(40)]);\n//", [][3]float64{{10, 20, 30}, {10, 20, 30}}},
		"a mistake ends it":      {"part(\"a\", box(1, 2, 3));\npart(\"b\", later);\nconst c = box(4, 4, 4);\n//", [][3]float64{{1, 2, 3}}},
		"overlaps are no matter": {"part(\"a\", box(1, 2, 3));\npart(\"b\", box(1, 2, 3));\n//", [][3]float64{{1, 2, 3}, {1, 2, 3}}},
	} {
		parts, err := draft(t, c.code)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var got [][3]float64
		for _, p := range parts {
			got = append(got, p.Size)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: shows %v, want %v", name, got, c.want)
		}
	}
	for _, code := range []string{"", "part(\"a\", box(1, 2, 3))", "const x = 1;\n//"} {
		if parts, err := draft(t, code); err == nil {
			t.Errorf("%q shows %v", code, parts)
		}
	}
}

// TestDraftsGrow writes the example of the guide line by line.
func TestDraftsGrow(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	_, example, _ := strings.Cut(guide, "```js\n")
	example, _, _ = strings.Cut(example, "```")
	lines := strings.SplitAfter(example, "\n")
	shown, longest := 0, time.Duration(0)
	for i := range lines {
		started := time.Now()
		_, err := draft(t, strings.Join(lines[:i+1], ""))
		longest = max(longest, time.Since(started))
		if _, mistake := err.(*canvas.SourceError); err != nil && !mistake {
			t.Fatalf("after %d lines: %v", i+1, err)
		}
		if err == nil {
			shown++
		}
	}
	if shown < len(lines)/2 {
		t.Errorf("only %d of %d beginnings show something", shown, len(lines))
	}
	t.Logf("%d of %d beginnings, the slowest took %v", shown, len(lines), longest)
}
