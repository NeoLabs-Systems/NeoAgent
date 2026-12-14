package voice

import (
	"context"
	"encoding/binary"
	"iter"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/audiox"
	"github.com/NeoLabs-Systems/neolabs-go/livevoice"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func TestSentenceSplitterSpeaksEarlyAndWhole(t *testing.T) {
	var s sentenceSplitter
	var got []string
	for _, delta := range []string{"Klar, ich schaue mir das ", "gleich an, einen Moment. Das ", "Wetter in Berlin ist 3.5 Grad", " kalt. Sonst noch was?"} {
		got = append(got, s.Push(delta)...)
	}
	if rest := s.Flush(); rest != "" {
		got = append(got, rest)
	}
	want := []string{"Klar, ich schaue mir das gleich an,", "einen Moment.", "Das Wetter in Berlin ist 3.5 Grad kalt.", "Sonst noch was?"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pieces = %q, want %q", got, want)
	}
}

func TestSpokenTextDropsMarkup(t *testing.T) {
	got := spokenText("**Fertig!** Siehe [den Bericht](https://x.example/r) unter https://x.example/r\n- erster Punkt")
	if want := "Fertig! Siehe den Bericht unter erster Punkt"; got != want {
		t.Fatalf("spokenText = %q, want %q", got, want)
	}
}

func tone(rate, ms int, amplitude float64) []byte {
	samples := make([]int16, rate*ms/1000)
	for i := range samples {
		samples[i] = int16(amplitude * math.Sin(2*math.Pi*220*float64(i)/float64(rate)))
	}
	return audiox.Bytes(samples)
}

func TestSpeechDetectorFindsASentence(t *testing.T) {
	d := newSpeechDetector(16000)
	var started, utterances int
	var length int
	feed := func(pcm []byte) {
		// The microphone sends small chunks.
		for len(pcm) > 0 {
			n := min(len(pcm), 1280)
			for _, ev := range d.Push(pcm[:n], false) {
				if ev.Started {
					started++
				}
				if ev.Utterance != nil {
					utterances++
					length = len(ev.Utterance)
				}
			}
			pcm = pcm[n:]
		}
	}
	feed(tone(16000, 500, 60))    // room noise
	feed(tone(16000, 1000, 8000)) // the owner speaks
	feed(tone(16000, 900, 60))    // and stops
	if started != 1 || utterances != 1 {
		t.Fatalf("started %d, utterances %d; want 1 and 1", started, utterances)
	}
	if ms := audiox.DurationMs(length, 16000); ms < 1000 || ms > 2100 {
		t.Fatalf("utterance is %.0f ms long", ms)
	}

	// A click is no sentence.
	feed(tone(16000, 120, 8000))
	feed(tone(16000, 900, 60))
	if utterances != 1 {
		t.Fatalf("a click became an utterance")
	}
}

func TestSpeechDetectorIsHarderToTriggerWhileTalking(t *testing.T) {
	d := newSpeechDetector(16000)
	d.Push(tone(16000, 500, 60), false)
	for _, ev := range d.Push(tone(16000, 200, 8000), true) {
		if ev.Started {
			t.Fatal("200 ms of sound cut the assistant off")
		}
	}
}

func wav(samples []int16, rate, channels int) []byte {
	pcm := audiox.Bytes(samples)
	return audiox.WrapWAV(pcm, audiox.PCMFormat{SampleRate: rate, Channels: channels, BitsPerSample: 16})
}

func TestCallPCMConvertsToMono24k(t *testing.T) {
	stereo := make([]int16, 48000*2) // one second at 48 kHz, two channels
	for i := 0; i < len(stereo); i += 2 {
		stereo[i], stereo[i+1] = 1000, 3000
	}
	pcm, err := callPCM(wav(stereo, 48000, 2), "audio/wav", 24000)
	if err != nil {
		t.Fatal(err)
	}
	if ms := audiox.DurationMs(len(pcm), 24000); math.Abs(ms-1000) > 5 {
		t.Fatalf("%.1f ms of audio, want 1000", ms)
	}
	if v := int16(binary.LittleEndian.Uint16(pcm[200:])); v != 2000 {
		t.Fatalf("sample %d, want the channels' mean 2000", v)
	}
	if _, err := callPCM([]byte("ID3 mp3 data"), "audio/mpeg", 24000); err == nil {
		t.Fatal("mp3 was accepted as call audio")
	}
}

func TestPipelineToolsUseJSONSchema(t *testing.T) {
	tools := pipelineTools([]any{
		map[string]any{"name": "run_task", "description": "d", "parameters": map[string]any{
			"type": "OBJECT", "properties": map[string]any{"request": map[string]any{"type": "STRING"}}, "required": []any{"request"},
		}},
		map[string]any{"name": "check_tasks"},
	})
	if len(tools) != 2 || tools[0].Parameters["type"] != "object" {
		t.Fatalf("tools = %+v", tools)
	}
	request := tools[0].Parameters["properties"].(map[string]any)["request"].(map[string]any)
	if request["type"] != "string" || tools[1].Parameters["type"] != "object" {
		t.Fatalf("types were not converted: %+v", tools)
	}
}

// pipelineRecorder collects what a pipeline reports to the session.
type pipelineRecorder struct {
	mu       sync.Mutex
	input    []string
	output   []string
	audio    int
	tools    []string
	thinking []bool
	errs     []error
	complete chan struct{}
}

func (r *pipelineRecorder) handlers() livevoice.Handlers {
	return livevoice.Handlers{
		OnAudio:            func(pcm []byte) { r.mu.Lock(); r.audio += len(pcm); r.mu.Unlock() },
		OnInputTranscript:  func(text string) { r.mu.Lock(); r.input = append(r.input, text); r.mu.Unlock() },
		OnOutputTranscript: func(text string) { r.mu.Lock(); r.output = append(r.output, text); r.mu.Unlock() },
		OnInterrupted:      func() {},
		OnThinking:         func(thinking bool) { r.mu.Lock(); r.thinking = append(r.thinking, thinking); r.mu.Unlock() },
		OnTurnComplete:     func(bool) { r.complete <- struct{}{} },
		OnToolCall: func(call livevoice.ToolCall) (any, bool) {
			r.mu.Lock()
			r.tools = append(r.tools, call.Name+":"+call.Args["request"].(string))
			r.mu.Unlock()
			return map[string]any{"result": "started", "task_id": "t1"}, true
		},
		OnHangUp:     func() {},
		OnDelegation: func(string) string { return "" },
		OnError:      func(err error) { r.mu.Lock(); r.errs = append(r.errs, err); r.mu.Unlock() },
		OnClosed:     func(string, string) {},
	}
}

func events(evs ...llm.Event) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		for _, ev := range evs {
			if !yield(ev, nil) {
				return
			}
		}
	}
}

