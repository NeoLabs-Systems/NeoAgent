package handlers

import (
	"context"
	"errors"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
)

type speechMedia struct {
	Media
	text, voice string
	err         error
}

func (m *speechMedia) Speak(_ context.Context, _ int64, _, text, voice string) (SpeechClip, error) {
	m.text, m.voice = text, voice
	if m.err != nil {
		return SpeechClip{}, m.err
	}
	return SpeechClip{Audio: []byte("ID3audio"), ContentType: "audio/mpeg", Extension: "mp3"}, nil
}

type speechArtifacts struct {
	Artifacts
	stored []NewArtifact
}

func (a *speechArtifacts) CreateBuffer(_ context.Context, _ int64, n NewArtifact) (StoredArtifact, error) {
	a.stored = append(a.stored, n)
	return StoredArtifact{ArtifactID: "a1", URL: "/artifacts/1/voice-message.mp3"}, nil
}

func speechBackend(t *testing.T, media Media, store Artifacts) (*Backend, *ai.Session) {
	t.Helper()
	reg, err := tools.NewRegistry(noEnv{})
	if err != nil {
		t.Fatal(err)
	}
	for _, def := range reg.Definitions() {
		if def.Name == "generate_speech" {
			return New(Deps{Tools: reg, Media: media, Artifacts: store}), &ai.Session{UserID: 1, Catalog: []tools.Definition{def}}
		}
	}
	t.Fatal("generate_speech is not defined")
	return nil, nil
}

// generate_speech stores the audio as a file; send_message shares it.
func TestGenerateSpeechStoresAudio(t *testing.T) {
	media, store := &speechMedia{}, &speechArtifacts{}
	b, s := speechBackend(t, media, store)
	got, err := b.Execute(context.Background(), s, ai.Call{Name: "generate_speech", Arguments: dyn.Map{"text": " Hallo Frank ", "voice": "rachel"}}, "")
	if err != nil || dyn.Get(got, "success") != true || dyn.Str(dyn.Get(got, "path")) != "/artifacts/1/voice-message.mp3" {
		t.Fatalf("%v %v", got, err)
	}
	if media.text != "Hallo Frank" || media.voice != "rachel" {
		t.Fatalf("spoke %q with %q", media.text, media.voice)
	}
	if len(store.stored) != 1 || store.stored[0].Extension != "mp3" || store.stored[0].ContentType != "audio/mpeg" || string(store.stored[0].Content) != "ID3audio" {
		t.Fatalf("stored %+v", store.stored)
	}
}

func TestGenerateSpeechReportsFailures(t *testing.T) {
	media, store := &speechMedia{err: errors.New("No text-to-speech provider is available.")}, &speechArtifacts{}
	b, s := speechBackend(t, media, store)
	got, _ := b.Execute(context.Background(), s, ai.Call{Name: "generate_speech", Arguments: dyn.Map{"text": "Hallo"}}, "")
	if dyn.Str(dyn.Get(got, "error")) == "" || len(store.stored) != 0 {
		t.Fatalf("%v %v", got, store.stored)
	}
	media.err, media.text = nil, ""
	got, _ = b.Execute(context.Background(), s, ai.Call{Name: "generate_speech", Arguments: dyn.Map{"text": "  "}}, "")
	if dyn.Str(dyn.Get(got, "error")) != "text is required." || media.text != "" {
		t.Fatalf("%v", got)
	}
}
