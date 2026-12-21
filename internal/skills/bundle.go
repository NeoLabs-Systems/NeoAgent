package skills

import (
	"context"
	"path"
	"path/filepath"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/installscan"
)

// The hub installs skills it fetched itself through the same pipeline as an
// uploaded library. Its files travel as installscan.File, the type the scan
// reads, so what was scanned is exactly what gets installed.

func toEntries(files []installscan.File) []zipEntry {
	out := make([]zipEntry, len(files))
	for i, f := range files {
		out[i] = zipEntry{path: f.Path, data: f.Data}
	}
	return out
}

func toFiles(entries []zipEntry) []installscan.File {
	out := make([]installscan.File, len(entries))
	for i, e := range entries {
		out[i] = installscan.File{Path: e.path, Data: e.data}
	}
	return out
}

// ReadZip reads an archive into files, dropping entries that could escape a
// folder and archive clutter.
func ReadZip(data []byte) ([]installscan.File, error) {
	entries, err := readZipEntries(data)
	if err != nil {
		return nil, err
	}
	return toFiles(safeEntries(entries)), nil
}

// SkillsIn lists the skills a bundle holds, as installing it would name them.
func SkillsIn(files []installscan.File) []BuiltinSkill {
	out := []BuiltinSkill{}
	for _, f := range findSkills(safeEntries(toEntries(files))) {
		parsed, _ := ParseFrontmatter(string(f.file.data))
		out = append(out, BuiltinSkill{
			Name:        NormalizeName(orDefaultString(parsed.Data["name"], path.Base(f.dir))),
			Description: collapseSpaces(parsed.Data["description"]),
		})
	}
	return out
}

// ScanFiles scans a bundle with the skill rules added.
func ScanFiles(files []installscan.File) installscan.Report {
	return installscan.Scan(files, MetadataCheck)
}

// InstallBundle installs the skills of a bundle as one library. Installing the
// same library again replaces its skills and removes the ones it lost.
func (r *Runner) InstallBundle(ctx context.Context, userID int64, files []installscan.File, library string) (Installed, error) {
	return r.installEntries(ctx, userID, toEntries(files), library)
}

// BuiltinFiles is the files of a library shipped in the binary and its
// manifest; the manifest file itself is left out.
func (r *Runner) BuiltinFiles(id string) ([]installscan.File, Builtin, error) {
	catalog, err := r.BuiltinLibraries()
	if err != nil {
		return nil, Builtin{}, err
	}
	for _, lib := range catalog {
		if lib.ID != id {
			continue
		}
		all, err := readTree(r.libraries, id, "")
		if err != nil {
			return nil, Builtin{}, err
		}
		var files []installscan.File
		for _, e := range all {
			if e.path != manifestFile {
				files = append(files, installscan.File{Path: e.path, Data: e.data})
			}
		}
		return files, lib, nil
	}
	return nil, Builtin{}, &StatusError{Status: 404, Message: "No built-in skill library named '" + id + "'"}
}

// Files downloads a skills.sh skill as a bundle: its SKILL.md under the
// skill's folder name and the files beside it.
func (s *SkillsSh) Files(ctx context.Context, ref Ref) ([]installscan.File, error) {
	content, extras, err := s.download(ctx, ref)
	if err != nil {
		return nil, err
	}
	dir := NormalizeName(orDefaultString(ref.SkillID, ref.Name))
	files := []installscan.File{{Path: dir + "/SKILL.md", Data: []byte(content)}}
	for _, f := range extras {
		files = append(files, installscan.File{Path: dir + "/" + f.relative, Data: f.data})
	}
	return files, nil
}

// BundleFiles are a skill's files as a bundle carries them: in a folder named
// after the skill, its instructions in SKILL.md.
func BundleFiles(s Skill) []installscan.File {
	files := skillFiles(s)
	single := !strings.EqualFold(filepath.Base(s.FilePath), "SKILL.md")
	for i := range files {
		if single {
			files[i].Path = "SKILL.md"
		}
		files[i].Path = s.Name + "/" + files[i].Path
	}
	return files
}