func TestPipelineAnswersASpokenTurnWithTools(t *testing.T) {
	rec := &pipelineRecorder{complete: make(chan struct{}, 1)}
	var mu sync.Mutex
	var rounds [][]llm.Message
	p := NewPipeline(PipelineConfig{
		Services: PipelineServices{
			Transcribe: func(_ context.Context, clip Clip) (string, error) {
				if clip.MimeType != "audio/wav" || len(clip.Audio) < 44 {
					t.Errorf("clip %s of %d bytes", clip.MimeType, len(clip.Audio))
				}
				return "Buch mir einen Tisch", nil
			},
			Reply: func(_ context.Context, msgs []llm.Message, _ []llm.Tool) iter.Seq2[llm.Event, error] {
				mu.Lock()
				rounds = append(rounds, msgs)
				round := len(rounds)
				mu.Unlock()
				if round == 1 {
					return events(llm.Event{Type: llm.EventToolCalls, ToolCalls: []llm.ToolCall{{ID: "c1", Type: "function",
						Function: llm.FunctionCall{Name: "run_task", Arguments: `{"request":"Tisch buchen"}`}}}})
				}
				return events(
					llm.Event{Type: llm.EventContent, Content: "Mach ich, ich buche gerade den Tisch. "},
					llm.Event{Type: llm.EventContent, Content: "Ich sag dir Bescheid."},
					llm.Event{Type: llm.EventDone},
				)
			},
			Speak: func(_ context.Context, text string) ([]byte, error) { return audiox.Silence(24000, 100), nil },
		},
		Tools:    []llm.Tool{{Name: "run_task"}},
		Handlers: rec.handlers(),
	})
	if err := p.Connect(context.Background(), livevoice.ConnectParams{Instructions: "Du bist Neo.", History: []livevoice.Message{{Role: "assistant", Text: "Hi"}}}); err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	p.StartInput()
	p.AppendAudio(tone(16000, 600, 8000))
	p.EndInput()
	select {
	case <-rec.complete:
	case <-time.After(5 * time.Second):
		t.Fatal("the turn never completed")
	}

	rec.mu.Lock()
	defer rec.mu.Unlock()
	if !reflect.DeepEqual(rec.input, []string{"Buch mir einen Tisch"}) {
		t.Errorf("input transcript %q", rec.input)
	}
	if len(rec.thinking) == 0 || !rec.thinking[0] {
		t.Errorf("the turn never showed thinking: %v", rec.thinking)
	}
	if !reflect.DeepEqual(rec.tools, []string{"run_task:Tisch buchen"}) {
		t.Errorf("tool calls %q", rec.tools)
	}
	if len(rec.output) != 2 || !strings.HasPrefix(rec.output[0], "Mach ich") {
		t.Errorf("spoken pieces %q", rec.output)
	}
	if rec.audio != 2*len(audiox.Silence(24000, 100)) || len(rec.errs) > 0 {
		t.Errorf("audio %d bytes, errors %v", rec.audio, rec.errs)
	}
	mu.Lock()
	defer mu.Unlock()
	second := rounds[1]
	if second[0].Role != "system" || second[1].Content != "Hi" || second[len(second)-1].Role != "tool" || second[len(second)-1].ToolCallID != "c1" {
		t.Errorf("second round saw %+v", second)
	}
}

