package messaging

import (
	"log/slog"
	"regexp"
	"strings"
)

// ChannelCapabilities describes what formatting a chat platform renders and the
// safety limits enforced by the delivery-time linter.
type ChannelCapabilities struct {
	MarkdownDocument bool // Full markdown document (e.g. GitHub comments)
	RendersLinks     bool // Supports [label](url) markdown links
	SlackLinks       bool // Converts [label](url) to Slack's <url|label>
	RendersTables    bool // Supports markdown tables
	RendersNested    bool // Supports multi-level nested lists
	PlainChat        bool // Plain-text chat channel (flatten headings/tables/deep lists)
	SoftCharLimit    int  // Lint threshold above which an oversized reply is flagged/logged
	HardCharLimit    int  // Condense/trim ceiling applied before sending (0 = no hard trim)
	MaxBubbles       int  // Maximum paragraph bubbles per reply
	MaxLinks         int  // Maximum URLs per reply (0 = unlimited)
}

var channelCapabilities = map[string]ChannelCapabilities{
	"whatsapp": {
		RendersLinks:  false,
		RendersTables: false,
		RendersNested: false,
		PlainChat:     true,
		SoftCharLimit: 1600,
		HardCharLimit: 1600,
		MaxBubbles:    4,
		MaxLinks:      5,
	},
	"signal": {
		RendersLinks:  false,
		RendersTables: false,
		RendersNested: false,
		PlainChat:     true,
		SoftCharLimit: 1600,
		HardCharLimit: 1600,
		MaxBubbles:    4,
		MaxLinks:      5,
	},
	"irc": {
		RendersLinks:  false,
		RendersTables: false,
		RendersNested: false,
		PlainChat:     true,
		SoftCharLimit: 400,
		HardCharLimit: 400,
		MaxBubbles:    2,
		MaxLinks:      3,
	},
	"twitch": {
		RendersLinks:  false,
		RendersTables: false,
		RendersNested: false,
		PlainChat:     true,
		SoftCharLimit: 450,
		HardCharLimit: 450,
		MaxBubbles:    2,
		MaxLinks:      2,
	},
	"slack": {
		RendersLinks:  false,
		SlackLinks:    true,
		RendersTables: false,
		RendersNested: false,
		PlainChat:     true,
		SoftCharLimit: 3000,
		HardCharLimit: 6000,
		MaxBubbles:    4,
		MaxLinks:      8,
	},
	"telegram": {
		RendersLinks:  false,
		RendersTables: false,
		RendersNested: false,
		PlainChat:     true,
		SoftCharLimit: 4096,
		HardCharLimit: 12288,
		MaxBubbles:    4,
		MaxLinks:      8,
	},
	"discord": {
		RendersLinks:  true,
		RendersTables: false,
		RendersNested: false,
		PlainChat:     true,
		SoftCharLimit: 2000,
		HardCharLimit: 6000,
		MaxBubbles:    4,
		MaxLinks:      8,
	},
	"email": {
		PlainChat:     true,
		SoftCharLimit: 8000,
		MaxBubbles:    1,
	},
	"github": {
		MarkdownDocument: true,
		RendersLinks:     true,
		RendersTables:    true,
		RendersNested:    true,
	},
}

var defaultChatCapabilities = ChannelCapabilities{
	RendersLinks:  false,
	RendersTables: false,
	RendersNested: false,
	PlainChat:     true,
	SoftCharLimit: 2000,
	HardCharLimit: 4000,
	MaxBubbles:    4,
	MaxLinks:      8,
}

// ChannelCapabilitiesFor returns the formatting capabilities for platform.
func ChannelCapabilitiesFor(platform string) ChannelCapabilities {
	if caps, ok := channelCapabilities[strings.ToLower(jsTrim(platform))]; ok {
		return caps
	}
	return defaultChatCapabilities
}

// ChannelLintViolation describes one channel-limit violation detected at delivery time.
type ChannelLintViolation struct {
	Platform  string
	Kind      string
	ReplySize int
	Limit     int
	Actual    int
}

var (
	mdLinkRe    = regexp.MustCompile(`\[([^\]\n]+)\]\((https?://[^\s)]+)\)`)
	bareURLRe   = regexp.MustCompile(`https?://[^\s<>()]+`)
	nestedLstRe = regexp.MustCompile(`(?m)^[ \t]+(?:[-*+]|\d+\.)[ \t]+`)
)

