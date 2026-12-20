package agentimport

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestSameSecondImportsKeepSeparateReports(t *testing.T) {
	s := &Session{}
	s.env.RuntimeHome = t.TempDir()
	now := time.Date(2026, 1, 2, 12, 30, 0, 0, time.UTC)
	s.Entries = []Entry{{Kind: "Memory", Status: "imported", Name: "first marker", Count: 1}}
	first, err := s.writeReport(nil, now)
	if err != nil {
		t.Fatal(err)
	}
	s.Entries[0].Name = "second marker"
	second, err := s.writeReport(nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("same-second reports share the same name")
	}
	for path, marker := range map[string]string{first: "first marker", second: "second marker"} {
		body, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(body), marker) {
			t.Fatalf("missing report content for %s: %v", marker, err)
		}
	}
}
