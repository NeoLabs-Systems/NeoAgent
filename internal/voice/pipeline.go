package voice

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/audiox"
	"github.com/NeoLabs-Systems/neolabs-go/livevoice"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// The speech pipeline is the call mode without a live speech-to-speech model:
// the owner's sentence goes through speech-to-text, the agent's voice reply
// model answers it with the same task tools a live model has, and
// text-to-speech speaks the answer sentence by sentence while the rest is
// still being written. It is a livevoice.Adapter like the live providers, so
// the call itself (who has the line, hand-offs, task outcomes, reconnects,
// what the app shows) works exactly as it does for them.

const (
	pipelineInputRate  = 16000
	pipelineOutputRate = 24000
	// pipelineToolRounds bounds the model's tool calls within one answer.
	pipelineToolRounds = 4
	// pipelineAudioChunkMs keeps audio messages to the app small.
	pipelineAudioChunkMs = 200
	pipelineMaxPTTMs     = 60_000
)

// pipelineSpeechNote tells the reply model how its words reach the owner.
const pipelineSpeechNote = "\n\nYour replies are read aloud by text-to-speech. Speak in short, natural sentences: no lists, markdown, emoji or web addresses."

// Wording of what the server tells the model, as the Gemini adapter words it.
const (
	pipelineSayPrefix  = "Tell the owner now, in your own words:\n"
	pipelineNotePrefix = "Context update (do not read aloud unless it becomes relevant):\n"
)

// PipelineServices are the three parts a speech pipeline call is built from.
// Each is an existing service of the voice runtime.
type PipelineServices struct {
	// Transcribe turns one spoken sentence (a WAV clip) into text.
	Transcribe func(ctx context.Context, clip Clip) (string, error)
	// Reply streams the reply model's answer.
	Reply func(ctx context.Context, msgs []llm.Message, tools []llm.Tool) iter.Seq2[llm.Event, error]
	// Speak turns text into 16-bit mono PCM at pipelineOutputRate.
	Speak func(ctx context.Context, text string) ([]byte, error)
}

// PipelineConfig configures one speech pipeline call.
type PipelineConfig struct {
	Services   PipelineServices
	Tools      []llm.Tool
	HangUpTool string
	HandsFree  bool
	Handlers   livevoice.Handlers
}

// Pipeline is a speech pipeline call. Handlers are called in order from one
// goroutine of its own, never from inside the session's calls into it.
type Pipeline struct {
	cfg  PipelineConfig
	done chan struct{}
	now  func() time.Time

	// events is an unbounded queue: emitting never waits, so the session may
	// call into the pipeline while it holds its own lock.
	eventsMu sync.Mutex
	events   []func()
	wake     chan struct{}

	mu     sync.Mutex
	closed bool
	// playingUntil is when the audio sent so far ends playing in the app.
	playingUntil time.Time
	history      []llm.Message
	detector     *speechDetector
	pushHeld     bool
	pushAudio    []byte
	turn         *pipelineTurn
	queued       []string
	// notes wait for the answer in flight, so they never land between a
	// tool call and its result.
	notes []llm.Message
}

// pipelineTurn is one answer in flight. Its messages join the history only
// when it ends, in one piece, so a cut-off answer never interleaves with the
// next one.
type pipelineTurn struct {
	cancel   context.CancelFunc
	messages []llm.Message
}

// NewPipeline builds an unconnected speech pipeline.
func NewPipeline(cfg PipelineConfig) *Pipeline {
	return &Pipeline{cfg: cfg, done: make(chan struct{}), wake: make(chan struct{}, 1), now: time.Now, detector: newSpeechDetector(pipelineInputRate)}
}

// ReportsTurnEnds: the pipeline knows when its answer is complete.
func (p *Pipeline) ReportsTurnEnds() bool { return true }

// Connect starts the call with its instructions and the recent conversation.
func (p *Pipeline) Connect(_ context.Context, params livevoice.ConnectParams) error {
	s := p.cfg.Services
	if s.Transcribe == nil || s.Reply == nil || s.Speak == nil {
		return errors.New("The speech pipeline needs speech-to-text, a reply model and text-to-speech.")
	}
	p.mu.Lock()
	p.history = []llm.Message{{Role: "system", Content: params.Instructions + pipelineSpeechNote}}
	for _, m := range params.History {
		role := "user"
		if m.Role == "assistant" {
			role = "assistant"
		}
		p.history = append(p.history, llm.Message{Role: role, Content: m.Text})
	}
	p.mu.Unlock()
	go p.deliver()
	return nil
}

