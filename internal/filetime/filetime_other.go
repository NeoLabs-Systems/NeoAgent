//go:build !linux && !darwin

package filetime

import (
	"io/fs"
	"time"
)

func statusChanged(fs.FileInfo) time.Time { return time.Time{} }
