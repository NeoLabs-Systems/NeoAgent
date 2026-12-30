package timezone

import (
	"os"
	"path/filepath"
	"strings"
)

// Host is the IANA zone of the machine the server runs on, UTC when unknown.
func Host() string {
	if tz := strings.TrimSpace(os.Getenv("TZ")); tz != "" {
		if zone, ok := Normalize(strings.TrimPrefix(tz, ":")); ok {
			return zone
		}
	}
	if target, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		if i := strings.Index(target, "zoneinfo/"); i >= 0 {
			if zone, ok := Normalize(target[i+len("zoneinfo/"):]); ok {
				return zone
			}
		}
	}
	return "UTC"
}
