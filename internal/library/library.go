// Package library lists in one place what agents made, captured or mentioned:
// pictures, screenshots, files, canvases, links, tables. It copies nothing. A
// Source knows one place where such things already are, and the library merges
// what its sources have, newest first.
package library

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Kinds an entry is filtered by.
const (
	Image    = "image"
	Document = "file"
	Link     = "link"
)

// Item is one entry. What it is decides which of its fields are set.
type Item struct {
	// ID stays the same for the same thing.
	ID string `json:"id"`
	// Type is what it is: artifact, canvas, file, folder, link, page, table or
	// chart. Kind is the filter it is under.
	Type  string `json:"type"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	// Name is the file name to save it under.
	Name        string `json:"name,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Size        int64  `json:"size,omitempty"`
	// At is when it was made, changed or mentioned.
	At      string `json:"at"`
	AgentID string `json:"agentId,omitempty"`
	RunID   string `json:"runId,omitempty"`
	Chat    *Chat  `json:"chat,omitempty"`
	// Device is the computer it is from, and Path where a file is in its
	// workspace.
	Device string `json:"device,omitempty"`
	Path   string `json:"path,omitempty"`
	// Content is the address of its bytes, Preview that of a small picture, and
	// Text what is written in the chat and nowhere else.
	Content string `json:"content,omitempty"`
	Preview string `json:"preview,omitempty"`
	Text    string `json:"text,omitempty"`
	// URL is where a link leads.
	URL string `json:"url,omitempty"`
	// Canvas is what kind of canvas it is, CanvasID which one.
	Canvas   string `json:"canvas,omitempty"`
	CanvasID string `json:"canvasId,omitempty"`
	// Count is how many there are in a series that is shown as one entry, or how
	// many files of a folder a run changed.
	Count int `json:"count,omitempty"`

	// Key orders entries of the same time. With At it is a place in the list.
	Key string `json:"-"`
}

// Chat is where something came up.
type Chat struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Position is a place in the list. The zero one is before the newest entry.
type Position struct{ At, Key string }

// precedes says whether an entry comes after p in a list that goes back in time.
func (p Position) precedes(i Item) bool {
	return p.At == "" || i.At < p.At || i.At == p.At && i.Key < p.Key
}

// Query is what to list; empty fields do not narrow it.
type Query struct {
	UserID                  int64
	AgentID, ChatID, Device string
	Kind, Text              string
	After                   Position
	Limit                   int
	// Computers are the user's, filled in by the library.
	Computers []Computer
}

// Source is one place that has something to list.
type Source interface {
	// Items are its newest entries that match q and come after q.After, at least
	// q.Limit of them if there are so many.
	Items(ctx context.Context, q Query) ([]Item, error)
}

// Config is what a Service works with.
type Config struct {
	DB        *dbx.DB
	Sources   []Source
	Computers Computers
	// Emit tells the user's apps about something.
	Emit func(userID int64, event string, payload any)
	Log  *slog.Logger
}

// changedEvent tells the user's apps that there is something new to list.
const changedEvent = "library:changed"

// Service answers for the library of every account.
type Service struct {
	cfg Config

	mu sync.Mutex
	// working are the runs going on, looked is when a folder was last compared.
	working map[string]*running
	looked  map[place]time.Time
	// late is work that goes on after what caused it, until stop is called.
	late sync.WaitGroup
	ctx  context.Context
	stop context.CancelFunc
}

// New creates a service.
func New(cfg Config) *Service {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	s := &Service{cfg: cfg, working: map[string]*running{}, looked: map[place]time.Time{}}
	s.ctx, s.stop = context.WithCancel(context.Background())
	return s
}

// Close ends what still goes on in the background.
func (s *Service) Close() {
	s.stop()
	s.late.Wait()
}

// Page is a part of the list.
type Page struct {
	Items []Item `json:"items"`
	// Next is where the next page starts, empty on the last one.
	Next string `json:"next,omitempty"`
	// Computers are the user's, on the first page only.
	Computers []Computer `json:"computers,omitempty"`
}

// List is one page of what matches q.
func (s *Service) List(ctx context.Context, q Query) (*Page, error) {
	q.Computers = s.cfg.Computers.List(ctx, q.UserID)
	ask := q
	ask.Limit++ // one more tells whether there is another page
	var found []Item
	for _, source := range s.cfg.Sources {
		items, err := source.Items(ctx, ask)
		if err != nil {
			return nil, fmt.Errorf("library: %T: %w", source, err)
		}
		found = append(found, items...)
	}
	slices.SortStableFunc(found, func(a, b Item) int { return cmp.Or(cmp.Compare(b.At, a.At), cmp.Compare(b.Key, a.Key)) })
	page := &Page{Items: []Item{}}
	seen := map[string]bool{}
	for _, item := range found {
		if len(page.Items) == q.Limit {
			last := page.Items[q.Limit-1]
			page.Next = last.At + " " + last.Key
			break
		}
		if !seen[item.ID] {
			seen[item.ID] = true
			page.Items = append(page.Items, item)
		}
	}
	if q.After == (Position{}) {
		page.Computers = q.Computers
	}
	s.compareLater(q.UserID, q.Computers, page.Items)
	return page, nil
}

func (s *Service) emit(userID int64) { s.cfg.Emit(userID, changedEvent, map[string]any{}) }

var errPosition = apperr.New(http.StatusBadRequest, "Invalid place in the list.", "LIBRARY_POSITION")

// position reads what Page.Next said.
func position(s string) (Position, error) {
	if s == "" {
		return Position{}, nil
	}
	at, key, ok := strings.Cut(s, " ")
	if _, err := time.Parse(time.RFC3339, at); !ok || err != nil {
		return Position{}, errPosition
	}
	return Position{At: at, Key: key}, nil
}

const isoLayout = "2006-01-02T15:04:05.000Z"

func iso(t time.Time) string { return t.UTC().Format(isoLayout) }

// Most tables have the time as SQLite writes it, to the second.
const sqlLayout = "2006-01-02 15:04:05"

// fromSQL is a stored time in the form of Item.At.
func fromSQL(s string) string {
	for _, layout := range []string{sqlLayout, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return iso(t)
		}
	}
	return s
}

// toSQL is a time of an Item in the form SQLite writes; the end of all times for
// the start of the list.
func toSQL(at string) string {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return "9999"
	}
	return t.UTC().Format(sqlLayout)
}
