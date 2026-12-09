// Package email is email as a messaging channel: people the agent may hear
// from write to its mailbox, and it answers in the same thread. Mail comes
// in over IMAP (IDLE where the server offers it, polling otherwise) and goes
// out over SMTP with an app password, the same account setup as the Email &
// Calendar integration (internal/mailbox).
//
// The agent cannot pick whom it writes to: a reply goes to someone allowed
// to message it (the access policy), and on the instance's shared mailbox
// only to the person whose chat the route belongs to (messaging.SharedRoute).
package email

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/mailbox"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

const name = "email"

// MediaStore keeps inbound images and audio for the agent.
type MediaStore interface {
	SaveInboundMedia(ctx context.Context, userID int64, media InboundMedia) (string, error)
}

// InboundMedia is one attachment to keep.
type InboundMedia struct {
	FilenameBase, Extension, ContentType string
	Content                              []byte
	MessageID                            string
}

// Deps is what the adapter needs beyond messaging.Config.
type Deps struct {
	// Media keeps image and audio attachments; without it they are named only.
	Media MediaStore
	// AgentName is the display name mail is sent under.
	AgentName func(userID int64, agentID string) string
}

// Settings reads an account from a connection's settings.
// The settings are the account form (mailbox.FormSetup).
func Settings(settings map[string]any) (mailbox.Account, error) {
	a, _, err := mailbox.Resolve(mailbox.FormSetup(settings))
	return a, err
}

// Factory builds email adapters.
func Factory(deps Deps) messaging.Factory {
	return func(cfg messaging.Config, ev messaging.Events) (messaging.Platform, error) {
		log := cfg.Log
		if log == nil {
			log = slog.Default()
		}
		p := &Platform{deps: deps, cfg: cfg, ev: ev, log: log, guard: messaging.NewAccessGuard(name, cfg, ev),
			status: messaging.StatusDisconnected, threads: map[string]mailbox.Message{}}
		if str, _ := cfg.Settings["email"].(string); str != "" {
			p.account, p.accountErr = Settings(cfg.Settings)
		} else {
			p.accountErr = &messaging.ConfigurationRequiredError{Message: "An email address and app password are required"}
		}
		return p, nil
	}
}

// Platform is one mailbox.
type Platform struct {
	deps    Deps
	cfg     messaging.Config
	ev      messaging.Events
	log     *slog.Logger
	guard   *messaging.AccessGuard
	account mailbox.Account
	// accountErr is why the settings name no usable account.
	accountErr error

	mu     sync.Mutex
	status string
	stop   context.CancelFunc
	done   chan struct{}
	// threads is the last message from each address, which a reply answers.
	threads map[string]mailbox.Message
}

func (p *Platform) Status() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.status
}

func (p *Platform) setStatus(s string) {
	p.mu.Lock()
	p.status = s
	p.mu.Unlock()
}

func (p *Platform) AuthInfo() map[string]any {
	if p.account.Email == "" {
		return nil
	}
	return map[string]any{"email": p.account.Email}
}

func (p *Platform) SetAccessPolicy(policy messaging.AccessPolicy) { p.guard.SetPolicy(policy) }
func (p *Platform) AccessPolicy() messaging.AccessPolicy          { return p.guard.Policy() }

// OwnerChatID is where the agent writes on its own: the first address
// allowed to message it.
func (p *Platform) OwnerChatID() string {
	for _, rule := range p.guard.Policy().DirectRules {
		if address := normalize(rule.Value); mailbox.ValidEmail(address) {
			return address
		}
	}
	return ""
}

// Connect signs in once, so a wrong password fails here, then keeps
// receiving until Disconnect.
func (p *Platform) Connect(ctx context.Context) error {
	if p.accountErr != nil {
		p.setStatus(messaging.StatusError)
		var required *messaging.ConfigurationRequiredError
		if errors.As(p.accountErr, &required) {
			return p.accountErr
		}
		return &messaging.ConfigurationRequiredError{Message: p.accountErr.Error()}
	}
	p.setStatus(messaging.StatusConnecting)
	if err := mailbox.Verify(ctx, p.account); err != nil {
		p.setStatus(messaging.StatusError)
		if errors.Is(err, mailbox.ErrRejected) {
			return &messaging.ConfigurationRequiredError{Message: err.Error()}
		}
		return err
	}
	p.mu.Lock()
	if p.stop != nil {
		p.stop()
	}
	run, stop := context.WithCancel(context.WithoutCancel(ctx))
	// Connected once the receiver has the inbox open and knows where new mail
	// starts; until then mail that arrives would count as already there.
	p.stop, p.done = stop, make(chan struct{})
	done := p.done
	p.mu.Unlock()
	go func() {
		defer close(done)
		p.receive(run)
	}()
	p.ev.Connected()
	return nil
}

func (p *Platform) Disconnect(context.Context) error {
	p.mu.Lock()
	stop, done := p.stop, p.done
	p.stop, p.done = nil, nil
	p.status = messaging.StatusDisconnected
	p.mu.Unlock()
	if stop != nil {
		stop()
		<-done
	}
	return nil
}

// normalize is an address as chats and rules name it.
func normalize(address string) string {
	address = strings.TrimSpace(strings.ToLower(address))
	address = strings.TrimPrefix(address, "mailto:")
	if i := strings.LastIndex(address, "<"); i >= 0 && strings.HasSuffix(address, ">") {
		address = address[i+1 : len(address)-1]
	}
	return address
}