func TestPipelineDropsAnAnswerTheOwnerCutOff(t *testing.T) {
	rec := &pipelineRecorder{complete: make(chan struct{}, 4)}
	release := make(chan struct{})
	p := NewPipeline(PipelineConfig{
		Services: PipelineServices{
			Transcribe: func(context.Context, Clip) (string, error) { return "Erzähl was", nil },
			Reply: func(ctx context.Context, _ []llm.Message, _ []llm.Tool) iter.Seq2[llm.Event, error] {
				return func(yield func(llm.Event, error) bool) {
					yield(llm.Event{Type: llm.EventContent, Content: "Es war einmal ein langer Satz. "}, nil)
					select {
					case <-release:
					case <-ctx.Done():
						yield(llm.Event{}, ctx.Err())
						return
					}
					yield(llm.Event{Type: llm.EventDone}, nil)
				}
			},
			Speak: func(context.Context, string) ([]byte, error) { return audiox.Silence(24000, 50), nil },
		},
		Handlers: rec.handlers(),
	})
	if err := p.Connect(context.Background(), livevoice.ConnectParams{Instructions: "x"}); err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	p.StartInput()
	p.AppendAudio(tone(16000, 300, 8000))
	p.EndInput()

	deadline := time.Now().Add(5 * time.Second)
	for {
		rec.mu.Lock()
		spoke := len(rec.output) > 0
		rec.mu.Unlock()
		if spoke {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("nothing was spoken")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// The owner presses the button again: the answer stops without completing.
	p.StartInput()
	close(release)
	select {
	case <-rec.complete:
		t.Fatal("a cut-off answer reported a completed turn")
	case <-time.After(200 * time.Millisecond):
	}
	history := p.snapshot()
	last := history[len(history)-1]
	if last.Role != "assistant" || last.Content != "Es war einmal ein langer Satz." {
		t.Fatalf("history ends with %+v; want only what was heard", last)
	}
}

func TestCatalogOffersThePipelineOnlyWhenReady(t *testing.T) {
	ready := false
	c := LiveCatalog{PipelineReady: func(context.Context, int64, string) bool { return ready }}
	if models, _ := c.ListModels(context.Background(), 1, "main", speechPipeline); len(models) != 0 {
		t.Fatalf("offered without speech-to-text and text-to-speech: %v", models)
	}
	ready = true
	model, found, err := c.Resolve(context.Background(), 1, "main", speechPipeline, "")
	if err != nil || !found || model.ID != PipelineAdapter {
		t.Fatalf("Resolve = %+v, %v, %v", model, found, err)
	}
	if p, ok := ProviderByID("speech"); !ok || !p.IsPipeline() || !p.TaskTools {
		t.Fatalf("speech provider = %+v", p)
	}
}

func TestPipelineKeepsNotesOutOfAnAnswerInFlight(t *testing.T) {
	p := NewPipeline(PipelineConfig{})
	turn := &pipelineTurn{cancel: func() {}}
	p.turn = turn
	p.Note("Task t1 finished.", "")
	turn.messages = []llm.Message{
		{Role: "user", Content: "Buch den Tisch"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "c1"}}},
		{Role: "tool", ToolCallID: "c1", Content: "{}"},
		{Role: "assistant", Content: "Läuft."},
	}
	p.endTurn(turn)
	var roles []string
	for _, m := range p.history {
		roles = append(roles, m.Role)
	}
	if want := []string{"user", "assistant", "tool", "assistant", "user"}; !reflect.DeepEqual(roles, want) {
		t.Fatalf("history roles %v, want %v", roles, want)
	}
	if !strings.Contains(p.history[4].Content.(string), "Task t1 finished.") {
		t.Fatalf("the note was lost: %+v", p.history[4])
	}
}
