package canvas

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

const (
	// keptVersions is how many versions of a canvas stay.
	keptVersions = 100
	// shownRenders is how many renders of a canvas its page offers.
	shownRenders = 20
)

// Who made a version.
const (
	ByAgent = "agent"
	ByUser  = "user"
)

// Owner says whose canvas it is and which chat it came from.
type Owner struct {
	UserID                  int64
	AgentID, ConversationID string
}

// Canvas is one thing being built.
type Canvas struct {
	ID             string `json:"id"`
	UserID         int64  `json:"-"`
	AgentID        string `json:"agentId,omitempty"`
	ConversationID string `json:"conversationId,omitempty"`
	Kind           string `json:"kind"`
	Title          string `json:"title"`
	// Version is the newest version, 0 while there is none.
	Version   int    `json:"version"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`

	agentVersion int
	// runs are those an agent worked on it in.
	runs []string
}

// Version is one state of a canvas.
type Version struct {
	Number int    `json:"version"`
	Author string `json:"author"`
	Note   string `json:"note,omitempty"`
	// Problem says why this version does not build; empty when it does.
	Problem   string `json:"problem,omitempty"`
	CreatedAt string `json:"createdAt"`
	Files     Files  `json:"-"`
	Values    Values `json:"-"`
}

// Store keeps canvases and their versions.
type Store struct{ DB *dbx.DB }

var (
	errNotFound = apperr.New(http.StatusNotFound, "Canvas not found.", "CANVAS_NOT_FOUND")
	errNoRender = apperr.New(http.StatusNotFound, "There is no such render.", "CANVAS_RENDER_NOT_FOUND")
)

func now() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") }

