package chats

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
)

// What a chat's labels may be, and how much of the chat is read for them.
const (
	labelWords    = 6
	labelTags     = 3
	labelMessages = 6
	labelExcerpt  = 1000
	labelTimeout  = time.Minute
)

// Question is what a chat asks the model about itself.
type Question struct {
	UserID  int64
	AgentID string
	// RunID is the run whose message led to it, which the usage counts for. What
	// the user wrote before its run started has none.
	RunID          string
	System, Prompt string
}

// labels are the name and the tags a model gave a chat.
type labels struct {
	title string
	tags  []string
}

// label has a chat named and tagged behind the user's work, once: a chat
// without tags has not been labelled. Every message is another chance, for a
// chat that had no subject yet or a model that did not answer.
func (s *Service) label(e Entry) {
	if s.Infer == nil || s.Behind == nil {
		return
	}
	_ = s.Behind("chat-labels:"+e.ChatID, func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, labelTimeout)
		defer cancel()
		return s.labelNow(ctx, e)
	})
}

func (s *Service) labelNow(ctx context.Context, e Entry) error {
	var agentID, title string
	var due bool
	err := s.DB.R.QueryRowContext(ctx, `SELECT COALESCE(c.agent_id, ''), COALESCE(c.title, ''), c.tags_json IS NULL AND `+inApp+`
		FROM conversations c WHERE c.id = ? AND c.user_id = ?`, e.ChatID, e.UserID).Scan(&agentID, &title, &due)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !due {
		return nil
	}
	if err != nil {
		return err
	}
	recent, err := s.Recent(ctx, e.UserID, e.ChatID, labelMessages)
	if err != nil {
		return err
	}
	for _, m := range recent {
		m["content"] = cut(m["content"].(string), labelExcerpt)
	}
	messages, err := json.Marshal(recent)
	if err != nil {
		return err
	}
	answer, err := s.Infer(ctx, Question{UserID: e.UserID, AgentID: agentID, RunID: e.RunID, Prompt: "Messages:\n" + string(messages),
		System: prompts.Render("runtime/chat_labels.md", map[string]string{"words": strconv.Itoa(labelWords), "tags": strconv.Itoa(labelTags)})})
	if err != nil {
		return err
	}
	found := readLabels(answer)
	if found.title == "" {
		return nil
	}
	tags, err := json.Marshal(found.tags)
	if err != nil {
		return err
	}
	// Only if the chat is still the one that was read: it can have been
	// renamed or emptied meanwhile.
	_, err = s.DB.W.ExecContext(ctx, `UPDATE conversations SET title = CASE title_set WHEN 1 THEN title ELSE ? END, tags_json = ?
		WHERE id = ? AND tags_json IS NULL AND COALESCE(title, '') = ?`, found.title, string(tags), e.ChatID, title)
	s.Refresh(e.UserID)
	return err
}

// readLabels takes the labels out of a model's answer and holds them to their
// limits.
func readLabels(answer map[string]any) labels {
	title, _ := answer["title"].(string)
	title = strings.Trim(strings.TrimSpace(title), `"'.`)
	if words := strings.Fields(title); len(words) > labelWords {
		title = strings.Join(words[:labelWords], " ") + "…"
	}
	found := labels{title: cleanTitle(title), tags: []string{}}
	list, _ := answer["tags"].([]any)
	for _, item := range list {
		tag, _ := item.(string)
		tag = cleanTitle(strings.ToLower(strings.TrimLeft(strings.TrimSpace(tag), "#")))
		if tag != "" && len(found.tags) < labelTags && !slices.Contains(found.tags, tag) {
			found.tags = append(found.tags, tag)
		}
	}
	return found
}
