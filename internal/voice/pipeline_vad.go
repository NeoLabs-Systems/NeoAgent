package voice

import (
	"math"

	"github.com/NeoLabs-Systems/neolabs-go/audiox"
)

// Timings of hands-free speech detection, in milliseconds.
const (
	vadFrameMs = 20
	// Speech must last this long before it counts as the owner talking; while
	// the assistant speaks it must last longer, so its own voice coming back
	// through the microphone does not cut it off.
	vadStartMs         = 100
	vadStartWhileTalk  = 300
	vadEndSilenceMs    = 700
	vadPrerollMs       = 300
	vadMinUtteranceMs  = 250
	vadMaxUtteranceMs  = 30_000
	vadMinLevel        = 450.0
	vadLevelOverNoise  = 3.0
	vadTalkLevelFactor = 2.0
	// vadNoiseAdapt is how fast the noise floor follows quiet frames.
	vadNoiseAdapt = 0.05
)

// speechEvent is what one chunk of microphone audio changed.
type speechEvent struct {
	// Started: the owner began to talk.
	Started bool
	// Utterance is a finished sentence, as 16-bit mono PCM; nil for none.
	Utterance []byte
}

// speechDetector finds the owner's sentences in a stream of microphone audio
// by its loudness against the room's noise floor. It is deliberately simple:
// no model, no extra service.
type speechDetector struct {
	rate       int
	frameBytes int
	carry      []byte
	noise      float64

	talking   bool
	voicedMs  int
	silentMs  int
	spokenMs  int
	preroll   [][]byte
	utterance []byte
}

func newSpeechDetector(rate int) *speechDetector {
	return &speechDetector{rate: rate, frameBytes: rate * 2 * vadFrameMs / 1000, noise: vadMinLevel / vadLevelOverNoise}
}

// Push feeds microphone audio. assistantTalking makes the start of speech
// harder to trigger.
func (d *speechDetector) Push(pcm []byte, assistantTalking bool) []speechEvent {
	var events []speechEvent
	data := append(d.carry, pcm...)
	for len(data) >= d.frameBytes {
		// A copy: the pre-roll outlives the caller's buffer.
		frame := append([]byte(nil), data[:d.frameBytes]...)
		data = data[d.frameBytes:]
		if ev, ok := d.frame(frame, assistantTalking); ok {
			events = append(events, ev)
		}
	}
	d.carry = append([]byte(nil), data...)
	return events
}

// Flush ends a sentence in progress (the microphone was switched off).
func (d *speechDetector) Flush() []byte {
	if !d.talking {
		return nil
	}
	return d.finish()
}

func (d *speechDetector) frame(frame []byte, assistantTalking bool) (speechEvent, bool) {
	level := rms(frame)
	threshold := math.Max(vadMinLevel, d.noise*vadLevelOverNoise)
	startMs := vadStartMs
	if assistantTalking {
		threshold *= vadTalkLevelFactor
		startMs = vadStartWhileTalk
	}
	loud := level >= threshold

	if !d.talking {
		if !loud {
			d.noise += (level - d.noise) * vadNoiseAdapt
			d.voicedMs = 0
		} else {
			d.voicedMs += vadFrameMs
		}
		d.preroll = append(d.preroll, frame)
		if len(d.preroll) > vadPrerollMs/vadFrameMs {
			d.preroll = d.preroll[1:]
		}
		if d.voicedMs < startMs {
			return speechEvent{}, false
		}
		d.talking, d.silentMs, d.spokenMs = true, 0, d.voicedMs
		for _, f := range d.preroll {
			d.utterance = append(d.utterance, f...)
		}
		d.preroll = nil
		return speechEvent{Started: true}, true
	}

	d.utterance = append(d.utterance, frame...)
	if loud {
		d.silentMs = 0
		d.spokenMs += vadFrameMs
	} else {
		d.silentMs += vadFrameMs
	}
	length := int(audiox.DurationMs(len(d.utterance), d.rate))
	if d.silentMs < vadEndSilenceMs && length < vadMaxUtteranceMs {
		return speechEvent{}, false
	}
	if utterance := d.finish(); utterance != nil {
		return speechEvent{Utterance: utterance}, true
	}
	return speechEvent{}, false
}

// finish closes the sentence; a mere click or cough is no sentence.
func (d *speechDetector) finish() []byte {
	utterance, spoken := d.utterance, d.spokenMs
	d.talking, d.voicedMs, d.silentMs, d.spokenMs, d.utterance = false, 0, 0, 0, nil
	if spoken < vadMinUtteranceMs {
		return nil
	}
	return utterance
}

func rms(frame []byte) float64 {
	samples := audiox.Samples(frame)
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, s := range samples {
		sum += float64(s) * float64(s)
	}
	return math.Sqrt(sum / float64(len(samples)))
}
