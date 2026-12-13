// Package onepassword is the 1Password integration, behind the credential
// broker. It reads vaults with a service account token through the 1Password
// CLI (`op`), or from a 1Password Connect server over its REST API.
package onepassword

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/vaultkit"
)

//go:embed provider.json
var specJSON []byte

const (
	maxItems       = 1000
	maxOutputBytes = 16 << 20
	maxMessage     = 300
	fetchWorkers   = 8
)

// New builds the 1Password integration.
func New(svc *integrations.Services) *vaultkit.Provider {
	return vaultkit.New(svc, specJSON, &Backend{Net: vaultkit.NetworkFor(svc)})
}

// Backend reads 1Password. Run is for tests; nil runs the op binary
// (ONEPASSWORD_CLI_PATH or op on PATH). Net reaches a Connect server.
type Backend struct {
	Run func(ctx context.Context, token string, args ...string) ([]byte, error)
	Net *vaultkit.Network
}

func (b *Backend) Fields() []vaultkit.Field {
	return []vaultkit.Field{
		{Key: "token", Label: "Access token", Kind: "secret", Required: true},
		{Key: "connectUrl", Label: "Connect server URL", Kind: "url"},
	}
}

// ---- item shape shared by op and Connect ---------------------------------------

type item struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Vault struct {
		ID string `json:"id"`
	} `json:"vault"`
	URLs []struct {
		Href string `json:"href"`
	} `json:"urls"`
	Fields []struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Purpose string `json:"purpose"`
		Label   string `json:"label"`
		Value   string `json:"value"`
	} `json:"fields"`
}

// toItem converts a 1Password item; ref is "<vault id>/<item id>".
func toItem(raw item, partial bool) credentials.Item {
	it := credentials.Item{ID: raw.Vault.ID + "/" + raw.ID, Name: raw.Title, URIs: []string{}, Partial: partial}
	for _, u := range raw.URLs {
		if u.Href != "" {
			it.URIs = append(it.URIs, u.Href)
		}
	}
	for _, f := range raw.Fields {
		switch {
		case f.Purpose == "USERNAME" && it.Username == "":
			it.Username = f.Value
		case f.Purpose == "PASSWORD" && !it.HasPassword:
			it.Password, it.HasPassword = f.Value, true
		case f.Purpose == "NOTES":
		default:
			name := f.Label
			if name == "" {
				name = f.ID
			}
			kind := 0.0
			if f.Type == "CONCEALED" || f.Type == "OTP" {
				kind = 1
			}
			it.Fields = append(it.Fields, credentials.Field{ID: f.ID, Name: name, Value: f.Value, Type: kind})
		}
	}
	return it
}

func splitRef(ref string) (vault, id string, err error) {
	vault, id, ok := strings.Cut(strings.TrimSpace(ref), "/")
	if !ok || vault == "" || id == "" || strings.Contains(id, "/") {
		return "", "", errors.New("The 1Password item reference is not valid.")
	}
	return vault, id, nil
}

// ---- dispatch ------------------------------------------------------------------

func (b *Backend) connectURL(cfg vaultkit.Config) (string, error) {
	raw := strings.TrimSpace(cfg["connectUrl"])
	if raw == "" {
		return "", nil
	}
	return b.Net.ServerURL(raw, "The 1Password Connect URL")
}

func (b *Backend) Check(ctx context.Context, cfg vaultkit.Config) (string, error) {
	base, err := b.connectURL(cfg)
	if err != nil {
		return "", err
	}
	if base != "" {
		var vaults []struct{ ID string }
		if err := b.get(ctx, base, cfg["token"], "/v1/vaults", &vaults); err != nil {
			return "", err
		}
		u, _ := url.Parse(base)
		return "Connect · " + u.Host, nil
	}
	out, err := b.op(ctx, cfg["token"], "whoami", "--format", "json")
	if err != nil {
		return "", err
	}
	var who struct {
		URL string `json:"url"`
	}
	_ = json.Unmarshal(out, &who)
	if who.URL != "" {
		return strings.TrimPrefix(strings.TrimPrefix(who.URL, "https://"), "http://"), nil
	}
	return "Service account", nil
}

