package vaultkit

import (
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/ssrf"
)

// AllowPrivateEnv is the operator's switch for servers on the local network,
// the same one http_request reads.
const AllowPrivateEnv = "NEOAGENT_HTTP_ALLOW_PRIVATE"

// Network is how a backend reaches a server a person typed in. By default
// only public HTTPS hosts: on a shared instance a server URL must not become
// a way to probe the machine or its network. An operator who runs vaults on
// the local network sets NEOAGENT_HTTP_ALLOW_PRIVATE=true, which allows
// private and loopback addresses (never link-local, so never the cloud
// metadata service) and plain http to them.
type Network struct {
	AllowPrivate bool
	// Client replaces the client (tests).
	Client *http.Client
	once   sync.Once
}

// NetworkFor reads the operator's switch from the services' environment.
func NetworkFor(svc *integrations.Services) *Network {
	return &Network{AllowPrivate: strings.EqualFold(strings.TrimSpace(svc.Env(AllowPrivateEnv)), "true")}
}

// HTTP is the client; it never follows redirects, so a token is only ever
// sent to the server the person named.
func (n *Network) HTTP() *http.Client {
	n.once.Do(func() {
		if n.Client != nil {
			return
		}
		if n.AllowPrivate {
			n.Client = integrations.NewSelfHostedClient()
			return
		}
		c := ssrf.NewClient(ssrf.Options{})
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		n.Client = c
	})
	return n.Client
}

var errLocal = errors.New("Servers on the local network or this machine can only be used when the operator sets " +
	AllowPrivateEnv + "=true.")

// ServerURL checks a server address and returns it without a trailing slash:
// http(s), a host, no credentials, query or fragment; plain http and local
// hosts only when the operator allows the local network.
func (n *Network) ServerURL(raw, label string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", errors.New(label + " must be an https URL without credentials.")
	}
	if !n.AllowPrivate {
		host := strings.ToLower(u.Hostname())
		if addr, err := netip.ParseAddr(host); (err == nil && ssrf.CheckAddr(addr) != nil) ||
			host == "localhost" || strings.HasSuffix(host, ".localhost") {
			return "", errLocal
		}
		if u.Scheme != "https" {
			return "", errors.New(label + " must use https.")
		}
	}
	return strings.TrimRight(u.String(), "/"), nil
}

// Unreachable is the error for a request that did not reach the server.
func Unreachable(err error, label string) error {
	if errors.Is(err, ssrf.ErrBlocked) {
		return errLocal
	}
	return errors.New(label + " could not be reached.")
}
