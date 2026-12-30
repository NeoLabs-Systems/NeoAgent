package memory

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
)

var testNames = strings.Fields(`Alder Basil Cedar Dahlia Elm Fennel Ginger Hazel Iris Jasmine
	Kale Laurel Maple Nettle Olive Poppy Quince Rowan Sage Thyme
	Umber Violet Willow Yarrow Zinnia Aster Briar Clover Daisy Fern`)

// The brief is core memory first, then one memory a line within its budget,
// and it says how much more there is to find.
func TestBriefKeepsWholeLinesAndPointsAtTheRest(t *testing.T) {
	mm, _, _ := newTestMemory(t)
	ctx := context.Background()
	home := "a third-floor flat in Maxvorstadt, Munich, " + strings.Repeat("close to the university, the museums and the old botanical garden, ", 4)
	for _, core := range [][2]string{{"name", "Neo"}, {"home", home}, {"active_context", "drafting release notes"}, {"ai_personality", "dry humour"}} {
		if err := mm.UpdateCore(ctx, 1, "main", core[0], core[1]); err != nil {
			t.Fatal(err)
		}
	}
	var saved []string
	for i, name := range testNames {
		text := name + " keeps the long notes on reviews, budgets, decisions, open questions and contacts, and each of them reads like a full paragraph."
		if _, err := mm.SaveMemory(ctx, 1, text, []string{"identity", "projects"}[i%2], 5, SaveOptions{AgentID: "main"}); err != nil {
			t.Fatal(err)
		}
		saved = append(saved, text)
	}

	brief, err := mm.Brief(ctx, 1, "main")
	if err != nil {
		t.Fatal(err)
	}
	core := brief.Lines[:2]
	if !slices.Contains(core, "name: Neo") {
		t.Fatalf("core memory does not lead the brief: %q", brief.Lines)
	}
	if cut := core[slices.IndexFunc(core, func(l string) bool { return strings.HasPrefix(l, "home: ") })]; jsx.Len(cut) != briefLineMax ||
		!strings.HasSuffix(cut, "…") || !strings.HasPrefix("home: "+home, strings.TrimSuffix(cut, "…")) {
		t.Fatalf("a long core value was not cut to one marked line: %q", cut)
	}
	used := jsx.Len(core[0]) + jsx.Len(core[1])
	for _, line := range brief.Lines[2:] {
		if !slices.Contains(saved, line) {
			t.Fatalf("a line is not a whole memory: %q", line)
		}
		used += jsx.Len(line)
	}
	if used > briefBudget || len(brief.IDs) == len(saved) || len(brief.IDs) != len(brief.Lines)-2 {
		t.Fatalf("%d chars in %d lines for %d of %d memories", used, len(brief.Lines), len(brief.IDs), len(saved))
	}
	if brief.Hidden != len(saved)-len(brief.IDs) {
		t.Fatalf("%d hidden, want %d", brief.Hidden, len(saved)-len(brief.IDs))
	}

	text, err := mm.BuildContext(ctx, 1, ContextOptions{AgentID: "main"})
	if err != nil {
		t.Fatal(err)
	}
	want := "## What you know about them\n- " + strings.Join(brief.Lines, "\n- ") +
		fmt.Sprintf("\n\nThat's the short version: %d more memories aren't shown here. memory_recall finds them by name or topic.", brief.Hidden)
	if text != want {
		t.Fatalf("context\n got  %q\n want %q", text, want)
	}
	if shared, _ := mm.BuildContext(ctx, 1, ContextOptions{AgentID: "main", Audience: "shared"}); shared != "" {
		t.Fatalf("a shared audience got the owner's brief: %q", shared)
	}
}

