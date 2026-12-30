package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

type twoPersonalityModels struct{ fakeModels }

func (m twoPersonalityModels) Catalog(ctx context.Context, userID int64, agentID string, fresh bool) ([]aimodels.Model, bool, error) {
	models, stale, _ := m.fakeModels.Catalog(ctx, userID, agentID, fresh)
	second := models[0]
	second.Provider, second.ModelID, second.ID = "alternate", "model-2", "alternate::model-2"
	return append(models, second), stale, nil
}

func TestOwnerCorrectionsAndCallbacksReachLaterRuns(t *testing.T) {
	ctx := context.Background()
	const firstPreference = "Bitte künftig etwas weniger sticheln."
	const nextPreference = "Bitte künftig ganz ohne Sticheleien."
	const episode = "Wir nennen den defekten Drucker Büro-Kryptid."
	extraction := func(category, predicate, quote string) llm.Event {
		result, _ := json.Marshal(map[string]any{"memory_candidates": []map[string]any{{
			"category": category, "subject": "topic", "predicate": predicate, "object": quote,
			"memory": quote, "evidence": quote, "relation": "new", "confidence": 0.9,
		}}})
		return llm.Event{Content: string(result)}
	}
	st := newStack(t,
		llm.Event{Content: "Verstanden."}, extraction("assistant_self", "teasing", firstPreference),
		llm.Event{Content: "Mach ich."}, extraction("assistant_self", "teasing", nextPreference),
		llm.Event{Content: "Passt."}, extraction("episodic", "nickname", episode),
		llm.Event{Content: "Was ist diesmal passiert?"}, llm.Event{Content: "{}"},
		llm.Event{Content: "The work is ready."}, llm.Event{Content: "Hello."}, llm.Event{Content: "{}"},
	)
	mm, err := memory.New(ctx, memory.Config{DB: st.db})
	if err != nil {
		t.Fatal(err)
	}
	st.engine.deps.Memory = mm
	st.engine.deps.Prompts = &ai.SystemPrompts{Sources: &PromptSources{DB: st.db, Memory: mm}}
	st.engine.deps.Models = twoPersonalityModels{fakeModels{st.provider}}
	for _, id := range []string{"first", "second", "third", "fourth", "shared"} {
		if _, err := st.db.W.ExecContext(ctx, `INSERT INTO conversations (id, user_id, agent_id) VALUES (?, 1, 'main-agent')`, id); err != nil {
			t.Fatal(err)
		}
	}
	run := func(text string, options Options) string {
		t.Helper()
		before := len(st.provider.seen)
		result, err := st.engine.Run(ctx, 1, text, options)
		if err != nil || result.Status != "completed" {
			t.Fatalf("run: %+v, %v", result, err)
		}
		key := "owner-conversation-learning:1:main-agent"
		if options.Audience == "shared" {
			key = "conversation-learning:1:main-agent:" + options.ConversationID
		}
		done := make(chan struct{})
		if err := st.engine.Background(key, false, func(context.Context) error { close(done); return nil }); err != nil {
			t.Fatal(err)
		}
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("conversation learning did not finish")
		}
		var system []string
		for _, msg := range st.provider.seen[before] {
			if msg.Role == "system" {
				text, _ := msg.Content.(string)
				system = append(system, text)
			}
		}
		return strings.Join(system, "\n")
	}
	run(firstPreference, Options{ConversationID: "first"})
	if prompt := run(nextPreference, Options{ConversationID: "second"}); !strings.Contains(prompt, firstPreference) {
		t.Fatal("the owner's correction was missing from a new thread")
	}
	run(episode, Options{ConversationID: "third"})
	prompt := run("Und diesmal?", Options{RunID: "switch-model", Model: "alternate::model-2",
		ConversationID: "fourth", Context: RunContext{ReplyTo: "Büro-Kryptid"}})
	if model := st.scalar(t, `SELECT model FROM agent_runs WHERE id = 'switch-model'`); model != "alternate::model-2" {
		t.Fatalf("the alternate model was not used: %q", model)
	}
	if !strings.Contains(prompt, "Possible callbacks") || !strings.Contains(prompt, episode) {
		t.Fatal("reply did not get the grounded callback")
	}
	if strings.Contains(prompt, firstPreference) || !strings.Contains(prompt, nextPreference) {
		t.Fatal("the old speaking preference was not replaced")
	}
	prompt = run("Write up the result.", Options{TaskID: 1, TriggerType: "schedule", TriggerSource: "schedule"})
	if persona, _ := prompts.Persona(prompts.Text, "owner"); !strings.Contains(prompt, persona) || !strings.Contains(prompt, nextPreference) {
		t.Fatal("task missed the chat persona or standing preference")
	}
	prompt = run("Büro-Kryptid?", Options{ConversationID: "shared", Audience: "shared", MemoryAudience: "shared", SkipGlobalRecall: true})
	if strings.Contains(prompt, episode) || strings.Contains(prompt, nextPreference) {
		t.Fatal("private context reached a shared conversation")
	}
}

