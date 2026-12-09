package mcpserver

import (
	"context"
)

// Servers a plugin brings are ordinary rows; these are the calls the hub
// makes to add, switch and remove them.

// AddServer stores a remote server for an agent and returns its id. It is
// added enabled and stopped: OAuth servers need the user to sign in once.
func (m *Manager) AddServer(ctx context.Context, userID int64, agentID, name, endpoint string, config map[string]any) (int64, error) {
	clean, err := ValidateEndpoint(endpoint)
	if err != nil {
		return 0, err
	}
	return m.store.Insert(ctx, userID, agentID, name, clean, config, true)
}

// ServerURLs maps the account's servers among ids to their URLs; ids that are
// gone are left out.
func (m *Manager) ServerURLs(ctx context.Context, userID int64, ids []int64) (map[int64]string, error) {
	out := map[int64]string{}
	for _, id := range ids {
		rows, err := m.store.rows(ctx, `WHERE id = ? AND user_id = ?`, id, userID)
		if err != nil {
			return nil, err
		}
		if len(rows) == 1 {
			out[id] = rows[0].Command
		}
	}
	return out, nil
}

// SetServerEnabled switches a server; switching it off also disconnects it.
func (m *Manager) SetServerEnabled(ctx context.Context, id int64, enabled bool) error {
	if _, err := m.store.DB.W.ExecContext(ctx, `UPDATE mcp_servers SET enabled = ? WHERE id = ?`, boolInt(enabled), id); err != nil {
		return err
	}
	if !enabled {
		m.Stop(id)
	}
	return nil
}

// RemoveServer disconnects and deletes a server.
func (m *Manager) RemoveServer(ctx context.Context, id int64) error {
	m.Stop(id)
	return m.store.Delete(ctx, id)
}
