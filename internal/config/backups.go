package config

import (
	"path/filepath"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/storekeep"
)

// BackupRotation is how many of each kind of backup under home/backups stay:
// the updater applies it after every backup, the server on its storage pass.
func BackupRotation(home string) []storekeep.Backups {
	dir := filepath.Join(home, "backups")
	kind := func(prefix string, keep int) storekeep.Backups {
		return storekeep.Backups{Dir: dir, Keep: keep, Match: func(name string) bool { return strings.HasPrefix(name, prefix+"-") }}
	}
	return []storekeep.Backups{kind("pre-update", 3), kind("pre-install", 1), kind("pre-restore", 2)}
}
