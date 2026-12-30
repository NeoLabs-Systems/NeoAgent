// Package filetime tells when a file came to be what and where it is.
package filetime

import (
	"io/fs"
	"time"
)

// Changed is when a file was last written, moved or put there. The time of
// modification alone is not that: a download or an unpacked archive keeps the
// one the file had elsewhere.
func Changed(info fs.FileInfo) time.Time {
	if at := statusChanged(info); at.After(info.ModTime()) {
		return at
	}
	return info.ModTime()
}