// AppendAudio takes 16 kHz microphone audio.
func (p *Pipeline) AppendAudio(pcm []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	if !p.cfg.HandsFree {
		if p.pushHeld && audiox.DurationMs(len(p.pushAudio), pipelineInputRate) < pipelineMaxPTTMs {
			p.pushAudio = append(p.pushAudio, pcm...)
		}
		return
	}
	for _, ev := range p.detector.Push(pcm, p.playing()) {
		if ev.Started && (p.turn != nil || p.playing()) {
			// The owner talks over the answer: it stops, their turn has the line.
			p.stopTurn()
			p.playingUntil = time.Time{}
			p.emit(func() { p.cfg.Handlers.OnInterrupted() })
		}
		if ev.Utterance != nil {
			p.startTurn(ev.Utterance, "")
		}
	}
}

// StartInput begins a push-to-talk sentence; the session has already
// interrupted the answer on screen.
func (p *Pipeline) StartInput() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.cfg.HandsFree {
		return
	}
	p.stopTurn()
	p.pushHeld, p.pushAudio = true, nil
}

// EndInput ends the sentence: the button was released, or hands-free, the
// microphone went off.
func (p *Pipeline) EndInput() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	audio := p.detector.Flush()
	if !p.cfg.HandsFree {
		audio, p.pushHeld, p.pushAudio = p.pushAudio, false, nil
	}
	if len(audio) > 0 {
		p.startTurn(audio, "")
	}
}

// Say has the model tell the owner something now; the session only calls it
// while the line is free.
func (p *Pipeline) Say(text, _ string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closed {
		p.startTurn(nil, pipelineSayPrefix+text)
	}
}

// Note adds context without asking for an answer.
func (p *Pipeline) Note(text, _ string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	note := llm.Message{Role: "user", Content: pipelineNotePrefix + text}
	if p.turn != nil {
		p.notes = append(p.notes, note)
		return
	}
	p.history = append(p.history, note)
}

// Close ends the call.
func (p *Pipeline) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	p.closed = true
	p.stopTurn()
	close(p.done)
}

// ── Turns ─────────────────────────────────────────────────────────────────

// startTurn answers a spoken sentence (audio) or a told message (prompt).
// Told messages wait for the answer in flight; a new sentence of the owner
// replaces it. Called with p.mu held.
func (p *Pipeline) startTurn(audio []byte, prompt string) {
	if p.turn != nil {
		if audio == nil {
			p.queued = append(p.queued, prompt)
			return
		}
		p.stopTurn()
	}
	ctx, cancel := context.WithCancel(context.Background())
	turn := &pipelineTurn{cancel: cancel}
	p.turn = turn
	go p.runTurn(ctx, turn, audio, prompt)
}

// playing reports whether the app is still playing the answer. Called with
// p.mu held.
func (p *Pipeline) playing() bool { return p.now().Before(p.playingUntil) }

// stopTurn cancels the answer in flight. Called with p.mu held.
func (p *Pipeline) stopTurn() {
	if p.turn != nil {
		p.turn.cancel()
		p.turn = nil
	}
}

func (p *Pipeline) runTurn(ctx context.Context, turn *pipelineTurn, audio []byte, prompt string) {
	defer p.endTurn(turn)
	// The owner sees the answer coming from the moment their sentence ends.
	p.emit(func() { p.cfg.Handlers.OnThinking(true) })
	if audio != nil {
		clip := Clip{Audio: audiox.WrapWAV(audio, audiox.PCMFormat{SampleRate: pipelineInputRate, Channels: 1, BitsPerSample: 16}),
			FileName: "call.wav", MimeType: "audio/wav"}
		text, err := p.cfg.Services.Transcribe(ctx, clip)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			p.emit(func() { p.cfg.Handlers.OnThinking(false); p.cfg.Handlers.OnError(err) })
			return
		}
		if prompt = strings.TrimSpace(text); prompt == "" {
			p.emit(func() { p.cfg.Handlers.OnThinking(false) })
			return
		}
		p.emit(func() { p.cfg.Handlers.OnInputTranscript(prompt) })
	}
	turn.messages = []llm.Message{{Role: "user", Content: prompt}}
	p.answer(ctx, turn)
}

