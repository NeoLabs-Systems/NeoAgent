package runtime

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/vm"
)

// fakeQemuFetch unpacks a runtime with the emulator for arch and qemu-img.
func fakeQemuFetch(arch string, calls *int) QemuFetch {
	return func(_ context.Context, dir string) error {
		*calls++
		for _, name := range []string{vm.SystemBinaryName(arch), "qemu-img"} {
			p := filepath.Join(dir, "bin", vm.ExecutableName(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
				return err
			}
		}
		return os.MkdirAll(filepath.Join(dir, "share", "qemu"), 0o755)
	}
}

func TestInstallQemuRuntimeKeepsTheOldOneUntilTheNewIsComplete(t *testing.T) {
	home := t.TempDir()
	dest := stagedQemuRuntimeDirectory(home)
	os.MkdirAll(filepath.Join(dest, "bin"), 0o755)
	os.WriteFile(filepath.Join(dest, "bin", "old"), nil, 0o644)

	broken := func(_ context.Context, dir string) error { return os.MkdirAll(dir, 0o755) }
	if err := InstallQemuRuntime(context.Background(), broken, dest, "x64"); err == nil {
		t.Fatal("an incomplete runtime was installed")
	}
	if _, err := os.Stat(filepath.Join(dest, "bin", "old")); err != nil {
		t.Fatal("a failed download removed the runtime in place")
	}
	failed := func(context.Context, string) error { return errors.New("offline") }
	if err := InstallQemuRuntime(context.Background(), failed, dest, "x64"); err == nil {
		t.Fatal("a failed download reported success")
	}

	calls := 0
	if err := InstallQemuRuntime(context.Background(), fakeQemuFetch("x64", &calls), dest, "x64"); err != nil {
		t.Fatal(err)
	}
	if !IsCompleteQemuRuntime(dest, "x64") {
		t.Fatal("runtime not in place")
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(dest), ".qemu-*")); len(left) != 0 {
		t.Fatalf("staging left behind: %v", left)
	}
}

func TestQemuWithoutBinariesIsReadyWhenItCanDownloadThem(t *testing.T) {
	dir := t.TempDir()
	calls := 0
	m := NewQemuManager(QemuOptions{
		Dirs: Dirs{AppDir: dir, RuntimeHome: dir, DataDir: filepath.Join(dir, "data")},
		Env:  Env{Getenv: func(string) string { return "" }}, Architecture: "x64",
		QemuBinary: "-", QemuImgBinary: "-", Accelerators: []string{"tcg"},
		Profile: &ResourceProfile{}, FetchQemu: fakeQemuFetch("x64", &calls),
	})
	r := m.Readiness()
	var missing []string
	r.Decode("missing", &missing)
	if r.Bool("qemuAvailable") || !r.Bool("qemuDownloadsOnStart") {
		t.Fatalf("readiness %v", r)
	}
	for _, name := range missing {
		if name == "qemu-img" || name == "qemu-system-x86_64" {
			t.Fatalf("a downloadable QEMU is reported missing: %v", missing)
		}
	}
	if calls != 0 {
		t.Fatal("QEMU was downloaded before any computer started")
	}
}

func TestFirstComputerStartDownloadsQemu(t *testing.T) {
	for _, name := range []string{"qemu-img", "qemu-system-x86_64", "qemu-system-aarch64"} {
		if vm.ResolveExecutable(name, wellKnownCandidates(name)) != "" {
			t.Skip("QEMU is installed on this computer, so discovery finds it")
		}
	}
	dir := t.TempDir()
	calls := 0
	m := NewQemuManager(QemuOptions{
		Dirs: Dirs{AppDir: dir, RuntimeHome: dir, DataDir: filepath.Join(dir, "data")},
		Env:  Env{Getenv: func(string) string { return "" }}, Architecture: "x64",
		Accelerators: []string{"tcg"}, Profile: &ResourceProfile{}, FetchQemu: fakeQemuFetch("x64", &calls),
	})
	for range 2 {
		if err := m.ensureQemu(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 || !m.Readiness().Bool("qemuAvailable") {
		t.Fatalf("calls %d, readiness %v", calls, m.Readiness())
	}
}

func TestAnUnreachableGuestImageIsAFailedRuntimeDownload(t *testing.T) {
	dir := t.TempDir()
	m := NewQemuManager(QemuOptions{
		Dirs: Dirs{AppDir: dir, RuntimeHome: dir, DataDir: filepath.Join(dir, "data")},
		Env:  Env{Getenv: func(string) string { return "" }}, Architecture: "x64",
		QemuBinary: "-", QemuImgBinary: "-", Accelerators: []string{"tcg"}, Profile: &ResourceProfile{},
		Download: func(context.Context, string, string) error { return errors.New("HTTP 502") },
	})
	_, err := m.ensureBaseImage(context.Background())
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != codeRuntimeDownloadFailed || !strings.Contains(coded.Message, "HTTP 502") {
		t.Fatalf("err = %v", err)
	}
}