// How the owner wants to be talked to is about them, not about the agent they
// said it to or the way an answer reaches them.
func TestSpeakingPreferencesReachWhateverTheOwnerReads(t *testing.T) {
	ctx := context.Background()
	st := newStack(t)
	mm, err := memory.New(ctx, memory.Config{DB: st.db})
	if err != nil {
		t.Fatal(err)
	}
	sources := &PromptSources{DB: st.db, Memory: mm}
	st.engine.deps.Memory, st.engine.deps.Prompts = mm, &ai.SystemPrompts{Sources: sources}
	if _, err := st.db.W.Exec(`INSERT INTO agents (id, user_id, slug, display_name) VALUES ('helper', 1, 'helper', 'Helper')`); err != nil {
		t.Fatal(err)
	}
	tell := func(agentID, topic, text string) {
		t.Helper()
		cue, ok := memory.OwnerConversationCue(memory.Candidate{Category: "assistant_self", Predicate: topic, Evidence: text, Confidence: 0.9}, text)
		if !ok {
			t.Fatalf("%q was not kept", text)
		}
		if _, err := mm.ConsolidateMemoryCandidates(ctx, 1, []memory.Candidate{cue}, memory.ConsolidateOptions{AgentID: agentID,
			Metadata: jsx.O("trustLevel", "user_stated", "verification", memory.OwnerVerification(cue.Memory), "conversationCue", true)}); err != nil {
			t.Fatal(err)
		}
	}
	const language, long, short, private = "Always talk to me in German.", "Give me long answers.", "Keep answers short.", "Call me captain."
	tell("main-agent", "language", language)
	tell("main-agent", "answer length", long)
	tell("helper", "answer_length", short)
	tell("helper", "nickname", private)

	systemOf := func(agentID string, o Options) string {
		t.Helper()
		st.provider.turns = append(st.provider.turns, llm.Event{Content: "ok"})
		before := len(st.provider.seen)
		o.AgentID = agentID
		if _, err := st.engine.Run(ctx, 1, "Check the inbox", o); err != nil {
			t.Fatal(err)
		}
		var system []string
		for _, m := range st.provider.seen[before] {
			if m.Role == "system" {
				system = append(system, dyn.Str(m.Content))
			}
		}
		return strings.Join(system, "\n")
	}
	call := func(agentID string) string {
		sections, err := sources.VoicePersonaSections(ctx, 1, agentID, "")
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(sections, "\n")
	}
	routine := Options{TaskID: 1, TriggerType: "schedule", TriggerSource: "schedule"}
	delivered := routine
	delivered.Delivery = &Delivery{NotifyTarget: &NotifyTarget{Platform: "telegram", To: "1"}}
	for _, agent := range []struct {
		id          string
		has, hasNot []string
	}{
		{"main-agent", []string{language, long}, []string{short, private}},
		{"helper", []string{language, short, private}, []string{long}},
	} {
		for name, prompt := range map[string]string{
			"a chat":                 systemOf(agent.id, Options{}),
			"a routine":              systemOf(agent.id, routine),
			"a routine to Telegram":  systemOf(agent.id, delivered),
			"another agent's task":   systemOf(agent.id, Options{TriggerSource: "agent_delegation"}),
			"work from a voice call": systemOf(agent.id, Options{TriggerSource: "voice_live"}),
			"a voice call":           call(agent.id),
		} {
			for _, want := range agent.has {
				if !strings.Contains(prompt, "\n- "+want) {
					t.Errorf("%s of %s misses %q", name, agent.id, want)
				}
			}
			for _, not := range agent.hasNot {
				if strings.Contains(prompt, not) {
					t.Errorf("%s of %s has %q", name, agent.id, not)
				}
			}
		}
		if prompt := systemOf(agent.id, Options{Audience: "shared", MemoryAudience: "shared"}); strings.Contains(prompt, language) {
			t.Errorf("a shared chat of %s got the owner's preferences", agent.id)
		}
	}
}

// One character on every surface: a chat reply, a scheduled task's result, a
// voice run and the live call get the same persona; only how it types or
// talks changes.
func TestChatTasksAndVoiceShareOnePersona(t *testing.T) {
	st := newStack(t, llm.Event{Content: "hey"}, llm.Event{Content: "done"}, llm.Event{Content: "sure"})
	ctx := context.Background()
	typed, _ := prompts.Persona(prompts.Text, "owner")
	spoken, _ := prompts.Persona(prompts.Spoken, "owner")
	systemOf := func(options Options) string {
		t.Helper()
		before := len(st.provider.seen)
		if _, err := st.engine.Run(ctx, 1, "hi", options); err != nil {
			t.Fatal(err)
		}
		return dyn.Str(st.provider.seen[before][0].Content)
	}
	if !strings.Contains(systemOf(Options{}), typed) {
		t.Fatal("a chat reply missed the persona")
	}
	if !strings.Contains(systemOf(Options{TaskID: 1, TriggerType: "schedule", TriggerSource: "schedule"}), typed) {
		t.Fatal("a scheduled task missed the persona")
	}
	if voice := systemOf(Options{TriggerSource: "voice_live"}); !strings.Contains(voice, spoken) || strings.Contains(voice, typed) {
		t.Fatal("a voice run did not get the spoken persona alone")
	}
	sections, err := (&PromptSources{DB: st.db}).VoicePersonaSections(ctx, 1, "main-agent", "")
	if err != nil || len(sections) == 0 || sections[0] != spoken {
		t.Fatalf("the live call got another persona: %v %v", sections, err)
	}
}
