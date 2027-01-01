package cad

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

const door = `part("frame", box(4, 40, 40)); part("door", box(30, 2, 40).move(17, 0, 0), { material: "wood", group: "moving", motion: (p, t) => p.turn("z", 90 * t) });`

// size is how large a picture is.
func size(t *testing.T, raw []byte) image.Point {
	t.Helper()
	about, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return image.Pt(about.Width, about.Height)
}

func TestRenders(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	r := build(t, door)
	export := func(format, words, part string) *canvas.Output {
		t.Helper()
		out, err := module.Export(t.Context(), canvas.Source{}, r, canvas.ExportRequest{Format: format, Part: part, Render: json.RawMessage(words)})
		if err != nil {
			t.Fatalf("%s %s: %v", format, words, err)
		}
		return out
	}
	shut, open := export("png", `{"size": [96, 72]}`, ""), export("png", `{"size": [96, 72], "at": 1}`, "")
	if size(t, shut.Content) != image.Pt(96, 72) || bytes.Equal(shut.Content, open.Content) {
		t.Error("the open door looks like the shut one")
	}
	if one := export("png", `{"size": [96, 72]}`, "moving"); bytes.Equal(one.Content, shut.Content) {
		t.Error("a group alone looks like everything")
	}
	if film := export("mp4", `{"size": [96, 72], "seconds": 0.5}`, ""); len(film.Content) < 1000 || size(t, film.Picture) != image.Pt(3*96, 2*72) {
		t.Errorf("the film has %d bytes", len(film.Content))
	}

	draft, err := module.Picture(t.Context(), canvas.Source{}, r, json.RawMessage(`{"render": {"size": [96, 72]}}`))
	if err != nil || size(t, draft.PNG) != image.Pt(96, 72) {
		t.Errorf("the draft: %v", err)
	}
	var mistake *canvas.SourceError
	if _, err := module.Picture(t.Context(), canvas.Source{}, r, json.RawMessage(`{"render": {"only": "roof"}}`)); !errors.As(err, &mistake) || !strings.Contains(err.Error(), "frame, door") {
		t.Errorf("a part that is not there gave %v", err)
	}
}

// TestMaterials checks that models can name what the renderer knows, and nothing else.
func TestMaterials(t *testing.T) {
	t.Parallel()
	var code strings.Builder
	names := slices.Sorted(maps.Keys(render.Materials))
	for _, name := range names {
		code.WriteString(`part("` + name + `", box(1, 1, 1), { material: "` + name + `" });`)
		if !strings.Contains(guide, name) {
			t.Errorf("the guide does not mention %s", name)
		}
	}
	for i, p := range build(t, code.String()).Kept.(model).parts {
		if p.Material != names[i] {
			t.Errorf("%s is made of %q", names[i], p.Material)
		}
	}
	_, err := module.Build(t.Context(), source(`part("a", box(1, 1, 1), { material: "cheese" })`))
	if err == nil {
		t.Fatal("there is a material cheese")
	}
	_, offered, _ := strings.Cut(strings.SplitN(err.Error(), "\n", 2)[0], ": use ")
	got := strings.Split(offered, ", ")
	slices.Sort(got)
	if !slices.Equal(got, names) {
		t.Errorf("models can name %v, the renderer knows %v", got, names)
	}
	usual := build(t, `part("a", box(1, 1, 1)); part("b", box(1, 1, 1).move(3), { print: false }); part("c", box(1, 1, 1).move(6), { prop: true });`).Kept.(model).parts
	if usual[0].Material != "plastic" || usual[1].Material != "metal" || usual[2].Material != "paper" {
		t.Errorf("without a word they are %s, %s and %s", usual[0].Material, usual[1].Material, usual[2].Material)
	}
}
