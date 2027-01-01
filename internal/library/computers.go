package library

import (
	"context"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
)

// What a computer is doing.
const (
	On = "on"
	// Off is one that NeoAgent can start.
	Off = "off"
	// Away is one of the user's own that is out of reach for now.
	Away = "away"
)

// Computer is one of the user's computers with a workspace.
type Computer struct {
	ID    string `json:"id"`
	State string `json:"state"`
	// Private is one whose files the user does not share with NeoAgent.
	Private bool `json:"private,omitempty"`
}

// open says that the files of a computer can be read now.
func (c Computer) open() bool { return c.State == On && !c.Private }

// File is a file or folder in a workspace; Path starts there.
type File struct {
	Path    string
	Folder  bool
	Size    int64
	Changed time.Time
}

// Computers reads the workspaces of the user's computers, all in the same way.
// It never starts one: a computer that is not on answers ErrNotOn.
type Computers interface {
	// List are those whose files are still there, on or not.
	List(ctx context.Context, userID int64) []Computer
	// Meant is the ID of the computer that a run was given as target; without one
	// it is the user's usual computer.
	Meant(ctx context.Context, userID int64, target string) string
	// Changed are the files that changed within the last while.
	Changed(ctx context.Context, userID int64, computer string, within time.Duration) ([]File, error)
	// Folder is what is directly in a folder, "." being the workspace.
	Folder(ctx context.Context, userID int64, computer, path string) ([]File, error)
	Read(ctx context.Context, userID int64, computer, path string) ([]byte, error)
}

var (
	// ErrNotOn is asking a computer that is not on, or not shared, for a file.
	ErrNotOn = apperr.New(http.StatusConflict, "This computer is not on.", "LIBRARY_COMPUTER_OFF")
	// ErrGone is asking for a file or folder that is not there.
	ErrGone = apperr.New(http.StatusNotFound, "This file is no longer there.", "LIBRARY_FILE_GONE")
)
