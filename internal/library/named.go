package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/files"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

// named is the entry of a file that an answer of a run names as its agent knows
// it: by the address of one the server keeps, or by its path in the workspace.
func (a *API) named(r *http.Request, userID int64, _ map[string]any) (any, error) {
	ctx, q := r.Context(), r.URL.Query()
	if id, err := files.ArtifactIDFromReference(q.Get("path")); err != nil || id != "" {
		return a.Artifacts.one(ctx, userID, id)
	}
	computer, err := a.Library.computerOf(ctx, userID, q.Get("run"))
	if err != nil {
		return nil, err
	}
	at := workspacePath(q.Get("path"))
	there, err := a.Library.cfg.Computers.Folder(ctx, userID, computer, path.Dir(at))
	if err != nil {
		return nil, a.explain(r, err, place{userID, computer, at})
	}
	for _, f := range there {
		if f.Path == at {
			item := fileItem(computer, at, f.Folder, f.Size)
			item.At = iso(f.Changed)
			return item, nil
		}
	}
	if len(there) < wholeFolder {
		return nil, ErrGone
	}
	return fileItem(computer, at, false, 0), nil
}

// computerOf is the computer whose workspace the paths in an answer of a run are
// in: the one it used last, or else the one it was started for.
func (s *Service) computerOf(ctx context.Context, userID int64, runID string) (string, error) {
	var target string
	err := s.cfg.DB.R.QueryRowContext(ctx, `SELECT COALESCE((
			SELECT CASE json_extract(s.tool_input, '$._device.provider') WHEN 'local' THEN 'local:' || json_extract(s.tool_input, '$._device.id') ELSE json_extract(s.tool_input, '$._device.provider') END
			FROM agent_steps s WHERE s.run_id = r.id AND json_valid(s.tool_input) AND json_extract(s.tool_input, '$._device.provider') IS NOT NULL
			ORDER BY s.step_index DESC LIMIT 1), r.device_target, '')
		FROM agent_runs r WHERE r.id = ? AND r.user_id = ?`, runID, userID).Scan(&target)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("library: computer of a run: %w", err)
	}
	return s.cfg.Computers.Meant(ctx, userID, target), nil
}

// workspacePath is a path as agents and apps write it, from where the workspace
// starts. The computer keeps it inside.
func workspacePath(written string) string {
	return path.Clean(strings.TrimPrefix(guestproto.FromWorkspacePath(written, "."), "/"))
}
