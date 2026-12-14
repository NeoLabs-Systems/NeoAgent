package release

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Markers around the download section of a release's notes.
const (
	notesStart = "<!-- neoagent-download:start -->"
	notesEnd   = "<!-- neoagent-download:end -->"
)

// ReleaseAsset is an uploaded asset as the GitHub API lists it.
type ReleaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

func encodeURIComponent(s string) string {
	return strings.NewReplacer("+", "%20", "%21", "!", "%27", "'", "%28", "(", "%29", ")", "%2A", "*", "%7E", "~").Replace(url.QueryEscape(s))
}

func badgeSegment(s string) string {
	s = strings.ReplaceAll(s, "-", "--")
	s = strings.ReplaceAll(s, "_", "__")
	return encodeURIComponent(s)
}

// DownloadCentreURL returns the GitHub Pages Download Centre link for tag.
func DownloadCentreURL(tag, repository string) string {
	if repository = strings.TrimSpace(repository); repository == "" {
		repository = Repository
	}
	owner, repo, ok := strings.Cut(repository, "/")
	if !ok || owner == "" || repo == "" {
		owner, repo = "neolabs-systems", "NeoAgent"
	}
	base := fmt.Sprintf("https://%s.github.io/%s/downloads.html", strings.ToLower(owner), repo)
	if strings.TrimSpace(tag) == "" {
		return base
	}
	return base + "?tag=" + encodeURIComponent(tag)
}

// DownloadNotes renders the Download Centre section for a release.
func DownloadNotes(tag, repository string, _ []ReleaseAsset) string {
	if repository = strings.TrimSpace(repository); repository == "" {
		repository = Repository
	}
	centreURL := DownloadCentreURL(tag, repository)
	badgeURL := "https://img.shields.io/badge/" + badgeSegment("Download Centre") + "-" + badgeSegment("NeoAgent "+tag) + "-b07d2b?style=for-the-badge"
	return strings.Join([]string{
		notesStart, "", `<p align="center">`, "  <strong>Download NeoAgent " + tag + "</strong>", "</p>", "",
		`<p align="center">`,
		fmt.Sprintf(`  <a href="%s"><img alt="Open NeoAgent Download Centre" src="%s"></a>`, centreURL, badgeURL),
		"</p>", "",
		fmt.Sprintf(`<p align="center"><sub>Apps, CLI executables, Docker images, and all versions are available in the <a href="%s">NeoAgent Download Centre</a>.</sub></p>`, centreURL),
		"", "---", "", notesEnd,
	}, "\n")
}

// MergeDownloadNotes replaces the download section in body, or puts it first.
func MergeDownloadNotes(body, section string) string {
	current := strings.TrimPrefix(body, "\uFEFF")
	section = strings.TrimSpace(section)
	if section == "" {
		return current
	}
	start, end := strings.Index(current, notesStart), strings.Index(current, notesEnd)
	if start >= 0 && end > start {
		before := strings.TrimRight(current[:start], " \t\r\n")
		after := strings.TrimLeft(current[end+len(notesEnd):], " \t\r\n")
		var parts []string
		for _, p := range []string{before, section, after} {
			if p != "" {
				parts = append(parts, p)
			}
		}
		return strings.TrimSpace(strings.Join(parts, "\n\n")) + "\n"
	}
	if strings.TrimSpace(current) == "" {
		return section + "\n"
	}
	return section + "\n\n" + strings.TrimLeft(current, " \t\r\n")
}

// UpdateDownloadNotes rewrites the download section of a published release
// through the gh CLI. It returns whether the notes changed.
func UpdateDownloadNotes(ctx context.Context, tag, repository string, dryRun bool) (bool, string, error) {
	out, err := exec.CommandContext(ctx, "gh", "api", "repos/"+repository+"/releases/tags/"+tag).Output()
	if err != nil {
		return false, "", fmt.Errorf("gh api: %w", err)
	}
	var rel struct {
		Body   string         `json:"body"`
		Assets []ReleaseAsset `json:"assets"`
	}
	if err := json.Unmarshal(out, &rel); err != nil {
		return false, "", err
	}
	next := MergeDownloadNotes(rel.Body, DownloadNotes(tag, repository, rel.Assets))
	if next == strings.TrimSpace(strings.TrimPrefix(rel.Body, "\uFEFF"))+"\n" {
		return false, next, nil
	}
	if dryRun {
		return true, next, nil
	}
	notes := filepath.Join(os.TempDir(), "neoagent-release-notes-"+strconv.Itoa(os.Getpid())+".md")
	if err := os.WriteFile(notes, []byte(next), 0o600); err != nil {
		return false, "", err
	}
	defer os.Remove(notes)
	cmd := exec.CommandContext(ctx, "gh", "release", "edit", tag, "--repo", repository, "--notes-file", notes)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return true, next, cmd.Run()
}

// WebBuildID is NEOAGENT_WEB_BUILD_ID when set, else the checked-out commit.
// A commit-stable value keeps independently built runtime bundles in sync.
func WebBuildID(getenv func(string) string, now time.Time) string {
	if v := strings.TrimSpace(getenv("NEOAGENT_WEB_BUILD_ID")); v != "" {
		return v
	}
	sha := "nogit"
	if out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output(); err == nil {
		sha = strings.TrimSpace(string(out))
	}
	return sha
}
