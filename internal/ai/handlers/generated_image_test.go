package handlers

import (
	"bytes"
	"context"
	"encoding/base64"
	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

type imageMedia struct {
	Media
	outputs []string
}

func (p imageMedia) GenerateImagesXAI(context.Context, string, int) ([]string, error) {
	return p.outputs, nil
}
func TestImageArtifactsMatchTheReturnedBytes(t *testing.T) {
	var jpg bytes.Buffer
	picture := image.NewRGBA(image.Rect(0, 0, 1, 1))
	picture.Set(0, 0, color.White)
	if err := jpeg.Encode(&jpg, picture, nil); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(jpg.Bytes())
	reg, err := tools.NewRegistry(noEnv{})
	if err != nil {
		t.Fatal(err)
	}
	var def tools.Definition
	for _, candidate := range reg.Definitions() {
		if candidate.Name == "generate_image" {
			def = candidate
			break
		}
	}
	for _, tc := range []struct {
		name   string
		images []string
		ok     bool
	}{{"JPEG", []string{encoded}, true}, {"empty result", nil, false}, {"bad bytes after genuine image", []string{encoded, "bm90IGFuIGltYWdl"}, false}, {"empty image", []string{""}, false}} {
		t.Run(tc.name, func(t *testing.T) {
			store := &speechArtifacts{}
			backend := New(Deps{Tools: reg, Media: imageMedia{outputs: tc.images}, Artifacts: store})
			session := &ai.Session{UserID: 1, Catalog: []tools.Definition{def}}
			got, err := backend.Execute(context.Background(), session, ai.Call{Name: "generate_image", Arguments: dyn.Map{"prompt": "a white pixel"}}, "")
			if err != nil {
				t.Fatal(err)
			}
			if !tc.ok {
				if dyn.Get(got, "error") == nil || len(store.stored) != 0 {
					t.Fatalf("unexpected artifacts/result: %d %v", len(store.stored), got)
				}
				return
			}
			if len(store.stored) != 1 || store.stored[0].ContentType != "image/jpeg" || store.stored[0].Extension != "jpg" || !bytes.Equal(store.stored[0].Content, jpg.Bytes()) {
				t.Fatalf("incorrect artifact: %+v", store.stored)
			}
		})
	}
}
