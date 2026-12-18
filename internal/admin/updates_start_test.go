package admin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/buildinfo"
)

func TestLogSetupFailureDoesNotLeavePhantomUpdate(t *testing.T) {
	old := buildinfo.Version
	buildinfo.Version = "1.0.0"
	t.Cleanup(func() { buildinfo.Version = old })
	t.Setenv("NEOAGENT_DEPLOYMENT_MODE", "self-hosted")
	t.Setenv("NEOAGENT_CONTAINER_IMAGE", "")
	for _, mode := range []string{"not-a-directory", "log-is-a-directory"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			logs := filepath.Join(dir, "logs")
			var err error
			if mode == "not-a-directory" {
				err = os.WriteFile(logs, []byte("file"), 0o600)
			} else {
				err = os.MkdirAll(filepath.Join(logs, "update.log"), 0o700)
			}
			if err != nil {
				t.Fatal(err)
			}
			u := &updater{deps: &UpdateDeps{DataDir: dir, LogDir: logs, Exe: filepath.Join(dir, "unused")}}
			if _, err := u.start(); err == nil {
				t.Fatal("bad log path accepted")
			}
			if u.job()["state"] != "idle" {
				t.Fatalf("no runner started, but state is %v", u.job()["state"])
			}
			if err := u.assertIdle(); err != nil {
				t.Fatalf("retry was blocked: %v", err)
			}
		})
	}
}
