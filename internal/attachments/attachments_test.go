package attachments

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/sessionx"

	"github.com/NeoLabs-Systems/neoagent/internal/artifacts"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

// newService keeps files of alice (1) and bob (2); upload sends one as a user.
func newService(t *testing.T) (*Service, func(user int64, name string, content []byte) (int, Attachment)) {
	t.Helper()
	dir := t.TempDir()
	db := schematest.Open(t, filepath.Join(dir, "a.db"))
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'alice', 'x'), (2, 'bob', 'x')`); err != nil {
		t.Fatal(err)
	}
	workspaces, err := workspace.New(filepath.Join(dir, "workspaces"), false)
	if err != nil {
		t.Fatal(err)
	}
	service := &Service{Artifacts: &artifacts.Store{DB: db, Root: filepath.Join(dir, "artifacts")}, Workspaces: workspaces}
	store, err := sessionx.NewStore(context.Background(), db.W)
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := sessionx.NewManager(store, sessionx.Options{Name: "sid", Secrets: []string{"test"}})
	if err != nil {
		t.Fatal(err)
	}
	routes := http.NewServeMux()
	(&API{Attachments: service, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}).Routes(routes)
	handler := sessions.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, _ := strconv.ParseInt(r.Header.Get("X-Test-User"), 10, 64); user > 0 {
			sessionx.FromContext(r.Context()).Set("userId", user)
		}
		routes.ServeHTTP(w, r)
	}))
	return service, func(user int64, name string, content []byte) (int, Attachment) {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, _ := form.CreateFormFile("file", name)
		_, _ = part.Write(content)
		_ = form.Close()
		r := httptest.NewRequest("POST", "/api/attachments", &body)
		r.Header.Set("Content-Type", form.FormDataContentType())
		r.Header.Set("X-Test-User", strconv.FormatInt(user, 10))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		var a Attachment
		_ = json.Unmarshal(w.Body.Bytes(), &a)
		return w.Code, a
	}
}

// noise is a picture that does not get small by packing it.
func noise(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	random := rand.New(rand.NewPCG(1, 2))
	for i := range width * height {
		v := random.Uint32()
		img.SetNRGBA(i%width, i/width, color.NRGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 255})
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func inWorkspace(t *testing.T, s *Service, a Attachment) []byte {
	t.Helper()
	root, err := s.Workspaces.Root("1")
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(root, a.Path))
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestAPictureReachesTheModelAndTheWorkspace(t *testing.T) {
	s, upload := newService(t)
	content := noise(t, 20, 10)
	// Named as something else than it is.
	status, sent := upload(1, "shot.jpg", content)
	if status != http.StatusCreated || sent.Name != "shot.jpg" || sent.MIMEType != "image/png" {
		t.Fatalf("%d %+v", status, sent)
	}
	files, err := s.Of(context.Background(), 1, []any{sent.ID})
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	if files[0].URL != sent.URL || files[0].Path != sent.Path || files[0].Name != sent.Name {
		t.Fatalf("found %+v, sent %+v", files[0], sent)
	}
	shown, err := os.ReadFile(files[0].Picture())
	if err != nil || !bytes.Equal(shown, content) || filepath.Ext(files[0].Picture()) != ".png" {
		t.Fatalf("the model is shown %s: %v", files[0].Picture(), err)
	}
	if !bytes.Equal(inWorkspace(t, s, sent), content) {
		t.Fatal("not in the workspace")
	}
	prompt := Prompt("What is this?", files)
	if !strings.HasPrefix(prompt, "What is this?\n\n") || !strings.HasSuffix(prompt, "- "+sent.Path+" (image/png)") {
		t.Fatalf("prompt %q", prompt)
	}
}

func TestALargePictureIsShownSmaller(t *testing.T) {
	s, upload := newService(t)
	content := noise(t, 2200, 700)
	if len(content) <= maxPictureBytes {
		t.Fatalf("only %d bytes", len(content))
	}
	_, sent := upload(1, "wide.png", content)
	files, err := s.Of(context.Background(), 1, []any{sent.ID})
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(files[0].Picture()); err != nil || info.Size() > maxPictureBytes {
		t.Fatalf("%v %v", info, err)
	}
	if !bytes.Equal(inWorkspace(t, s, sent), content) {
		t.Fatal("the workspace has not the original")
	}
}

func TestOtherFilesAreNotShown(t *testing.T) {
	s, upload := newService(t)
	for name, content := range map[string]string{"notes.txt": "hello", "broken.png": "not a picture", "../../evil.sh": "x"} {
		status, sent := upload(1, name, []byte(content))
		files, err := s.Of(context.Background(), 1, []any{sent.ID})
		if status != http.StatusCreated || err != nil || files[0].Picture() != "" {
			t.Errorf("%s: %d %+v %v", name, status, files, err)
			continue
		}
		if filepath.Dir(sent.Path) != "inbox" || string(inWorkspace(t, s, sent)) != content {
			t.Errorf("%s is at %s", name, sent.Path)
		}
	}
}

func TestOnlyOwnUploadsGoWithAMessage(t *testing.T) {
	s, upload := newService(t)
	_, sent := upload(1, "a.txt", []byte("a"))
	ctx := context.Background()
	other, err := s.Artifacts.CreateBufferArtifact(ctx, "1", artifacts.File{Kind: "image", Content: []byte("x")})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		user int64
		id   any
	}{{2, sent.ID}, {1, other.ID}, {1, "/etc/passwd"}, {1, nil}} {
		if files, err := s.Of(ctx, c.user, []any{c.id}); err == nil {
			t.Errorf("user %d got %v: %+v", c.user, c.id, files)
		}
	}
	if files, err := s.Of(ctx, 1, nil); err != nil || files != nil {
		t.Errorf("none: %v %v", files, err)
	}
	if _, err := s.Of(ctx, 1, make([]any, maxPerMessage+1)); err == nil {
		t.Error("took too many")
	}
}

func TestRefusedUploads(t *testing.T) {
	_, upload := newService(t)
	for name, c := range map[string]struct {
		user    int64
		content []byte
		status  int
	}{
		"signed out": {0, []byte("a"), http.StatusUnauthorized},
		"empty":      {1, nil, http.StatusBadRequest},
		"too large":  {1, make([]byte, maxBytes+1), http.StatusRequestEntityTooLarge},
		"far larger": {1, make([]byte, maxBytes+2<<20), http.StatusRequestEntityTooLarge},
	} {
		if status, _ := upload(c.user, "a.bin", c.content); status != c.status {
			t.Errorf("%s: %d, want %d", name, status, c.status)
		}
	}
}
