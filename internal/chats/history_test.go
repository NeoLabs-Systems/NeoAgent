package chats

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"
)

// A chat reads oldest first, merges what was said on calls with the messages
// of its platform and pages backwards with the cursor the previous page
// returned.
func TestChatHistoryOrderMergeAndPaging(t *testing.T) {
	f := newFixture(t)
	db := f.db
	for _, statement := range []string{
		// Both stored time formats, and a tie between the two tables.
		`INSERT INTO conversations (id, user_id, agent_id, platform, platform_chat_id, title) VALUES ('sam', 1, 'a1', 'telegram', '77', 'telegram — Sam')`,
		`INSERT INTO conversation_history (user_id, agent_id, conversation_id, role, content, created_at) VALUES
			(1, 'a1', 'sam', 'user', 'one', '2026-01-01 10:00:00'),
			(1, 'a1', 'sam', 'assistant', 'three', '2026-01-01 10:02:00'),
			(1, 'a1', 'sam', 'user', 'five', '2026-01-01 10:04:00')`,
		`INSERT INTO messages (user_id, agent_id, role, content, platform, platform_chat_id, metadata, created_at) VALUES
			(1, 'a1', 'user', 'two', 'telegram', '77', '{"senderName":"Sam"}', '2026-01-01T10:01:00.000Z'),
			(1, 'a1', 'user', 'four', 'telegram', '77', NULL, '2026-01-01 10:02:00')`,
	} {
		if _, err := db.W.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	type page struct {
		Messages            []map[string]any `json:"messages"`
		HasMore             bool             `json:"hasMore"`
		NextBeforeCreatedAt string           `json:"nextBeforeCreatedAt"`
		NextBeforeSource    string           `json:"nextBeforeSource"`
		NextBeforeID        string           `json:"nextBeforeId"`
	}
	get := func(params url.Values) (p page, contents []string) {
		params.Set("conversationId", "sam")
		code, body := f.call(t, 1, "GET", "/api/agents/chat-history?"+params.Encode(), "")
		if code != http.StatusOK {
			t.Fatalf("status %d: %s", code, body)
		}
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			t.Fatal(err)
		}
		for _, m := range p.Messages {
			contents = append(contents, m["content"].(string))
		}
		return p, contents
	}

	var pages [][]string
	params := url.Values{"limit": {"2"}}
	for range 3 {
		p, contents := get(params)
		pages = append(pages, contents)
		if p.HasMore != (len(pages) < 3) {
			t.Fatalf("page %d: hasMore = %v", len(pages), p.HasMore)
		}
		params = url.Values{"limit": {"2"}, "beforeCreatedAt": {p.NextBeforeCreatedAt},
			"beforeSource": {p.NextBeforeSource}, "beforeId": {p.NextBeforeID}}
	}
	want := [][]string{{"four", "five"}, {"two", "three"}, {"one"}}
	if !slices.EqualFunc(pages, want, slices.Equal[[]string]) {
		t.Fatalf("pages = %v, want %v", pages, want)
	}
	all, _ := get(url.Values{})
	if m := all.Messages[1]; m["platform"] != "telegram" || m["sender_name"] != "Sam" || m["history_source"] != "message" {
		t.Fatalf("telegram message = %v", m)
	}
	// The cursor is a string in JSON, but the tables use integer IDs. Make
	// the last digit roll over during a burst in one second and page through it.
	for i := 0; i < 12; i++ {
		_, err := db.W.Exec(`INSERT INTO conversation_history (user_id, agent_id, conversation_id, role, content, created_at)
            VALUES (1, 'a1', 'sam', 'user', ?, '2026-01-02 12:30:01')`, fmt.Sprint(i))
		if err != nil {
			t.Fatal(err)
		}
	}
	params = url.Values{"limit": {"3"}}
	for _, want := range [][]string{{"9", "10", "11"}, {"6", "7", "8"}, {"3", "4", "5"}, {"0", "1", "2"}} {
		p, got := get(params)
		if !slices.Equal(got, want) {
			t.Fatalf("same-second page: got %q, want %q", got, want)
		}
		params = url.Values{"limit": {"3"}, "beforeCreatedAt": {p.NextBeforeCreatedAt},
			"beforeSource": {p.NextBeforeSource}, "beforeId": {p.NextBeforeID}}
	}

	params.Set("beforeId", "not-a-row-id")
	if code, body := f.call(t, 1, "GET", "/api/agents/chat-history?"+params.Encode(), ""); code != http.StatusBadRequest || body != `{"error":"Invalid message cursor"}` {
		t.Fatalf("malformed cursor: %d %s", code, body)
	}
}