// FormatForChannel enforces per-channel formatting capabilities and lint limits
// at delivery time. Violations are logged with platform and reply size.
func FormatForChannel(platform, text string, log *slog.Logger) (string, []ChannelLintViolation) {
	caps := ChannelCapabilitiesFor(platform)
	if caps.MarkdownDocument || strings.TrimSpace(text) == "" {
		return text, nil
	}

	out := transformChatProse(text, func(out string) string {
		// 1. Flatten tables before link conversion so Slack <url|label> pipes are preserved.
		if !caps.RendersTables {
			out = tableRuleRe.ReplaceAllString(out, "")
			out = tableRowRe.ReplaceAllStringFunc(out, collapseTableRow)
		}

		// 2. Convert markdown links on platforms that do not render [label](url).
		if !caps.RendersLinks {
			out = mdLinkRe.ReplaceAllStringFunc(out, func(match string) string {
				sub := mdLinkRe.FindStringSubmatch(match)
				if len(sub) < 3 {
					return match
				}
				label := strings.TrimSpace(sub[1])
				url := strings.TrimSpace(sub[2])
				if caps.SlackLinks {
					if label == "" || label == url {
						return "<" + url + ">"
					}
					return "<" + url + "|" + label + ">"
				}
				if label == "" || strings.EqualFold(label, url) {
					return url
				}
				return label + " (" + url + ")"
			})
		}

		// 3. Flatten headings and multi-level nested lists to single-level lists.
		if caps.PlainChat {
			out = headingRe.ReplaceAllString(out, "")
		}
		if !caps.RendersNested {
			out = nestedLstRe.ReplaceAllString(out, "- ")
		}
		return out
	})

	out = trailingSpaceRe.ReplaceAllString(out, "\n")
	out = blankRunRe.ReplaceAllString(out, "\n\n")
	out = jsTrim(out)

	// 4. Lint against channel limits (link count, bubble count, character count).
	var violations []ChannelLintViolation
	origSize := utf16Len(out)
	record := func(kind string, limit, actual int) {
		v := ChannelLintViolation{
			Platform:  strings.ToLower(jsTrim(platform)),
			Kind:      kind,
			ReplySize: origSize,
			Limit:     limit,
			Actual:    actual,
		}
		violations = append(violations, v)
		if log != nil {
			log.Warn("Channel reply formatting limit exceeded",
				"platform", v.Platform, "kind", v.Kind, "reply_size", v.ReplySize, "limit", v.Limit, "actual", v.Actual)
		}
	}

	if caps.MaxLinks > 0 {
		urls := bareURLRe.FindAllString(out, -1)
		if len(urls) > caps.MaxLinks {
			record("link_count", caps.MaxLinks, len(urls))
			out = trimExcessLinks(out, caps.MaxLinks)
		}
	}

	if caps.MaxBubbles > 0 {
		bubbles := strings.Split(out, "\n\n")
		if len(bubbles) > caps.MaxBubbles {
			record("bubble_count", caps.MaxBubbles, len(bubbles))
			out = mergeExcessBubbles(bubbles, caps.MaxBubbles)
		}
	}

	size := utf16Len(out)
	if caps.SoftCharLimit > 0 && size > caps.SoftCharLimit {
		record("char_count", caps.SoftCharLimit, size)
	}
	if caps.HardCharLimit > 0 && size > caps.HardCharLimit {
		out = condenseToLength(out, caps.HardCharLimit)
	}

	return out, violations
}

func trimExcessLinks(text string, maxLinks int) string {
	seen := 0
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		urls := bareURLRe.FindAllString(line, -1)
		if len(urls) == 0 {
			kept = append(kept, line)
			continue
		}
		if seen+len(urls) <= maxLinks {
			seen += len(urls)
			kept = append(kept, line)
			continue
		}
		// Drop pure-URL overflow lines; otherwise strip excess URLs inline.
		stripped := strings.TrimSpace(bareURLRe.ReplaceAllString(line, ""))
		if stripped == "" || stripped == "-" || stripped == "*" {
			continue
		}
		cleaned := bareURLRe.ReplaceAllStringFunc(line, func(u string) string {
			if seen < maxLinks {
				seen++
				return u
			}
			return ""
		})
		kept = append(kept, strings.TrimSpace(cleaned))
	}
	return jsTrim(blankRunRe.ReplaceAllString(strings.Join(kept, "\n"), "\n\n"))
}

func mergeExcessBubbles(bubbles []string, maxBubbles int) string {
	if len(bubbles) <= maxBubbles || maxBubbles < 1 {
		return strings.Join(bubbles, "\n\n")
	}
	head := bubbles[:maxBubbles-1]
	tail := strings.Join(bubbles[maxBubbles-1:], "\n")
	return strings.Join(append(head, tail), "\n\n")
}

func condenseToLength(text string, limit int) string {
	if limit <= 3 || utf16Len(text) <= limit {
		return text
	}
	suffix := "..."
	budget := limit - utf16Len(suffix)
	parts := cutToLength(text, budget)
	if len(parts) == 0 {
		return suffix
	}
	head := parts[0]
	// Prefer a clean word or newline boundary near the end of the budget.
	if idx := strings.LastIndexAny(head, "\n "); idx > len(head)/2 {
		head = head[:idx]
	}
	return strings.TrimRight(head, " \t\n.,;:-") + suffix
}