// A flood of what is going on does not push out who someone is.
func TestProfileKeepsBothKinds(t *testing.T) {
	mm, _, _ := newTestMemory(t)
	ctx := context.Background()
	for _, first := range testNames[:10] {
		for _, second := range testNames[10:20] {
			text := first + " " + second + " runs the weekly supply review for the northern depot."
			if _, err := mm.SaveMemory(ctx, 1, text, "projects", 9, SaveOptions{AgentID: "main"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := mm.SaveMemory(ctx, 1, "Neo is allergic to penicillin.", "identity", 5, SaveOptions{AgentID: "main"}); err != nil {
		t.Fatal(err)
	}
	profile, err := mm.UserProfile(ctx, 1, "main", 30)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(profile.Static, []string{"Neo is allergic to penicillin."}) || len(profile.Dynamic) != 15 || len(profile.DynamicIDs) != 15 {
		t.Fatalf("static %q, %d dynamic", profile.Static, len(profile.Dynamic))
	}
}

// Other chats of the last three days that have a summary, newest first.
func TestRecentThreads(t *testing.T) {
	mm, _, _ := newTestMemory(t)
	ctx := context.Background()
	now := time.Now().UTC()
	for _, c := range []struct {
		id, title, platform, state string
		age                        time.Duration
	}{
		{"here", "", "web", `{"summary":"This very chat."}`, time.Minute},
		{"trip", "Lisbon trip", "web", `{"summary":"Booked flights to Lisbon.","open_commitments":["find a hotel","ask Max about the car","pack"]}`, 3 * time.Hour},
		{"blank", "", "web", `{"summary":""}`, time.Hour},
		{"work", "", "whatsapp", `{"summary":"Went over the release plan."}`, 26 * time.Hour},
		{"old", "", "web", `{"summary":"Long ago."}`, 5 * 24 * time.Hour},
	} {
		if _, err := mm.db.W.ExecContext(ctx, `INSERT INTO conversations (id, user_id, agent_id, title, platform, working_state_json, updated_at) VALUES (?, 1, 'main', ?, ?, ?, ?)`,
			c.id, c.title, c.platform, c.state, now.Add(-c.age).Format(time.DateTime)); err != nil {
			t.Fatal(err)
		}
	}
	threads, err := mm.RecentThreads(ctx, 1, "main", "here", 3)
	if err != nil {
		t.Fatal(err)
	}
	want := "- Lisbon trip, 3 hours ago: Booked flights to Lisbon. Still open: find a hotel; ask Max about the car\n" +
		"- whatsapp chat, yesterday: Went over the release plan."
	if got := ThreadLines(threads); got != want {
		t.Fatalf("threads\n got  %q\n want %q", got, want)
	}
}

// What a run sums up of a conversation is kept, unless the conversation was
// cleared while it did.
func TestClearedConversationTakesNoLateSummary(t *testing.T) {
	mm, _, _ := newTestMemory(t)
	ctx := context.Background()
	id, err := mm.EnsureConversation(ctx, 1, ConversationParams{Platform: "telegram", PlatformChatID: "1", AgentID: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mm.db.W.ExecContext(ctx, `INSERT INTO conversation_messages (conversation_id, run_id, role, content) VALUES (?, 'run-1', 'user', 'Book Lisbon')`, id); err != nil {
		t.Fatal(err)
	}
	summary := func() any {
		t.Helper()
		if err := mm.UpdateConversationState(ctx, id, "run-1", jsx.O("summary", "Booking Lisbon.")); err != nil {
			t.Fatal(err)
		}
		state, err := mm.ConversationState(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return state.Value("summary")
	}
	if got := summary(); got != "Booking Lisbon." {
		t.Fatalf("summary = %v", got)
	}
	if err := mm.ClearConversation(ctx, id); err != nil {
		t.Fatal(err)
	}
	if got := summary(); !jsx.Nullish(got) {
		t.Fatalf("the cleared conversation got %v back", got)
	}
}

// Going back to a message leaves what was said before it, also in the second it
// was written, and nothing that was derived from the rest.
func TestRewindConversation(t *testing.T) {
	mm, _, _ := newTestMemory(t)
	ctx := context.Background()
	id, err := mm.EnsureConversation(ctx, 1, ConversationParams{Platform: "web", PlatformChatID: "1", AgentID: "main"})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range [][3]string{{"user", "Plan a trip", "10:00:01"}, {"assistant", "Where to?", "10:00:05"}, {"user", "Rome", "10:00:05"},
		{"assistant", "Booked", "10:00:09"}, {"user", "Thanks", "10:01:00"}} {
		if _, err := mm.db.W.ExecContext(ctx, `INSERT INTO conversation_messages (conversation_id, role, content, created_at) VALUES (?, ?, ?, '2026-12-30 ' || ?)`,
			id, m[0], m[1], m[2]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := mm.db.W.ExecContext(ctx, `UPDATE conversations SET summary = 'Older.', working_state_json = '{"summary":"Rome is booked."}',
		last_verified_facts_json = '["Rome"]', task_ledger_json = '{}' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	left := func(second int) (messages, derived string) {
		t.Helper()
		if err := mm.RewindConversation(ctx, id, time.Date(2026, 12, 30, 10, 0, second, 0, time.UTC)); err != nil {
			t.Fatal(err)
		}
		if err := mm.db.R.QueryRowContext(ctx, `SELECT COALESCE((SELECT group_concat(content, '|' ORDER BY id) FROM conversation_messages WHERE conversation_id = c.id), ''),
			COALESCE(summary, '-') || COALESCE(working_state_json, '-') || COALESCE(last_verified_facts_json, '-') || COALESCE(task_ledger_json, '-')
			FROM conversations c WHERE id = ?`, id).Scan(&messages, &derived); err != nil {
			t.Fatal(err)
		}
		return messages, derived
	}
	if messages, derived := left(5); messages != "Plan a trip|Where to?" || derived != "Older.---" {
		t.Errorf("left %q and %q", messages, derived)
	}
	if messages, derived := left(1); messages != "" || derived != "----" {
		t.Errorf("at the start: %q and %q", messages, derived)
	}
}
