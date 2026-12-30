package chats

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestChatsAreLabelledOnce(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	var asked []Question
	var answer map[string]any
	var failure error
	var meanwhile func()
	f.chats.Behind = func(_ string, task func(context.Context) error) error { _ = task(ctx); return nil }
	f.chats.Infer = func(_ context.Context, q Question) (map[string]any, error) {
		asked = append(asked, q)
		if meanwhile != nil {
			meanwhile()
		}
		return answer, failure
	}
	trip := map[string]any{"title": "Zugreise nach Rom", "tags": []any{"Reisen", "italien"}}
	check := func(when, id, title, tags string, questions int) {
		t.Helper()
		var stored sql.NullString
		if err := f.db.R.QueryRow(`SELECT tags_json FROM conversations WHERE id = ?`, id).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		if got := f.chat(t, id).Title; got != title || stored.String != tags || len(asked) != questions {
			t.Fatalf("%s: %q, tags %q after %d questions; want %q, %q after %d", when, got, stored.String, len(asked), title, tags, questions)
		}
	}

	chat := f.create(t, "a2")
	failure = errors.New("no model")
	f.say(t, chat, "hi")
	check("without a model the first message stands in", chat.ID, "hi", "", 1)
	failure, answer = nil, map[string]any{"title": "", "tags": []any{"greeting"}}
	f.reply(t, chat, "r1", "Hallo!")
	check("a greeting has no subject", chat.ID, "hi", "", 2)
	answer = trip
	f.say(t, chat, "Plan mir eine Zugreise nach Rom")
	check("the subject came up", chat.ID, "Zugreise nach Rom", `["reisen","italien"]`, 3)
	if q := asked[2]; q.UserID != 1 || q.AgentID != "a2" || !strings.Contains(q.Prompt, "Hallo!") || !strings.Contains(q.Prompt, "Zugreise") || !strings.Contains(q.System, "at most 6 words") {
		t.Fatalf("question %+v", q)
	}
	f.reply(t, chat, "r2", "Gern.")
	if asked[1].RunID != "r1" {
		t.Fatalf("the usage has no run: %+v", asked[1])
	}
	check("once is enough", chat.ID, "Zugreise nach Rom", `["reisen","italien"]`, 3)

	if err := f.chats.Clear(ctx, 1, chat.ID); err != nil {
		t.Fatal(err)
	}
	check("an emptied chat starts over", chat.ID, "", "", 3)

	if _, err := f.chats.Rename(ctx, 1, chat.ID, "Mine"); err != nil {
		t.Fatal(err)
	}
	f.say(t, chat, "Nach Rom, bitte")
	check("the user's name stays", chat.ID, "Mine", `["reisen","italien"]`, 4)

	chat = f.create(t, "a1")
	meanwhile = func() {
		if _, err := f.chats.Rename(ctx, 1, chat.ID, "Holiday"); err != nil {
			t.Fatal(err)
		}
	}
	f.say(t, chat, "Nach Rom, bitte")
	check("renamed while the model was thinking", chat.ID, "Holiday", "", 5)
	meanwhile = nil

	if err := f.chats.OpenForWork(ctx, 1, "a1", "work", "Look up trains to Rome and compare them"); err != nil {
		t.Fatal(err)
	}
	f.reply(t, f.chat(t, "work"), "r3", "Three trains go there.")
	check("work names its chat only for now", "work", "Zugreise nach Rom", `["reisen","italien"]`, 6)

	f.exec(t, `INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title) VALUES ('tg', 1, 'a1', 'telegram', '5', 'telegram — Sam')`)
	f.chats.label(Entry{UserID: 1, ChatID: "tg"})
	f.chats.label(Entry{UserID: 1, ChatID: "gone"})
	if len(asked) != 6 {
		t.Fatal("a messenger's chat, or one that is gone, was labelled")
	}
}

func TestLabelsKeepToTheirLimits(t *testing.T) {
	for name, c := range map[string]struct {
		answer map[string]any
		want   labels
	}{
		"nothing":   {nil, labels{tags: []string{}}},
		"no text":   {map[string]any{"title": 3, "tags": "x"}, labels{tags: []string{}}},
		"too much":  {map[string]any{"title": "\"One two\nthree four five six seven\"", "tags": []any{"#Travel", " travel ", "", 4, "a", "b", "c"}}, labels{"One two three four five six…", []string{"travel", "a", "b"}}},
		"one word":  {map[string]any{"title": "Rom."}, labels{"Rom", []string{}}},
		"no spaces": {map[string]any{"title": strings.Repeat("旅", 200)}, labels{strings.Repeat("旅", maxTitle-1) + "…", []string{}}},
	} {
		if got := readLabels(c.answer); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}
