package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"path"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/fileview"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Files are the files agents worked on in the workspaces of the user's
// computers. The computer has them; workspace_files says where they are, so
// they are listed while it is off.
type Files struct{ DB *dbx.DB }

var fileRows = `SELECT w.device, w.path, w.folder, w.content_type, w.size, w.changed_at, w.agent_id, w.run_id, COALESCE(c.id, ''), ` + chatTitle("c") + `
	FROM workspace_files w` + chatOfRun("NULLIF(w.run_id, '')")

// Items implements Source.
func (s Files) Items(ctx context.Context, q Query) ([]Item, error) {
	if q.Kind == Link {
		return nil, nil
	}
	known := []string{}
	for _, computer := range q.Computers {
		known = append(known, computer.ID)
	}
	devices, err := json.Marshal(known)
	if err != nil {
		return nil, err
	}
	var c conditions
	c.add("w.user_id = ? AND w.device IN (SELECT value FROM json_each(?))", q.UserID, string(devices))
	switch q.Kind {
	case Image:
		c.add("w.content_type LIKE 'image/%'")
	case Document:
		c.add("w.content_type NOT LIKE 'image/%'")
	}
	c.is("w.agent_id", q.AgentID)
	c.is("w.device", q.Device)
	c.is("c.id", q.ChatID)
	c.contains(q.Text, "w.path", "c.title")
	if q.After.At != "" {
		c.add("(w.changed_at, 'file:' || w.device || ':' || w.path) < (?, ?)", q.After.At, q.After.Key)
	}
	rows, err := s.DB.R.QueryContext(ctx, fileRows+c.where()+`ORDER BY w.changed_at DESC, w.device DESC, w.path DESC LIMIT ?`, append(c.args, q.Limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		item, err := scanFile(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanFile(rows *sql.Rows) (Item, error) {
	var device, file, contentType, at, agentID, runID, chatID, chatName string
	var folder bool
	var size int64
	err := rows.Scan(&device, &file, &folder, &contentType, &size, &at, &agentID, &runID, &chatID, &chatName)
	item := fileItem(device, file, folder, size)
	item.At, item.AgentID, item.RunID, item.Chat = at, agentID, runID, chat(chatID, chatName)
	if folder {
		item.Count = int(size)
	}
	return item, err
}

// previewable is the size up to which a picture is fetched from a computer to
// make a small one for the list.
const previewable = 8 << 20

func fileItem(device, file string, folder bool, size int64) Item {
	id := "file:" + device + ":" + file
	item := Item{ID: id, Key: id, Type: "file", Kind: Document, Title: path.Base(file), Name: path.Base(file), Device: device, Path: file, Size: size}
	if folder {
		item.Type, item.Size = "folder", 0
		return item
	}
	item.ContentType = fileview.TypeOf(file)
	item.Content = "/api/library/file?" + url.Values{"device": {device}, "path": {file}}.Encode()
	if strings.HasPrefix(item.ContentType, "image/") {
		item.Kind = Image
		if size <= previewable {
			item.Preview = small(item.Content)
		}
	}
	return item
}
