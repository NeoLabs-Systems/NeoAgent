package wiring

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neoagent/internal/workspacemirror"
)

// headlessSyncLimit bounds bringing a run's files back, which still happens
// when the run itself was cancelled.
const headlessSyncLimit = 30 * time.Minute

// cloudComputer is the account's isolated computer as a workspace mirror
// needs it.
type cloudComputer struct {
	m   *runtime.Manager
	key string
}

func (c cloudComputer) Request(ctx context.Context, method, path string, body any) (*runtime.Object, error) {
	// Listing a large directory takes longer than the default request does.
	return c.m.RequestComputer(ctx, c.key, method, path, body, "cloud", runtime.RequestOptions{Timeout: 11 * time.Minute})
}

func (c cloudComputer) ImportArchive(ctx context.Context, archivePath, sha256 string) error {
	backend := c.m.Backend()
	if backend == nil {
		return errors.New("no isolated computer is available")
	}
	imported, err := backend.ImportWorkspaceArchive(ctx, c.key, archivePath, sha256)
	if err == nil && imported.String("sha256") != sha256 {
		err = errors.New("the computer did not confirm the archive checksum")
	}
	return err
}

// lendWorkspace copies root into the account's computer and returns the
// function that brings the changes back.
func (a *App) lendWorkspace(ctx context.Context, userID int64, root string, logf func(string)) (func(), error) {
	layout := workspacemirror.Layout{HomeDir: guestproto.Home, WorkspaceDir: guestproto.WorkspaceDir}
	mirror, report, err := workspacemirror.Open(ctx, cloudComputer{a.computer.Manager, userKey(userID)}, layout, root)
	if err != nil {
		return nil, err
	}
	logFiles(logf, "not copied into the guest workspace", report.Skipped)
	logf(fmt.Sprintf("[exec] copied %d file(s) from %s into the guest workspace", report.Copied, root))
	return func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), headlessSyncLimit)
		defer cancel()
		report, err := mirror.Close(ctx)
		if err != nil {
			logf("[exec] could not finish syncing the guest workspace: " + err.Error())
		}
		logFiles(logf, "changed on both sides and left as they are here", report.Conflicts)
		logFiles(logf, "not copied back", report.Failed)
		if report.KeptIn != "" {
			logf("[exec] the run's files are still on the computer in " + report.KeptIn)
		}
		logf(fmt.Sprintf("[exec] copied %d changed file(s) back to %s and removed %d", report.Copied, root, report.Removed))
	}, nil
}

func logFiles(logf func(string), what string, names []string) {
	if len(names) > 0 {
		logf(fmt.Sprintf("[exec] %d file(s) %s: %s", len(names), what, strings.Join(names[:min(10, len(names))], ", ")))
	}
}
