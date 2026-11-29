package workspacemirror

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// excluded directories are rebuilt where they are needed and never travel.
var excluded = map[string]bool{"node_modules": true, ".neobench": true, "__pycache__": true}

// oneWay directories are copied in so tools such as git work, and never copied
// back: a partly synced repository would be a broken one.
const oneWay = ".git"

type archive struct {
	path, sha256 string
	files        int
	checksums    map[string]string
	skipped      []string
}

// pack writes root to a temporary gzip tarball, dotfiles, file modes and
// links that stay inside root included.
func pack(root string) (out archive, err error) {
	f, err := os.CreateTemp("", "neoagent-exec-*.tar.gz")
	if err != nil {
		return out, err
	}
	out = archive{path: f.Name(), checksums: map[string]string{}}
	total := sha256.New()
	gz := gzip.NewWriter(io.MultiWriter(f, total))
	tw := tar.NewWriter(gz)
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if p == root {
			return walkErr
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if walkErr != nil {
			out.skipped = append(out.skipped, rel)
			return nil
		}
		if d.IsDir() && excluded[d.Name()] {
			return filepath.SkipDir
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			out.skipped = append(out.skipped, rel)
			return nil
		}
		link := ""
		var content *os.File
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			link, err = os.Readlink(p)
			// The guest refuses a whole archive over one link that leads out.
			if err != nil || filepath.IsAbs(link) || !within(path.Join(path.Dir(rel), filepath.ToSlash(link))) {
				out.skipped = append(out.skipped, rel)
				return nil
			}
		case info.Mode().IsRegular():
			if content, err = os.Open(p); err != nil {
				out.skipped = append(out.skipped, rel)
				return nil
			}
			defer content.Close()
		case !d.IsDir():
			out.skipped = append(out.skipped, rel)
			return nil
		}
		header, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		header.Name = rel
		if err := tw.WriteHeader(header); err != nil || content == nil {
			return err
		}
		sum := sha256.New()
		if _, err := io.CopyN(io.MultiWriter(tw, sum), content, header.Size); err != nil {
			return err
		}
		out.files++
		if syncedBack(rel) {
			out.checksums[rel] = hex.EncodeToString(sum.Sum(nil))
		}
		return nil
	})
	for _, closer := range []io.Closer{tw, gz, f} {
		if closeErr := closer.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		os.Remove(out.path)
		return out, err
	}
	out.sha256 = hex.EncodeToString(total.Sum(nil))
	return out, nil
}

func within(rel string) bool { return rel != ".." && !strings.HasPrefix(rel, "../") }

// syncedBack reports whether a file's changes are copied back to the host.
func syncedBack(rel string) bool {
	for _, part := range strings.Split(rel, "/") {
		if part == oneWay || excluded[part] {
			return false
		}
	}
	return true
}
