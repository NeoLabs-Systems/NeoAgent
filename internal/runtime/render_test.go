package runtime

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/chromium"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
	"github.com/NeoLabs-Systems/neolabs-go/proc"
)

func TestRenderAsksTheCloudComputer(t *testing.T) {
	var got guestproto.RenderRequest
	old := true // a guest from before it could draw
	guest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path != guestproto.RenderPath:
			_, _ = w.Write([]byte(`{"status": "ok"}`))
		case old:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error": "Not found"}`))
		default:
			_ = json.NewDecoder(r.Body).Decode(&got)
			_, _ = w.Write([]byte(`{"content": "` + base64.StdEncoding.EncodeToString([]byte("PNG")) + `", "page": "<p>"}`))
		}
	}))
	defer guest.Close()
	p, err := proc.Start(proc.Spec{Path: "sleep", Args: []string{"600"}})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	f := newFakeVM(t)
	b := NewVMBackend(BackendOptions{Manager: f, IdleTimeout: -1})
	b.PreflightRuntimes = []RuntimeSpec{}
	t.Cleanup(b.Shutdown)
	m := NewManager(ManagerOptions{Backend: b})
	s := NewSession()
	s.BaseURL, s.GuestToken, s.Process, s.DirectBoot = guest.URL, "tok", p, true
	f.inst["1"] = s

	if _, err := m.Render(t.Context(), "1", guestproto.RenderRequest{Open: "a.html"}); !errors.Is(err, ErrNoRenderer) {
		t.Fatalf("an old computer: %v", err)
	}
	old = false
	drawn, err := m.Render(t.Context(), "1", guestproto.RenderRequest{Open: "b.html", Width: 7})
	if err != nil {
		t.Fatal(err)
	}
	if string(drawn.Content) != "PNG" || drawn.Page != "<p>" || got.Open != "b.html" || got.Width != 7 {
		t.Errorf("asked for %+v and got %+v", got, drawn)
	}
	if _, err := NewManager(ManagerOptions{}).Render(t.Context(), "1", guestproto.RenderRequest{}); !errors.Is(err, ErrNoRenderer) {
		t.Errorf("without a computer: %v", err)
	}
}

func TestRenderDrawsOnTheServerWhenThatIsTheComputer(t *testing.T) {
	if chromium.Find(os.Getenv) == "" {
		t.Skip("no Chrome or Chromium installed")
	}
	m := NewManager(ManagerOptions{Host: &LocalBackend{}})
	drawn, err := m.Render(t.Context(), "1", guestproto.RenderRequest{Files: map[string]string{"a.html": "<p>here"}, Open: "a.html", Width: 90, Height: 60})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(drawn.Content, []byte("\x89PNG")) || !bytes.Contains([]byte(drawn.Page), []byte("here")) {
		t.Errorf("got %d bytes of a picture and the page %q", len(drawn.Content), drawn.Page)
	}
}
