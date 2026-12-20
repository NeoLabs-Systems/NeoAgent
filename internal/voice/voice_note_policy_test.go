package voice

import (
	"context"
	"path/filepath"
	"testing"
)

func TestLongVoiceNoteRemainsContextWithoutVAD(t *testing.T) {
	processor := NoteProcessor{FFmpeg: filepath.Join(t.TempDir(), "missing-ffmpeg")}
	// Deliberately leave Transcriber unset: this long note is context and
	// must not attempt to upload audio to a transcription provider.
	msg := Message{
		LocalMediaPath: "fixture.ogg",
		VoiceNote:      &VoiceNote{Source: "whatsapp_ptt", DurationSec: dictationMaxSeconds + 1},
	}
	got, err := processor.PrepareVoiceNote(context.Background(), 1, "main", msg)
	if err != nil {
		t.Fatal(err)
	}
	if got.VoiceNote == msg.VoiceNote || got.VoiceNote.Intent != IntentAudioContext ||
		got.VoiceNote.Speech != "unavailable" || got.Content != "" || got.LocalMediaPath != msg.LocalMediaPath {
		t.Fatalf("long note should remain context and retain its audio: %#v", got)
	}
}

func TestVoiceNoteDurationPolicy(t *testing.T) {
	yes := true
	for _, vad := range []*SpeechActivity{nil, {Speech: &yes}} {
		for _, seconds := range []float64{0, dictationMaxSeconds} {
			if got := ClassifyVoiceNote(vad, "discord_voice_message", seconds, "", false); got != IntentDictation {
				t.Errorf("duration %v with VAD %v: got %q, want dictation", seconds, vad != nil, got)
			}
		}
		if got := ClassifyVoiceNote(vad, "discord_voice_message", dictationMaxSeconds+1, "", false); got != IntentAudioContext {
			t.Errorf("long note with VAD %v: got %q, want audio context", vad != nil, got)
		}
	}
}
