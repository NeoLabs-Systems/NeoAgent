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
