package manager

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRebuildWebRequiresABundledEntryWithoutSources(t *testing.T) {
	for _, name := range []string{"missing", "directory", "bundled"} {
		t.Run(name, func(t *testing.T) {
			a := newTestApp(t)
			a.AppDir = t.TempDir()
			entry := filepath.Join(a.AppDir, "public", "index.html")
			if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
				t.Fatal(err)
			}
			switch name {
			case "directory":
				if err := os.Mkdir(entry, 0o755); err != nil {
					t.Fatal(err)
				}
			case "bundled":
				if err := os.WriteFile(entry, []byte("<!doctype html>"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			err := a.rebuildWeb(context.Background())
			if name == "bundled" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "public/index.html") {
				t.Fatalf("want a missing-client error, got %v", err)
			}
		})
	}
}
