package filetime

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// A file that was downloaded or unpacked keeps an old time of modification.
func TestChangedIsWhenTheFileArrived(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("this system does not say when a file arrived")
	}
	file := filepath.Join(t.TempDir(), "old.pdf")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	long := time.Now().AddDate(-3, 0, 0)
	if err := os.Chtimes(file, long, long); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if ago := time.Since(Changed(info)); ago < -time.Second || ago > time.Minute {
		t.Fatalf("changed %s ago", ago)
	}
}
