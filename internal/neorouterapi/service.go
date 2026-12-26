package neorouterapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/NeoLabs-Systems/neoagent/internal/cloudsec"
	"github.com/NeoLabs-Systems/neolabs-go/neorouter"
)

// EnvStore reads and persists server-wide environment settings.
type EnvStore interface {
	Get(key string) string
	Set(key, value string) error
}

// SettingsStore reads and updates per-user/agent NeoRouter and voice settings.
type SettingsStore interface {
	NeoRouter(ctx context.Context, userID int64, agentID string) (apiKey, baseURL string, roles any, err error)
	SaveUserNeoRouter(ctx context.Context, userID int64, agentID, baseURL, apiKey string, roles []string, enableSystemOne bool) error
	ClearUserNeoRouter(ctx context.Context, userID int64, agentID string) error
	UpdateUserRoles(ctx context.Context, userID int64, agentID string, roles []string) error
	GetVoiceLiveProvider(ctx context.Context, userID int64, agentID string) (string, error)
	SetVoiceLiveProvider(ctx context.Context, userID int64, agentID, provider string) error
	IsLiveProviderUsable(ctx context.Context, scope string, userID int64, agentID, provider string) (bool, error)
}

// Accounts provides user admin status and agent ID resolution.
type Accounts interface {
	IsAdmin(ctx context.Context, userID int64) bool
	ResolveAgentID(ctx context.Context, userID int64, rawAgentID string) string
}

// Config configures the NeoRouter service.
type Config struct {
	Env      EnvStore
	Settings SettingsStore
	Accounts Accounts
	Checker  *cloudsec.Checker
	// AllowPrivate lets people connect a NeoRouter on a private network. The
	// server's own may always be on one.
	AllowPrivate bool
	// HTTPClient replaces the guarded clients, for tests.
	HTTPClient *http.Client
	Log        *slog.Logger
}

// Service is the NeoRouter client with NeoAgent's connections.
type Service struct {
	*neorouter.Client
	env      EnvStore
	settings SettingsStore
	accounts Accounts
	checker  *cloudsec.Checker
}

type nopEnv struct{}

func (nopEnv) Get(string) string        { return "" }
func (nopEnv) Set(string, string) error { return nil }

// New creates a NeoRouter Service. Close it when the app stops.
func New(cfg Config) *Service {
	s := &Service{env: cfg.Env, settings: cfg.Settings, accounts: cfg.Accounts, checker: cfg.Checker}
	if s.env == nil {
		s.env = nopEnv{}
	}
	if s.checker == nil {
		s.checker = &cloudsec.Checker{}
	}
	s.Client = neorouter.New(neorouter.Options{
		ClientID: "neoagent", AppName: "NeoAgent", Roles: Roles,
		Server: s.ServerConnection, AllowPrivate: cfg.AllowPrivate, HTTPClient: cfg.HTTPClient, Log: cfg.Log,
	})
	return s
}
