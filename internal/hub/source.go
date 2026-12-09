package hub

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/skills"
)

// Source kinds. A git source is a repository on GitHub, GitLab or Codeberg,
// optionally pinned to a ref and narrowed to a folder.
const (
	kindGit      = "git"
	kindBuiltin  = "builtin"
	kindSkillsSh = "skills.sh"
	kindUpload   = "upload"
)

// Source says where a package comes from and how to fetch it again.
type Source struct {
	Kind string
	// Host is github.com, gitlab.com or codeberg.org for git sources.
	Host    string
	Repo    string // owner/name (GitLab: the full group path)
	Ref     string // branch, tag or commit; empty is the default branch
	Subpath string // folder inside the repository
	ID      string // builtin library id
	Skill   skills.Ref
}

var (
	segment   = `[A-Za-z0-9._-]+`
	githubURL = regexp.MustCompile(`^https://(?:www\.)?github\.com/(` + segment + `/` + segment + `?)(?:\.git)?(?:/(?:tree|blob)/([^/]+)(?:/(.+?))?)?/?$`)
	gitlabURL = regexp.MustCompile(`^https://gitlab\.com/((?:` + segment + `/)+` + segment + `?)(?:\.git)?(?:/-/tree/([^/]+)(?:/(.+?))?)?/?$`)
	codeberg  = regexp.MustCompile(`^https://codeberg\.org/(` + segment + `/` + segment + `?)(?:\.git)?(?:/src/(?:branch|tag|commit)/([^/]+)(?:/(.+?))?)?/?$`)
	safePath  = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)
)

// ParseSource reads what a person pastes or the registry names: a repository
// URL, builtin:<id> or skills.sh:<owner/repo/skill>.
func ParseSource(raw string) (Source, error) {
	raw = strings.TrimSpace(raw)
	if id, ok := strings.CutPrefix(raw, "builtin:"); ok && id != "" {
		return Source{Kind: kindBuiltin, ID: id}, nil
	}
	if ref, ok := strings.CutPrefix(raw, "skills.sh:"); ok {
		if r, parsed := skills.ParseRef(ref); parsed {
			return Source{Kind: kindSkillsSh, Host: "github.com", Repo: r.Source, Skill: r}, nil
		}
		return Source{}, badRequest("not a skills.sh skill: " + ref)
	}
	if r, ok := skills.ParseRef(raw); ok && (strings.Contains(raw, "skills.sh") || strings.Contains(raw, "skills add")) {
		return Source{Kind: kindSkillsSh, Host: "github.com", Repo: r.Source, Skill: r}, nil
	}
	for host, re := range map[string]*regexp.Regexp{"github.com": githubURL, "gitlab.com": gitlabURL, "codeberg.org": codeberg} {
		m := re.FindStringSubmatch(strings.TrimSuffix(raw, "/"))
		if m == nil {
			continue
		}
		ref, sub := m[2], strings.Trim(m[3], "/")
		if ref != "" && !safePath.MatchString(ref) || sub != "" && (!safePath.MatchString(sub) || strings.Contains(sub, "..")) {
			return Source{}, badRequest("unsupported characters in the repository URL")
		}
		if u, _ := url.PathUnescape(ref); u != ref {
			return Source{}, badRequest("unsupported characters in the repository URL")
		}
		return Source{Kind: kindGit, Host: host, Repo: m[1], Ref: ref, Subpath: sub}, nil
	}
	return Source{}, badRequest("Paste a GitHub, GitLab or Codeberg repository URL")
}

// String is the source as stored: it parses back to the same source.
func (s Source) String() string {
	switch s.Kind {
	case kindBuiltin:
		return "builtin:" + s.ID
	case kindSkillsSh:
		return "skills.sh:" + s.Skill.Source + "/" + s.Skill.SkillID
	case kindUpload:
		return ""
	}
	base := "https://" + s.Host + "/" + s.Repo
	if s.Ref == "" && s.Subpath == "" {
		return base
	}
	ref := s.Ref
	if ref == "" {
		ref = "HEAD"
	}
	switch s.Host {
	case "gitlab.com":
		base += "/-/tree/" + ref
	case "codeberg.org":
		base += "/src/branch/" + ref
	default:
		base += "/tree/" + ref
	}
	if s.Subpath != "" {
		base += "/" + s.Subpath
	}
	return base
}

// Updatable reports whether the package can be fetched again.
func (s Source) Updatable() bool { return s.Kind != kindUpload }

// Error is a failure the API answers with its own status.
type Error struct {
	Status  int
	Message string
	Code    string `json:"code,omitempty"`
}

func (e *Error) Error() string { return e.Message }

func badRequest(msg string) error { return &Error{Status: http.StatusBadRequest, Message: msg} }
