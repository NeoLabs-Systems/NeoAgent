package workspacemirror

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"slices"
	"sort"
	"strings"
)

const (
	manifestName = ".neoagent-manifest"
	linkMark     = "link"
)

// syncBack applies the guest's changes to the host: changed and new files are
// copied, files the run removed are removed. A file the host changed in the
// meantime is a conflict and is left as it is.
func (m *Mirror) syncBack(ctx context.Context) (Report, error) {
	var report Report
	guest, err := m.manifest(ctx)
	if err != nil {
		return report, fmt.Errorf("could not list the run's files: %w", err)
	}
	root, err := os.OpenRoot(m.root) // writes stay inside it, links included
	if err != nil {
		return report, err
	}
	defer root.Close()

	names := make([]string, 0, len(guest))
	for name := range guest {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		sum, seeded := guest[name], m.seeded[name]
		if sum == linkMark || sum == seeded {
			continue
		}
		current, err := checksum(root, name)
		switch {
		case err != nil:
			report.Failed = append(report.Failed, name)
		case current == sum:
		case current != seeded:
			report.Conflicts = append(report.Conflicts, name)
		default:
			if err := m.fetch(ctx, root, name); err != nil {
				report.Failed = append(report.Failed, name)
				continue
			}
			report.Copied++
		}
	}

	for name, seeded := range m.seeded {
		if _, there := guest[name]; there {
			continue
		}
		switch current, err := checksum(root, name); {
		case err != nil:
			report.Failed = append(report.Failed, name)
		case current == "":
		case current != seeded:
			report.Conflicts = append(report.Conflicts, name)
		default:
			if err := root.Remove(name); err != nil {
				report.Failed = append(report.Failed, name)
				continue
			}
			report.Removed++
		}
	}
	slices.Sort(report.Failed)
	slices.Sort(report.Conflicts)
	return report, nil
}

// manifest maps every file the run left behind to its checksum. It comes back
// as a file because command output is cut and directory listings are capped.
func (m *Mirror) manifest(ctx context.Context) (map[string]string, error) {
	prune := "-name " + quote(oneWay)
	for name := range excluded {
		prune += " -o -name " + quote(name)
	}
	find := `find . \( ` + prune + ` \) -prune -o `
	script := "cd " + quote(m.layout.WorkspaceDir) + " && { " +
		find + "-type f ! -path ./" + manifestName + " -exec sha256sum {} + && " +
		find + "-type l -exec printf '" + linkMark + `  %s\n' {} +; } > ` + manifestName
	if err := m.shell(ctx, script); err != nil {
		return nil, err
	}
	data, err := m.download(ctx, manifestName)
	if err != nil {
		return nil, err
	}
	if err := m.shell(ctx, "rm -f "+quote(path.Join(m.layout.WorkspaceDir, manifestName))); err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		// sha256sum marks a line whose file name it had to escape.
		line, escaped := strings.CutPrefix(line, `\`)
		sum, name, ok := strings.Cut(line, "  ")
		name, found := strings.CutPrefix(name, "./")
		if !ok || !found {
			return nil, errors.New("the file list is unreadable")
		}
		if escaped {
			name = strings.NewReplacer(`\\`, `\`, `\n`, "\n").Replace(name)
		}
		files[name] = sum
	}
	return files, nil
}

func (m *Mirror) download(ctx context.Context, name string) ([]byte, error) {
	answer, err := m.computer.Request(ctx, "GET", "/workspace/files/download?path="+url.QueryEscape(name), nil)
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(answer.String("content"))
}

func (m *Mirror) fetch(ctx context.Context, root *os.Root, name string) error {
	data, err := m.download(ctx, name)
	if err != nil {
		return err
	}
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	return root.WriteFile(name, data, 0o644)
}

// checksum is the host file's, or "" when there is none.
func checksum(root *os.Root, name string) (string, error) {
	data, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
