package release

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/setupcontract"
	nlrelease "github.com/NeoLabs-Systems/neolabs-go/cli/release"
)

func TestDownloadNotesLinksDownloadCentre(t *testing.T) {
	section := DownloadNotes("v3.8.1-beta.1", "NeoLabs-Systems/NeoAgent", nil)
	wantURL := "https://neolabs-systems.github.io/NeoAgent/downloads.html?tag=v3.8.1-beta.1"
	for _, want := range []string{
		notesStart,
		notesEnd,
		"Download NeoAgent v3.8.1-beta.1",
		wantURL,
		"NeoAgent%20v3.8.1--beta.1",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("section missing %q:\n%s", want, section)
		}
	}
	merged := MergeDownloadNotes("\uFEFFintro\n\n<!-- neoagent-download:start -->old<!-- neoagent-download:end -->\n\n  rest", section)
	if !strings.Contains(merged, "intro") || !strings.Contains(merged, "rest") || strings.Contains(merged, "old") || strings.Count(merged, notesStart) != 1 {
		t.Fatalf("unexpected merge1:\n%s", merged)
	}
	prepended := MergeDownloadNotes("  body", section)
	if !strings.HasPrefix(prepended, notesStart) || !strings.HasSuffix(prepended, "\n\nbody") {
		t.Fatalf("unexpected merge2:\n%q", prepended)
	}
}

func TestWebBuildID(t *testing.T) {
	if WebBuildID(func(string) string { return " fixed " }, time.Time{}) != "fixed" {
		t.Fatal("explicit id")
	}
	getenv := func(string) string { return "" }
	first := WebBuildID(getenv, time.UnixMilli(36*36))
	second := WebBuildID(getenv, time.UnixMilli(72*36))
	if first == "" || first != second {
		t.Fatalf("same source produced different build IDs: %q != %q", first, second)
	}
}

func TestStageRuntimeAndMetadata(t *testing.T) {
	src := t.TempDir()
	write := func(rel, body string, mode os.FileMode) string {
		p := filepath.Join(src, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), mode)
		return p
	}
	bin := write("build/neoagent", "bin", 0o755)
	guest := write("build/neoagent-guest-linux-amd64", "guest", 0o755)
	write("public/index.html", "<html>", 0o644)
	write("landing/index.html", "landing", 0o644)
	write("qemu/bin/qemu-system-x86_64", "q", 0o755)
	write("qemu/bin/qemu-img", "i", 0o755)
	write("qemu/share/qemu/bios.bin", "b", 0o644)
	write("qemu/manifest.json", "{}", 0o644)
	lic := write("LICENSE", "AGPL", 0o644)

	stage := filepath.Join(t.TempDir(), "stage")
	err := StageRuntime(StageOptions{Output: stage, Binary: bin, Guests: []string{guest}, WebDir: filepath.Join(src, "public"), LandingDir: filepath.Join(src, "landing"),
		Platform: "linux", Architecture: "x64", License: lic})
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"app/bin/neoagent", "app/bin/neoagent-guest-linux-amd64", "app/public/index.html", "app/landing/index.html", "app/LICENSE"} {
		if _, err := os.Stat(filepath.Join(stage, rel)); err != nil {
			t.Errorf("missing %s", rel)
		}
	}
	// QEMU ships as its own archive, downloaded when a computer first starts.
	if _, err := os.Stat(filepath.Join(stage, "app", "computer-runtime")); err == nil {
		t.Error("the runtime still carries QEMU")
	}
	if info, _ := os.Stat(filepath.Join(stage, "app/bin/neoagent")); info.Mode().Perm()&0o111 == 0 {
		t.Fatal("binary is not executable")
	}
	if err := StageRuntime(StageOptions{Output: stage, Binary: bin, WebDir: filepath.Join(src, "missing"), Platform: "linux"}); err == nil {
		t.Fatal("missing web client accepted")
	}

	// Fail after base inputs were copied as well: the old archive must still be intact.
	if err := StageRuntime(StageOptions{Output: stage, Binary: bin, WebDir: filepath.Join(src, "public"), License: filepath.Join(src, "missing-license"), Platform: "linux"}); err == nil {
		t.Fatal("missing license accepted")
	}
	if got, err := os.ReadFile(filepath.Join(stage, "app", "landing", "index.html")); err != nil || string(got) != "landing" {
		t.Fatalf("previous complete runtime changed: %q, %v", got, err)
	}
	if entries, err := os.ReadDir(stage); err != nil || len(entries) != 1 || entries[0].Name() != "app" {
		t.Fatalf("partial files left behind: %v, %v", entries, err)
	}

	dist := t.TempDir()
	asset := filepath.Join(dist, RuntimeAssetName("linux", "x64", "v1.2.3"))
	if err := StageRuntime(StageOptions{Output: stage, Binary: bin, WebDir: filepath.Join(src, "public"), Platform: "linux"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(stage, "app", "landing")); !os.IsNotExist(err) {
		t.Fatalf("obsolete landing files retained: %v", err)
	}
	if err := nlrelease.CreateZip(stage, asset); err != nil {
		t.Fatal(err)
	}
	if err := WriteRuntimeMetadata(asset, filepath.Join(dist, RuntimeMetadataPrefix+"linux-x64.json"), "linux", "x64"); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dist, RuntimeMetadataPrefix+"linux-x64.json"))
	var meta nlrelease.Artifact
	json.Unmarshal(raw, &meta)
	if meta.AssetName != "neoagent-runtime-linux-x64-1.2.3.zip" || meta.SizeBytes <= 0 || len(meta.SHA256) != 64 {
		t.Fatalf("%s", raw)
	}
	if err := WriteRuntimeMetadata(asset, filepath.Join(dist, "x.json"), "linux", "arm64"); err == nil {
		t.Fatal("unsupported target accepted")
	}
	zr, err := zip.OpenReader(asset)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	found := false
	for _, f := range zr.File {
		found = found || f.Name == "app/bin/neoagent"
	}
	if !found {
		t.Fatal("archive lacks app/bin/neoagent")
	}
	// A release missing a platform gets no manifest, so no updater picks it.
	manifest := filepath.Join(dist, RuntimeManifestPrefix+"1.2.3.json")
	err = WriteRuntimeManifest(dist, manifest, "1.2.3", "")
	if err == nil || !strings.Contains(err.Error(), "macos-arm64") {
		t.Fatal("partial release accepted:", err)
	}
	// Leaving out a platform on purpose covers only that platform.
	err = WriteRuntimeManifest(dist, manifest, "1.2.3", "", "macos")
	if err == nil || strings.Contains(err.Error(), "macos") || !strings.Contains(err.Error(), "windows-x64") {
		t.Fatal("skip:", err)
	}
	for platform, architectures := range setupcontract.C.RuntimeTargets {
		for _, architecture := range architectures {
			name := RuntimeMetadataPrefix + platform + "-" + architecture + ".json"
			if err := WriteRuntimeMetadata(asset, filepath.Join(dist, name), platform, architecture); err != nil {
				t.Fatal(err)
			}
		}
	}
	// The computer runtime manifest reads only its own metadata.
	if err := WriteComputerRuntimeManifest(dist, filepath.Join(dist, ComputerRuntimeManifestPrefix+"1.2.3.json"), "1.2.3", ""); err == nil || !strings.Contains(err.Error(), "computer runtime builds are missing") {
		t.Fatal("computer runtime manifest:", err)
	}
	// Without the real private key the manifest cannot be signed.
	if err := WriteRuntimeManifest(dist, filepath.Join(dist, RuntimeManifestPrefix+"1.2.3.json"), "1.2.3", ""); err == nil {
		t.Fatal("signed without a key")
	}
	if setupcontract.PublicKey() == "" {
		t.Fatal("no embedded key")
	}
}

