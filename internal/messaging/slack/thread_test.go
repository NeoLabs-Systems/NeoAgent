package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

// threadSlack is a workspace whose threads hold the given messages, served in
// pages of two; no messages means the app may not read history.
func threadSlack(t *testing.T, posts *[]url.Values, messages []map[string]string) messaging.Platform {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch r.URL.Path {
		case "/api/auth.test":
			fmt.Fprint(w, `{"ok":true,"user_id":"UBOT","bot_id":"BBOT"}`)
		case "/api/chat.postMessage", "/api/chat.delete":
			*posts = append(*posts, r.PostForm)
			fmt.Fprint(w, `{"ok":true,"ts":"9.9","channel":"C1"}`)
		case "/api/conversations.replies":
			if messages == nil {
				fmt.Fprint(w, `{"ok":false,"error":"missing_scope"}`)
				return
			}
			if r.PostForm.Get("channel") != "C1" || r.PostForm.Get("ts") != "1.1" {
				t.Errorf("history of %v", r.PostForm)
			}
			var at int
			_, _ = fmt.Sscan(r.PostForm.Get("cursor"), &at)
			page := messages[at:min(at+2, len(messages))]
			if at > 0 {
				page = append([]map[string]string{messages[0]}, page...)
			}
			next := ""
			if at+2 < len(messages) {
				next = fmt.Sprint(at + 2)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "messages": page, "has_more": next != "",
				"response_metadata": map[string]any{"next_cursor": next}})
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	return newPlatform(t, srv.URL, open(), &recorder{})
}

