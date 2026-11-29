package workspace

import (
	"fmt"
	"strings"
)

// RangeResult is a file with a range of its lines replaced.
type RangeResult struct {
	Content       string
	ReplacedLines int
	InsertedLines int
	TotalLines    int
}

// ReplaceLines swaps the 1-based inclusive lines start to end for replacement;
// an empty replacement deletes them. The other lines keep their bytes, the new
// ones take the file's line ending, and a file without a final newline stays
// without one. A range outside the file is refused.
func ReplaceLines(content string, start, end int, replacement string) (RangeResult, error) {
	lines := strings.SplitAfter(content, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	total := max(len(lines), 1)
	if start < 1 || end < start {
		return RangeResult{}, fmt.Errorf("start_line must be at least 1 and not after end_line")
	}
	if end > total {
		return RangeResult{TotalLines: total}, fmt.Errorf("line range %d-%d is outside file with %d lines", start, end, total)
	}
	eol := "\n"
	if strings.Contains(content, "\r\n") {
		eol = "\r\n"
	}
	var inserted []string
	if replacement != "" {
		inserted = strings.Split(strings.TrimSuffix(strings.ReplaceAll(replacement, "\r\n", "\n"), "\n"), "\n")
	}
	finalNewline := strings.HasSuffix(content, "\n")
	head := strings.Join(lines[:min(start-1, len(lines))], "")
	tail := strings.Join(lines[min(end, len(lines)):], "")
	middle := strings.Join(inserted, eol)
	switch {
	case len(inserted) > 0 && (end < total || finalNewline):
		middle += eol
	case len(inserted) == 0 && end >= total && !finalNewline:
		head = strings.TrimSuffix(strings.TrimSuffix(head, "\n"), "\r")
	}
	return RangeResult{
		Content:       head + middle + tail,
		ReplacedLines: end - start + 1,
		InsertedLines: len(inserted),
		TotalLines:    len(lines) - min(end, len(lines)) + min(start-1, len(lines)) + len(inserted),
	}, nil
}
