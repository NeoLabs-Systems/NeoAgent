package workspace

import (
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/filetime"
)

// maxChangedFiles is where a list of changed files ends.
const maxChangedFiles = 500

// ChangedFile is one file found by changedFiles.
type ChangedFile struct {
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	ModifiedAt string `json:"modifiedAt"`
}

// changedFiles lists the files under dir that changed within the last while,
// those programs keep for themselves aside.
func (m *Manager) changedFiles(userKey, dir string, within time.Duration) (Obj, error) {
	root, err := m.open(userKey)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	since := time.Now().Add(-within)
	found := []ChangedFile{}
	err = fs.WalkDir(root.FS(), path.Clean(dir), func(at string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil // gone or closed to us meanwhile
		case entry.IsDir():
			if at != dir && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "node_modules") {
				return fs.SkipDir
			}
			return nil
		case !entry.Type().IsRegular():
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		if changed := filetime.Changed(info); !changed.Before(since) {
			found = append(found, ChangedFile{public(at), info.Size(), changed.UTC().Format("2006-01-02T15:04:05.000Z")})
		}
		if len(found) >= maxChangedFiles {
			return fs.SkipAll
		}
		return nil
	})
	return Obj{{"results", found}, {"truncated", len(found) >= maxChangedFiles}}, err
}
