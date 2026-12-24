package surfaces

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// The asking guard turns a question down when what the person did with the
// agent's earlier questions says it is not needed:
//
//   - the same question was answered in this conversation recently, and the
//     conversation was not cleared since: the answer is handed back instead;
//   - the person took the agent's own suggestion the last few times it asked:
//     the agent decides with its suggestion and says what it chose.
//
// It reads only stored answers, so it changes as soon as the person answers
// differently, and costs no model call.
const (
	repeatWindow  = 24 * time.Hour
	keptStreakLen = 3
)

func (s *Service) admit(ctx context.Context, a Ask, sig string) (string, error) {
	place, args := `conversation_id = ? AND EXISTS (SELECT 1 FROM conversation_messages m
		WHERE m.conversation_id = ui_surfaces.conversation_id AND m.run_id = ui_surfaces.run_id)`, []any{a.ConversationID}
	if a.ConversationID == "" {
		place, args = "platform = ? AND chat_id = ?", []any{a.Platform, a.ChatID}
	}
	var earlier sql.NullString
	err := s.DB.R.QueryRowContext(ctx, `SELECT answer_text FROM ui_surfaces WHERE user_id = ? AND COALESCE(agent_id, '') = ? AND signature = ?
		AND status = 'answered' AND answered_at >= ? AND `+place+` ORDER BY answered_at DESC LIMIT 1`,
		append([]any{a.UserID, a.AgentID, sig, sinceTime(s.now().Add(-repeatWindow))}, args...)...).Scan(&earlier)
	switch {
	case err == nil && earlier.String != "":
		return fmt.Sprintf("You asked this already in this conversation, and the user answered: %q. Go on with that answer.", earlier.String), nil
	case err != nil && !errors.Is(err, sql.ErrNoRows):
		return "", err
	}
	rows, err := s.DB.R.QueryContext(ctx, `SELECT kept_default FROM ui_surfaces WHERE user_id = ? AND COALESCE(agent_id, '') = ?
		AND status IN ('answered', 'superseded') AND kept_default IS NOT NULL ORDER BY answered_at DESC LIMIT ?`, a.UserID, a.AgentID, keptStreakLen)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	streak := 0
	for rows.Next() {
		var kept int
		if err := rows.Scan(&kept); err != nil {
			return "", err
		}
		if kept != 1 {
			return "", rows.Err()
		}
		streak++
	}
	if streak < keptStreakLen {
		return "", rows.Err()
	}
	return fmt.Sprintf("The user took your suggested answer the last %d times you asked. Decide this one yourself with the answer you would have suggested, "+
		"tell them what you chose, and carry on. If a wrong choice here would be costly or cannot be undone, ask in your reply instead.", keptStreakLen), nil
}
