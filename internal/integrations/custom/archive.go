package custom

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
)

const (
	// MaxArchive is the largest zip taken; a manifest is a few kilobytes.
	MaxArchive      = 1 << 20
	maxManifest     = 256 << 10
	maxArchiveFiles = 32
	manifestFile    = "integration.json"
	secretsFile     = "secrets.json"
)

// ReadArchive finds and checks the manifest of an uploaded zip, with the
// secrets beside it. Only those two files are unpacked, in memory and up to a
// limit; everything else in the archive (a README, macOS metadata) is ignored
// and nothing is ever written to disk.
func ReadArchive(data []byte) (*Manifest, error) {
	if len(data) > MaxArchive {
		return nil, errors.New("The zip is larger than 1 MB.")
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, errors.New("This file is not a zip archive.")
	}
	if len(archive.File) > maxArchiveFiles {
		return nil, fmt.Errorf("The zip holds more than %d files.", maxArchiveFiles)
	}
	found := map[string]*zip.File{}
	for _, f := range archive.File {
		dir, name := path.Split(f.Name)
		// At the top, or in the one folder zipping a folder creates.
		if name != manifestFile && name != secretsFile || strings.Count(dir, "/") > 1 || strings.HasPrefix(dir, "__MACOSX") {
			continue
		}
		if found[name] != nil {
			return nil, fmt.Errorf("The zip holds more than one %s.", name)
		}
		found[name] = f
	}
	if found[manifestFile] == nil {
		return nil, errors.New("The zip has no integration.json at its top level.")
	}
	manifest, err := unpack(found[manifestFile], manifestFile)
	if err != nil {
		return nil, err
	}
	var secrets []byte
	if found[secretsFile] != nil {
		if secrets, err = unpack(found[secretsFile], secretsFile); err != nil {
			return nil, err
		}
	}
	return ParseManifest(manifest, secrets)
}

func unpack(f *zip.File, name string) ([]byte, error) {
	file, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("%s cannot be unpacked.", name)
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxManifest+1))
	if err != nil {
		return nil, fmt.Errorf("%s cannot be unpacked.", name)
	}
	if len(raw) > maxManifest {
		return nil, fmt.Errorf("%s is larger than 256 KB.", name)
	}
	return raw, nil
}
