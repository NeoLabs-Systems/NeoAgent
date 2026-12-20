package agentimport

import (
	"errors"
	"strings"
	"testing"
)

func TestImportSummarySurvivesFollowUpFailure(t *testing.T) {
	for _, step := range []string{"report", "finish"} {
		t.Run(step, func(t *testing.T) {
			s := &Session{Entries: []Entry{{Kind: "Memory", Status: "imported", Count: 2}}}
			for range attentionLimit + 2 {
				s.record("Skill", "skipped", "needs review", "")
			}
			s.record("Key", "exists", "example", "")
			finishes := 0
			out := completeImport(s, func() (string, error) {
				if step == "report" {
					return "/incomplete.md", errors.New("synthetic filesystem detail")
				}
				return "/report.md", nil
			}, func() (string, error) {
				finishes++
				return "", errors.New("synthetic task detail")
			}, nil)
			if len(out.BroughtOver) != 1 || out.BroughtOver[0] != "2 memories" || out.AlreadyThere != 1 || !out.RestartRequired {
				t.Fatalf("lost completed stages: %+v", out)
			}
			if len(out.Attention) != attentionLimit || out.AttentionTotal != attentionLimit+3 ||
				out.Attention[0].Status != "failed" || strings.Contains(out.Attention[0].Detail, "synthetic") ||
				out.FinishTask != nil {
				t.Fatalf("lost follow-up warning or misrepresented completion: %+v", out)
			}
			if step == "report" && (finishes != 0 || out.ReportFile != "" || out.Attention[0].Kind != "Import report") {
				t.Fatalf("incomplete report queued follow-up or appeared saved: %+v (queued %d)", out, finishes)
			}
			if step == "finish" && (finishes != 1 || out.ReportFile != "/report.md" || out.Attention[0].Kind != "Finish task") {
				t.Fatalf("valid report was lost or finish was retried: %+v (queued %d)", out, finishes)
			}
		})
	}
}
