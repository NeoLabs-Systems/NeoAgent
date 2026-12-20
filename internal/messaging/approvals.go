package messaging

import (
	"context"
	"errors"
)

func (m *Manager) live(ctx context.Context, userID int64, agentID, platform string) (*managedConn, string) {
	agentID = m.resolveAgent(ctx, userID, agentID)
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.conns[connKey{userID: userID, agentID: agentID, platform: platform}], agentID
}

// ResolveAgent is the agent a value names.
func (m *Manager) ResolveAgent(ctx context.Context, userID int64, agentID string) string {
	return m.resolveAgent(ctx, userID, agentID)
}

// ConnectedAccessPolicy is the access policy of a connected platform, and
// whether it is connected.
func (m *Manager) ConnectedAccessPolicy(ctx context.Context, userID int64, agentID, platform string) (AccessPolicy, bool) {
	status, _ := m.GetPlatformStatus(ctx, userID, agentID, platform)["status"].(string)
	if status != StatusConnected {
		return AccessPolicy{}, false
	}
	policy, err := m.store.LoadAccessPolicy(ctx, userID, m.resolveAgent(ctx, userID, agentID), platform)
	if err != nil {
		return AccessPolicy{}, false
	}
	return policy, true
}

// SendPlain sends a fixed text to a chat as it is.
func (m *Manager) SendPlain(ctx context.Context, userID int64, agentID, platform, chatID, text string) error {
	mc, _ := m.live(ctx, userID, agentID, platform)
	if mc == nil || mc.platform == nil {
		return errors.New(platform + " is not connected")
	}
	res, err := mc.platform.SendMessage(ctx, chatID, text, SendOptions{})
	if err != nil {
		return err
	}
	return res.rejection()
}
