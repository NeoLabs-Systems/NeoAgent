package hub

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/installscan"
	"github.com/NeoLabs-Systems/neoagent/internal/skills"
)

const (
	maxArchiveBytes = 32 << 20
	fetchTimeout    = 60 * time.Second
)

// Fetcher downloads packages. Git sources come as the host's archive of one
// commit, so the revision installed is exactly the one scanned.
type Fetcher struct {
	// HTTP must only reach public hosts (neolabs-go/ssrf).
	HTTP        *http.Client
	GithubToken string
	Runner      *skills.Runner
	SkillsSh    *skills.SkillsSh
	// APIBase overrides the hosts' addresses in tests: host -> base URL.
	APIBase map[string]string
}

// bundle is what a fetch yields.
type bundle struct {
	files    []installscan.File
	revision string
	// title and description a builtin library declares.
	title, description string
}

// Resolve finds the revision a source points at now without downloading it.
func (f *Fetcher) Resolve(ctx context.Context, src Source) (string, error) {
	switch src.Kind {
	case kindBuiltin:
		_, lib, err := f.Runner.BuiltinFiles(src.ID)
		return lib.Revision, err
	case kindGit, kindSkillsSh:
		return f.commit(ctx, src)
	}
	return "", badRequest("this package was uploaded and has no source to update from")
}

// Fetch downloads a source.
func (f *Fetcher) Fetch(ctx context.Context, src Source) (bundle, error) {
	switch src.Kind {
	case kindBuiltin:
		files, lib, err := f.Runner.BuiltinFiles(src.ID)
		return bundle{files: files, revision: lib.Revision, title: lib.Title, description: lib.Description}, err
	case kindSkillsSh:
		rev, err := f.commit(ctx, src)
		if err != nil {
			return bundle{}, err
		}
		files, err := f.SkillsSh.Files(ctx, src.Skill)
		return bundle{files: files, revision: rev}, err
	case kindGit:
		rev, err := f.commit(ctx, src)
		if err != nil {
			return bundle{}, err
		}
		data, err := f.get(ctx, f.archiveURL(src, rev), "")
		if err != nil {
			return bundle{}, err
		}
		files, err := skills.ReadZip(data)
		if err != nil {
			return bundle{}, err
		}
		return bundle{files: narrow(files, src.Subpath), revision: rev}, nil
	}
	return bundle{}, badRequest("this package was uploaded and has no source to fetch")
}

// narrow drops the archive's top folder and keeps the subpath's files.
func narrow(files []installscan.File, subpath string) []installscan.File {
	prefix := ""
	if subpath != "" {
		prefix = strings.Trim(subpath, "/") + "/"
	}
	var out []installscan.File
	for _, f := range files {
		_, rest, ok := strings.Cut(f.Path, "/")
		if !ok || !strings.HasPrefix(rest, prefix) || rest == prefix {
			continue
		}
		out = append(out, installscan.File{Path: strings.TrimPrefix(rest, prefix), Data: f.Data})
	}
	return out
}

func (f *Fetcher) base(host string) string {
	if b, ok := f.APIBase[host]; ok {
		return b
	}
	switch host {
	case "github.com":
		return "https://api.github.com"
	case "gitlab.com":
		return "https://gitlab.com/api/v4"
	}
	return "https://codeberg.org"
}

// commit resolves the source's ref to a commit id.
func (f *Fetcher) commit(ctx context.Context, src Source) (string, error) {
	ref := src.Ref
	switch src.Host {
	case "github.com":
		if ref == "" {
			ref = "HEAD"
		}
		sha, err := f.get(ctx, f.base(src.Host)+"/repos/"+src.Repo+"/commits/"+url.PathEscape(ref), "application/vnd.github.sha")
		return strings.TrimSpace(string(sha)), err
	case "gitlab.com":
		if ref == "" {
			ref = "HEAD"
		}
		var c struct {
			ID string `json:"id"`
		}
		err := f.getJSON(ctx, f.base(src.Host)+"/projects/"+url.PathEscape(src.Repo)+"/repository/commits/"+url.PathEscape(ref), &c)
		return c.ID, err
	default:
		target := f.base(src.Host) + "/api/v1/repos/" + src.Repo + "/commits?limit=1"
		if ref != "" {
			target += "&sha=" + url.QueryEscape(ref)
		}
		var list []struct {
			SHA string `json:"sha"`
		}
		if err := f.getJSON(ctx, target, &list); err != nil {
			return "", err
		}
		if len(list) == 0 {
			return "", &Error{Status: http.StatusNotFound, Message: src.Repo + " has no commits"}
		}
		return list[0].SHA, nil
	}
}

func (f *Fetcher) archiveURL(src Source, sha string) string {
	switch src.Host {
	case "github.com":
		if b, ok := f.APIBase["codeload"]; ok {
			return b + "/" + src.Repo + "/zip/" + sha
		}
		return "https://codeload.github.com/" + src.Repo + "/zip/" + sha
	case "gitlab.com":
		return f.base(src.Host) + "/projects/" + url.PathEscape(src.Repo) + "/repository/archive.zip?sha=" + sha
	}
	return f.base(src.Host) + "/" + src.Repo + "/archive/" + sha + ".zip"
}

func (f *Fetcher) getJSON(ctx context.Context, target string, into any) error {
	body, err := f.get(ctx, target, "application/json")
	if err != nil {
		return err
	}
	return json.Unmarshal(body, into)
}

func (f *Fetcher) get(ctx context.Context, target, accept string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NeoAgent")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if f.GithubToken != "" && strings.HasPrefix(target, f.base("github.com")) {
		req.Header.Set("Authorization", "Bearer "+f.GithubToken)
	}
	resp, err := f.HTTP.Do(req)
	if err != nil {
		return nil, &Error{Status: http.StatusBadGateway, Message: "could not reach " + req.URL.Host}
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, &Error{Status: http.StatusNotFound, Message: "repository or ref not found"}
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return nil, &Error{Status: http.StatusBadGateway, Message: fmt.Sprintf("%s answered %d", req.URL.Host, resp.StatusCode)}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArchiveBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxArchiveBytes {
		return nil, &Error{Status: http.StatusRequestEntityTooLarge, Message: "the repository is larger than 32 MB"}
	}
	return data, nil
}

// contentRevision names an upload by its content, so uploading the same
// archive again is recognised.
func contentRevision(files []installscan.File) string {
	sorted := append([]installscan.File(nil), files...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	h := sha256.New()
	for _, f := range sorted {
		h.Write([]byte(f.Path))
		h.Write([]byte{0})
		h.Write(f.Data)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))[:16]
}