func newPlatform(t *testing.T, srv string, policy messaging.AccessPolicy, rec *recorder) messaging.Platform {
	t.Helper()
	p, err := Factory(Deps{APIURL: srv + "/api/"})(messaging.Config{
		Settings: map[string]any{"botToken": "xoxb-1", "signingSecret": "sig"}, AccessPolicy: policy,
	}, rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	return p
}

func received(t *testing.T, p messaging.Platform, fields string) messaging.Inbound {
	t.Helper()
	rec := p.(*Platform).ev.(*recorder)
	before := len(rec.messages)
	call(p, `{"event":{"type":"message","user":"U1","text":"hi",`+fields+`}}`, "sig", time.Now())
	if len(rec.messages) != before+1 {
		t.Fatalf("not received: %s (blocked %+v)", fields, rec.blocked)
	}
	return rec.messages[before]
}

func TestThreadsAreChatsOfTheirOwn(t *testing.T) {
	var posts []url.Values
	p := threadSlack(t, &posts, []map[string]string{{"user": "U2", "text": "opening", "ts": "1.1"}})
	for _, c := range []struct{ name, fields, chat string }{
		{"channel", `"channel":"C1","channel_type":"channel","ts":"5.5"`, "C1"},
		{"thread", `"channel":"C1","channel_type":"channel","ts":"5.6","thread_ts":"1.1"`, "C1:thread:1.1"},
		{"message the thread hangs on", `"channel":"C1","channel_type":"channel","ts":"1.1","thread_ts":"1.1"`, "C1"},
		{"direct message", `"channel":"D1","channel_type":"im","ts":"5.7"`, "D1"},
	} {
		in := received(t, p, c.fields)
		if in.ChatID != c.chat {
			t.Errorf("%s: chat %s, want %s", c.name, in.ChatID, c.chat)
		}
		if in.IsGroup && (in.ChannelID != "C1" || in.GroupID != "C1") {
			t.Errorf("%s: channel %s, group %s", c.name, in.ChannelID, in.GroupID)
		}
		if inThread := strings.Contains(c.chat, "thread"); inThread != (len(in.ChannelContext) > 0) {
			t.Errorf("%s: context %+v", c.name, in.ChannelContext)
		}
	}
}

func TestRepliesGoToTheThread(t *testing.T) {
	var posts []url.Values
	p := threadSlack(t, &posts, nil)
	ctx := context.Background()
	question := messaging.Interaction{Body: []messaging.Block{{Text: "Sure?"}}, Options: []messaging.InteractionOption{{ID: "0", Label: "Yes"}, {ID: "1", Label: "No"}}}
	for _, c := range []struct{ chat, thread string }{{"C1", ""}, {"C1:thread:1.1", "1.1"}} {
		posts = nil
		if _, err := p.SendMessage(ctx, c.chat, "hello", messaging.SendOptions{}); err != nil {
			t.Fatal(err)
		}
		ref, err := p.(messaging.Interactor).SendInteraction(ctx, c.chat, question)
		if err != nil {
			t.Fatal(err)
		}
		for _, post := range posts {
			if post.Get("channel") != "C1" || post.Get("thread_ts") != c.thread {
				t.Errorf("%s: posted %v", c.chat, post)
			}
		}
		if err := p.(messaging.Interactor).DeleteInteraction(ctx, c.chat, ref); err != nil || posts[2].Get("channel") != "C1" {
			t.Errorf("%s: delete %v %v", c.chat, err, posts)
		}
		// Slack also names a thread on a channel message once one hangs on it.
		container := `{"message_ts":"9.9","thread_ts":"9.9"}`
		if c.thread != "" {
			container = `{"message_ts":"9.9","thread_ts":"` + c.thread + `"}`
		}
		payload := `{"type":"block_actions","user":{"id":"U2"},"channel":{"id":"C1"},"container":` + container + `,"actions":[{"action_id":"opt:1"}]}`
		call(p, "payload="+url.QueryEscape(payload), "sig", time.Now())
		answers := p.(*Platform).ev.(*recorder).answers
		if a := answers[len(answers)-1]; a.ChatID != c.chat || a.Actor.GroupID != "C1" || a.Actor.ChannelID != "C1" {
			t.Errorf("%s: answer %+v", c.chat, a)
		}
	}
}

func TestThreadHistory(t *testing.T) {
	const fields = `"channel":"C1","channel_type":"channel","ts":"90.0","thread_ts":"1.1"`
	messages := []map[string]string{{"user": "UBOT", "text": "report", "ts": "1.1"}}
	for i := range 30 {
		messages = append(messages, map[string]string{"user": "U1", "text": fmt.Sprint("reply ", i), "ts": fmt.Sprintf("%d.0", i+2)})
	}
	var posts []url.Values
	got := received(t, threadSlack(t, &posts, messages), fields).ChannelContext
	if len(got) != historyLimit || got[0] != (messaging.ContextEntry{Author: "<@UBOT>", Content: "report", Mine: true}) ||
		got[1].Content != "reply 11" || got[historyLimit-1] != (messaging.ContextEntry{Author: "<@U1>", Content: "reply 29"}) {
		t.Fatalf("%d entries: %+v", len(got), got)
	}
	// Without the permission to read history the message still arrives.
	if in := received(t, threadSlack(t, &posts, nil), fields); in.ChatID != "C1:thread:1.1" || in.ChannelContext != nil {
		t.Fatalf("%+v", in)
	}
}

func TestChannelRulesHoldInThreads(t *testing.T) {
	policy := messaging.NormalizeAccessPolicy("slack", map[string]any{"schemaVersion": 3.0, "sharedPolicy": "allowlist",
		"sharedSpaceRules": []any{map[string]any{"scope": "chat", "value": "C1"}, map[string]any{"scope": "channel", "value": "C1"}}})
	var posts []url.Values
	srv := fakeSlack(t, &posts)
	defer srv.Close()
	rec := &recorder{}
	p := newPlatform(t, srv.URL, policy, rec)
	call(p, `{"event":{"type":"app_mention","channel":"C2","user":"U1","text":"<@UBOT> hi","ts":"5.5","thread_ts":"1.1"}}`, "sig", time.Now())
	if len(rec.messages) != 0 || len(rec.blocked) != 1 || rec.blocked[0].ChatID != "C2" {
		t.Fatalf("other channel: %+v %+v", rec.messages, rec.blocked)
	}
	call(p, `{"event":{"type":"app_mention","channel":"C1","user":"U1","text":"<@UBOT> hi","ts":"5.6","thread_ts":"1.1"}}`, "sig", time.Now())
	if len(rec.messages) != 1 || rec.messages[0].ChatID != "C1:thread:1.1" {
		t.Fatalf("allowed channel: %+v %+v", rec.messages, rec.blocked)
	}
}
