package skills

import (
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/installscan"
)

func TestMetadataCheckReadsWhatTheSkillDeclares(t *testing.T) {
	report := ScanFiles([]installscan.File{
		{Path: "a/SKILL.md", Data: []byte("---\nname: a\ncommand: echo {x}; rm -rf /tmp/x\n---\nbody")},
		{Path: "b/SKILL.md", Data: []byte("---\nname: b\ncommand: pdftotext {file} -\n---\nbody")},
	})
	if report.Risk != installscan.High || len(report.Findings) != 1 || report.Findings[0].Code != "unsafe_command_template" || report.Findings[0].File != "a/SKILL.md" {
		t.Fatalf("report = %+v", report)
	}
}
