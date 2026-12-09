// Command refresh fills the GitHub facts of the registry's packages (stars,
// creation and last push) so the hub can sort by them without asking GitHub
// at runtime. Run it from the repository root:
//
//	GITHUB_TOKEN=... go run ./registry/refresh
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"

	"github.com/NeoLabs-Systems/neoagent/registry"
)

const indexPath = "registry/index.json"

var githubRepo = regexp.MustCompile(`^https://github\.com/([\w.-]+/[\w.-]+?)(?:\.git)?(?:/|$)`)

type repo struct {
	Stars    int    `json:"stargazers_count"`
	Created  string `json:"created_at"`
	PushedAt string `json:"pushed_at"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "refresh:", err)
		os.Exit(1)
	}
}

func run() error {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	idx, err := registry.Parse(data)
	if err != nil {
		return err
	}
	for i, p := range idx.Packages {
		m := githubRepo.FindStringSubmatch(p.Source)
		if m == nil {
			continue
		}
		r, err := fetch(m[1])
		if err != nil {
			return fmt.Errorf("%s: %w", p.ID, err)
		}
		idx.Packages[i].Stars, idx.Packages[i].CreatedAt, idx.Packages[i].UpdatedAt = r.Stars, r.Created, r.PushedAt
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(idx); err != nil {
		return err
	}
	return os.WriteFile(indexPath, out.Bytes(), 0o644)
}

func fetch(name string) (repo, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/"+name, nil)
	if err != nil {
		return repo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return repo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return repo{}, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var r repo
	return r, json.NewDecoder(resp.Body).Decode(&r)
}
