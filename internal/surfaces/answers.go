package surfaces

import (
	"context"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

// Answered is a surface answered in the app: the person's message for the
// run it starts, and what to store with it.
type Answered struct {
	Text     string
	Metadata map[string]any
}

func answerMetadata(r *record, a a2ui.Answer) map[string]any {
	return map[string]any{"a2ui": map[string]any{"surfaceId": r.ID, "action": a.Action}}
}

// Answer takes an action the app's renderer sent for one of the user's open
// surfaces, with the surface's data model.
func (s *Service) Answer(ctx context.Context, userID int64, message any, dataModel map[string]any) (Answered, error) {
	action, err := a2ui.ParseAction(message)
	if err != nil {
		return Answered{}, err
	}
	r := s.openByID(ctx, userID, action.SurfaceID)
	if r == nil {
		return Answered{}, ErrClosed
	}
	// A question asked in a chat is answered there; its run goes on there.
	if r.Channel != ChannelWeb {
		return Answered{}, ErrElsewhere
	}
	form, err := r.Surface.Project()
	if err != nil {
		return Answered{}, err
	}
	answer, err := form.Received(action, dataModel)
	if err != nil {
		return Answered{}, err
	}
	if !s.resolve(ctx, r, "answered", answer.Text, form.KeptSuggestion(answer)) {
		return Answered{}, ErrClosed
	}
	return Answered{Text: answer.Text, Metadata: answerMetadata(r, answer)}, nil
}

// PassOver closes the open surfaces of a conversation the person wrote in
// instead of answering them.
func (s *Service) PassOver(ctx context.Context, userID int64, agentID, conversationID string) {
	if conversationID == "" {
		return
	}
	s.supersedeOpen(ctx, userID, agentID, conversationID, "", "")
}

// supersedeOpen passes over the questions open in a conversation or chat.
func (s *Service) supersedeOpen(ctx context.Context, userID int64, agentID, conversationID, platform, chatID string) {
	where, args := "user_id = ? AND COALESCE(agent_id, '') = ? AND conversation_id = ?", []any{userID, agentID, conversationID}
	if platform != "" && chatID != "" {
		where, args = "user_id = ? AND COALESCE(agent_id, '') = ? AND platform = ? AND chat_id = ?", []any{userID, agentID, platform, chatID}
	} else if conversationID == "" {
		return
	}
	rows, err := s.DB.R.QueryContext(ctx, `SELECT `+recordColumns+` FROM ui_surfaces WHERE status = 'open' AND `+where, args...)
	if err != nil {
		s.log().Warn("Could not read open surfaces", "error", err)
		return
	}
	var open []*record
	for rows.Next() {
		if r, err := scanRecord(rows); err == nil {
			open = append(open, r)
		}
	}
	_ = rows.Close()
	notKept := false
	for _, r := range open {
		s.resolve(ctx, r, "superseded", "", &notKept)
	}
}

// resolve closes a surface and lets everything showing it know: the chat
// interaction is taken down, the app's copy marked answered.
func (s *Service) resolve(ctx context.Context, r *record, status, answer string, kept *bool) bool {
	if !s.close(ctx, r.ID, status, answer, kept) {
		return false
	}
	s.cancelSettle(r.ID)
	if r.Platform != "" && r.Ref.MessageID != "" && s.Messenger != nil {
		go func() {
			if err := s.Messenger.DeleteInteraction(context.Background(), r.UserID, r.AgentID, r.Platform, r.ChatID, r.Ref); err != nil {
				s.log().Warn("Could not take an answered question down", "platform", r.Platform, "error", err)
			}
		}()
	}
	state := map[string]any{"status": status, "answer": nullable(answer), "at": s.now().UTC().Format(time.RFC3339)}
	if r.RunID != "" {
		s.markInHistory(ctx, r, marshal(state))
	}
	if s.Emitter != nil {
		s.Emitter.EmitToUser(r.UserID, ResolvedEvent, map[string]any{"surfaceId": r.ID, "conversationId": nullable(r.ConversationID),
			"runId": nullable(r.RunID), "state": state})
	}
	return true
}

// mayAnswer: in a chat, the person the agent asked, or the account holder.
func mayAnswer(r *record, sender string, accountHolder bool) bool {
	return r.AskedOf == "" || accountHolder || sender == r.AskedOf
}

// HandleResponse takes a button press or vote on one of the open questions.
func (s *Service) HandleResponse(userID int64, agentID string, resp messaging.InteractionResponse) bool {
	ctx := context.Background()
	r := s.openByRef(ctx, userID, agentID, resp.Platform, resp.ChatID, resp.MessageID)
	if r == nil {
		return false
	}
	if !mayAnswer(r, resp.Actor.Sender, resp.Actor.IsAccountHolder) {
		return true
	}
	if resp.Pending && s.SettleDelay > 0 {
		s.settle(r.ID, func() { s.pick(r, resp) })
		return true
	}
	s.pick(r, resp)
	return true
}

func (s *Service) pick(r *record, resp messaging.InteractionResponse) {
	ctx := context.Background()
	form, err := r.Surface.Project()
	if err != nil {
		return
	}
	choice, ok := form.Choice()
	if !ok {
		return
	}
	values := make([]string, 0, len(resp.Choices))
	for _, id := range resp.Choices {
		i, err := strconv.Atoi(id)
		if err != nil || i < 0 || i >= len(choice.Options) {
			return
		}
		values = append(values, choice.Options[i].Value)
	}
	answer, err := form.Pick(choice, values, s.now())
	if err != nil {
		s.log().Warn("A chat answer does not fit its question", "surface", r.ID, "error", err)
		return
	}
	if !s.resolve(ctx, r, "answered", answer.Text, form.KeptSuggestion(answer)) || s.Messenger == nil {
		return
	}
	actor := resp.Actor
	s.Messenger.Ingest(r.UserID, r.AgentID, r.Platform, messaging.Inbound{
		Platform: r.Platform, ChatID: r.ChatID, MessageID: "a2ui:" + r.ID, Sender: actor.Sender, SenderName: actor.SenderName,
		SenderUsername: actor.SenderUsername, Content: answer.Text, IsGroup: actor.IsGroup, GroupID: actor.GroupID, ChannelID: actor.ChannelID,
		GuildID: actor.GuildID, RoleIDs: actor.RoleIDs, Timestamp: s.now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Metadata: mergeMetadata(actor.Metadata, answerMetadata(r, answer)),
	})
}

// HandleInbound sees a message in a chat with an open question. A message
// from the person asked answers it: a typed option counts as picking it,
// anything else is their answer in their own words. The question is taken
// down either way and the message goes on to the agent.
func (s *Service) HandleInbound(userID int64, agentID, platform string, in *messaging.Inbound) bool {
	ctx := context.Background()
	r := s.openInChat(ctx, userID, agentID, platform, in.ChatID)
	if r == nil || !mayAnswer(r, in.Sender, false) {
		return false
	}
	form, err := r.Surface.Project()
	if err != nil {
		return false
	}
	text := in.Content
	notKept := false
	kept := &notKept
	meta := map[string]any{"a2ui": map[string]any{"surfaceId": r.ID, "typed": true}}
	if choice, ok := form.Choice(); ok {
		if picked := interactionFor(form).MatchReply(in.Content, r.Ref.Numbered); picked != nil {
			values := make([]string, len(picked))
			for i, id := range picked {
				n, _ := strconv.Atoi(id)
				values[i] = choice.Options[n].Value
			}
			if answer, err := form.Pick(choice, values, s.now()); err == nil {
				text, kept, meta = answer.Text, form.KeptSuggestion(answer), answerMetadata(r, answer)
			}
		}
	}
	if !s.resolve(ctx, r, "answered", text, kept) {
		return false
	}
	in.Content = text
	in.Metadata = mergeMetadata(in.Metadata, meta)
	return false
}

// settle runs fn once a selection has stayed unchanged for SettleDelay; a
// newer selection replaces it.
func (s *Service) settle(id string, fn func()) {
	s.settleAfter(id, fn, time.AfterFunc)
}

func (s *Service) settleAfter(id string, fn func(), after func(time.Duration, func()) *time.Timer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.settling == nil {
		s.settling = map[string]*time.Timer{}
	}
	if t := s.settling[id]; t != nil {
		t.Stop()
	}
	// Stop does not wait for a callback that was already dispatched.
	// Only the timer that still owns this question may deliver a choice.
	var timer *time.Timer
	timer = after(s.SettleDelay, func() {
		s.mu.Lock()
		if s.settling[id] != timer {
			s.mu.Unlock()
			return
		}
		delete(s.settling, id)
		s.mu.Unlock()
		fn()
	})
	s.settling[id] = timer
}

func (s *Service) cancelSettle(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := s.settling[id]; t != nil {
		t.Stop()
		delete(s.settling, id)
	}
}

func mergeMetadata(base, extra map[string]any) map[string]any {
	out := make(map[string]any, len(base)+len(extra))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

// historyRows are where a run's question is kept for the app to show again:
// the web chat history, the conversation, and the chat messages.
var historyRows = []struct{ table, metadata, run string }{
	{"conversation_history", "metadata", "agent_run_id"},
	{"conversation_messages", "metadata_json", "run_id"},
	{"messages", "metadata", "run_id"},
}

// markInHistory records a surface's answer next to the stored question, so
// the app shows it answered after a reload.
func (s *Service) markInHistory(ctx context.Context, r *record, state string) {
	for _, h := range historyRows {
		query := `UPDATE ` + h.table + ` SET ` + h.metadata + ` = json_set(COALESCE(` + h.metadata + `, '{}'), '$.a2uiState', json(?))
			WHERE ` + h.run + ` = ? AND role = 'assistant' AND json_extract(` + h.metadata + `, '$.a2ui.createSurface.surfaceId') = ?`
		if _, err := s.DB.W.ExecContext(ctx, query, state, r.RunID, r.ID); err != nil {
			s.log().Warn("Could not mark a surface answered in history", "table", h.table, "surface", r.ID, "error", err)
		}
	}
}
