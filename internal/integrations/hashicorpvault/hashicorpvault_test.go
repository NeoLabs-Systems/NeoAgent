package hashicorpvault

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations/vaultkit"
)

func TestReadsTheKVMount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Vault-Token") != "hvs.x" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/v1/kv/metadata":
			w.Write([]byte(`{"data":{"keys":["github","apps/"]}}`))
		case "/v1/kv/metadata/apps":
			w.Write([]byte(`{"data":{"keys":["stripe"]}}`))
		case "/v1/kv/data/apps/stripe":
			w.Write([]byte(`{"data":{"data":{"token":"sk_1","url":"https://api.stripe.com","retries":3}}}`))
		case "/v1/kv/data/github":
			w.Write([]byte(`{"data":{"data":{"username":"octo","password":"hunter22"}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	b := &Backend{Net: &vaultkit.Network{AllowPrivate: true, Client: srv.Client()}}
	ctx := context.Background()
	cfg := vaultkit.Config{"serverUrl": srv.URL, "token": "hvs.x", "mount": "kv"}
	if account, err := b.Check(ctx, cfg); err != nil || !strings.HasSuffix(account, "· kv") {
		t.Fatalf("check = %q, %v", account, err)
	}
	items, err := b.Items(ctx, cfg)
	if err != nil || len(items) != 2 || items[0].ID != "apps/stripe" || items[1].ID != "github" || !items[0].Partial {
		t.Fatalf("items = %+v, %v", items, err)
	}
	stripe, err := b.Item(ctx, cfg, "apps/stripe")
	if err != nil || stripe.Read("token") != "sk_1" || stripe.Read("retries") != "3" || len(stripe.URIs) != 1 || stripe.HasPassword {
		t.Fatalf("stripe = %+v, %v", stripe, err)
	}
	gh, err := b.Item(ctx, cfg, "github")
	if err != nil || gh.Username != "octo" || gh.Password != "hunter22" {
		t.Fatalf("github = %+v, %v", gh, err)
	}
	if _, err := b.Item(ctx, cfg, "../sys/raw"); err == nil {
		t.Fatal("a path outside the mount was read")
	}
	cfg["token"] = "nope"
	if _, err := b.Check(ctx, cfg); err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("bad token: %v", err)
	}
}
