package manager

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/cli"

	"github.com/NeoLabs-Systems/neoagent/internal/companion"
)

func TestParseConnectInputTakesWhatTheAppShows(t *testing.T) {
	for input, want := range map[string][2]string{
		"neoagent connect https://agent.example.com abc_123":                                {"https://agent.example.com", "abc_123"},
		"bash <(curl -fsSL https://x/install.sh) connect https://agent.example.com abc_123": {"https://agent.example.com", "abc_123"},
		"  https://agent.example.com   abc_123 ":                                            {"https://agent.example.com", "abc_123"},
		"agent.example.com":                                                                 {"agent.example.com", ""},
		"":                                                                                  {"", ""},
	} {
		server, code := parseConnectInput(input)
		if server != want[0] || code != want[1] {
			t.Errorf("%q: got %q %q, want %q %q", input, server, code, want[0], want[1])
		}
	}
}

// The guided flow asks for the rest, explains a refused code and stops
// quietly when the user does not want another try; nothing is saved.
func TestConnectGuidedAsksAndStopsOnARefusedCode(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/api/computer/devices/pair" {
			t.Errorf("unexpected %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"Pairing code expired"}`))
	}))
	defer srv.Close()
	a := newTestApp(t)
	var out bytes.Buffer
	a.UI.Out, a.UI.Err = &out, &out
	a.UI.In = strings.NewReader("ftp://files.example.com\n" + srv.URL + "\nabc123\n\nn\n")
	err := a.connectGuided(context.Background())
	if !errors.Is(err, cli.ErrCancelled) || !strings.Contains(out.String(), "Pairing code expired") {
		t.Fatalf("err = %v\n%s", err, out.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("pair calls = %d", calls.Load())
	}
	if _, statErr := companion.LoadConfig(a.companionConfigPath()); statErr == nil {
		t.Fatal("a refused code must not leave a saved connection")
	}
}
