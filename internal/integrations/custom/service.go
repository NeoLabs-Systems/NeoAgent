package custom

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
)

// EnabledEnv is the admin's server-wide switch; custom integrations are on
// unless it says otherwise.
const EnabledEnv = "NEOAGENT_CUSTOM_INTEGRATIONS_ENABLED"

// maxPerUser is how many integrations one account can install.
const maxPerUser = 20

var (
	errDisabled = errors.New("Custom integrations are turned off on this server.")
	errNotFound = errors.New("That integration is not installed.")
)

// Service installs custom integrations and offers them to the Manager.
type Service struct {
	svc   *integrations.Services
	store store
	log   *slog.Logger

	mu sync.Mutex
	// built holds the provider of each installed row, with the sealed manifest
	// and secrets it was built from.
	built map[int64]builtProvider
}

type builtProvider struct {
	sealed   [2]string
	provider *Provider
}

// NewService builds the service.
func NewService(svc *integrations.Services, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{svc: svc, store: store{db: svc.DB}, log: log, built: map[int64]builtProvider{}}
}

// Enabled is the admin's switch. Turning it off keeps what people installed
// but offers none of it, to them or their agents.
func (s *Service) Enabled() bool {
	switch strings.ToLower(strings.TrimSpace(s.svc.Env(EnabledEnv))) {
	case "", "1", "true", "yes", "on":
		return true
	}
	return false
}

// Providers are the integrations one account installed.
func (s *Service) Providers(ctx context.Context, userID int64) ([]integrations.Provider, error) {
	if !s.Enabled() {
		return nil, nil
	}
	rows, err := s.store.list(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []integrations.Provider
	for _, r := range rows {
		p, err := s.provider(r)
		if err != nil {
			// One unreadable manifest must not take the others away.
			s.log.Warn("custom integration cannot be loaded", "id", r.ID, "error", err)
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *Service) provider(r row) (*Provider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, ok := s.built[r.ID]; ok && b.sealed == [2]string{r.Sealed, r.Secrets} {
		return b.provider, nil
	}
	m, err := s.manifest(r)
	if err != nil {
		return nil, err
	}
	p, err := newProvider(s.svc, m)
	if err != nil {
		return nil, err
	}
	s.built[r.ID] = builtProvider{sealed: [2]string{r.Sealed, r.Secrets}, provider: p}
	return p, nil
}

func (s *Service) manifest(r row) (*Manifest, error) {
	plain, err := s.svc.Open(r.Sealed)
	if err != nil {
		return nil, err
	}
	secrets, err := s.svc.Open(r.Secrets)
	if err != nil {
		return nil, err
	}
	return ParseManifest([]byte(plain), []byte(secrets))
}

// Inspect says what installing an archive would add, changing nothing.
func (s *Service) Inspect(ctx context.Context, userID int64, archive []byte) (*Review, error) {
	if !s.Enabled() {
		return nil, errDisabled
	}
	m, err := ReadArchive(archive)
	if err != nil {
		return nil, err
	}
	review := m.review()
	previous, err := s.installed(ctx, userID, m.Name)
	if err != nil {
		return nil, err
	}
	if previous != nil {
		review.Replaces = previous.Label
		review.Reconnect = needsReconnect(previous, m)
	}
	return review, nil
}

func (s *Service) installed(ctx context.Context, userID int64, name string) (*Manifest, error) {
	r, err := s.store.find(ctx, userID, name)
	if err != nil || r == nil {
		return nil, err
	}
	m, err := s.manifest(*r)
	if err != nil {
		// Unreadable, so anything may have changed.
		return &Manifest{Label: name}, nil
	}
	return m, nil
}

// needsReconnect reports an update that would send stored sign-in details
// somewhere the person did not agree to, or that asks for new ones.
func needsReconnect(old, next *Manifest) bool {
	if old.base == nil {
		return true
	}
	for _, o := range next.Origins() {
		if !slices.Contains(old.Origins(), o) {
			return true
		}
	}
	for _, f := range next.Fields {
		known := slices.ContainsFunc(old.Fields, func(o Field) bool { return o.ID == f.ID && (f.Optional || !o.Optional) })
		if !known && !f.Optional {
			return true
		}
	}
	return false
}

// Install adds the integration of an archive, or updates the one of the same
// name.
func (s *Service) Install(ctx context.Context, userID int64, archive []byte) (*Review, error) {
	review, err := s.Inspect(ctx, userID, archive)
	if err != nil {
		return nil, err
	}
	sealed, err := s.svc.Seal(review.manifest.encode())
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(review.manifest.secrets)
	if err != nil {
		return nil, err
	}
	secrets, err := s.svc.Seal(string(raw))
	if err != nil {
		return nil, err
	}
	ok, err := s.store.save(ctx, userID, review.Name, sealed, secrets, maxPerUser, review.Reconnect)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("You can install up to %d integrations of your own. Remove one first.", maxPerUser)
	}
	return review, nil
}

// Remove uninstalls an integration and disconnects its accounts. It works
// while the feature is off, so people can still clean up.
func (s *Service) Remove(ctx context.Context, userID int64, name string) error {
	ok, err := s.store.remove(ctx, userID, name)
	if err != nil {
		return err
	}
	if !ok {
		return errNotFound
	}
	return nil
}

// CheckTrigger says what is wrong with a task's choice of trigger.
func (s *Service) CheckTrigger(ctx context.Context, userID int64, providerKey, trigger string, params map[string]any) error {
	if !s.Enabled() {
		return errDisabled
	}
	r, err := s.store.find(ctx, userID, strings.TrimPrefix(providerKey, KeyPrefix))
	if err != nil {
		return err
	}
	if r == nil {
		return errNotFound
	}
	p, err := s.provider(*r)
	if err != nil {
		return err
	}
	return p.CheckTrigger(trigger, params)
}
