package chats

import (
	"context"
	"time"
)

// ChangedEvent tells the user's apps which chats changed, in full, and which
// are gone.
const ChangedEvent = "chats:changed"

// refreshDelay gathers the changes of one moment (a run that ends, its reply,
// its question) into one event.
const refreshDelay = 50 * time.Millisecond

// Refresh tells the user's apps what changed in their list of chats, if
// anything did. Callers only say that something happened: the list itself is
// read from the database and the engine, so no event has to be right.
func (s *Service) Refresh(userID int64) {
	if s.Emit == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.queued[userID] {
		return
	}
	if s.queued == nil {
		s.queued = map[int64]bool{}
	}
	s.queued[userID] = true
	time.AfterFunc(refreshDelay, func() { s.publish(userID) })
}

func (s *Service) publish(userID int64) {
	s.publishing.Lock()
	defer s.publishing.Unlock()
	s.mu.Lock()
	delete(s.queued, userID)
	s.mu.Unlock()
	list, err := s.query(context.Background(), userID, "")
	if err != nil {
		s.Log.Warn("Could not read the chats", "error", err)
		return
	}
	before := s.shown[userID]
	now := make(map[string]Chat, len(list))
	changed := []Chat{}
	for _, c := range list {
		now[c.ID] = c
		if before[c.ID] != c {
			changed = append(changed, c)
		}
	}
	if s.shown == nil {
		s.shown = map[int64]map[string]Chat{}
	}
	s.shown[userID] = now
	if len(changed) > 0 {
		s.changed(userID, changed, []string{})
	}
}

// gone tells the user's apps that a chat was deleted.
func (s *Service) gone(userID int64, id string) {
	s.publishing.Lock()
	defer s.publishing.Unlock()
	delete(s.shown[userID], id)
	s.changed(userID, []Chat{}, []string{id})
}

func (s *Service) changed(userID int64, chats []Chat, deleted []string) {
	if s.Emit != nil {
		s.Emit(userID, ChangedEvent, map[string]any{"chats": chats, "deleted": deleted})
	}
}
