package artifacts

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	sharedHTTP   = regexp.MustCompile("(?i)https?://[^\\s<>\"'`]+")
	tableDivider = regexp.MustCompile(`^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?\s*$`)
)

// Chat tools return tables and Mermaid diagrams inline. Expose bounded plain
// text snippets, never execute rich content or fetch remote link previews.
func messageEntries(seq int64, body string, base libraryItem) []libraryItem {
	items := []libraryItem{}
	add := func(kind, name, link, source string) {
		item := base
		item.ID = fmt.Sprintf("message-%d-%d", seq, len(items))
		item.Kind, item.Name, item.Link, item.Text = kind, name, link, source
		if source != "" {
			item.Mime = "text/plain"
			item.Size = int64(len(source))
		}
		items = append(items, item)
	}
	seen := map[string]bool{}
	for _, raw := range sharedHTTP.FindAllString(body, 32) {
		raw = strings.TrimRight(raw, ".,;:!?")
		if excess := strings.Count(raw, ")") - strings.Count(raw, "("); excess > 0 {
			trailing := len(raw) - len(strings.TrimRight(raw, ")"))
			raw = raw[:len(raw)-min(excess, trailing)]
		}
		if len(raw) > 2048 || seen[raw] {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || u.User != nil {
			continue
		}
		seen[raw] = true
		add("link", u.Host, raw, "")
	}
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	const fence = "```"
	for i := 0; i < len(lines); i++ {
		var name, text string
		if strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
			start := i
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != fence; i++ {
			}
			if i < len(lines) && strings.TrimSpace(lines[start]) == fence+"mermaid" {
				name = "chart.mmd"
				text = strings.Join(lines[start+1:i], "\n")
			}
		} else if strings.Contains(lines[i], "|") && i+1 < len(lines) && tableDivider.MatchString(lines[i+1]) {
			start := i
			i += 2
			for i < len(lines) && strings.Contains(lines[i], "|") && strings.TrimSpace(lines[i]) != "" {
				i++
			}
			name = "table.md"
			text = strings.Join(lines[start:i], "\n")
			i--
		}
		if name != "" && len(text) > 0 && len(text) <= 32768 {
			add("file", name, "", text)
		}
	}
	return items
}
