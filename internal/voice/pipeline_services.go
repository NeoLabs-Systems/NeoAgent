package voice

import (
	"context"
	"errors"
	"iter"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/audiox"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// pipelineSTTTimeout bounds the transcription of one spoken sentence.
const pipelineSTTTimeout = 30 * time.Second

// ErrPipelineUnavailable: a call without a live voice model needs speech-to-text,
// text-to-speech and a reply model, and one of them is missing.
var ErrPipelineUnavailable = errors.New("Calls without a live voice model need speech-to-text and text-to-speech. Set both up under Settings → Voice.")

var errUnplayableSpeech = errors.New("Text-to-speech returned audio a call cannot play.")

// pipelineReady reports whether an agent can call through the speech pipeline.
func (m *Manager) pipelineReady(ctx context.Context, userID int64, agentID string) bool {
	return m.cfg.Reply != nil && m.synthesizer.Ready(userID, agentID) && m.transcriber.Ready(ctx, userID, agentID)
}

// pipelineServices are the agent's own speech-to-text, reply model and
// text-to-speech, as one call uses them.
func (m *Manager) pipelineServices(userID int64, agentID string) PipelineServices {
	return PipelineServices{
		Transcribe: func(ctx context.Context, clip Clip) (string, error) {
			return m.transcriber.TranscribeClip(ctx, userID, agentID, clip, pipelineSTTTimeout)
		},
		Reply: func(ctx context.Context, msgs []llm.Message, tools []llm.Tool) iter.Seq2[llm.Event, error] {
			return m.cfg.Reply.StreamReply(ctx, userID, agentID, msgs, tools)
		},
		Speak: func(ctx context.Context, text string) ([]byte, error) {
			res, err := m.synthesizer.Speak(ctx, userID, agentID, SpeakRequest{Text: text, Format: "wav"})
			if err != nil {
				return nil, err
			}
			return callPCM(res.Audio, res.Mime, pipelineOutputRate)
		},
	}
}

// callPCM turns synthesized speech (a WAV file, or raw PCM its content type
// describes) into 16-bit mono PCM at the call's output rate.
func callPCM(audio []byte, mime string, rate int) ([]byte, error) {
	pcm, format, err := audiox.ParseWAV(audio)
	if err != nil {
		raw, isPCM := audiox.ParsePCMMime(mime)
		if !isPCM {
			return nil, errUnplayableSpeech
		}
		pcm, format = audio, raw
	}
	if format.BitsPerSample != 16 || format.SampleRate <= 0 {
		return nil, errUnplayableSpeech
	}
	samples := audiox.Samples(pcm)
	if channels := format.Channels; channels > 1 {
		mono := make([]int16, len(samples)/channels)
		for i := range mono {
			var sum int
			for c := 0; c < channels; c++ {
				sum += int(samples[i*channels+c])
			}
			mono[i] = int16(sum / channels)
		}
		samples = mono
	}
	if format.SampleRate != rate {
		samples = audiox.Resample(samples, format.SampleRate, rate)
	}
	return audiox.Bytes(samples), nil
}

// pipelineTools are the live model's tool declarations (Gemini's schema, with
// upper-case types) as chat tools (JSON Schema).
func pipelineTools(declarations []any) []llm.Tool {
	tools := make([]llm.Tool, 0, len(declarations))
	for _, raw := range declarations {
		d, _ := raw.(map[string]any)
		name, _ := d["name"].(string)
		if name == "" {
			continue
		}
		description, _ := d["description"].(string)
		params, _ := jsonSchema(d["parameters"]).(map[string]any)
		if params == nil {
			params = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		tools = append(tools, llm.Tool{Name: name, Description: description, Parameters: params})
	}
	return tools
}

func jsonSchema(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if s, ok := val.(string); ok && k == "type" {
				out[k] = strings.ToLower(s)
				continue
			}
			out[k] = jsonSchema(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = jsonSchema(val)
		}
		return out
	}
	return v
}
