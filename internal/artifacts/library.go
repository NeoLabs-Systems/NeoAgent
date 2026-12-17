package artifacts

import (
	"context"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

// A library entry references existing content. Host paths and raw artifact
// metadata must never enter this response.
type libraryItem struct {
	WorkspacePath   string `json:"workspacePath,omitempty"`
	WorkspaceDevice string `json:"workspaceDevice,omitempty"`
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	Name            string `json:"name"`
	Device          string `json:"device,omitempty"`
	Session         string `json:"session,omitempty"`
	Created         string `json:"createdAt"`
	Mime            string `json:"mime,omitempty"`
	Size            int64  `json:"size,omitempty"`
	Link            string `json:"link,omitempty"`
	Text            string `json:"text,omitempty"`
}

const libraryPageSize = 32

type libraryPage struct {
	Items []libraryItem `json:"items"`
	Next  int64         `json:"next,omitempty"`
}

func (a *API) handleLibrary(w http.ResponseWriter, r *http.Request) {
	uid, ok := a.owner(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if a.cfg.DB == nil {
		httpx.Error(w, 503, "Artifact store not available")
		return
	}
	q := r.URL.Query()
	kind, search := q.Get("kind"), strings.TrimSpace(q.Get("q"))
	if kind == "" {
		kind = "all"
	}
	cursor := int64(0)
	var err error
	if raw := q.Get("before"); raw != "" {
		cursor, err = strconv.ParseInt(raw, 10, 64)
	}
	if err != nil || cursor < 0 || len(search) > 1024 || (kind != "all" && kind != "image" && kind != "file" && kind != "link") {
		httpx.Error(w, 400, "Invalid library query")
		return
	}
	var page libraryPage
	switch q.Get("source") {
	case "artifacts":
		page, err = a.artifactPage(r.Context(), uid, cursor, kind, search)
	case "history":
		page, err = a.historyPage(r.Context(), uid, cursor, kind, search)
	default:
		httpx.Error(w, 400, "Unknown library source")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "Could not load library")
		return
	}
	httpx.WriteJSON(w, 200, page)
}

// Source row ids are monotonic: inserting a new item while paging neither
// duplicates nor skips rows. Each optional join checks ownership independently.
func (a *API) artifactPage(ctx context.Context, uid, before int64, kind, q string) (libraryPage, error) {
	page := libraryPage{Items: []libraryItem{}}
	if kind == "link" {
		return page, nil
	}
	rows, err := a.cfg.DB.R.QueryContext(ctx, `WITH owned AS (
  SELECT a.rowid AS seq, a.*, CASE WHEN json_valid(a.metadata_json) THEN a.metadata_json END AS meta
    FROM artifacts AS a WHERE a.user_id = ? AND (? = 0 OR a.rowid < ?)
), entries AS (
  SELECT a.seq, a.id, coalesce(nullif(a.original_filename, ''), a.kind) AS name,
    CASE WHEN a.content_type LIKE 'image/%' OR
      (a.kind = 'workspace-file' AND (lower(a.original_filename) LIKE '%.png' OR lower(a.original_filename) LIKE '%.jpeg'
       OR lower(a.original_filename) LIKE '%.jpg' OR lower(a.original_filename) LIKE '%.webp'
       OR lower(a.original_filename) LIKE '%.gif' OR lower(a.original_filename) LIKE '%.svg')) THEN 'image' ELSE 'file' END AS category,
    coalesce(a.content_type, '') AS mime, coalesce(a.byte_size, 0) AS size, coalesce(a.created_at, '') AS stamp,
    coalesce(nullif(json_extract(meta,'$.deviceTarget'),''), nullif(r.device_target,''), nullif(json_extract(meta,'$.deviceId'),''), a.backend, '') AS device,
    coalesce(nullif(c.title,''), nullif(r.title,''), c.id, '') AS session,
    CASE WHEN a.kind = 'workspace-file' THEN coalesce(json_extract(meta,'$.workspacePath'),'') ELSE '' END AS wspath,
    coalesce(json_extract(meta,'$.deviceTarget'),'') AS wstarget
  FROM owned a LEFT JOIN agent_runs r ON r.user_id=a.user_id AND r.id=json_extract(meta,'$.runId')
    LEFT JOIN conversations c ON c.user_id=a.user_id AND c.id=r.conversation_id
) SELECT seq,id,name,category,mime,size,stamp,device,session,wspath,wstarget FROM entries
  WHERE (?='all' OR category=?) AND instr(lower(name||' '||device||' '||session),lower(?))>0
  ORDER BY seq DESC LIMIT ?`, uid, before, before, kind, kind, q, libraryPageSize+1)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	var last int64
	for rows.Next() {
		var seq int64
		var v libraryItem
		if err := rows.Scan(&seq, &v.ID, &v.Name, &v.Kind, &v.Mime, &v.Size, &v.Created, &v.Device, &v.Session, &v.WorkspacePath, &v.WorkspaceDevice); err != nil {
			return page, err
		}
		if len(page.Items) == libraryPageSize {
			page.Next = last
			break
		}
		// Only reveal a file with a known, stable target inside the VM's
		// canonical workspace. An old capture must not open another computer.
		rel, ok := strings.CutPrefix(v.WorkspacePath, guestproto.WorkspaceDir+"/")
		stable := v.WorkspaceDevice == "cloud" || v.WorkspaceDevice == "daytona" || strings.HasPrefix(v.WorkspaceDevice, "local:") && len(v.WorkspaceDevice) > 6
		if ok && fs.ValidPath(rel) && rel != "." && !strings.ContainsAny(rel, "\\\x00") && stable {
			v.WorkspacePath = rel
			v.Device = v.WorkspaceDevice
		} else {
			v.WorkspacePath = ""
			v.WorkspaceDevice = ""
		}
		page.Items = append(page.Items, v)
		last = seq
	}
	return page, rows.Err()
}

func (a *API) historyPage(ctx context.Context, uid, before int64, kind, q string) (libraryPage, error) {
	page := libraryPage{Items: []libraryItem{}}
	if kind == "image" {
		return page, nil
	}
	rows, err := a.cfg.DB.R.QueryContext(ctx, `WITH entries AS (
 SELECT h.id AS seq,substr(h.content,1,65536) AS body,coalesce(h.created_at,'') AS stamp,
 coalesce(r.device_target,'') AS device,coalesce(nullif(c.title,''),nullif(r.title,''),c.id,'') AS session
 FROM conversation_history h LEFT JOIN agent_runs r ON r.id=h.agent_run_id AND r.user_id=h.user_id
 LEFT JOIN conversations c ON c.id=coalesce(h.conversation_id,r.conversation_id) AND c.user_id=h.user_id
 WHERE h.user_id=? AND h.role IN ('user','assistant') AND (?=0 OR h.id<?)
 ) SELECT seq,body,stamp,device,session FROM entries WHERE
 ((?!='file' AND body LIKE '%http%') OR (?!='link' AND (instr(body,'|')>0 OR instr(body,'mermaid')>0)))
 AND instr(lower(body||' '||device||' '||session||' chart.mmd table.md'),lower(?))>0 ORDER BY seq DESC LIMIT ?`, uid, before, before, kind, kind, q, libraryPageSize+1)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	var last int64
	for n := 0; rows.Next(); n++ {
		var seq int64
		var body string
		var base libraryItem
		if err := rows.Scan(&seq, &body, &base.Created, &base.Device, &base.Session); err != nil {
			return page, err
		}
		if n == libraryPageSize {
			page.Next = last
			break
		}
		last = seq
		for _, item := range messageEntries(seq, body, base) {
			if (kind == "all" || kind == item.Kind) && strings.Contains(strings.ToLower(strings.Join([]string{item.Name, item.Link, item.Device, item.Session, item.Text}, " ")), strings.ToLower(q)) {
				page.Items = append(page.Items, item)
			}
		}
	}
	return page, rows.Err()
}
