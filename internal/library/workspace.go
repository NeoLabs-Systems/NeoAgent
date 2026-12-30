package library

import (
	"context"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/fileview"
)

// Run is the work a file comes from.
type Run struct {
	ID, AgentID string
	UserID      int64
}

// running is a run going on, with since when it uses which computers.
type running struct {
	Run
	computers map[string]time.Time
}

const (
	// slack is added to how long a run used a computer, so that nothing at its
	// very beginning is missed.
	slack = 5 * time.Second
	// computerTimeout is how long a computer may take to list files.
	computerTimeout = 30 * time.Second
	// manyFiles is from how many changed files on a folder is listed instead.
	manyFiles = 30
	// comparedFor is how long a folder that was compared is taken to be right.
	comparedFor = 30 * time.Second
)

// Working notes that a run makes something, and on which computer when it uses
// one.
func (s *Service) Working(run Run, computer string) {
	if run.ID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.working[run.ID]
	if r == nil {
		r = &running{Run: run, computers: map[string]time.Time{}}
		s.working[run.ID] = r
	}
	if _, known := r.computers[computer]; !known && computer != "" {
		r.computers[computer] = time.Now()
	}
}

// RunEnded looks up what a run left on the computers it used.
func (s *Service) RunEnded(runID string) {
	s.mu.Lock()
	r := s.working[runID]
	delete(s.working, runID)
	s.mu.Unlock()
	if r == nil {
		return
	}
	s.later(func(ctx context.Context) {
		for computer, since := range r.computers {
			s.lookUp(ctx, r.Run, computer, time.Since(since))
		}
		s.emit(r.UserID)
	})
}

// Finished looks up what work of a run left on a computer that went on after
// the run was over.
func (s *Service) Finished(run Run, computer string, took time.Duration) {
	s.later(func(ctx context.Context) {
		if s.lookUp(ctx, run, computer, took) {
			s.emit(run.UserID)
		}
	})
}

func (s *Service) later(work func(ctx context.Context)) {
	s.late.Go(func() {
		ctx, stop := context.WithTimeout(s.ctx, 2*computerTimeout)
		defer stop()
		work(ctx)
	})
}

func (s *Service) computer(ctx context.Context, userID int64, id string) Computer {
	for _, c := range s.cfg.Computers.List(ctx, userID) {
		if c.ID == id {
			return c
		}
	}
	return Computer{}
}

// lookUp notes down what changed on a computer within the last while, and says
// whether anything did.
func (s *Service) lookUp(ctx context.Context, run Run, computer string, within time.Duration) bool {
	if !s.computer(ctx, run.UserID, computer).open() {
		return false
	}
	ctx, stop := context.WithTimeout(ctx, computerTimeout)
	defer stop()
	files, err := s.cfg.Computers.Changed(ctx, run.UserID, computer, within+slack)
	if err == nil && len(files) > 0 {
		err = s.record(ctx, run, computer, files)
	}
	if err != nil {
		s.cfg.Log.Warn("Could not note down the files of a run", "run", run.ID, "error", err)
	}
	return err == nil && len(files) > 0
}

