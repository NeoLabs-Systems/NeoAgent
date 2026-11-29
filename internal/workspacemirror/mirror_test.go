package workspacemirror

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guest"
)

// computer is a real guest agent working in temporary directories.
type computer struct {
	client *runtime.GuestClient
	layout Layout
}

func (c computer) Request(ctx context.Context, method, path string, body any) (*runtime.Object, error) {
	return c.client.Request(ctx, method, path, body, runtime.RequestOptions{})
}

func (c computer) ImportArchive(ctx context.Context, archivePath, sha256 string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	_, err = c.client.RequestStream(ctx, "POST", "/workspace/import", f, "application/gzip", info.Size(),
		map[string]string{"x-neoagent-sha256": sha256}, runtime.RequestOptions{})
	return err
}

func newComputer(t *testing.T) computer {
	t.Helper()
	home := t.TempDir()
	layout := Layout{HomeDir: home, WorkspaceDir: filepath.Join(home, "workspace")}
	server, err := guest.New(guest.Config{Token: "t", HomeDir: home, RuntimeHome: filepath.Join(home, ".neoagent"), WorkspaceRoot: layout.WorkspaceDir, MinFreeDiskBytes: 1})
	if err != nil {
		t.Fatal(err)
	}
	web := httptest.NewServer(server.Handler())
	t.Cleanup(web.Close)
	return computer{runtime.NewGuestClient(web.URL, "t", nil), layout}
}

func write(t *testing.T, root, name, content string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(root, name string) string {
	data, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		return "<missing>"
	}
	return string(data)
}

func TestRunChangesComeHomeAndTheWorkspaceReturns(t *testing.T) {
	ctx := context.Background()
	c := newComputer(t)
	guestDir := c.layout.WorkspaceDir
	write(t, guestDir, "mine.txt", "the user's own file")
	write(t, guestDir, ".config/x", "hidden")

	host := t.TempDir()
	long := strings.Repeat("0123456789\n", 5000)
	write(t, host, "big.txt", long)
	write(t, host, "gone.txt", "delete me")
	write(t, host, ".env", "A=1")
	write(t, host, ".git/HEAD", "ref")
	write(t, host, "node_modules/m.js", "dependency")
	write(t, host, "run.sh", "echo")
	if err := os.Chmod(filepath.Join(host, "run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/hosts", filepath.Join(host, "outside")); err != nil {
		t.Fatal(err)
	}

	m, report, err := Open(ctx, c, c.layout, host)
	if err != nil {
		t.Fatal(err)
	}
	if read(guestDir, "big.txt") != long || read(guestDir, ".env") != "A=1" || read(guestDir, ".git/HEAD") != "ref" {
		t.Fatal("the directory was not copied whole")
	}
	if read(guestDir, "mine.txt") != "<missing>" || read(guestDir, "node_modules/m.js") != "<missing>" {
		t.Fatal("the workspace holds more than the directory")
	}
	if info, err := os.Stat(filepath.Join(guestDir, "run.sh")); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatal("run.sh lost its executable bit", err)
	}
	if len(report.Skipped) != 1 || report.Skipped[0] != "outside" {
		t.Fatalf("skipped %v", report.Skipped)
	}

	// The run edits, creates and deletes, and touches what must not come back.
	write(t, guestDir, "big.txt", long+"more\n")
	write(t, guestDir, "new dir/made.txt", "new")
	write(t, guestDir, ".git/HEAD", "moved")
	write(t, guestDir, "node_modules/built.js", "built")
	if err := os.Remove(filepath.Join(guestDir, "gone.txt")); err != nil {
		t.Fatal(err)
	}

	report, err = m.Close(ctx)
	if err != nil || report.KeptIn != "" || report.Copied != 2 || report.Removed != 1 {
		t.Fatalf("%+v %v", report, err)
	}
	if read(host, "big.txt") != long+"more\n" || read(host, "new dir/made.txt") != "new" || read(host, "gone.txt") != "<missing>" {
		t.Fatal("changes did not come back")
	}
	if read(host, ".git/HEAD") != "ref" || read(host, "node_modules/built.js") != "<missing>" {
		t.Fatal("an excluded directory came back")
	}
	if read(guestDir, "mine.txt") != "the user's own file" || read(guestDir, ".config/x") != "hidden" || read(guestDir, "big.txt") != "<missing>" {
		t.Fatal("the workspace was not restored")
	}
	if _, err := os.Stat(filepath.Join(c.layout.HomeDir, ".neoagent-exec")); !os.IsNotExist(err) {
		t.Fatal("scratch directories were left behind", err)
	}
}

func TestConflictsKeepBothVersions(t *testing.T) {
	ctx := context.Background()
	c := newComputer(t)
	host := t.TempDir()
	write(t, host, "a.txt", "start")
	write(t, c.layout.WorkspaceDir, "mine.txt", "mine")
	m, _, err := Open(ctx, c, c.layout, host)
	if err != nil {
		t.Fatal(err)
	}
	write(t, host, "a.txt", "edited on the host")
	write(t, c.layout.WorkspaceDir, "a.txt", "edited by the run")
	report, err := m.Close(ctx)
	if err != nil || len(report.Conflicts) != 1 || report.KeptIn == "" {
		t.Fatalf("%+v %v", report, err)
	}
	if read(host, "a.txt") != "edited on the host" || read(report.KeptIn, "a.txt") != "edited by the run" || read(c.layout.WorkspaceDir, "mine.txt") != "mine" {
		t.Fatal("a version was lost")
	}
}
