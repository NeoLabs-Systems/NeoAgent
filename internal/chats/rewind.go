package chats

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// RewoundEvent tells the user's apps that a chat went back to an earlier
// message, so what they show of it is outdated.
const RewoundEvent = "chat:rewound"

// Rewind takes a message of the user and everything after it out of a chat, so
// they can say it differently. A message is known by its id in the history or
// by the one the app gave it. Work it started is stopped; what was done by then
// stays done, and stays in the run log.
func (s *Service) Rewind(ctx context.Context, userID int64, id string, historyID int64, messageID string) (Chat, error) {
	if _, err := s.own(ctx, userID, id); err != nil {
		return Chat{}, err
	}
	var from int64
	var written string
	err := s.DB.R.QueryRowContext(ctx, `SELECT h.id, h.created_at FROM conversation_history h WHERE `+ofChat+` AND h.role = 'user'
		AND (h.id = @historyId OR @messageId != '' AND json_extract(h.metadata, '$.messageId') = @messageId) ORDER BY h.id LIMIT 1`,
		sql.Named("userId", userID), sql.Named("chatId", id), sql.Named("historyId", historyID), sql.Named("messageId", messageID)).Scan(&from, &written)
	if errors.Is(err, sql.ErrNoRows) {
		return Chat{}, errNoMessage
	}
	if err != nil {
		return Chat{}, err
	}
	since, err := time.Parse(time.DateTime, written)
	if err != nil {
		return Chat{}, err
	}
	if s.Runs != nil {
		s.Runs.StopSince(ctx, userID, id, since)
	}
	// The transcript goes last: as long as the message is in it, a call that
	// failed halfway can be repeated.
	if err := s.Context.RewindConversation(ctx, id, since); err != nil {
		return Chat{}, err
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM conversation_history AS h WHERE `+ofChat+` AND h.id >= @from`,
			sql.Named("userId", userID), sql.Named("chatId", id), sql.Named("from", from)); err != nil {
			return err
		}
		// A chat named after its first message is named again after the new one.
		_, err := tx.ExecContext(ctx, `UPDATE conversations SET title = '' WHERE id = ? AND title_set = 0
			AND NOT EXISTS (SELECT 1 FROM conversation_history h WHERE h.conversation_id = conversations.id AND h.role = 'user')`, id)
		return err
	})
	if err != nil {
		return Chat{}, err
	}
	if s.Emit != nil {
		s.Emit(userID, RewoundEvent, map[string]any{"conversationId": id})
	}
	s.Refresh(userID)
	return s.Chat(ctx, userID, id)
}
