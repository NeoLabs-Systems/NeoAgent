package agentimport

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestImportLeavesUnreadableEnvironmentIntact(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	const original = "# marker\nNEOAGENT_KEEP_TEST=original\n"
	if err := os.WriteFile(path, []byte(original), 0o200); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(path); !errors.Is(err, fs.ErrPermission) {
		t.Skip("fixture must be unreadable by the current user")
	}
	if err := upsertEnvValue(path, "NEOAGENT_IMPORTED_TEST", "new"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("write must report the read permission failure, got %v", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != original {
		t.Fatalf("existing settings were not preserved: %q, %v", got, err)
	}
}

func TestImportCreatesNewPrivateEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", ".env")
	if err := upsertEnvValue(path, "NEOAGENT_IMPORTED_TEST", "new"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "NEOAGENT_IMPORTED_TEST=new\n" {
		t.Fatalf("new configuration: %q, %v", got, err)
	}
}