// Older Node.js installations update by checking out a release and running
// npm install: package.json must carry the release version (or the updater
// sees nothing newer) and .npmrc must keep that install a dry run.
func TestNodeHandoverFiles(t *testing.T) {
	version, err := os.ReadFile("../../" + VersionFile)
	if err != nil {
		t.Skip("not in the repository")
	}
	var pkg struct {
		Version string            `json:"version"`
		Scripts map[string]string `json:"scripts"`
	}
	raw, err := os.ReadFile("../../package.json")
	if err != nil || json.Unmarshal(raw, &pkg) != nil {
		t.Fatalf("package.json: %v", err)
	}
	if pkg.Version != strings.TrimSpace(string(version)) {
		t.Fatalf("package.json version %q != VERSION %q", pkg.Version, strings.TrimSpace(string(version)))
	}
	if pkg.Scripts["postinstall"] != "sh scripts/node-handover.sh" || len(pkg.Scripts) != 1 {
		t.Fatalf("scripts %v", pkg.Scripts)
	}
	npmrc, _ := os.ReadFile("../../.npmrc")
	if !strings.Contains(string(npmrc), "\ndry-run=true\n") {
		t.Fatalf(".npmrc lacks dry-run: %q", npmrc)
	}
}

func TestRuntimeStageRejectsUnrelatedFilesAndRecursiveInput(t *testing.T) {
	root := t.TempDir()
	note := filepath.Join(root, "unrelated.txt")
	if err := os.WriteFile(note, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := StageRuntime(StageOptions{Output: root}); err == nil {
		t.Fatal("unrelated directory accepted")
	}
	if got, err := os.ReadFile(note); err != nil || string(got) != "keep" {
		t.Fatalf("unrelated file lost: %q, %v", got, err)
	}
	other := t.TempDir()
	if err := os.Mkdir(filepath.Join(other, "app"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := StageRuntime(StageOptions{Output: other}); err == nil {
		t.Fatal("unrelated app directory accepted")
	}

	if err := StageRuntime(StageOptions{Output: filepath.Join(root, "out"), WebDir: root, Binary: note}); err == nil {
		t.Fatal("output inside web input accepted")
	}
}
