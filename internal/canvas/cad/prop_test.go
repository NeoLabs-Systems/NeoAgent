package cad

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
)

const stand = `part("stand", box(80, 60, 10).cut(box(70, 12, 20).move(0, 0, 4)));`

// TestPropsShowTheUse: a prop is looked at and checked, and gets into no file.
func TestPropsShowTheUse(t *testing.T) {
	t.Parallel()
	alone := build(t, stand)
	used := build(t, stand+`
part("phone", box(68, 14, 140).move(0, 0, 4), { prop: true, motion: (p, t) => p.move(0, 0, 200 * t) });`)

	known := used.Facts.(facts)
	if phone := known.Parts[1]; !phone.Prop || phone.Bought || phone.Contact != nil {
		t.Errorf("the phone is %+v", phone)
	}
	var told []string
	for _, f := range used.Findings {
		told = append(told, f.Kind+": "+f.Text)
	}
	if len(told) != 1 || !strings.HasPrefix(told[0], `overlap: "stand" and "phone"`) {
		t.Errorf("a phone too thick for its stand is all there is to say, got %q", told)
	}

	files := func(r *canvas.Result, format, words string) []byte {
		t.Helper()
		out, err := module.Export(t.Context(), canvas.Source{}, r, canvas.ExportRequest{Format: format, Render: json.RawMessage(words)})
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		return out.Content
	}
	for _, format := range []string{"stl", "3mf", "glb", "csv"} {
		if !bytes.Equal(files(used, format, ""), files(alone, format, "")) {
			t.Errorf("the %s has the phone in it", format)
		}
	}
	if bytes.Equal(files(used, "png", `{"size":[96,72]}`), files(alone, "png", `{"size":[96,72]}`)) {
		t.Error("the picture does not show the phone")
	}
	if _, err := module.Export(t.Context(), canvas.Source{}, used, canvas.ExportRequest{Format: "stl", Part: "phone"}); err == nil {
		t.Error("the phone can be saved")
	}
}

func TestPropsAreNotPrinted(t *testing.T) {
	t.Parallel()
	r := build(t, stand+`part("phone", box(68, 10, 140).move(0, 0, 4), { prop: true });`)
	look := func(view string) error {
		_, err := module.Picture(t.Context(), canvas.Source{}, r, json.RawMessage(view))
		return err
	}
	if err := look(`{"only":["phone"]}`); err != nil {
		t.Error(err)
	}
	if err := look(`{"only":["phone"],"printed":true}`); err == nil {
		t.Error("the phone lies on the print bed")
	}
}
