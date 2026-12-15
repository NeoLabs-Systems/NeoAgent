package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrNoTTSProvider means no NeoRouter connection with the speech role is configured.
var ErrNoTTSProvider = errors.New("No text-to-speech provider is available. Connect NeoRouter with speech models enabled.")

// TTSModelEntry is one speech synthesis model offered dynamically by NeoRouter.
type TTSModelEntry struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// TTSCapabilities is what Settings → Voice offers for text-to-speech: whether a
// connected NeoRouter handles speech, and the live list of speech models it serves.
type TTSCapabilities struct {
	NeoRouter bool            `json:"neorouter"`
	Models    []TTSModelEntry `json:"models"`
}

// SpeakRequest configures one text-to-speech synthesis call.
type SpeakRequest struct {
	Text   string
	Model  string
	Voice  string
	Format string
	Speed  *float64
}

// SpeakResult holds synthesized audio bytes and content metadata.
type SpeakResult struct {
	Audio  []byte
	Mime   string
	Format string
}

// Extension is the file extension the audio is stored under, from the format
// NeoRouter reported, else its content type.
func (r *SpeakResult) Extension() string {
	format := strings.ToLower(strings.TrimSpace(r.Format))
	switch format {
	case "mp3", "wav", "ogg", "flac", "aac", "m4a":
		return format
	case "opus":
		return "ogg"
	case "pcm":
		return "wav"
	}
	mime, _, _ := strings.Cut(strings.ToLower(r.Mime), ";")
	switch strings.TrimSpace(mime) {
	case "audio/mpeg", "audio/mp3":
		return "mp3"
	case "audio/ogg", "audio/opus":
		return "ogg"
	case "audio/flac":
		return "flac"
	case "audio/aac":
		return "aac"
	case "audio/mp4", "audio/x-m4a":
		return "m4a"
	}
	return "wav"
}

// Synthesizer turns text into speech through the agent's connected NeoRouter.
type Synthesizer struct {
	AI       AIDirectory
	Settings SettingsReader
	client   *http.Client
}

// NewSynthesizer builds a text-to-speech synthesizer.
func NewSynthesizer(ai AIDirectory, settings SettingsReader, client *http.Client) *Synthesizer {
	return &Synthesizer{AI: ai, Settings: settings, client: client}
}

// Describe lists the text-to-speech models NeoRouter offers for this agent.
func (s *Synthesizer) Describe(ctx context.Context, userID int64, agentID string) TTSCapabilities {
	router, hasRouter := s.AI.NeoRouterFor(userID, agentID, "speech")
	models := []TTSModelEntry{}
	if hasRouter {
		listed, err := s.AI.NeoRouterModels(ctx, router, "speech")
		if err == nil {
			for _, m := range listed {
				if m.ID == "auto" || !strings.HasPrefix(m.ID, "auto") {
					label := strings.TrimSpace(m.Name)
					if label == "" {
						label = m.ID
					}
					models = append(models, TTSModelEntry{ID: m.ID, Label: label})
				}
			}
		}
	}
	return TTSCapabilities{
		NeoRouter: hasRouter,
		Models:    models,
	}
}

// Ready reports whether a NeoRouter speaks for the agent.
func (s *Synthesizer) Ready(userID int64, agentID string) bool {
	router, ok := s.AI.NeoRouterFor(userID, agentID, "speech")
	return ok && strings.TrimSpace(router.APIKey) != "" && strings.TrimSpace(router.APIBase) != ""
}

// Speak synthesizes text into audio using NeoRouter's POST /v1/audio/speech.
func (s *Synthesizer) Speak(ctx context.Context, userID int64, agentID string, req SpeakRequest) (*SpeakResult, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return nil, errors.New("text is required.")
	}
	router, ok := s.AI.NeoRouterFor(userID, agentID, "speech")
	if !ok || strings.TrimSpace(router.APIKey) == "" || strings.TrimSpace(router.APIBase) == "" {
		return nil, ErrNoTTSProvider
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		if s.Settings.DB != nil {
			if cfg, err := s.Settings.Read(ctx, userID, agentID); err == nil && cfg.SpeechModel != "" {
				model = cfg.SpeechModel
			}
		}
	}
	if model == "" {
		model = "auto"
	}

	payload := map[string]any{
		"model": model,
		"input": text,
	}
	if v := strings.TrimSpace(req.Voice); v != "" {
		payload["voice"] = v
	}
	if f := strings.TrimSpace(req.Format); f != "" {
		payload["response_format"] = f
	}
	if req.Speed != nil && *req.Speed > 0 {
		payload["speed"] = *req.Speed
	}
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	endpoint := strings.TrimRight(router.APIBase, "/") + "/audio/speech"
	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+router.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := s.client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	audio, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(audio))
		if msg == "" {
			msg = resp.Status
		}
		return nil, fmt.Errorf("NeoRouter speech failed (HTTP %d): %s", resp.StatusCode, msg)
	}
	mime := strings.TrimSpace(resp.Header.Get("Content-Type"))
	format := strings.TrimSpace(resp.Header.Get("X-NeoRouter-Audio-Format"))
	if sniffedFormat, sniffedMime := sniffAudioFormat(audio); sniffedFormat != "" {
		format = sniffedFormat
		mime = sniffedMime
	}
	if mime == "" {
		mime = "audio/wav"
	}
	if format == "" {
		format = strings.TrimSpace(req.Format)
		if format == "" {
			format = "wav"
		}
	}
	return &SpeakResult{Audio: audio, Mime: mime, Format: format}, nil
}

// sniffAudioFormat inspects container magic bytes so an upstream TTS provider
// that ignores response_format is still stored under its real extension and MIME.
func sniffAudioFormat(audio []byte) (format, mime string) {
	switch {
	case len(audio) >= 12 && string(audio[:4]) == "RIFF" && string(audio[8:12]) == "WAVE":
		return "wav", "audio/wav"
	case len(audio) >= 4 && string(audio[:4]) == "OggS":
		return "ogg", "audio/ogg"
	case len(audio) >= 4 && string(audio[:4]) == "fLaC":
		return "flac", "audio/flac"
	case len(audio) >= 8 && string(audio[4:8]) == "ftyp":
		return "m4a", "audio/mp4"
	case (len(audio) >= 3 && string(audio[:3]) == "ID3") || (len(audio) >= 2 && audio[0] == 0xff && audio[1]&0xe0 == 0xe0):
		return "mp3", "audio/mpeg"
	}
	return "", ""
}
