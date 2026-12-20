package release

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	nlrelease "github.com/NeoLabs-Systems/neolabs-go/cli/release"
	"github.com/NeoLabs-Systems/neolabs-go/cli/update"

	"github.com/NeoLabs-Systems/neoagent/internal/setupcontract"
)

// computerRuntimeRelease publishes a signed computer runtime for this computer
// under tag on a fake GitHub API.
func computerRuntimeRelease(t *testing.T, tag string) (*httptest.Server, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(priv)
	privateKey, publicKey := base64.StdEncoding.EncodeToString(der), base64.StdEncoding.EncodeToString(pub)

	platform, architecture := update.Host()
	version := strings.TrimPrefix(tag, "v")
	dist := t.TempDir()
	src := filepath.Join(t.TempDir(), "qemu")
	os.MkdirAll(filepath.Join(src, "bin"), 0o755)
	os.WriteFile(filepath.Join(src, "bin", "qemu-img"), []byte("img"), 0o755)
	asset := filepath.Join(dist, ComputerRuntimeAssetName(platform, architecture, version))
	if err := nlrelease.CreateZip(src, asset); err != nil {
		t.Fatal(err)
	}
	if err := WriteRuntimeMetadata(asset, filepath.Join(dist, ComputerRuntimeMetadataPrefix+"x.json"), platform, architecture); err != nil {
		t.Skip("this computer is not a release target")
	}
	var a nlrelease.Artifact
	raw, _ := os.ReadFile(filepath.Join(dist, ComputerRuntimeMetadataPrefix+"x.json"))
	json.Unmarshal(raw, &a)
	m, err := nlrelease.NewRuntimeManifest(setupcontract.C.SchemaVersion, version, []nlrelease.Artifact{a}, setupcontract.C.RuntimeTargets)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := nlrelease.Serialize(m)
	manifest := filepath.Join(dist, ComputerRuntimeManifestPrefix+version+".json")
	if err := nlrelease.WriteSigned(manifest, data, privateKey, publicKey); err != nil {
		t.Fatal(err)
	}

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/"+Repository+"/releases/tags/"+tag {
			assets := []map[string]string{}
			for _, name := range []string{filepath.Base(asset), filepath.Base(manifest), filepath.Base(manifest) + ".sig"} {
				assets = append(assets, map[string]string{"name": name, "browser_download_url": srv.URL + "/assets/" + name})
			}
			json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": assets})
			return
		}
		if name, ok := strings.CutPrefix(r.URL.Path, "/assets/"); ok {
			http.ServeFile(w, r, filepath.Join(dist, name))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, publicKey
}

func TestComputerRuntimeFetchesTheSignedArchiveOfItsRelease(t *testing.T) {
	srv, key := computerRuntimeRelease(t, "v1.2.3")
	client := &nlrelease.Client{APIBase: srv.URL, AllowHTTP: true}
	dir := filepath.Join(t.TempDir(), "computer-runtime", "qemu")
	if err := (ComputerRuntime{Client: client, PublicKey: key, Version: "1.2.3"}).Fetch(context.Background(), dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, "bin", "qemu-img"))
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("qemu-img not unpacked as an executable: %v", err)
	}
	leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(dir), ".computer-runtime-*"))
	if len(leftovers) != 0 {
		t.Fatalf("download staging left behind: %v", leftovers)
	}

	// A manifest signed by anyone else is refused.
	other, _, _ := ed25519.GenerateKey(rand.Reader)
	err = (ComputerRuntime{Client: client, PublicKey: base64.StdEncoding.EncodeToString(other), Version: "1.2.3"}).Fetch(context.Background(), filepath.Join(t.TempDir(), "qemu"))
	if err == nil {
		t.Fatal("an archive under a foreign signature was unpacked")
	}
}
