package chats

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// rewound notes how far back the model's context was asked to go.
type rewound struct {
	since []string
	err   error
}

func (r *rewound) RewindConversation(_ context.Context, id string, since time.Time) error {
	r.since = append(r.since, id+" "+since.Format(time.DateTime))
	return r.err
}

func TestRewind(t *testing.T) {
	f := newFixture(t)
	context := &rewound{}
	f.chats.Context = context
	chat, other := f.create(t, "a1"), f.create(t, "a1")
	for i, m := range [][2]string{{"user", "Plan a trip"}, {"assistant", "Where to?"}, {"user", "Rome"}, {"assistant", "Booked Rome"}, {"user", "Thanks"}} {
		f.exec(t, `INSERT INTO conversation_history (id, user_id, agent_id, conversation_id, role, content, metadata, created_at)
			VALUES (?, 1, 'a1', ?, ?, ?, json_object('messageId', ?), ?)`, 100+i, chat.ID, m[0], m[1], "m"+m[1], "2026-12-30 10:00:0"+string(rune('0'+i)))
	}
	f.exec(t, `UPDATE conversations SET title = 'Plan a trip' WHERE id = ?`, chat.ID)
	f.say(t, other, "elsewhere")
	path := "/api/chats/" + chat.ID + "/rewind"

	for name, c := range map[string]struct {
		user int64
		body string
		code string
	}{
		"someone else's chat":  {2, `{"historyId":"102"}`, "CHAT_NOT_FOUND"},
		"an answer":            {1, `{"historyId":"103"}`, "CHAT_MESSAGE_NOT_FOUND"},
		"no message":           {1, `{}`, "CHAT_MESSAGE_NOT_FOUND"},
		"another chat's":       {1, `{"historyId":"105"}`, "CHAT_MESSAGE_NOT_FOUND"},
		"an id no app gave it": {1, `{"messageId":"m9"}`, "CHAT_MESSAGE_NOT_FOUND"},
	} {
		if code, body := f.call(t, c.user, "POST", path, c.body); code != 404 || !strings.Contains(body, c.code) {
			t.Errorf("%s: %d %s", name, code, body)
		}
	}

	// The transcript stays until the model's context has gone back.
	context.err = errors.New("busy")
	if code, _ := f.call(t, 1, "POST", path, `{"historyId":"102"}`); code != 500 {
		t.Errorf("failed halfway: %d", code)
	}
	if got := f.transcript(t, "conversationId="+chat.ID); got != "Plan a trip|Where to?|Rome|Booked Rome|Thanks" {
		t.Errorf("after a failure: %s", got)
	}
	context.err = nil

	if code, body := f.call(t, 1, "POST", path, `{"historyId":"102"}`); code != 200 || !strings.Contains(body, `"title":"Plan a trip"`) {
		t.Errorf("rewind: %d %s", code, body)
	}
	if got := f.transcript(t, "conversationId="+chat.ID); got != "Plan a trip|Where to?" {
		t.Errorf("left: %s", got)
	}
	if got := f.transcript(t, "conversationId="+other.ID); got != "elsewhere" {
		t.Errorf("the other chat: %s", got)
	}
	want := chat.ID + " 2026-12-30 10:00:02"
	if len(context.since) != 2 || context.since[1] != want || f.runs.since != want {
		t.Errorf("context back to %v, runs stopped since %q, want %q", context.since, f.runs.since, want)
	}

	// Going back to the first message lets the next one name the chat.
	if code, body := f.call(t, 1, "POST", path, `{"messageId":"mPlan a trip"}`); code != 200 || !strings.Contains(body, `"title":""`) {
		t.Errorf("rewind to the start: %d %s", code, body)
	}
}
