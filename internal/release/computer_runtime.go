package release

import (
	"context"
	"os"
	"path/filepath"

	nlrelease "github.com/NeoLabs-Systems/neolabs-go/cli/release"
	"github.com/NeoLabs-Systems/neolabs-go/cli/update"

	"github.com/NeoLabs-Systems/neoagent/internal/setupcontract"
)

// ComputerRuntime downloads the signed portable QEMU runtime of a release.
// Servers fetch it the first time a cloud computer starts, so installing
// NeoAgent does not cost a QEMU download nobody may need.
type ComputerRuntime struct {
	Client    *nlrelease.Client
	PublicKey string
	// Version is this server's version, whose release is tried first; QEMU
	// does not depend on it, so the channel's newest one stands in when that
	// release has none (a development build, a platform left out).
	Version string
	Channel string
}

// Fetch unpacks the computer runtime for this computer into dir, which must
// not exist yet.
func (c ComputerRuntime) Fetch(ctx context.Context, dir string) error {
	source := update.Source{
		Client: c.Client, Repository: Repository, ManifestPrefix: ComputerRuntimeManifestPrefix,
		PublicKey: c.PublicKey, SchemaVersion: setupcontract.C.SchemaVersion, Targets: setupcontract.C.RuntimeTargets,
	}
	candidate, err := c.find(ctx, source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(filepath.Dir(dir), ".computer-runtime-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	archive := filepath.Join(staging, candidate.Artifact.AssetName)
	if err := c.Client.Download(ctx, candidate.Release.Assets[candidate.Artifact.AssetName], archive, candidate.Artifact.SizeBytes, candidate.Artifact.SHA256); err != nil {
		return err
	}
	return nlrelease.ExtractZip(archive, dir)
}

func (c ComputerRuntime) find(ctx context.Context, source update.Source) (update.Candidate, error) {
	if _, err := nlrelease.NormalizeVersion(c.Version); err == nil {
		if rel, err := c.Client.ReleaseByTag(ctx, Repository, c.Version, ComputerRuntimeManifestPrefix); err == nil {
			if candidate, err := source.Select(ctx, rel); err == nil {
				return candidate, nil
			}
		}
	}
	return source.Find(ctx, c.Channel)
}
