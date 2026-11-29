// Package workspacemirror lends a directory of this server to a user's
// computer for one command-line run: it copies the directory into the guest
// workspace and brings the changes back. A guest has no view of the host, and
// its workspace persists between runs, so what was there is set aside for the
// run and put back afterwards. Nothing is deleted until its changes are home.
package workspacemirror

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
)

// Computer is what a mirror needs from the user's computer.
type Computer interface {
	// Request calls the guest agent.
	Request(ctx context.Context, method, path string, body any) (*runtime.Object, error)
	// ImportArchive unpacks a gzip tarball into the guest workspace.
	ImportArchive(ctx context.Context, archivePath, sha256 string) error
}

// Layout names the guest directories. Files are set aside under HomeDir, which
// is on the volume that survives the computer restarting.
type Layout struct{ HomeDir, WorkspaceDir string }

// Mirror is one directory lent to a computer.
type Mirror struct {
	computer Computer
	layout   Layout
	root     string // the host directory
	keep     string // where the guest keeps what was set aside
	// seeded is the checksum of every file copied in that is also synced back.
	seeded map[string]string
}

// Report says what a sync did and what it left alone.
type Report struct {
	Copied, Removed int
	// Skipped files were not copied into the guest.
	Skipped []string
	// Conflicts were changed on both sides; the host's version stands.
	Conflicts []string
	// Failed files could not be brought back.
	Failed []string
	// KeptIn is the guest directory holding the run's files when not
	// everything came home.
	KeptIn string
}

// Open sets the guest workspace aside and copies root into it. The report
// lists what could not be copied.
func Open(ctx context.Context, c Computer, layout Layout, root string) (*Mirror, Report, error) {
	var id [8]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, Report{}, err
	}
	m := &Mirror{computer: c, layout: layout, root: root, keep: path.Join(layout.HomeDir, ".neoagent-exec", hex.EncodeToString(id[:]))}
	archive, err := pack(root)
	if err != nil {
		return nil, Report{}, err
	}
	defer os.Remove(archive.path)
	m.seeded = archive.checksums
	report := Report{Copied: archive.files, Skipped: archive.skipped}
	if err := m.shell(ctx, moveContents(layout.WorkspaceDir, m.saved())); err != nil {
		// Whatever did move goes back.
		return nil, report, errors.Join(fmt.Errorf("could not set the computer's workspace aside: %w", err), m.putBack(ctx))
	}
	if err := c.ImportArchive(ctx, archive.path, archive.sha256); err != nil {
		return nil, report, errors.Join(fmt.Errorf("could not copy %s into the computer: %w", root, err), m.restore(ctx, false))
	}
	return m, report, nil
}

// saved holds the workspace's previous files during the run.
func (m *Mirror) saved() string { return path.Join(m.keep, "workspace") }
func (m *Mirror) run() string   { return path.Join(m.keep, "run") }

// Close brings the run's changes back and restores the guest workspace. When
// anything could not come back, the run's files stay in Report.KeptIn.
func (m *Mirror) Close(ctx context.Context) (Report, error) {
	report, err := m.syncBack(ctx)
	complete := err == nil && len(report.Failed) == 0 && len(report.Conflicts) == 0
	if !complete {
		report.KeptIn = m.run()
	}
	return report, errors.Join(err, m.restore(ctx, !complete))
}

// restore puts the previous workspace back, first keeping or dropping what is
// in the workspace now.
func (m *Mirror) restore(ctx context.Context, keepRun bool) error {
	dir := quote(m.layout.WorkspaceDir)
	clear := "chmod -R u+w " + dir + " && find " + dir + " -mindepth 1 -delete"
	if keepRun {
		clear = moveContents(m.layout.WorkspaceDir, m.run())
	}
	if err := m.shell(ctx, clear); err != nil {
		return fmt.Errorf("the previous workspace is still in %s: %w", m.saved(), err)
	}
	return m.putBack(ctx)
}

func (m *Mirror) putBack(ctx context.Context) error {
	script := moveContents(m.saved(), m.layout.WorkspaceDir) + " && rmdir " + quote(m.saved()) +
		// Both stay when they still hold the run's files.
		" && { rmdir " + quote(m.keep) + " " + quote(path.Dir(m.keep)) + " 2>/dev/null || true; }"
	if err := m.shell(ctx, script); err != nil {
		return fmt.Errorf("the previous workspace is still in %s: %w", m.saved(), err)
	}
	return nil
}

func moveContents(from, to string) string {
	return "mkdir -p " + quote(to) + " && find " + quote(from) + ` -mindepth 1 -maxdepth 1 -exec sh -c 'mv -- "$@" "$0"/' ` + quote(to) + " {} +"
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// shell runs a script in the guest and fails unless it succeeds.
func (m *Mirror) shell(ctx context.Context, script string) error {
	answer, err := m.computer.Request(ctx, "POST", "/exec", map[string]any{"command": script, "timeout": 600000})
	if err != nil {
		return err
	}
	var code *int
	answer.Decode("exitCode", &code)
	if code == nil || *code != 0 {
		detail := strings.TrimSpace(answer.String("stderr"))
		if detail == "" {
			detail = answer.String("error")
		}
		return fmt.Errorf("guest command failed: %s", detail)
	}
	return nil
}
