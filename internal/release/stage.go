package release

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/NeoLabs-Systems/neolabs-go/vm"
)

// StageOptions are the inputs of a runtime archive.
type StageOptions struct {
	Output string
	// Binary is the neoagent executable for the target platform.
	Binary string
	// Guests are static Linux guest agents (neoagent-guest-linux-<arch>).
	Guests []string
	// WebDir is the Flutter web build, LandingDir the marketing site.
	WebDir, LandingDir string
	// ComputerRuntime is a portable QEMU runtime (StageQemu output), optional.
	ComputerRuntime string
	// Platform is macos, linux or windows; Architecture x64 or arm64.
	Platform, Architecture string
	License                string
}

// The archive layout, which the desktop app's installer and the CLI's
// updater both rely on:
//
//	app/bin/neoagent[.exe]                 the server and CLI
//	app/bin/neoagent-guest-linux-<arch>    guest agents, next to the binary
//	app/public/                            web client
//	app/landing/                           landing page
//	app/computer-runtime/qemu/             portable QEMU (optional)
//	app/LICENSE

// BinaryName is the executable name on platform.
func BinaryName(platform string) string {
	if platform == "windows" {
		return "neoagent.exe"
	}
	return "neoagent"
}

// StageRuntime assembles a runtime archive directory. Only the app/ tree
// belongs to this command. A bad input must not erase a previous good build.
func StageRuntime(o StageOptions) (result error) {
	if o.Output == "" {
		return fmt.Errorf("a runtime output directory is required")
	}
	root, err := filepath.Abs(o.Output)
	if err != nil {
		return err
	}
	// Do not archive unrelated files or replace an unrelated output directory.
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range entries {
		if entry.Name() != "app" || !entry.IsDir() {
			return fmt.Errorf("runtime output contains unrelated entries; choose a fresh stage directory")
		}
		info, err := os.Stat(filepath.Join(root, "app", "public", "index.html"))
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("existing app is not a complete runtime stage; choose a fresh stage directory")
		}
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	// Copying an input directory into itself would recursively copy our
	// temporary stage. Check real paths, including parents reached via symlinks.
	for _, input := range []string{o.WebDir, o.LandingDir, o.ComputerRuntime} {
		if input == "" {
			continue
		}
		abs, err := filepath.Abs(input)
		if err != nil {
			return err
		}
		source, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return fmt.Errorf("runtime input %s: %w", input, err)
		}
		rel, err := filepath.Rel(source, root)
		if err == nil && (rel == "." || filepath.IsLocal(rel)) {
			return fmt.Errorf("runtime output must be outside its input directory %s", input)
		}
	}
	scratch, err := os.MkdirTemp(root, ".runtime-stage-")
	if err != nil {
		return err
	}
	// If restoring an old build fails, preserve the backup for the operator.
	keepScratch := false
	defer func() {
		if !keepScratch {
			if err := os.RemoveAll(scratch); err != nil && result == nil {
				result = fmt.Errorf("could not clean runtime staging directory: %w", err)
			}
		}
	}()
	prepared := filepath.Join(scratch, "new")
	if err := assembleRuntime(o, prepared); err != nil {
		return err
	}
	app := filepath.Join(root, "app")
	backup := filepath.Join(scratch, "previous")
	hadPrevious := false
	if err := os.Rename(app, backup); err == nil {
		hadPrevious = true
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(prepared, app); err != nil {
		if hadPrevious {
			if restore := os.Rename(backup, app); restore != nil {
				keepScratch = true
				return fmt.Errorf("publish runtime: %w; previous build is at %s (restore failed: %v)", err, backup, restore)
			}
		}
		return err
	}
	return nil
}

func assembleRuntime(o StageOptions, app string) error {
	bin := filepath.Join(app, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	if err := copyFile(o.Binary, filepath.Join(bin, BinaryName(o.Platform)), 0o755); err != nil {
		return fmt.Errorf("runtime binary: %w", err)
	}
	for _, g := range o.Guests {
		if err := copyFile(g, filepath.Join(bin, filepath.Base(g)), 0o755); err != nil {
			return fmt.Errorf("guest agent: %w", err)
		}
	}
	if _, err := os.Stat(filepath.Join(o.WebDir, "index.html")); err != nil {
		return fmt.Errorf("the web client build is missing at %s (build it into public/ first)", o.WebDir)
	}
	if err := os.CopyFS(filepath.Join(app, "public"), os.DirFS(o.WebDir)); err != nil {
		return err
	}
	if o.LandingDir != "" {
		if err := os.CopyFS(filepath.Join(app, "landing"), os.DirFS(o.LandingDir)); err != nil {
			return err
		}
	}
	if o.License != "" {
		if err := copyFile(o.License, filepath.Join(app, "LICENSE"), 0o644); err != nil {
			return err
		}
	}
	if o.ComputerRuntime != "" {
		arch := "amd64"
		if o.Architecture == "arm64" {
			arch = "arm64"
		}
		for _, rel := range []string{
			filepath.Join("bin", exe(o.Platform, vm.SystemBinaryName(arch))),
			filepath.Join("bin", exe(o.Platform, "qemu-img")),
			filepath.Join("share", "qemu"),
			"manifest.json",
		} {
			if _, err := os.Stat(filepath.Join(o.ComputerRuntime, rel)); err != nil {
				return fmt.Errorf("Computer runtime is incomplete: %s", rel)
			}
		}
		if err := os.CopyFS(filepath.Join(app, "computer-runtime", "qemu"), os.DirFS(o.ComputerRuntime)); err != nil {
			return err
		}
	}
	return nil
}

func exe(platform, name string) string {
	if platform == "windows" {
		return name + ".exe"
	}
	return name
}

func copyFile(src, dst string, mode os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dst, data, mode); err != nil {
		return err
	}
	return os.Chmod(dst, mode)
}
