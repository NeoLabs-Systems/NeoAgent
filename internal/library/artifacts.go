package library

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Artifacts are the files the server keeps: generated pictures and speech,
// screenshots, exports, what people sent, and copies of files that agents sent.
type Artifacts struct{ DB *dbx.DB }

// A received file has no run; its chat is the one of the message it came with.
var artifactRows = `SELECT a.id, a.rowid, COALESCE(a.original_filename, ''), COALESCE(a.content_type, ''), a.byte_size, a.created_at, a.device, a.agent_id, a.run_id,
	CASE a.series WHEN '' THEN 1 ELSE (SELECT COUNT(*) FROM artifacts n WHERE n.user_id = a.user_id AND n.series = a.series) END,
	COALESCE(c.id, mc.id, ''), CASE WHEN c.id IS NULL THEN ` + chatTitle("mc") + ` ELSE ` + chatTitle("c") + ` END, COALESCE(r.title, '')
	FROM artifacts a` + chatOfRun("NULLIF(a.run_id, '')") + `
	LEFT JOIN messages m ON a.run_id = '' AND m.user_id = a.user_id AND m.platform = json_extract(a.metadata_json, '$.platform')
		AND m.platform_msg_id = json_extract(a.metadata_json, '$.messageId')
	LEFT JOIN conversations mc ON mc.user_id = m.user_id AND mc.agent_id = m.agent_id AND mc.platform = m.platform AND mc.platform_chat_id = m.platform_chat_id`

// Of a series only the newest is listed. A copy of a file of a workspace is not,
// while that file itself is.
const newestOfItsKind = `(a.series = '' OR NOT EXISTS (SELECT 1 FROM artifacts n WHERE n.user_id = a.user_id AND n.series = a.series
		AND (n.created_at, n.rowid) > (a.created_at, a.rowid))
	AND NOT EXISTS (SELECT 1 FROM workspace_files w WHERE w.user_id = a.user_id AND w.device = a.device
		AND w.path = substr(a.series, length('file:' || a.device || ':') + 1) AND a.series LIKE 'file:%'))`

// Items implements Source.
func (s Artifacts) Items(ctx context.Context, q Query) ([]Item, error) {
	var c conditions
	c.add("a.user_id = ? AND a.internal = 0 AND a.byte_size > 0", q.UserID)
	switch q.Kind {
	case Image:
		c.add("a.content_type LIKE 'image/%'")
	case Document:
		c.add("COALESCE(a.content_type, '') NOT LIKE 'image/%'")
	case Link:
		return nil, nil
	}
	c.is("a.agent_id", q.AgentID)
	c.is("a.device", q.Device)
	c.is("COALESCE(c.id, mc.id)", q.ChatID)
	c.contains(q.Text, "a.original_filename", "c.title", "mc.title", "r.title")
	c.add(newestOfItsKind)
	if q.After.At != "" {
		c.add("a.created_at <= ?", toSQL(q.After.At))
		c.add("(strftime('%Y-%m-%dT%H:%M:%fZ', a.created_at), printf('artifact:%012d', a.rowid)) < (?, ?)", q.After.At, q.After.Key)
	}
	return s.read(ctx, c, q.Limit)
}

// Series are all the artifacts shown as one entry with the given one, the
// newest first.
func (s Artifacts) Series(ctx context.Context, userID int64, id string) ([]Item, error) {
	var c conditions
	c.add("a.user_id = ? AND a.internal = 0 AND a.series != '' AND a.series = (SELECT series FROM artifacts WHERE id = ? AND user_id = ?)", userID, id, userID)
	return s.read(ctx, c, 500)
}

// one is the entry of a single artifact.
func (s Artifacts) one(ctx context.Context, userID int64, id string) (*Item, error) {
	var c conditions
	c.add("a.user_id = ? AND a.id = ?", userID, id)
	items, err := s.read(ctx, c, 1)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrGone
	}
	return &items[0], nil
}

func (s Artifacts) read(ctx context.Context, c conditions, limit int) ([]Item, error) {
	rows, err := s.DB.R.QueryContext(ctx, artifactRows+c.where()+`ORDER BY a.created_at DESC, a.rowid DESC LIMIT ?`, append(c.args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var id, original, chatID, chatName, work string
		var row int64
		item := Item{Type: "artifact", Kind: Document}
		if err := rows.Scan(&id, &row, &original, &item.ContentType, &item.Size, &item.At, &item.Device, &item.AgentID, &item.RunID, &item.Count,
			&chatID, &chatName, &work); err != nil {
			return nil, err
		}
		item.ID, item.Key = "artifact:"+id, fmt.Sprintf("artifact:%012d", row)
		item.At = fromSQL(item.At)
		item.Chat = chat(chatID, chatName)
		item.Name = strings.TrimPrefix(original, id+"-")
		item.Title = item.Name
		if item.Name != original {
			// It was given no name; what the run was asked for says more.
			item.Title = cmp.Or(work, chatName, item.Name)
		}
		if item.Count == 1 {
			item.Count = 0
		}
		item.Content = "/api/artifacts/" + url.PathEscape(id) + "/content"
		if strings.HasPrefix(item.ContentType, "image/") {
			item.Kind, item.Preview = Image, small(item.Content)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
