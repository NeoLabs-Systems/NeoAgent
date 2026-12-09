package skills

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func readTestZip(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "zips", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestReadZipRefusesWhatItCannotRead(t *testing.T) {
	for zip, want := range map[string]string{
		"encrypted.zip": "Encrypted zip archives are not supported",
		"method9.zip":   "Unsupported zip compression (method 9)",
		"notzip.zip":    "This file is not a zip archive",
		"tiny.zip":      "This file is not a zip archive",
	} {
		if _, err := ReadZip(readTestZip(t, zip)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", zip, err, want)
		}
	}
}

// installZip reads a test zip and installs it as one library.
func installZip(t *testing.T, r *Runner, zip, library string) (Installed, error) {
	t.Helper()
	files, err := ReadZip(readTestZip(t, zip))
	if err != nil {
		t.Fatal(err)
	}
	return r.InstallBundle(context.Background(), 1, files, library)
}

func TestInstallBundleInstallsOneLibrary(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'alice', 'x')`); err != nil {
		t.Fatal(err)
	}
	r := NewRunner(RunnerConfig{DB: db, Dir: filepath.Join(t.TempDir(), "skills"), Log: newLogger(t)})
	if err := r.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Create(ctx, 1, "beta", "Does beta", "Beta body", Meta{{Key: "source", Value: "user"}}); err != nil {
		t.Fatal(err)
	}

	if _, err := installZip(t, r, "empty.zip", "empty"); err == nil || !strings.Contains(err.Error(), "No skills found") {
		t.Fatalf("a zip without skills installed: %v", err)
	}

	first, err := installZip(t, r, "lib-main.zip", "pack-name")
	if err != nil {
		t.Fatal(err)
	}
	skipped := map[string]string{}
	for _, s := range first.Skipped {
		skipped[s.Name] += s.Reason + ";"
	}
	if !reflect.DeepEqual(first.Installed, []string{"alpha-lib"}) ||
		skipped["beta"] != "You already have a skill with this name;" ||
		skipped["alpha-lib"] != "Another skill in this zip has the same name;" ||
		skipped["!!!"] != "No usable skill name;" {
		t.Fatalf("first install: %+v", first)
	}
	if s, ok := r.GetSkill("alpha-lib", 1); !ok || s.Metadata.Value("library") != "pack-name" {
		t.Fatalf("alpha-lib is not tagged with its library: %+v", s.Metadata)
	}

	// A new version replaces the library's skills and adds new ones.
	second, err := installZip(t, r, "lib-main-v2.zip", "pack-name")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(second.Installed, []string{"alpha-lib", "gamma"}) || len(second.Removed) != 0 {
		t.Fatalf("v2: %+v", second)
	}
	// Going back drops what the old version does not have.
	third, err := installZip(t, r, "lib-main.zip", "pack-name")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(third.Removed, []string{"gamma"}) {
		t.Fatalf("reinstall kept a skill the library no longer has: %+v", third)
	}

	// Another library cannot take over names this one owns.
	other, err := installZip(t, r, "lib-main-v2.zip", "other")
	if err != nil {
		t.Fatal(err)
	}
	if len(other.Installed) != 1 || other.Installed[0] != "gamma" {
		t.Fatalf("another library: %+v", other)
	}

	solo, err := installZip(t, r, "solo.zip", "solo")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(solo.Installed, []string{"solo-skill"}) || solo.Library != "solo" {
		t.Fatalf("a one-skill zip is still a library: %+v", solo)
	}
}
