package surfaces

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
)

type fakeMessenger struct {
	mu      sync.Mutex
	deleted []messaging.InteractionRef
	ingest  []messaging.Inbound
}

func (f *fakeMessenger) DeleteInteraction(_ context.Context, _ int64, _, _, _ string, ref messaging.InteractionRef) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, ref)
	return nil
}

func (f *fakeMessenger) Ingest(_ int64, _, _ string, in messaging.Inbound) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ingest = append(f.ingest, in)
}

func (f *fakeMessenger) counts() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.deleted), len(f.ingest)
}

type fakeEmitter struct {
	mu     sync.Mutex
	events []map[string]any
}

func (f *fakeEmitter) EmitToUser(_ int64, event string, payload any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if event == ResolvedEvent {
		f.events = append(f.events, payload.(map[string]any))
	}
}

func newService(t *testing.T) (*Service, *fakeMessenger, *fakeEmitter) {
	db := schematest.Open(t, filepath.Join(t.TempDir(), "t.db"))
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'owner', 'x')`); err != nil {
		t.Fatal(err)
	}
	m, e := &fakeMessenger{}, &fakeEmitter{}
	clock := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	s := &Service{DB: db, Messenger: m, Emitter: e, Now: func() time.Time { clock = clock.Add(time.Second); return clock }}
	return s, m, e
}

func surface(t *testing.T, raw string) a2ui.Surface {
	t.Helper()
	s, err := a2ui.ParseSurface([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const tableQuestion = `{"components":[
 {"id":"root","component":"Column","children":["q","pick","go"]},
 {"id":"q","component":"Text","text":"Which table?"},
 {"id":"pick","component":"ChoicePicker","value":{"@path":"/table"},"options":[{"label":"Window","value":"window"},{"label":"Bar","value":"bar"}]},
 {"id":"go","component":"Button","child":"l","action":{"event":{"name":"book","context":{"table":{"@path":"/table"}}}}},
 {"id":"l","component":"Text","text":"Book"}
],"dataModel":{"table":["window"]}}`

const confirmQuestion = `{"components":[
 {"id":"root","component":"Column","children":["q","row"]},
 {"id":"q","component":"Text","text":"Send the invoice now?"},
 {"id":"row","component":"Row","children":["yes","no"]},
 {"id":"yes","component":"Button","variant":"primary","child":"yl","action":{"event":{"name":"send"}}},
 {"id":"yl","component":"Text","text":"Send"},
 {"id":"no","component":"Button","child":"nl","action":{"event":{"name":"wait"}}},
 {"id":"nl","component":"Text","text":"Later"}
]}`

func chatAsk(t *testing.T, raw string) Ask {
	return Ask{UserID: 1, AgentID: "a1", RunID: "r1", ConversationID: "c1", Channel: ChannelMessaging, Platform: "whatsapp",
		ChatID: "4912@s.whatsapp.net", AskedOf: "4912@s.whatsapp.net", Surface: surface(t, raw)}
}

func TestChatChoiceIsAPollAnsweredByVote(t *testing.T) {
	s, m, e := newService(t)
	ctx := context.Background()
	ask := chatAsk(t, tableQuestion)
	var err error
	ask.Surface, err = a2ui.Choices{Question: "Which table?", Options: []string{"Window", "Bar"}}.Surface()
	if err != nil {
		t.Fatal(err)
	}
	opened, err := s.Open(ctx, ask)
	if err != nil {
		t.Fatal(err)
	}
	in := opened.Interaction
	if opened.Prompt != "Which table?" || len(in.Options) != 2 || in.Options[1].Label != "Bar" || in.Multi {
		t.Fatalf("%+v", opened)
	}
	s.Delivered(ctx, opened.Surface.ID, messaging.InteractionRef{MessageID: "POLL1"})

	stranger := messaging.InteractionResponse{Platform: "whatsapp", ChatID: "4912@s.whatsapp.net", MessageID: "POLL1", Choices: []string{"1"},
		Actor: messaging.Actor{Sender: "4999@s.whatsapp.net", IsGroup: true}}
	if !s.HandleResponse(1, "a1", stranger) {
		t.Fatal("a vote on the question is the question's, whoever votes")
	}
	if _, n := m.counts(); n != 0 {
		t.Fatal("only the person asked answers")
	}
	vote := stranger
	vote.Actor = messaging.Actor{Sender: "4912@s.whatsapp.net"}
	s.HandleResponse(1, "a1", vote)
	m.mu.Lock()
	got := m.ingest
	m.mu.Unlock()
	if len(got) != 1 || got[0].Content != "Bar" || got[0].Sender != "4912@s.whatsapp.net" || got[0].Metadata["a2ui"] == nil {
		t.Fatalf("%+v", got)
	}
	time.Sleep(20 * time.Millisecond)
	if d, _ := m.counts(); d != 1 {
		t.Fatal("the answered poll is taken down")
	}
	if len(e.events) != 1 || e.events[0]["surfaceId"] != opened.Surface.ID {
		t.Fatalf("%+v", e.events)
	}
	if s.HandleResponse(1, "a1", vote) {
		t.Fatal("an answered question takes no second answer")
	}
}

func TestTypedMessageAnswersAndTakesThePollDown(t *testing.T) {
	s, m, _ := newService(t)
	ctx := context.Background()
	opened, _ := s.Open(ctx, chatAsk(t, tableQuestion))
	s.Delivered(ctx, opened.Surface.ID, messaging.InteractionRef{MessageID: "POLL1"})

	other := &messaging.Inbound{ChatID: "4912@s.whatsapp.net", Sender: "4999@s.whatsapp.net", Content: "hi all"}
	if s.HandleInbound(1, "a1", "whatsapp", other) || other.Content != "hi all" {
		t.Fatal("someone else's message passes by")
	}
	in := &messaging.Inbound{ChatID: "4912@s.whatsapp.net", Sender: "4912@s.whatsapp.net", Content: "Actually the terrace, if free"}
	if s.HandleInbound(1, "a1", "whatsapp", in) {
		t.Fatal("a typed answer still goes to the agent")
	}
	if in.Content != "Actually the terrace, if free" || in.Metadata["a2ui"] == nil {
		t.Fatalf("%+v", in)
	}
	time.Sleep(20 * time.Millisecond)
	if d, _ := m.counts(); d != 1 {
		t.Fatal("writing instead of voting takes the poll down")
	}
}

func TestTypedOptionCountsAsThePick(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	opened, _ := s.Open(ctx, chatAsk(t, tableQuestion))
	s.Delivered(ctx, opened.Surface.ID, messaging.InteractionRef{MessageID: "M1", Numbered: true})
	in := &messaging.Inbound{ChatID: "4912@s.whatsapp.net", Sender: "4912@s.whatsapp.net", Content: "2"}
	s.HandleInbound(1, "a1", "whatsapp", in)
	if in.Content != "Bar" {
		t.Fatalf("%q", in.Content)
	}
}

func TestSeveralAnswersSettleBeforeAnswering(t *testing.T) {
	s, m, _ := newService(t)
	s.SettleDelay = time.Hour // the test says when it is over
	ctx := context.Background()
	multi := strings.Replace(tableQuestion, `"component":"ChoicePicker",`, `"component":"ChoicePicker","variant":"multipleSelection",`, 1)
	opened, err := s.Open(ctx, chatAsk(t, multi))
	if err != nil || !opened.Interaction.Multi {
		t.Fatalf("%+v %v", opened, err)
	}
	s.Delivered(ctx, opened.Surface.ID, messaging.InteractionRef{MessageID: "P"})
	vote := func(choices ...string) {
		s.HandleResponse(1, "a1", messaging.InteractionResponse{Platform: "whatsapp", ChatID: "4912@s.whatsapp.net", MessageID: "P",
			Choices: choices, Pending: true, Actor: messaging.Actor{Sender: "4912@s.whatsapp.net"}})
	}
	vote("0")
	vote("0", "1")
	if _, answers := m.counts(); answers != 0 {
		t.Fatal("answered while the choice could still change")
	}
	s.mu.Lock()
	s.settling[opened.Surface.ID].Reset(0)
	s.mu.Unlock()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		if _, answers := m.counts(); answers > 0 {
			break
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.ingest) != 1 || m.ingest[0].Content != "Window, Bar" {
		t.Fatalf("%+v", m.ingest)
	}
}

func TestAppAnswer(t *testing.T) {
	s, _, e := newService(t)
	ctx := context.Background()
	ask := chatAsk(t, tableQuestion)
	ask.Channel, ask.Platform, ask.ChatID, ask.AskedOf = ChannelWeb, "", "", ""
	opened, _ := s.Open(ctx, ask)
	msg := map[string]any{"version": "1.0", "action": map[string]any{"name": "book", "surfaceId": opened.Surface.ID, "sourceComponentId": "go",
		"timestamp": "2026-11-29T12:00:00Z", "context": map[string]any{"table": []any{"bar"}}}}
	got, err := s.Answer(ctx, 1, msg, map[string]any{"table": []any{"bar"}})
	if err != nil || got.Text != "Bar" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := s.Answer(ctx, 1, msg, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("answered twice: %v", err)
	}
	if _, err := s.Answer(ctx, 2, msg, nil); err == nil {
		t.Fatal("another user's surface")
	}
	inChat, _ := s.Open(ctx, chatAsk(t, confirmQuestion))
	chatMsg := map[string]any{"version": "1.0", "action": map[string]any{"name": "send", "surfaceId": inChat.Surface.ID, "sourceComponentId": "yes",
		"timestamp": "2026-11-29T12:00:00Z", "context": map[string]any{}}}
	if _, err := s.Answer(ctx, 1, chatMsg, nil); !errors.Is(err, ErrElsewhere) {
		t.Fatalf("a chat's question answered from the app: %v", err)
	}
	if len(e.events) != 1 {
		t.Fatal(e.events)
	}
}

func TestOpenRefusesWhatCannotBeAnswered(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	noButton := `{"components":[{"id":"root","component":"Text","text":"Just saying"}]}`
	if _, err := s.Open(ctx, chatAsk(t, noButton)); !isRefusal(err) {
		t.Fatalf("no way to answer: %v", err)
	}
	password := `{"components":[{"id":"root","component":"Column","children":["pw","b"]},{"id":"pw","component":"TextField","label":"Password","value":{"@path":"/pw"},"variant":"obscured"},
	 {"id":"b","component":"Button","child":"l","action":{"event":{"name":"go"}}},{"id":"l","component":"Text","text":"Go"}]}`
	if _, err := s.Open(ctx, chatAsk(t, password)); !isRefusal(err) {
		t.Fatalf("a password in a chat: %v", err)
	}
	invalid := `{"components":[{"id":"root","component":"Spreadsheet"}]}`
	if _, err := s.Open(ctx, chatAsk(t, invalid)); !isRefusal(err) {
		t.Fatalf("invalid: %v", err)
	}
}

func isRefusal(err error) bool {
	var r *Refusal
	return errors.As(err, &r)
}

func isDeclined(err error) bool {
	var d *Declined
	return errors.As(err, &d)
}

func TestGuardRepeatAndSuggestionStreak(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	answerApp := func(raw, source string) error {
		ask := chatAsk(t, raw)
		ask.Channel, ask.Platform, ask.ChatID, ask.AskedOf = ChannelWeb, "", "", ""
		opened, err := s.Open(ctx, ask)
		if err != nil {
			return err
		}
		msg := map[string]any{"version": "1.0", "action": map[string]any{"name": map[string]string{"yes": "send", "no": "wait"}[source],
			"surfaceId": opened.Surface.ID, "sourceComponentId": source, "timestamp": "2026-11-29T12:00:00Z", "context": map[string]any{}}}
		_, err = s.Answer(ctx, 1, msg, nil)
		return err
	}
	if _, err := s.DB.W.Exec(`INSERT INTO conversations (id, user_id, platform) VALUES ('c1', 1, 'web');
		INSERT INTO conversation_messages (conversation_id, run_id, role, content) VALUES ('c1', 'r1', 'user', 'The invoice is ready.')`); err != nil {
		t.Fatal(err)
	}
	if err := answerApp(confirmQuestion, "yes"); err != nil {
		t.Fatal(err)
	}
	if err := answerApp(confirmQuestion, "yes"); !isDeclined(err) || !strings.Contains(err.Error(), `"Send"`) {
		t.Fatalf("the same question again hands the answer back: %v", err)
	}
	// Different questions, each answered with the suggestion.
	for i, q := range []string{"Archive the old drafts?", "Reply to Ada?"} {
		raw := strings.Replace(confirmQuestion, "Send the invoice now?", q, 1)
		if err := answerApp(raw, "yes"); err != nil {
			t.Fatalf("%d: %v", i, err)
		}
	}
	next := strings.Replace(confirmQuestion, "Send the invoice now?", "Book the train?", 1)
	if err := answerApp(next, "yes"); !isDeclined(err) || !strings.Contains(err.Error(), "suggested") {
		t.Fatalf("three suggestions taken in a row: %v", err)
	}
	// Once the conversation was cleared, only the streak stands in the way.
	if _, err := s.DB.W.Exec(`DELETE FROM conversation_messages`); err != nil {
		t.Fatal(err)
	}
	if err := answerApp(confirmQuestion, "yes"); !isDeclined(err) || strings.Contains(err.Error(), "already") {
		t.Fatalf("an answer from before the clear still counts: %v", err)
	}
	// Taking another answer once resets the streak.
	if _, err := s.DB.W.Exec(`UPDATE ui_surfaces SET kept_default = 0 WHERE signature = (SELECT signature FROM ui_surfaces ORDER BY answered_at DESC LIMIT 1)`); err != nil {
		t.Fatal(err)
	}
	if err := answerApp(next, "no"); err != nil {
		t.Fatalf("after a different answer the agent may ask again: %v", err)
	}
}

func TestNewQuestionPassesOverTheOpenOne(t *testing.T) {
	s, m, _ := newService(t)
	ctx := context.Background()
	first, _ := s.Open(ctx, chatAsk(t, tableQuestion))
	s.Delivered(ctx, first.Surface.ID, messaging.InteractionRef{MessageID: "OLD"})
	if _, err := s.Open(ctx, chatAsk(t, confirmQuestion)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.deleted) != 1 || m.deleted[0].MessageID != "OLD" {
		t.Fatalf("%+v", m.deleted)
	}
}

func TestOnlyNewestSettlementTimerMayComplete(t *testing.T) {
	s := &Service{SettleDelay: time.Second}
	var callbacks []func()
	after := func(_ time.Duration, fn func()) *time.Timer {
		// Record a callback already dispatched but still waiting to run.
		callbacks = append(callbacks, fn)
		timer := time.NewTimer(time.Hour)
		t.Cleanup(func() { timer.Stop() })
		return timer
	}
	var picks []string
	s.settleAfter("poll", func() { picks = append(picks, "first") }, after)
	s.settleAfter("poll", func() { picks = append(picks, "latest") }, after)
	callbacks[0]()
	if len(picks) != 0 {
		t.Errorf("a replaced timer delivered an old choice: %v", picks)
	}
	callbacks[1]()
	if len(picks) != 1 || picks[0] != "latest" {
		t.Fatalf("want exactly latest choice, got %v", picks)
	}

	s.settleAfter("closed-poll", func() { picks = append(picks, "cancelled") }, after)
	s.cancelSettle("closed-poll")
	callbacks[2]()
	if len(picks) != 1 {
		t.Fatalf("cancelled timer delivered a choice: %v", picks)
	}
}
