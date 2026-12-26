package neorouterapi

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
)

// connect starts the sign-in that fetches a key for the server or the person.
func (s *Service) connect(ctx context.Context, scope string, userID int64, agentID, address string) (neorouter.SignInStarted, error) {
	return s.BeginSignIn(ctx, neorouter.SignIn{
		Owner: owner(userID), Scope: scope, Address: address,
		Save: func(ctx context.Context, conn *neorouter.Connection) error { return s.save(ctx, conn, userID, agentID) },
	})
}

func owner(userID int64) string { return strconv.FormatInt(userID, 10) }

func (s *Service) save(ctx context.Context, conn *neorouter.Connection, userID int64, agentID string) error {
	offer, _ := s.DescribeOffer(ctx, conn, false)
	if conn.Scope == neorouter.ScopeServer {
		if err := s.setServer(conn); err != nil {
			return err
		}
	} else {
		if s.settings == nil {
			return errors.New("settings store is not configured")
		}
		decides := offer != nil && offer.Roles["system_one"] > 0
		if err := s.settings.SaveUserNeoRouter(ctx, userID, agentID, conn.APIBase, conn.APIKey, conn.Roles, decides); err != nil {
			return err
		}
	}
	return s.applyLiveChoice(ctx, conn, conn.Scope, userID, agentID, false, offer)
}

func (s *Service) setServer(conn *neorouter.Connection) error {
	for name, value := range neorouter.Env(conn) {
		if err := s.env.Set(name, value); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) disconnect(ctx context.Context, scope string, userID int64, agentID string) error {
	if scope == neorouter.ScopeServer {
		if err := s.setServer(nil); err != nil {
			return err
		}
	} else if s.settings != nil {
		if err := s.settings.ClearUserNeoRouter(ctx, userID, agentID); err != nil {
			return err
		}
	}
	return s.applyLiveChoice(ctx, nil, scope, userID, agentID, false, nil)
}

// updateRoles stores which work goes through a connection and returns the
// known roles of names.
func (s *Service) updateRoles(ctx context.Context, scope string, userID int64, agentID string, names []string) ([]string, error) {
	roles := Roles.Pick(names)
	var conn *neorouter.Connection
	if scope == neorouter.ScopeServer {
		if err := s.env.Set(neorouter.EnvRoles, neorouter.RolesEnv(roles)); err != nil {
			return nil, err
		}
		conn = s.ServerConnection()
	} else {
		if s.settings != nil {
			if err := s.settings.UpdateUserRoles(ctx, userID, agentID, roles); err != nil {
				return nil, err
			}
		}
		conn, _ = s.UserConnection(ctx, userID, agentID)
	}
	_ = s.applyLiveChoice(ctx, conn, scope, userID, agentID, false, nil)
	return roles, nil
}

const envLiveProvider = "VOICE_LIVE_PROVIDER"

// liveProviders are the live-voice providers behind NeoRouter's protocols, the
// preferred one first.
var liveProviders = []struct{ protocol, provider string }{
	{"openai_live", "neorouter_openai"},
	{"gemini_live", "neorouter_google"},
}

func liveProviderFor(offer *neorouter.Offer) string {
	if offer != nil {
		for _, live := range liveProviders {
			if slices.Contains(offer.LiveProtocols, live.protocol) {
				return live.provider
			}
		}
	}
	return ""
}

func isNeoRouterLive(provider string) bool {
	for _, live := range liveProviders {
		if live.provider == provider {
			return true
		}
	}
	return false
}

// applyLiveChoice updates the live-voice provider when NeoRouter's live role or
// its live models change.
func (s *Service) applyLiveChoice(ctx context.Context, conn *neorouter.Connection, scope string, userID int64, agentID string, onlyIfUnusable bool, offer *neorouter.Offer) error {
	var current string
	if scope == neorouter.ScopeServer {
		current = s.env.Get(envLiveProvider)
	} else if s.settings != nil {
		var err error
		if current, err = s.settings.GetVoiceLiveProvider(ctx, userID, agentID); err != nil {
			return err
		}
	}
	next := current
	if conn.HasRole("live") {
		if offer == nil {
			offer, _ = s.DescribeOffer(ctx, conn, false)
		}
		routed, usable := liveProviderFor(offer), false
		if s.settings != nil && current != "" {
			usable, _ = s.settings.IsLiveProviderUsable(ctx, scope, userID, agentID, current)
		}
		keep := onlyIfUnusable && usable && (!isNeoRouterLive(current) || routed == current)
		if !keep && routed != "" {
			next = routed
		}
	} else if isNeoRouterLive(current) {
		next = ""
	}
	if next == current {
		return nil
	}
	if scope == neorouter.ScopeServer {
		return s.env.Set(envLiveProvider, next)
	}
	if s.settings != nil {
		return s.settings.SetVoiceLiveProvider(ctx, userID, agentID, next)
	}
	return nil
}
