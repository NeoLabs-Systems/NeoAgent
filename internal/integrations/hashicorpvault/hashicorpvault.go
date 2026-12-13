// Package hashicorpvault is the HashiCorp Vault integration (OpenBao speaks the
// same API): secrets of a KV version 2 mount, behind the credential broker.
// Each secret path is one item; its keys are the item's fields.
package hashicorpvault

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/vaultkit"
)

//go:embed provider.json
var specJSON []byte

const (
	maxItems     = 1000
	maxListCalls = 200
	maxBody      = 4 << 20
	maxMessage   = 300
)

// New builds the HashiCorp Vault integration.
func New(svc *integrations.Services) *vaultkit.Provider {
	return vaultkit.New(svc, specJSON, &Backend{Net: vaultkit.NetworkFor(svc)})
}

// Backend reads a KV v2 mount; Net reaches the server.
type Backend struct {
	Net *vaultkit.Network
}

func (b *Backend) Fields() []vaultkit.Field {
	return []vaultkit.Field{
		{Key: "serverUrl", Label: "Server URL", Kind: "url", Required: true},
		{Key: "token", Label: "Token", Kind: "secret", Required: true},
		{Key: "mount", Label: "KV mount", Kind: "text", Default: "secret"},
		{Key: "namespace", Label: "Namespace", Kind: "text"},
	}
}

type server struct {
	b                      *Backend
	base, token, mount, ns string
}

func (b *Backend) server(cfg vaultkit.Config) (server, error) {
	base, err := b.Net.ServerURL(cfg["serverUrl"], "The Vault server")
	if err != nil {
		return server{}, err
	}
	mount := strings.Trim(strings.TrimSpace(cfg["mount"]), "/")
	if mount == "" {
		mount = "secret"
	}
	if err := checkPath(mount); err != nil {
		return server{}, err
	}
	return server{b: b, base: base, token: cfg["token"], mount: mount,
		ns: strings.TrimSpace(cfg["namespace"])}, nil
}

func checkPath(p string) error {
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return errors.New("The Vault path is not valid.")
		}
	}
	return nil
}

func escape(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	return strings.Join(segs, "/")
}

// call reads a Vault API path; found is false on 404.
func (s server) call(ctx context.Context, path string, into any) (found bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.base+"/v1/"+path, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("X-Vault-Token", s.token)
	req.Header.Set("X-Vault-Request", "true")
	if s.ns != "" {
		req.Header.Set("X-Vault-Namespace", s.ns)
	}
	resp, err := s.b.Net.HTTP().Do(req)
	if err != nil {
		return false, vaultkit.Unreachable(err, "The Vault server")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return false, err
	}
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return false, nil
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized:
		return false, errors.New("Vault denied the token access. Check its policy allows list and read on the mount.")
	case resp.StatusCode != http.StatusOK:
		var e struct{ Errors []string }
		_ = json.Unmarshal(body, &e)
		if len(e.Errors) > 0 {
			msg := e.Errors[0]
			if len(msg) > maxMessage {
				msg = msg[:maxMessage]
			}
			return false, fmt.Errorf("Vault: %s", msg)
		}
		return false, fmt.Errorf("Vault answered HTTP %d.", resp.StatusCode)
	}
	if err := json.Unmarshal(body, into); err != nil {
		return false, errors.New("Vault returned an unreadable answer.")
	}
	return true, nil
}

// list is the keys under a folder ("" is the mount's root); folders end in /.
func (s server) list(ctx context.Context, folder string) ([]string, error) {
	var out struct {
		Data struct {
			Keys []string `json:"keys"`
		} `json:"data"`
	}
	path := s.mount + "/metadata"
	if folder != "" {
		path += "/" + escape(strings.TrimSuffix(folder, "/"))
	}
	if _, err := s.call(ctx, path+"?list=true", &out); err != nil {
		return nil, err
	}
	return out.Data.Keys, nil
}

func (b *Backend) Check(ctx context.Context, cfg vaultkit.Config) (string, error) {
	s, err := b.server(cfg)
	if err != nil {
		return "", err
	}
	if _, err := s.list(ctx, ""); err != nil {
		return "", err
	}
	u, _ := url.Parse(s.base)
	return u.Host + " · " + s.mount, nil
}

// Items walks the mount's folders; each secret is listed by path, without
// reading its values.
func (b *Backend) Items(ctx context.Context, cfg vaultkit.Config) ([]credentials.Item, error) {
	s, err := b.server(cfg)
	if err != nil {
		return nil, err
	}
	paths := []string{}
	queue := []string{""}
	for calls := 0; len(queue) > 0 && calls < maxListCalls && len(paths) < maxItems; calls++ {
		folder := queue[0]
		queue = queue[1:]
		keys, err := s.list(ctx, folder)
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			if strings.HasSuffix(k, "/") {
				queue = append(queue, folder+k)
			} else if len(paths) < maxItems {
				paths = append(paths, folder+k)
			}
		}
	}
	sort.Strings(paths)
	items := make([]credentials.Item, 0, len(paths))
	for _, p := range paths {
		items = append(items, credentials.Item{ID: p, Name: p, URIs: []string{}, Partial: true})
	}
	return items, nil
}

// login keys are read as the item's username, password and address.
var (
	usernameKeys = []string{"username", "user", "login"}
	passwordKeys = []string{"password", "pass"}
	urlKeys      = []string{"url", "uri", "website"}
)

func (b *Backend) Item(ctx context.Context, cfg vaultkit.Config, ref string) (credentials.Item, error) {
	s, err := b.server(cfg)
	if err != nil {
		return credentials.Item{}, err
	}
	ref = strings.TrimSpace(ref)
	if err := checkPath(ref); err != nil {
		return credentials.Item{}, err
	}
	var out struct {
		Data struct {
			Data map[string]any `json:"data"`
		} `json:"data"`
	}
	found, err := s.call(ctx, s.mount+"/data/"+escape(ref), &out)
	if err != nil {
		return credentials.Item{}, err
	}
	if !found {
		return credentials.Item{}, errors.New("The Vault secret was not found.")
	}
	values := map[string]string{}
	keys := []string{}
	for k, v := range out.Data.Data {
		text, ok := v.(string)
		if !ok {
			raw, _ := json.Marshal(v)
			text = string(raw)
		}
		values[k] = text
		keys = append(keys, k)
	}
	sort.Strings(keys)
	it := credentials.Item{ID: ref, Name: ref, URIs: []string{}}
	pick := func(names []string) (string, bool) {
		for _, n := range names {
			if v, ok := values[n]; ok {
				return v, true
			}
		}
		return "", false
	}
	it.Username, _ = pick(usernameKeys)
	it.Password, it.HasPassword = pick(passwordKeys)
	if u, ok := pick(urlKeys); ok && u != "" {
		it.URIs = append(it.URIs, u)
	}
	for _, k := range keys {
		it.Fields = append(it.Fields, credentials.Field{ID: k, Name: k, Value: values[k], Type: 1})
	}
	return it, nil
}
