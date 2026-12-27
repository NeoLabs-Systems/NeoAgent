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
	errAdmins   = errors.New("Only admins can share an integration or change a shared one.")
)

// Service installs custom integrations and offers them to the Manager. An
// integration belongs to the account that installed it; an admin can share one
// with everybody, and then it is in the hands of the admins. Sharing never
// covers accounts: everyone connects their own.
type Service struct {
	svc     *integrations.Services
	store   store
	log     *slog.Logger
	isAdmin func(ctx context.Context, userID int64) bool

	mu sync.Mutex
	// built holds the provider of each installed row, as it was
	// when built.
	built map[int64]builtProvider
}

type builtProvider struct {
	row      row
	provider *Provider
}

// NewService builds the service. isAdmin tells who may share.
func NewService(svc *integrations.Services, log *slog.Logger, isAdmin func(ctx context.Context, userID int64) bool) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{svc: svc, store: store{db: svc.DB}, log: log, isAdmin: isAdmin, built: map[int64]builtProvider{}}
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

// Providers are the integrations one account is offered: its own and the
// shared ones.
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
	if b, ok := s.built[r.ID]; ok && b.row == r {
		return b.provider, nil
	}
	m, err := s.manifest(r)
	if err != nil {
		return nil, err
	}
	p, err := newProvider(s.svc, m, func(snap *integrations.Snapshot, scope integrations.Scope) {
		snap.Extra["shared"] = r.Shared
		snap.Extra["manageable"] = s.manages(context.Background(), scope.UserID, &r)
	})
	if err != nil {
		return nil, err
	}
	s.built[r.ID] = builtProvider{row: r, provider: p}
	return p, nil
}

// manages says who may update, remove or share an integration: its owner, or
// the admins once it is shared.
func (s *Service) manages(ctx context.Context, userID int64, r *row) bool {
	if r.Shared {
		return s.isAdmin(ctx, userID)
	}
	return r.UserID == userID
}

// managed finds an integration the account may change.
func (s *Service) managed(ctx context.Context, userID int64, name string) (*row, error) {
	r, err := s.store.find(ctx, userID, name)
	switch {
	case err != nil:
		return nil, err
	case r == nil:
		return nil, errNotFound
	case !s.manages(ctx, userID, r):
		return nil, errAdmins
	}
	return r, nil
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
	r, err := s.store.find(ctx, userID, m.Name)
	if err != nil || r == nil {
		return review, err
	}
	// Someone else's shared one stays as it is; this account gets its own.
	if review.previous = r; r.UserID == userID && !s.manages(ctx, userID, r) {
		return nil, errAdmins
	}
	previous, err := s.manifest(*r)
	if err != nil {
		// Unreadable, so anything may have changed.
		previous = &Manifest{Label: m.Name}
	}
	review.Replaces = previous.Label
	review.Reconnect = needsReconnect(previous, m)
	review.Shared = r.Shared && s.manages(ctx, userID, r)
	return review, nil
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
// name. An admin's upload updates a shared one for everybody.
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
	next := &row{UserID: userID, Name: review.Name}
	replace := review.previous != nil && s.manages(ctx, userID, review.previous)
	if replace {
		*next = *review.previous
	}
	next.Sealed, next.Secrets = sealed, secrets
	// First of all, so the new manifest never meets credentials it may not have.
	if review.Reconnect {
		if err := s.store.expire(ctx, next); err != nil {
			return nil, err
		}
	}
	if replace {
		return review, s.store.update(ctx, next)
	}
	ok, err := s.store.add(ctx, next, maxPerUser, review.previous != nil)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("You can install up to %d integrations of your own. Remove one first.", maxPerUser)
	}
	return review, nil
}

// Share offers an integration to everybody on the server, or takes it back
// and disconnects the accounts other people connected to it.
func (s *Service) Share(ctx context.Context, userID int64, name string, shared bool) error {
	if shared && !s.Enabled() {
		return errDisabled
	}
	r, err := s.managed(ctx, userID, name)
	if err != nil {
		return err
	}
	if !s.isAdmin(ctx, userID) {
		return errAdmins
	}
	if r.Shared == shared {
		return nil
	}
	ok, err := s.store.share(ctx, r, shared)
	if err == nil && !ok {
		err = fmt.Errorf("Another integration named %q is already shared.", name)
	}
	return err
}

// Remove uninstalls an integration and disconnects its accounts. It works
// while the feature is off, so people can still clean up.
func (s *Service) Remove(ctx context.Context, userID int64, name string) error {
	r, err := s.managed(ctx, userID, name)
	if err != nil {
		return err
	}
	return s.store.remove(ctx, r)
}

// OfferedTriggers are the triggers of one integration.
type OfferedTriggers struct {
	Key, Label, Description string
	Triggers                []TriggerView
}

// Triggers lists the triggers of the integrations an account is offered.
func (s *Service) Triggers(ctx context.Context, userID int64) ([]OfferedTriggers, error) {
	providers, err := s.Providers(ctx, userID)
	var out []OfferedTriggers
	for _, p := range providers {
		if p, ok := p.(*Provider); ok && len(p.m.Triggers) > 0 {
			out = append(out, OfferedTriggers{p.m.Key(), p.m.Label, p.m.Description, p.m.triggerViews()})
		}
	}
	return out, err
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