// record notes down changed files. One that is noted down with the same change
// already stays with the run that made it.
func (s *Service) record(ctx context.Context, run Run, computer string, files []File) error {
	files = slices.DeleteFunc(files, func(f File) bool { return hidden(f.Path) })
	folders, err := s.folders(ctx, run.UserID, computer)
	if err != nil {
		return err
	}
	tx, err := s.cfg.DB.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, f := range summary(files, folders) {
		contentType := ""
		if f.Folder {
			// It stands for everything in it. "0" is the character after "/".
			if _, err := tx.ExecContext(ctx, `DELETE FROM workspace_files WHERE user_id = ? AND device = ? AND path > ? AND path < ?`, run.UserID, computer, f.Path+"/", f.Path+"0"); err != nil {
				return err
			}
		} else {
			contentType = fileview.TypeOf(f.Path)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO workspace_files (user_id, device, path, folder, content_type, size, changed_at, agent_id, run_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (user_id, device, path) DO UPDATE SET folder = excluded.folder, content_type = excluded.content_type, size = excluded.size, changed_at = excluded.changed_at,
				agent_id = excluded.agent_id, run_id = excluded.run_id WHERE excluded.changed_at > workspace_files.changed_at`,
			run.UserID, computer, f.Path, f.Folder, contentType, f.Size, iso(f.Changed), run.AgentID, run.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// folders are those listed for what is in them.
func (s *Service) folders(ctx context.Context, userID int64, computer string) (map[string]bool, error) {
	rows, err := s.cfg.DB.R.QueryContext(ctx, `SELECT path FROM workspace_files WHERE user_id = ? AND device = ? AND folder = 1`, userID, computer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	folders := map[string]bool{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		folders[p] = true
	}
	return folders, rows.Err()
}

// hidden files belong to programs: settings, caches and what they install.
func hidden(file string) bool {
	return slices.ContainsFunc(strings.Split(file, "/"), func(part string) bool {
		return strings.HasPrefix(part, ".") || part == "node_modules" || part == "__pycache__"
	})
}

// summary is changed files as they are listed: a project of many files is one
// folder, and so is everything in a folder that is listed already. The size of
// such a folder is how many of its files changed.
func summary(files []File, folders map[string]bool) []File {
	inside := map[string][]File{} // by every folder above a file
	directly := map[string]int{}  // how many files a folder has itself
	standing := map[string]File{} // folders to list
	for _, f := range files {
		directly[path.Dir(f.Path)]++
		for dir := path.Dir(f.Path); dir != "."; dir = path.Dir(dir) {
			inside[dir] = append(inside[dir], f)
		}
	}
	var out []File
	for _, f := range files {
		// The topmost folder that is listed, or has to be, stands for the file.
		folder := ""
		for dir := path.Dir(f.Path); dir != "."; dir = path.Dir(dir) {
			if folders[dir] || len(inside[dir]) > manyFiles && directly[dir] > 0 {
				folder = dir
			}
		}
		if folder == "" {
			out = append(out, f)
			continue
		}
		s := standing[folder]
		s.Path, s.Folder = folder, true
		s.Size++
		if f.Changed.After(s.Changed) {
			s.Changed = f.Changed
		}
		standing[folder] = s
	}
	for _, f := range standing {
		out = append(out, f)
	}
	return out
}

// place is a file or folder in the workspace of a computer.
type place struct {
	userID         int64
	computer, path string
}

// compareLater checks the files that were just listed against their computers,
// when these are on, and tells the apps when something was no longer right.
func (s *Service) compareLater(userID int64, computers []Computer, items []Item) {
	places := map[place][]Item{}
	for _, item := range items {
		if item.Type == "file" || item.Type == "folder" {
			at := place{userID, item.Device, path.Dir(item.Path)}
			places[at] = append(places[at], item)
		}
	}
	if len(places) == 0 {
		return
	}
	open := map[string]bool{}
	for _, c := range computers {
		open[c.ID] = c.open()
	}
	s.later(func(ctx context.Context) {
		changed := false
		for at, listed := range places {
			if open[at.computer] && s.due(at) {
				differed, err := s.compare(ctx, at, listed)
				if err != nil {
					s.cfg.Log.Debug("Could not compare a folder", "computer", at.computer, "error", err)
				}
				changed = changed || differed
			}
		}
		if changed {
			s.emit(userID)
		}
	})
}

// due says whether a folder should be compared again, and that it now is.
func (s *Service) due(at place) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if now.Sub(s.looked[at]) < comparedFor {
		return false
	}
	for old, when := range s.looked {
		if now.Sub(when) >= comparedFor {
			delete(s.looked, old)
		}
	}
	s.looked[at] = now
	return true
}

// wholeFolder is how many entries a computer lists of a folder at most. In a
// longer list something may be missing that is there.
const wholeFolder = 1000

// compare corrects the listed files of one folder.
func (s *Service) compare(ctx context.Context, at place, listed []Item) (changed bool, err error) {
	there, err := s.cfg.Computers.Folder(ctx, at.userID, at.computer, at.path)
	if err != nil && !s.gone(ctx, at) {
		return false, err
	}
	now := map[string]File{}
	for _, f := range there {
		now[f.Path] = f
	}
	for _, item := range listed {
		f, is := now[item.Path]
		switch {
		case !is && len(there) < wholeFolder:
			err = s.forget(ctx, at.userID, at.computer, item.Path)
		case is && !f.Folder && (f.Size != item.Size || iso(f.Changed) > item.At):
			_, err = s.cfg.DB.W.ExecContext(ctx, `UPDATE workspace_files SET size = ?, changed_at = MAX(changed_at, ?) WHERE user_id = ? AND device = ? AND path = ?`,
				f.Size, iso(f.Changed), at.userID, at.computer, item.Path)
		default:
			continue
		}
		if err != nil {
			return changed, err
		}
		changed = true
	}
	return changed, nil
}

// gone says whether something is no longer in a workspace. Computers word that
// differently when they fail to read it, so its folder is asked.
func (s *Service) gone(ctx context.Context, what place) bool {
	if what.path == "." {
		return false
	}
	above := place{what.userID, what.computer, path.Dir(what.path)}
	there, err := s.cfg.Computers.Folder(ctx, above.userID, above.computer, above.path)
	if err != nil {
		return s.gone(ctx, above)
	}
	return len(there) < wholeFolder && !slices.ContainsFunc(there, func(f File) bool { return f.Path == what.path })
}

func (s *Service) forget(ctx context.Context, userID int64, computer, file string) error {
	_, err := s.cfg.DB.W.ExecContext(ctx, `DELETE FROM workspace_files WHERE user_id = ? AND device = ? AND path = ?`, userID, computer, file)
	return err
}
