package neorouterapi

import (
	"context"
	"fmt"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
)

// RoleSandbox is the role that runs the person's sandbox computer.
const RoleSandbox = "sandbox"

// Roles are the kinds of work NeoAgent can send through a NeoRouter.
var Roles = neorouter.Roles{
	{Name: "chat", Kind: neorouter.KindChat},
	{Name: "system_one", Kind: neorouter.KindDecision},
	{Name: "transcription", Kind: neorouter.KindTranscription},
	{Name: "speech", Kind: neorouter.KindSpeech},
	{Name: "live", Kind: neorouter.KindLive},
	{Name: "embeddings", Kind: neorouter.KindEmbedding},
	{Name: "images", Kind: neorouter.KindImage},
	{Name: "search", Kind: neorouter.KindSearch},
	{Name: RoleSandbox, Kind: neorouter.KindSandbox},
}

// storedRoles reads a person's roles setting. An unset value means every role.
func storedRoles(value any) []string {
	var names []string
	switch v := value.(type) {
	case nil:
		return Roles.Names()
	case string:
		names = strings.Split(v, ",")
	case []string:
		names = v
	case []any:
		for _, item := range v {
			name, _ := item.(string)
			names = append(names, name)
		}
	}
	return Roles.Pick(names)
}

// ServerConnection is the connection the admin set up, kept in the
// environment; nil when there is none.
func (s *Service) ServerConnection() *neorouter.Connection {
	return neorouter.FromEnv(s.env.Get, Roles)
}

// UserConnection is a person's own connection, from their sign-in; nil when
// they have none.
func (s *Service) UserConnection(ctx context.Context, userID int64, agentID string) (*neorouter.Connection, error) {
	if userID == 0 || s.settings == nil {
		return nil, nil
	}
	key, address, roles, err := s.settings.NeoRouter(ctx, userID, agentID)
	if err != nil {
		return nil, fmt.Errorf("read NeoRouter settings: %w", err)
	}
	return neorouter.Connect(neorouter.ScopeUser, address, key, storedRoles(roles)), nil
}

// ConnectionFor is the person's own connection, else the server's.
func (s *Service) ConnectionFor(ctx context.Context, userID int64, agentID string) (*neorouter.Connection, error) {
	own, err := s.UserConnection(ctx, userID, agentID)
	if own != nil || err != nil {
		return own, err
	}
	return s.ServerConnection(), nil
}

// ForRole is the connection that handles role for this person, or nil.
func (s *Service) ForRole(ctx context.Context, userID int64, agentID, role string) (*neorouter.Connection, error) {
	conn, err := s.ConnectionFor(ctx, userID, agentID)
	if err != nil || !conn.HasRole(role) {
		return nil, err
	}
	return conn, nil
}

// SandboxesFor are the sandboxes a person can use, or nil when they have no
// NeoRouter or its sandbox role is switched off. A sandbox belongs to the
// person, not to one of their agents, so their default agent's connection
// decides.
func (s *Service) SandboxesFor(ctx context.Context, userID int64) (*neorouter.Sandboxes, error) {
	conn, err := s.ForRole(ctx, userID, s.agentID(ctx, userID, ""), RoleSandbox)
	if err != nil || conn == nil {
		return nil, err
	}
	return s.Sandboxes(conn), nil
}

// agentID is the agent raw names, the person's default one when it is empty.
func (s *Service) agentID(ctx context.Context, userID int64, raw string) string {
	if s.accounts != nil {
		return s.accounts.ResolveAgentID(ctx, userID, raw)
	}
	if raw == "" {
		return "main"
	}
	return raw
}