func (b *Backend) Items(ctx context.Context, cfg vaultkit.Config) ([]credentials.Item, error) {
	base, err := b.connectURL(cfg)
	if err != nil {
		return nil, err
	}
	var raws []item
	if base != "" {
		var vaults []struct{ ID string }
		if err := b.get(ctx, base, cfg["token"], "/v1/vaults", &vaults); err != nil {
			return nil, err
		}
		for _, v := range vaults {
			var page []item
			if err := b.get(ctx, base, cfg["token"], "/v1/vaults/"+url.PathEscape(v.ID)+"/items", &page); err != nil {
				return nil, err
			}
			raws = append(raws, page...)
		}
	} else {
		out, err := b.op(ctx, cfg["token"], "item", "list", "--format", "json")
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(out, &raws); err != nil {
			return nil, errors.New("1Password returned an unreadable item list.")
		}
	}
	if len(raws) > maxItems {
		raws = raws[:maxItems]
	}
	items := make([]credentials.Item, 0, len(raws))
	for _, r := range raws {
		items = append(items, toItem(r, true))
	}
	return items, nil
}

func (b *Backend) Item(ctx context.Context, cfg vaultkit.Config, ref string) (credentials.Item, error) {
	vault, id, err := splitRef(ref)
	if err != nil {
		return credentials.Item{}, err
	}
	base, err := b.connectURL(cfg)
	if err != nil {
		return credentials.Item{}, err
	}
	var raw item
	if base != "" {
		path := "/v1/vaults/" + url.PathEscape(vault) + "/items/" + url.PathEscape(id)
		if err := b.get(ctx, base, cfg["token"], path, &raw); err != nil {
			return credentials.Item{}, err
		}
	} else {
		out, err := b.op(ctx, cfg["token"], "item", "get", id, "--vault", vault, "--format", "json", "--reveal")
		if err != nil {
			return credentials.Item{}, err
		}
		if err := json.Unmarshal(out, &raw); err != nil {
			return credentials.Item{}, errors.New("1Password returned an unreadable item.")
		}
	}
	return toItem(raw, false), nil
}

// ---- Connect ---------------------------------------------------------------------

func (b *Backend) get(ctx context.Context, base, token, path string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := b.Net.HTTP().Do(req)
	if err != nil {
		return vaultkit.Unreachable(err, "The 1Password Connect server")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxOutputBytes))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		var e struct{ Message string }
		_ = json.Unmarshal(body, &e)
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return errors.New("1Password Connect rejected the access token.")
		}
		if e.Message != "" {
			return fmt.Errorf("1Password Connect: %s", clip(e.Message))
		}
		return fmt.Errorf("1Password Connect answered HTTP %d.", resp.StatusCode)
	}
	if err := json.Unmarshal(body, into); err != nil {
		return errors.New("1Password Connect returned an unreadable answer.")
	}
	return nil
}

// ---- op CLI ------------------------------------------------------------------------

var opError = regexp.MustCompile(`^\[ERROR\]\s+\S+\s+\S+\s+`)

func clip(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > maxMessage {
		s = s[:maxMessage]
	}
	return s
}

func (b *Backend) op(ctx context.Context, token string, args ...string) ([]byte, error) {
	if b.Run != nil {
		return b.Run(ctx, token, args...)
	}
	bin := os.Getenv("ONEPASSWORD_CLI_PATH")
	if bin == "" {
		path, err := exec.LookPath("op")
		if err != nil {
			return nil, errors.New("The 1Password CLI is not installed. Install the op command (or set ONEPASSWORD_CLI_PATH), or use a 1Password Connect server.")
		}
		bin = path
	}
	home, err := os.MkdirTemp("", "neoagent-op-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(home)
	cmd := exec.CommandContext(ctx, bin, args...)
	// Only what op needs: never the server's own environment.
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "OP_SERVICE_ACCOUNT_TOKEN=" + token,
		"OP_INTEGRATION_NAME=NeoAgent", "OP_CACHE=false"}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &limited{w: &stdout}, &limited{w: &stderr}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("1Password did not answer in time.")
		}
		msg := clip(opError.ReplaceAllString(lastLine(stderr.String()), ""))
		if msg == "" {
			msg = "the op command failed"
		}
		return nil, fmt.Errorf("1Password: %s", msg)
	}
	return stdout.Bytes(), nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}

// limited drops output past maxOutputBytes.
type limited struct {
	w *bytes.Buffer
}

func (l *limited) Write(p []byte) (int, error) {
	if room := maxOutputBytes - l.w.Len(); room > 0 {
		if len(p) > room {
			l.w.Write(p[:room])
		} else {
			l.w.Write(p)
		}
	}
	return len(p), nil
}
