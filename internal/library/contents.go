package library

import (
	"encoding/csv"
	"net"
	"net/url"
	"regexp"
	"strings"
)

var (
	// A link with its text, or an address standing alone. Brackets in an address
	// belong to it when they come in pairs.
	links = regexp.MustCompile(`\[([^\[\]\n]{1,300})\]\(<?(` + address + `)>?(?:\s+"[^"\n]*")?\)|(` + address + `)`)
	// The line under the head of a table.
	tableRule = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
	fence     = regexp.MustCompile("^\\s*(```+|~~~+)\\s*([A-Za-z0-9_-]*)")
	chartName = regexp.MustCompile(`(?m)^\s*(?:pie\s+(?:showData\s+)?)?(?:title:?|accTitle:)\s+"?([^"\n]+)"?\s*$`)
)

const address = "https?://[^\\s<>()\\[\\]\"`|\\\\]+(?:\\([^\\s<>()]*\\)[^\\s<>()\\[\\]\"`|\\\\]*)*"

// contents are the links, tables and charts of a message, in the order they
// come in. Code is not looked into: an address in there is rarely meant to be
// opened.
func contents(text string) []Item {
	var found []Item
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		if open := fence.FindStringSubmatch(lines[i]); open != nil {
			start := i + 1
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), open[1]); i++ {
			}
			if strings.EqualFold(open[2], "mermaid") {
				if code := strings.TrimSpace(strings.Join(lines[start:min(i, len(lines))], "\n")); code != "" {
					found = append(found, chart(code, caption(lines[:start-1])))
				}
			}
			continue
		}
		if i+2 < len(lines) && strings.Contains(lines[i], "|") && strings.Contains(lines[i+1], "|") && tableRule.MatchString(lines[i+1]) && strings.Contains(lines[i+2], "|") {
			head, rows := i, [][]string{cells(lines[i])}
			for i += 2; i < len(lines) && strings.Contains(lines[i], "|"); i++ {
				rows = append(rows, cells(lines[i]))
			}
			found = append(found, table(rows, caption(lines[:head])))
			found = append(found, linksOf(strings.Join(lines[head:i], "\n"))...)
			i--
			continue
		}
		found = append(found, linksOf(lines[i])...)
	}
	return found
}

func linksOf(text string) []Item {
	var found []Item
	for _, m := range links.FindAllStringSubmatch(text, -1) {
		title, to := plain(m[1]), m[2]
		if to == "" {
			to = strings.TrimRight(m[3], ".,;:!?*_~'")
		}
		at, err := url.Parse(to)
		if err != nil || at.Host == "" || onlyHere(at.Hostname()) {
			continue
		}
		if title == "" || strings.Contains(title, "://") {
			title = strings.TrimPrefix(at.Host, "www.") + strings.TrimSuffix(at.Path, "/")
		}
		found = append(found, Item{ID: "link:" + to, Type: "link", Kind: Link, Title: title, URL: to})
	}
	return found
}

// onlyHere says that an address means the computer it is opened on, which is not
// the one the agent wrote it on.
func onlyHere(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || strings.HasSuffix(host, ".localhost") || ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}

func chart(code, title string) Item {
	if m := chartName.FindStringSubmatch(code); m != nil {
		title = strings.TrimSpace(m[1])
	}
	return Item{Type: "chart", Kind: Document, Title: title, Name: fileName(title, "chart") + ".mmd", ContentType: "text/vnd.mermaid", Text: code, Size: int64(len(code))}
}

func table(rows [][]string, title string) Item {
	if title == "" {
		title = strings.Join(rows[0], ", ")
	}
	var out strings.Builder
	w := csv.NewWriter(&out)
	_ = w.WriteAll(rows) // a Builder takes everything
	return Item{Type: "table", Kind: Document, Title: title, Name: fileName(title, "table") + ".csv", ContentType: "text/csv", Text: out.String(), Size: int64(out.Len())}
}

func cells(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
	const escaped = "\x00"
	parts := strings.Split(strings.ReplaceAll(line, `\|`, escaped), "|")
	for i, part := range parts {
		parts[i] = plain(strings.ReplaceAll(part, escaped, "|"))
	}
	return parts
}

// caption is what the lines before a table or chart call it: a heading, a line
// in bold, or one that ends in a colon.
func caption(before []string) string {
	for i := len(before) - 1; i >= 0; i-- {
		line := strings.TrimSpace(before[i])
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "**") && strings.HasSuffix(strings.TrimSuffix(line, ":"), "**") || strings.HasSuffix(line, ":") {
			title := strings.TrimSpace(strings.TrimSuffix(plain(strings.TrimLeft(line, "# ")), ":"))
			if len([]rune(title)) <= 80 && !strings.Contains(title, "://") {
				return title
			}
		}
		return ""
	}
	return ""
}

var marks = strings.NewReplacer("**", "", "__", "", "`", "", "<br>", " ", "<br/>", " ", "<br />", " ")

// plain is a piece of Markdown without its marks.
func plain(text string) string { return strings.TrimSpace(marks.Replace(text)) }

// fileName is a title as the name of a file on any system.
func fileName(title, fallback string) string {
	name := strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`/\:*?"<>|`, r) {
			return -1
		}
		return r
	}, title)
	if runes := []rune(name); len(runes) > 60 {
		name = string(runes[:60])
	}
	if name = strings.Trim(name, " ."); name == "" {
		return fallback
	}
	return name
}
