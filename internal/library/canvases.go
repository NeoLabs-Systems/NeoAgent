package library

import (
	"context"
	"encoding/json"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Canvases are the designs, parts and boards agents build beside the chat.
type Canvases struct {
	DB *dbx.DB
	// Pictures are the kinds of canvas whose result is a picture; that of any
	// other is a thing.
	Pictures []string
}

var canvasRows = `SELECT k.id, k.kind, k.title, k.updated_at, k.agent_id, k.picture, k.kind IN (SELECT value FROM json_each(?)),
	COALESCE((SELECT run_id FROM canvas_runs WHERE canvas_id = k.id LIMIT 1), ''), COALESCE(c.id, ''), ` + chatTitle("c") + `
	FROM canvases k LEFT JOIN conversations c ON c.id = k.conversation_id AND c.user_id = k.user_id`

// Items implements Source.
func (s Canvases) Items(ctx context.Context, q Query) ([]Item, error) {
	if q.Kind == Link || q.Device != "" {
		return nil, nil
	}
	pictures, err := json.Marshal(append([]string{}, s.Pictures...))
	if err != nil {
		return nil, err
	}
	c := conditions{args: []any{string(pictures)}}
	c.add("k.user_id = ? AND EXISTS (SELECT 1 FROM canvas_versions v WHERE v.canvas_id = k.id)", q.UserID)
	if q.Kind != "" {
		c.add("(k.kind IN (SELECT value FROM json_each(?))) = ?", string(pictures), q.Kind == Image)
	}
	c.is("k.agent_id", q.AgentID)
	c.is("k.conversation_id", q.ChatID)
	c.contains(q.Text, "k.title", "c.title")
	if q.After.At != "" {
		c.add("(k.updated_at, 'canvas:' || k.id) < (?, ?)", q.After.At, q.After.Key)
	}
	rows, err := s.DB.R.QueryContext(ctx, canvasRows+c.where()+`ORDER BY k.updated_at DESC, k.id DESC LIMIT ?`, append(c.args, q.Limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var picture, chatID, chatName string
		var isPicture bool
		item := Item{Type: "canvas", Kind: Document}
		if err := rows.Scan(&item.CanvasID, &item.Canvas, &item.Title, &item.At, &item.AgentID, &picture, &isPicture, &item.RunID, &chatID, &chatName); err != nil {
			return nil, err
		}
		item.ID = "canvas:" + item.CanvasID
		item.Key = item.ID
		item.Chat = chat(chatID, chatName)
		if isPicture {
			item.Kind = Image
		}
		if picture != "" {
			item.Preview = small(picture)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
