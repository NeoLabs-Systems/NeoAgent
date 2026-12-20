package admin

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestEnvFileRefusesToReplaceUnreadableExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	const original = "# existing test configuration\nKEEP_ME=marker\n"
	if err := os.WriteFile(path, []byte(original), 0o200); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(path); !os.IsPermission(err) {
		t.Skip("fixture must be non-readable to the current user")
	}
	err := upsertEnvValue(path, "NEW_SETTING", "value")
	if err == nil {
		t.Error("rewrite succeeded despite unreadable existing file")
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, []byte(original)) {
		t.Errorf("existing configuration did not survive: %q, %v", got, err)
	}
}

func TestEnvFileCanStillCreateMissingFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	path := filepath.Join(dir, ".env")
	if err := upsertEnvValue(path, "NEW_SETTING", "value"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "NEW_SETTING=value\n" {
		t.Fatalf("expected new configuration, got %q, %v", got, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if p := info.Mode().Perm(); p&fs.FileMode(0o077) != 0 {
		t.Errorf("new configuration permissions are not private: %03o", p)
	}
}
