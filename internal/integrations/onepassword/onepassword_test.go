package onepassword

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations/vaultkit"
)

const full = `{"id":"i1","title":"GitHub","vault":{"id":"v1"},"urls":[{"href":"https://github.com"}],
"fields":[{"id":"username","type":"STRING","purpose":"USERNAME","label":"username","value":"octo"},
{"id":"password","type":"CONCEALED","purpose":"PASSWORD","label":"password","value":"hunter22"},
{"id":"notesPlain","type":"STRING","purpose":"NOTES","label":"notes","value":"x"},
{"id":"abc","type":"CONCEALED","label":"api token","value":"tok_1"}]}`

func TestServiceAccountThroughTheCLI(t *testing.T) {
	var calls []string
	b := &Backend{Net: &vaultkit.Network{}, Run: func(_ context.Context, token string, args ...string) ([]byte, error) {
		if token != "ops_x" {
			t.Fatalf("token = %q", token)
		}
		calls = append(calls, strings.Join(args, " "))
		switch args[0] + " " + args[1] {
		case "whoami --format":
			return []byte(`{"url":"https://acme.1password.com","user_type":"SERVICE_ACCOUNT"}`), nil
		case "item list":
			return []byte(`[{"id":"i1","title":"GitHub","vault":{"id":"v1"},"urls":[{"href":"https://github.com"}]}]`), nil
		case "item get":
			return []byte(full), nil
		}
		return nil, nil
	}}
	ctx, cfg := context.Background(), vaultkit.Config{"token": "ops_x"}
	if account, err := b.Check(ctx, cfg); err != nil || account != "acme.1password.com" {
		t.Fatalf("check = %q, %v", account, err)
	}
	items, err := b.Items(ctx, cfg)
	if err != nil || len(items) != 1 || items[0].ID != "v1/i1" || !items[0].Partial {
		t.Fatalf("items = %+v, %v", items, err)
	}
	it, err := b.Item(ctx, cfg, "v1/i1")
	if err != nil || it.Username != "octo" || it.Password != "hunter22" || it.Read("api token") != "tok_1" || len(it.Fields) != 1 {
		t.Fatalf("item = %+v, %v", it, err)
	}
	if calls[2] != "item get i1 --vault v1 --format json --reveal" {
		t.Fatalf("calls = %q", calls)
	}
	if _, err := b.Item(ctx, cfg, "no-vault"); err == nil {
		t.Fatal("a reference without a vault was read")
	}
}

func TestConnectServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer conn_tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/v1/vaults":
			w.Write([]byte(`[{"id":"v1"}]`))
		case "/v1/vaults/v1/items":
			w.Write([]byte(`[{"id":"i1","title":"GitHub","vault":{"id":"v1"}}]`))
		case "/v1/vaults/v1/items/i1":
			w.Write([]byte(full))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	b := &Backend{Net: &vaultkit.Network{AllowPrivate: true, Client: srv.Client()}}
	ctx, cfg := context.Background(), vaultkit.Config{"token": "conn_tok", "connectUrl": srv.URL + "/"}
	if _, err := b.Check(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	items, err := b.Items(ctx, cfg)
	if err != nil || len(items) != 1 || items[0].ID != "v1/i1" {
		t.Fatalf("items = %+v, %v", items, err)
	}
	if it, err := b.Item(ctx, cfg, "v1/i1"); err != nil || it.Password != "hunter22" {
		t.Fatalf("item = %+v, %v", it, err)
	}
	cfg["token"] = "wrong"
	if _, err := b.Check(ctx, cfg); err == nil || !strings.Contains(err.Error(), "rejected") {
		t.Fatalf("bad token: %v", err)
	}
}
