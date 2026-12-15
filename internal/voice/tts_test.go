package voice

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeTTSAI struct {
	router Router
	has    bool
	models []RouterModel
}

func (f fakeTTSAI) ResolveAPIKey([]string) string { return "" }
func (f fakeTTSAI) ProviderCredentials(int64, string, string) Credentials {
	return Credentials{}
}
func (f fakeTTSAI) ProviderServesRole(string, int64, string, string) bool { return true }
func (f fakeTTSAI) ListVoiceModels(context.Context, int64, string, Credentials) ([]LiveModel, error) {
	return nil, nil
}
func (f fakeTTSAI) NeoRouterFor(_ int64, _ string, role string) (Router, bool) {
	if role == "speech" && f.has {
		return f.router, true
	}
	return Router{}, false
}
func (f fakeTTSAI) NeoRouterModels(_ context.Context, _ Router, kind string) ([]RouterModel, error) {
	if kind == "speech" {
		return f.models, nil
	}
	return nil, nil
}

func TestSynthesizerDescribeAndSpeak(t *testing.T) {
	var gotModel, gotInput string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/speech" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer nr-key" {
			t.Fatalf("unexpected auth %q", r.Header.Get("Authorization"))
		}
		var body struct {
			Model string `json:"model"`
			Input string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		gotModel, gotInput = body.Model, body.Input
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("X-NeoRouter-Audio-Format", "wav")
		_, _ = w.Write([]byte("RIFFfakewav"))
	}))
	defer srv.Close()

	ai := fakeTTSAI{
		has:    true,
		router: Router{APIBase: srv.URL + "/v1", APIKey: "nr-key"},
		models: []RouterModel{
			{ID: "auto", Name: "Auto"},
			{ID: "auto:fast", Name: "Auto Fast"},
			{ID: "subnautica-voice/pda-en", Name: "Subnautica PDA (English)"},
			{ID: "subnautica-voice/pda-de", Name: "Subnautica PDA (German)"},
		},
	}
	synth := NewSynthesizer(ai, SettingsReader{}, srv.Client())

	caps := synth.Describe(context.Background(), 1, "main")
	if !caps.NeoRouter || len(caps.Models) != 3 {
		t.Fatalf("Describe = %+v, want NeoRouter=true and 3 models (auto, pda-en, pda-de)", caps)
	}
	if caps.Models[1].ID != "subnautica-voice/pda-en" || caps.Models[2].ID != "subnautica-voice/pda-de" {
		t.Fatalf("unexpected models: %+v", caps.Models)
	}

	res, err := synth.Speak(context.Background(), 1, "main", SpeakRequest{
		Text:  "Welcome aboard, captain.",
		Model: "subnautica-voice/pda-en",
	})
	if err != nil {
		t.Fatalf("Speak: %v", err)
	}
	if gotModel != "subnautica-voice/pda-en" || gotInput != "Welcome aboard, captain." {
		t.Fatalf("sent model=%q input=%q", gotModel, gotInput)
	}
	if string(res.Audio) != "RIFFfakewav" || res.Mime != "audio/wav" || res.Format != "wav" {
		t.Fatalf("result = %+v", res)
	}
}

func TestSpeakResultExtension(t *testing.T) {
	for _, c := range []struct{ format, mime, want string }{
		{"mp3", "", "mp3"},
		{"opus", "", "ogg"},
		{"pcm", "", "wav"},
		{"", "audio/mpeg", "mp3"},
		{"", "audio/ogg; codecs=opus", "ogg"},
		{"", "application/octet-stream", "wav"},
	} {
		if got := (&SpeakResult{Format: c.format, Mime: c.mime}).Extension(); got != c.want {
			t.Errorf("%q %q: %s, want %s", c.format, c.mime, got, c.want)
		}
	}
}

func TestSniffAudioFormat(t *testing.T) {
	for _, c := range []struct {
		name           string
		data           []byte
		wantFmt, wantM string
	}{
		{"wav", []byte("RIFF\x24\x00\x00\x00WAVEfmt "), "wav", "audio/wav"},
		{"ogg", []byte("OggS\x00\x02"), "ogg", "audio/ogg"},
		{"mp3-id3", []byte("ID3\x04\x00"), "mp3", "audio/mpeg"},
		{"mp3-sync", []byte{0xff, 0xfb, 0x90, 0x00}, "mp3", "audio/mpeg"},
		{"m4a", []byte("\x00\x00\x00\x20ftypM4A "), "m4a", "audio/mp4"},
		{"unknown", []byte("plain"), "", ""},
	} {
		gotFmt, gotMime := sniffAudioFormat(c.data)
		if gotFmt != c.wantFmt || gotMime != c.wantM {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", c.name, gotFmt, gotMime, c.wantFmt, c.wantM)
		}
	}
}
