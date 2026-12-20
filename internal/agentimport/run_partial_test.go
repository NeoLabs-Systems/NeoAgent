package agentimport

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRunImportReportsAppliedChangesAfterReportFailure(t *testing.T) {
	r := newRig(t, loadApply(t)["fresh"], false)
	// A file at the report directory's location makes writing a report fail
	// deterministically without restricting the temporary import database.
	if err := os.WriteFile(filepath.Join(r.env.RuntimeHome, "imports"), []byte("test marker"), 0o600); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(r.root, "openclaw")
	api := New(Config{Env: r.env, Scanner: Scanner{HomeDir: home, Now: fixedNow}})
	summary, err := api.RunImport(context.Background(), 1, []string{filepath.Join(home, ".openclaw")}, []string{"keys", "memories"}, true)
	if err != nil || len(summary.BroughtOver) == 0 || !summary.RestartRequired {
		t.Fatalf("already applied changes were not reported: %+v (%v)", summary, err)
	}
	if summary.ReportFile != "" || summary.FinishTask != nil || len(r.host.tasks) != 0 ||
		len(summary.Attention) == 0 || summary.Attention[0].Kind != "Import report" {
		t.Fatalf("expected only a visible follow-up warning: %+v", summary)
	}
}
