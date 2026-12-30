package telegram

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

const topicChat = "-100:thread:42"

// inTopic is a message in topic 42, which points at the topic's opening notice
// unless it answers another message.
func inTopic(extra map[string]any) map[string]any {
	m := map[string]any{"message_thread_id": 42, "is_topic_message": true, "reply_to_message": map[string]any{
		"message_id": 42, "date": 1, "chat": group, "forum_topic_created": map[string]any{"name": "Design", "icon_color": 1}}}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func TestForumTopicsAreChatsOfTheirOwn(t *testing.T) {
	f := newFakeAPI(t)
	p, rec := connect(t, f, openPolicy())
	if _, err := p.SendMessage(context.Background(), topicChat, "earlier", messaging.SendOptions{}); err != nil {
		t.Fatal(err)
	}
	human := map[string]any{"message_id": 9, "date": 1, "chat": group, "from": alice, "text": "question"}
	// Updates are handled side by side, so each one waits for the last.
	for i, update := range []map[string]any{
		message(1, group, alice, map[string]any{"text": "general"}),
		message(2, group, alice, inTopic(map[string]any{"text": "topic"})),
		// An ordinary group numbers its reply chains too; that is no topic.
		message(3, group, alice, map[string]any{"text": "answer", "message_thread_id": 9, "reply_to_message": human}),
	} {
		f.queue(update)
		eventually(t, "message", func() bool { rec.mu.Lock(); defer rec.mu.Unlock(); return len(rec.inbound) == i+1 })
	}

	for i, want := range []struct {
		chat, channel string
		context       []string
	}{
		{"-100", "Team", []string{"general"}},
		{topicChat, "Design", []string{"earlier", "topic"}},
		{"-100", "Team", []string{"general", "answer"}},
	} {
		got := rec.inbound[i]
		if got.ChatID != want.chat || got.ChannelName != want.channel || got.GroupID != "-100" || got.GroupName != "Team" {
			t.Errorf("message %d: %s", i, jsonOf(got))
		}
		var context []string
		for _, e := range got.ChannelContext {
			context = append(context, e.Content)
		}
		if !equalJSON(context, want.context) {
			t.Errorf("message %d: context %v, want %v", i, context, want.context)
		}
	}
	if rec.inbound[1].ReplyTo != nil || rec.inbound[2].ReplyTo == nil {
		t.Error("the opening notice of a topic is not a reply, an answered message is")
	}
}

func TestEverythingSentToATopicStaysInIt(t *testing.T) {
	f := newFakeAPI(t)
	p, rec := connect(t, f, openPolicy())
	ctx := context.Background()
	options := []messaging.InteractionOption{{ID: "0", Label: "Mon"}, {ID: "1", Label: "Tue"}}
	photo := writePNG(t, "shot.png", 4, 4)
	document := writePNG(t, "long.png", 1, 100)
	send := func(chat string) {
		t.Helper()
		if _, err := p.SendMessage(ctx, chat, "hi", messaging.SendOptions{}); err != nil {
			t.Fatal(err)
		}
		for _, file := range []string{photo, document} {
			if _, err := p.SendFile(ctx, chat, "look", file, messaging.SendOptions{}); err != nil {
				t.Fatal(err)
			}
		}
		if err := p.SendTyping(ctx, chat, true); err != nil {
			t.Fatal(err)
		}
		for _, multi := range []bool{false, true} {
			if _, err := p.SendInteraction(ctx, chat, messaging.Interaction{Body: []messaging.Block{{Text: "Which?"}}, Options: options, Multi: multi}); err != nil {
				t.Fatal(err)
			}
		}
	}
	send(topicChat)
	send("-100")
	for method, each := range map[string]int{"sendMessage": 2, "sendPhoto": 1, "sendDocument": 1, "sendChatAction": 1, "sendPoll": 1} {
		calls := f.called(method)
		if len(calls) != 2*each {
			t.Fatalf("%s: %d calls", method, len(calls))
		}
		for i, body := range calls {
			var topic any
			if i < each {
				topic = "42"
			}
			if body["chat_id"] != "-100" || body["message_thread_id"] != topic {
				t.Errorf("%s call %d: %v", method, i, body)
			}
		}
	}
	if err := p.SendReaction(ctx, topicChat, "5", "👍"); err != nil || f.called("setMessageReaction")[0]["chat_id"] != "-100" {
		t.Errorf("reaction %v %v", err, f.called("setMessageReaction"))
	}
	if err := p.DeleteInteraction(ctx, topicChat, messaging.InteractionRef{MessageID: "7"}); err != nil || f.called("deleteMessage")[0]["chat_id"] != "-100" {
		t.Errorf("delete %v %v", err, f.called("deleteMessage"))
	}

	// Answers come from the topic, by someone in the group.
	if _, err := p.SendInteraction(ctx, topicChat, messaging.Interaction{Body: []messaging.Block{{Text: "Which?"}}, Options: options, Multi: true}); err != nil {
		t.Fatal(err)
	}
	f.queue(map[string]any{"update_id": 1, "callback_query": map[string]any{"id": "cb", "from": alice, "data": "opt:1", "chat_instance": "x",
		"message": map[string]any{"message_id": 4242, "date": 1700000000, "chat": group, "message_thread_id": 42, "is_topic_message": true}}})
	f.queue(map[string]any{"update_id": 2, "poll_answer": map[string]any{"poll_id": "P1", "user": alice, "option_ids": []any{0}}})
	eventually(t, "answers", func() bool { rec.mu.Lock(); defer rec.mu.Unlock(); return len(rec.answers) == 2 })
	for _, a := range rec.answers {
		if a.ChatID != topicChat || a.Actor.GroupID != "-100" || !a.Actor.IsGroup {
			t.Errorf("answer %+v", a)
		}
	}
}

func TestGroupRulesHoldInTopics(t *testing.T) {
	policy := messaging.NormalizeAccessPolicy("telegram", map[string]any{"schemaVersion": 3.0, "sharedPolicy": "allowlist",
		"sharedSpaceRules": []any{map[string]any{"scope": "group", "value": "-100"}}})
	f := newFakeAPI(t)
	_, rec := connect(t, f, policy)
	other := map[string]any{"id": -200, "type": "supergroup", "title": "Other"}
	f.queue(message(1, other, alice, inTopic(map[string]any{"text": "@NeoBot hi"})))
	f.queue(message(2, group, alice, inTopic(map[string]any{"text": "@NeoBot hi"})))
	eventually(t, "both messages", func() bool {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		return len(rec.inbound) == 1 && len(rec.blocked) == 1
	})
	if rec.inbound[0].ChatID != topicChat || rec.blocked[0].ChatID != "-200" {
		t.Fatalf("%s blocked %s", jsonOf(rec.inbound), jsonOf(rec.blocked))
	}
}