// endTurn adds the turn to the history, with the notes that waited for it,
// and starts a told message that waited.
func (p *Pipeline) endTurn(turn *pipelineTurn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	turn.cancel()
	p.history = append(p.history, turn.messages...)
	if p.turn != turn {
		return
	}
	p.turn = nil
	p.history = append(p.history, p.notes...)
	p.notes = nil
	if len(p.queued) > 0 && !p.closed {
		next := p.queued[0]
		p.queued = p.queued[1:]
		p.startTurn(nil, next)
	}
}

// answer streams the model's reply into speech, running the tools it calls,
// until it has said its piece. What the owner did not hear because they cut
// in is left out of the history, as they never heard it.
func (p *Pipeline) answer(ctx context.Context, turn *pipelineTurn) {
	voice := newPipelineVoice(ctx, p, turn)
	defer voice.Close()
	for round := 0; round < pipelineToolRounds; round++ {
		reply, err := p.streamRound(ctx, voice, turn.messages)
		if ctx.Err() != nil {
			// Only what the owner heard of a cut-off answer is kept; its
			// unfinished tool calls are left out.
			voice.Close()
			if heard := voice.Heard(); heard != "" {
				turn.messages = append(turn.messages, llm.Message{Role: "assistant", Content: heard})
			}
			return
		}
		if err != nil {
			p.emit(func() { p.cfg.Handlers.OnThinking(false); p.cfg.Handlers.OnError(err) })
			return
		}
		if len(reply.ToolCalls) == 0 {
			turn.messages = append(turn.messages, reply)
			break
		}
		results := make([]llm.Message, 0, len(reply.ToolCalls))
		hangingUp := false
		for _, call := range reply.ToolCalls {
			results = append(results, llm.Message{Role: "tool", ToolCallID: call.ID, Content: p.runTool(voice, call)})
			hangingUp = hangingUp || call.Function.Name == p.cfg.HangUpTool
		}
		turn.messages = append(append(turn.messages, reply), results...)
		if hangingUp {
			break
		}
	}
	voice.Close()
	if ctx.Err() == nil {
		p.emit(func() { p.cfg.Handlers.OnTurnComplete(true) })
	}
}

// streamRound is one model call: its text is spoken as it streams. It
// returns the answer as the history keeps it.
func (p *Pipeline) streamRound(ctx context.Context, voice *pipelineVoice, turnMessages []llm.Message) (llm.Message, error) {
	var splitter sentenceSplitter
	var text strings.Builder
	reply := llm.Message{Role: "assistant"}
	for ev, err := range p.cfg.Services.Reply(ctx, append(p.snapshot(), turnMessages...), p.cfg.Tools) {
		if err != nil {
			return llm.Message{}, err
		}
		switch ev.Type {
		case llm.EventContent:
			if ev.Reset {
				text.Reset()
				splitter.Reset()
			}
			text.WriteString(ev.Content)
			for _, piece := range splitter.Push(ev.Content) {
				voice.Say(piece)
			}
		case llm.EventToolCalls, llm.EventDone:
			reply.ToolCalls, reply.ReasoningState = ev.ToolCalls, ev.ReasoningState
		}
	}
	if rest := splitter.Flush(); rest != "" {
		voice.Say(rest)
	}
	reply.Content = text.String()
	return reply, nil
}

// runTool answers one tool call through the session, like a live model's.
func (p *Pipeline) runTool(voice *pipelineVoice, call llm.ToolCall) string {
	args := map[string]any{}
	if strings.TrimSpace(call.Function.Arguments) != "" {
		_ = json.Unmarshal([]byte(call.Function.Arguments), &args)
	}
	if call.Function.Name == p.cfg.HangUpTool {
		// The goodbye is spoken first; the session hangs up once it is heard.
		voice.Close()
		p.emit(func() { p.cfg.Handlers.OnHangUp() })
		return `{"result":"The call is ending."}`
	}
	answer := make(chan any, 1)
	if !p.emit(func() {
		response, _ := p.cfg.Handlers.OnToolCall(livevoice.ToolCall{ID: call.ID, Name: call.Function.Name, Args: args})
		answer <- response
	}) {
		return `{"error":"The call has ended."}`
	}
	select {
	case response := <-answer:
		encoded, err := json.Marshal(response)
		if err != nil {
			return `{"error":"The tool answer could not be read."}`
		}
		return string(encoded)
	case <-p.done:
		return `{"error":"The call has ended."}`
	}
}