func (s *Store) create(ctx context.Context, owner Owner, kind, title string) (Canvas, error) {
	at := now()
	c := Canvas{ID: uuid.NewString(), UserID: owner.UserID, AgentID: owner.AgentID, ConversationID: owner.ConversationID,
		Kind: kind, Title: title, CreatedAt: at, UpdatedAt: at}
	_, err := s.DB.W.ExecContext(ctx, `INSERT INTO canvases (id, user_id, agent_id, conversation_id, kind, title, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, c.ID, c.UserID, c.AgentID, c.ConversationID, kind, title, at, at)
	return c, err
}

const selectCanvas = `SELECT id, user_id, agent_id, conversation_id, kind, title, agent_version, created_at, updated_at,
	(SELECT COALESCE(MAX(version), 0) FROM canvas_versions WHERE canvas_id = canvases.id),
	(SELECT json_group_array(run_id) FROM canvas_runs WHERE canvas_id = canvases.id) FROM canvases `

func scanCanvas(row interface{ Scan(...any) error }) (Canvas, error) {
	var c Canvas
	var runs []byte
	if err := row.Scan(&c.ID, &c.UserID, &c.AgentID, &c.ConversationID, &c.Kind, &c.Title, &c.agentVersion, &c.CreatedAt, &c.UpdatedAt, &c.Version, &runs); err != nil {
		return Canvas{}, err
	}
	return c, json.Unmarshal(runs, &c.runs)
}

func (s *Store) get(ctx context.Context, userID int64, id string) (Canvas, error) {
	c, err := scanCanvas(s.DB.R.QueryRowContext(ctx, selectCanvas+`WHERE id = ? AND user_id = ?`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return Canvas{}, errNotFound
	}
	return c, err
}

// Filter narrows a list; empty fields do not.
type Filter struct{ AgentID, ConversationID string }

func (s *Store) list(ctx context.Context, userID int64, f Filter) ([]Canvas, error) {
	rows, err := s.DB.R.QueryContext(ctx, selectCanvas+`WHERE user_id = ? AND (? = '' OR agent_id = ?) AND (? = '' OR conversation_id = ?)
		ORDER BY updated_at DESC, id LIMIT 100`, userID, f.AgentID, f.AgentID, f.ConversationID, f.ConversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCanvases(rows)
}

func scanCanvases(rows *sql.Rows) ([]Canvas, error) {
	out := []Canvas{}
	for rows.Next() {
		c, err := scanCanvas(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ofRun lists the canvases that were worked on in a run.
func (s *Store) ofRun(ctx context.Context, userID int64, runID string) ([]Canvas, error) {
	rows, err := s.DB.R.QueryContext(ctx, selectCanvas+`WHERE user_id = ? AND id IN (SELECT canvas_id FROM canvas_runs WHERE run_id = ?)`, userID, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCanvases(rows)
}

func (s *Store) rename(ctx context.Context, id, title string) error {
	_, err := s.DB.W.ExecContext(ctx, `UPDATE canvases SET title = ?, updated_at = ? WHERE id = ?`, title, now(), id)
	return err
}

// setPicture remembers where the last picture of the whole canvas is.
func (s *Store) setPicture(ctx context.Context, id, address string) error {
	_, err := s.DB.W.ExecContext(ctx, `UPDATE canvases SET picture = ? WHERE id = ?`, address, id)
	return err
}

func (s *Store) remove(ctx context.Context, id string) error {
	_, err := s.DB.W.ExecContext(ctx, `DELETE FROM canvases WHERE id = ?`, id)
	return err
}

// workedOn records that an agent worked on a canvas in a run.
func (s *Store) workedOn(ctx context.Context, id, runID string) error {
	_, err := s.DB.W.ExecContext(ctx, `INSERT OR IGNORE INTO canvas_runs (canvas_id, run_id) VALUES (?, ?)`, id, runID)
	return err
}

// seenByAgent records that the agent knows a version.
func (s *Store) seenByAgent(ctx context.Context, id string, version int) error {
	_, err := s.DB.W.ExecContext(ctx, `UPDATE canvases SET agent_version = ? WHERE id = ?`, version, id)
	return err
}

// add stores a version as the newest. replaces names an older one it takes the
// place of, or is 0. The version the agent last saw stays, to compare with.
func (s *Store) add(ctx context.Context, c Canvas, v Version, replaces int) error {
	files, err := json.Marshal(v.Files)
	if err != nil {
		return err
	}
	values, err := json.Marshal(v.Values)
	if err != nil {
		return err
	}
	tx, err := s.DB.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO canvas_versions (canvas_id, version, user_id, author, note, files_json, values_json, problem, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, c.ID, v.Number, c.UserID, v.Author, v.Note, files, values, v.Problem, v.CreatedAt); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM canvas_versions WHERE canvas_id = ?1
		AND version <> (SELECT agent_version FROM canvases WHERE id = ?1)
		AND (version = ?2 OR version <= ?3 AND version <> (SELECT MAX(version) FROM canvas_versions WHERE canvas_id = ?1 AND problem = ''))`, c.ID, replaces, v.Number-keptVersions); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE canvases SET updated_at = ? WHERE id = ?`, v.CreatedAt, c.ID); err != nil {
		return err
	}
	return tx.Commit()
}

// version loads one version with its sources.
func (s *Store) version(ctx context.Context, id string, number int) (Version, error) {
	var v Version
	var files, values []byte
	err := s.DB.R.QueryRowContext(ctx, `SELECT version, author, note, problem, created_at, files_json, values_json
		FROM canvas_versions WHERE canvas_id = ? AND version = ?`, id, number).
		Scan(&v.Number, &v.Author, &v.Note, &v.Problem, &v.CreatedAt, &files, &values)
	if errors.Is(err, sql.ErrNoRows) {
		return Version{}, apperr.New(http.StatusNotFound, "This version no longer exists.", "CANVAS_VERSION_NOT_FOUND")
	}
	if err != nil {
		return Version{}, err
	}
	if err := json.Unmarshal(files, &v.Files); err != nil {
		return Version{}, err
	}
	return v, json.Unmarshal(values, &v.Values)
}

// versions lists all versions without their sources, the newest first.
func (s *Store) versions(ctx context.Context, id string) ([]Version, error) {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT version, author, note, problem, created_at FROM canvas_versions
		WHERE canvas_id = ? ORDER BY version DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Version{}
	for rows.Next() {
		var v Version
		if err := rows.Scan(&v.Number, &v.Author, &v.Note, &v.Problem, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// addRender remembers a finished render, and where its file is.
func (s *Store) addRender(ctx context.Context, canvas string, r Render, file string) error {
	_, err := s.DB.W.ExecContext(ctx, `INSERT INTO canvas_renders (id, canvas_id, version, format, file, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		r.ID, canvas, r.Version, r.Format, file, r.CreatedAt)
	return err
}

// renders lists the last finished renders of a canvas, the newest first.
func (s *Store) renders(ctx context.Context, canvas string) ([]Render, error) {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT id, format, version, created_at FROM canvas_renders
		WHERE canvas_id = ? ORDER BY rowid DESC LIMIT ?`, canvas, shownRenders)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Render{}
	for rows.Next() {
		r := Render{Done: 1, Ready: true}
		if err := rows.Scan(&r.ID, &r.Format, &r.Version, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// render finds the format of a finished render and where its file is.
func (s *Store) render(ctx context.Context, canvas, id string) (format, file string, err error) {
	err = s.DB.R.QueryRowContext(ctx, `SELECT format, file FROM canvas_renders WHERE canvas_id = ? AND id = ?`, canvas, id).Scan(&format, &file)
	if errors.Is(err, sql.ErrNoRows) {
		err = errNoRender
	}
	return format, file, err
}
