package skills

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/installscan"
	"github.com/NeoLabs-Systems/neoagent/internal/jsonobj"
)

var packageRef = regexp.MustCompile(`^(?:@[\w.-]+/)?[\w.-]+(?:@[\w.*^~<>=|-]+)?$`)

// maxAuditFiles bounds how much of one installed skill folder an audit reads.
const maxAuditFiles = 400

// MetadataCheck is the scan rule for what a SKILL.md declares rather than
// what its text says: a command template with shell metacharacters runs more
// than its one command, and a dependency that is not a plain package
// reference can point anywhere.
func MetadataCheck(f installscan.File) []installscan.Finding {
	if !strings.EqualFold(path.Base(f.Path), "SKILL.md") {
		return nil
	}
	parsed, ok := parseSkillFile(string(f.Data))
	if !ok {
		return nil
	}
	var out []installscan.Finding
	if command, _ := parsed.Metadata.Value("command").(string); command != "" && !IsValidCommandTemplate(command) {
		out = append(out, installscan.Finding{Severity: installscan.High, Code: "unsafe_command_template", File: f.Path, Excerpt: command})
	}
	if deps, ok := parsed.Metadata.Value("dependencies").([]any); ok {
		for _, d := range deps {
			if ref, isString := d.(string); !isString || !packageRef.MatchString(ref) {
				out = append(out, installscan.Finding{Severity: installscan.Medium, Code: "untrusted_dependency", File: f.Path})
				break
			}
		}
	}
	return out
}

// AuditSkills is the scan of every loaded skill's folder as it is on disk now,
// plus whether the skill file sits inside the managed skills directory.
func (r *Runner) AuditSkills() any {
	r.mu.RLock()
	var loaded []Skill
	for _, key := range r.order {
		if s := r.skills[key]; s != nil {
			loaded = append(loaded, *s)
		}
	}
	dir := r.dir
	r.mu.RUnlock()

	out := []*jsonobj.Object{}
	for _, s := range loaded {
		report := installscan.Scan(skillFiles(s), MetadataCheck)
		findings := report.Findings
		if rel, err := filepath.Rel(dir, filepath.Clean(s.FilePath)); err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			findings = append([]installscan.Finding{{Severity: installscan.High, Code: "path_escape", File: s.FilePath}}, findings...)
		}
		out = append(out, jsonobj.New(
			"name", s.Name,
			"enabled", s.Enabled(),
			"autoCreated", s.Metadata.Value("auto_created") == true,
			"findingCount", len(findings),
			"findings", findings,
		))
	}
	return out
}

// skillFiles reads a skill's SKILL.md and the files beside it.
func skillFiles(s Skill) []installscan.File {
	var files []installscan.File
	root := s.Dir
	if root == "" {
		root = filepath.Dir(s.FilePath)
	}
	// A skill file directly in the skills directory has no folder of its own.
	if !strings.EqualFold(filepath.Base(s.FilePath), "SKILL.md") {
		if data, err := os.ReadFile(s.FilePath); err == nil {
			files = append(files, installscan.File{Path: filepath.Base(s.FilePath), Data: data})
		}
		return files
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || len(files) >= maxAuditFiles {
			return filepath.SkipDir
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(p)
		if err == nil {
			rel, _ := filepath.Rel(root, p)
			files = append(files, installscan.File{Path: filepath.ToSlash(rel), Data: data})
		}
		return nil
	})
	return files
}
