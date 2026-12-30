package library

import (
	"cmp"
	"context"
	"slices"
)

// SharedPage is an app an agent runs on a computer and has given an address.
type SharedPage struct {
	ID, Title, URL, AgentID, Device string
	CreatedAt                       string // as SQLite writes it
}

// Pages are the pages agents share. There are few of them, so List gives all.
type Pages struct {
	List func(ctx context.Context, userID int64) ([]SharedPage, error)
}

// Items implements Source.
func (s Pages) Items(ctx context.Context, q Query) ([]Item, error) {
	if q.Kind != "" && q.Kind != Link || q.ChatID != "" {
		return nil, nil
	}
	pages, err := s.List(ctx, q.UserID)
	if err != nil {
		return nil, err
	}
	items := []Item{}
	for _, p := range pages {
		item := Item{ID: "page:" + p.ID, Type: "page", Kind: Link, Title: p.Title, URL: p.URL, AgentID: p.AgentID, Device: p.Device, At: fromSQL(p.CreatedAt), Key: "page:" + p.ID}
		if (q.AgentID == "" || q.AgentID == p.AgentID) && (q.Device == "" || q.Device == p.Device) && q.After.precedes(item) && matches(q.Text, p.Title, p.URL) {
			items = append(items, item)
		}
	}
	slices.SortFunc(items, func(a, b Item) int { return cmp.Or(cmp.Compare(b.At, a.At), cmp.Compare(b.Key, a.Key)) })
	return items, nil
}