func (p *Pipeline) snapshot() []llm.Message {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]llm.Message(nil), p.history...)
}

// ── Events ────────────────────────────────────────────────────────────────

// emit queues a handler call. It reports false once the call has ended.
func (p *Pipeline) emit(fn func()) bool {
	select {
	case <-p.done:
		return false
	default:
	}
	p.eventsMu.Lock()
	p.events = append(p.events, fn)
	p.eventsMu.Unlock()
	select {
	case p.wake <- struct{}{}:
	default:
	}
	return true
}

// deliver calls the handlers in order until the call ends.
func (p *Pipeline) deliver() {
	for {
		select {
		case <-p.wake:
		case <-p.done:
			return
		}
		for {
			p.eventsMu.Lock()
			batch := p.events
			p.events = nil
			p.eventsMu.Unlock()
			if len(batch) == 0 {
				break
			}
			for _, fn := range batch {
				select {
				case <-p.done:
					return
				default:
				}
				fn()
			}
		}
	}
}

func laterOf(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// ── Speaking ──────────────────────────────────────────────────────────────

// pipelineVoice speaks one answer's pieces in order. Each piece is
// synthesized while the one before it plays.
type pipelineVoice struct {
	p      *Pipeline
	turn   *pipelineTurn
	ctx    context.Context
	pieces chan string
	idle   chan struct{}
	once   sync.Once

	mu    sync.Mutex
	heard []string
}

func newPipelineVoice(ctx context.Context, p *Pipeline, turn *pipelineTurn) *pipelineVoice {
	v := &pipelineVoice{p: p, turn: turn, ctx: ctx, pieces: make(chan string, 64), idle: make(chan struct{})}
	go v.run()
	return v
}

// Say queues a piece of the answer.
func (v *pipelineVoice) Say(text string) {
	if text = spokenText(text); text == "" {
		return
	}
	select {
	case v.pieces <- text:
	case <-v.ctx.Done():
	}
}

// Close waits until everything queued has been spoken, or the answer stopped.
func (v *pipelineVoice) Close() {
	v.once.Do(func() { close(v.pieces) })
	<-v.idle
}

// Heard is what the owner has been sent of the answer.
func (v *pipelineVoice) Heard() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return strings.Join(v.heard, " ")
}

func (v *pipelineVoice) run() {
	defer close(v.idle)
	for text := range v.pieces {
		if v.ctx.Err() != nil {
			continue
		}
		pcm, err := v.p.cfg.Services.Speak(v.ctx, text)
		if v.ctx.Err() != nil {
			continue
		}
		if err != nil {
			v.p.emit(func() { v.p.cfg.Handlers.OnError(err) })
			continue
		}
		// Under the pipeline's lock, so an interruption either comes before
		// this piece (which is then dropped) or after all of it.
		v.p.mu.Lock()
		if v.p.turn != v.turn {
			v.p.mu.Unlock()
			continue
		}
		v.p.playingUntil = laterOf(v.p.now(), v.p.playingUntil).Add(time.Duration(audiox.DurationMs(len(pcm), pipelineOutputRate) * float64(time.Millisecond)))
		v.mu.Lock()
		v.heard = append(v.heard, text)
		v.mu.Unlock()
		v.p.emit(func() { v.p.cfg.Handlers.OnOutputTranscript(text) })
		chunk := pipelineOutputRate * 2 * pipelineAudioChunkMs / 1000
		for start := 0; start < len(pcm); start += chunk {
			piece := pcm[start:min(start+chunk, len(pcm))]
			v.p.emit(func() { v.p.cfg.Handlers.OnAudio(piece) })
		}
		v.p.mu.Unlock()
	}
}
