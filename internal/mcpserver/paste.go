package mcpserver

import (
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Pasted is a remote server read from a pasted snippet, ready to add.
type Pasted struct {
	Name      string            `json:"name"`
	URL       string            `json:"url"`
	Transport string            `json:"transport"`
	Auth      string            `json:"auth"` // none or bearer
	Token     string            `json:"token,omitempty"`
	Headers   map[string]string `json:"headers"`
	// NeedsToken is set when the snippet asks for a bearer token but only
	// holds a placeholder for it.
	NeedsToken bool `json:"needsToken"`
}

// Skipped is a server a snippet names that cannot be added, with a reason
// code the app words: local_process (runs a program on this machine) or
// invalid_url.
type Skipped struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
	Detail string `json:"detail"`
}

// ParseResult is what a pasted snippet holds.
type ParseResult struct {
	Servers []Pasted  `json:"servers"`
	Skipped []Skipped `json:"skipped"`
}

var (
	urlInText     = regexp.MustCompile(`https?://[^\s"'<>]+`)
	envRef        = regexp.MustCompile(`\$\{?([A-Za-z_][A-Za-z0-9_]*)\}?`)
	placeholderRe = regexp.MustCompile(`(?i)^(<[^>]*>|\$\{[^}]*\}|\$[A-Za-z_][A-Za-z0-9_]*|your[_-]?.*|x{3,}|\.\.\.)$`)
	hostNoise     = regexp.MustCompile(`^(mcp|api|www|server)\.`)
	// Programs that only bridge a remote server to stdio: the URL in their
	// arguments is what to connect to.
	remoteBridges = []string{"mcp-remote", "@modelcontextprotocol/remote", "supergateway"}
)

// ParsePaste reads the servers out of what people copy from MCP docs: a URL,
// an mcp.json / VS Code / Claude Desktop config, a `claude mcp add` line or an
// `npx mcp-remote <url>` command. Local programs are reported, not added.
func ParsePaste(text string) ParseResult {
	out := ParseResult{Servers: []Pasted{}, Skipped: []Skipped{}}
	text = strings.TrimSpace(text)
	if text == "" {
		return out
	}
	if entries, ok := jsonServers(text); ok {
		names := make([]string, 0, len(entries))
		for name := range entries {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			out.add(fromConfig(name, entries[name]))
		}
		return out
	}
	for _, line := range commandLines(text) {
		out.add(fromCommand(line))
	}
	return out
}

func (r *ParseResult) add(p *Pasted, s *Skipped) {
	if p != nil {
		r.Servers = append(r.Servers, *p)
	}
	if s != nil {
		r.Skipped = append(r.Skipped, *s)
	}
}

// jsonServers finds the server map of a JSON snippet. A fragment such as
// `"linear": {...}` is read as if it had its braces.
func jsonServers(text string) (map[string]map[string]any, bool) {
	var doc map[string]any
	if json.Unmarshal([]byte(text), &doc) != nil {
		trimmed := strings.TrimSuffix(strings.TrimSpace(text), ",")
		if json.Unmarshal([]byte("{"+trimmed+"}"), &doc) != nil {
			return nil, false
		}
	}
	if mcp, ok := doc["mcp"].(map[string]any); ok {
		doc = mcp
	}
	for _, key := range []string{"mcpServers", "servers", "context_servers"} {
		if m, ok := doc[key].(map[string]any); ok {
			doc = m
			break
		}
	}
	if isServerConfig(doc) {
		return map[string]map[string]any{"": doc}, true
	}
	out := map[string]map[string]any{}
	for name, v := range doc {
		if cfg, ok := v.(map[string]any); ok && isServerConfig(cfg) {
			out[name] = cfg
		}
	}
	return out, len(out) > 0
}

func isServerConfig(m map[string]any) bool {
	for _, key := range []string{"url", "serverUrl", "httpUrl", "uri", "command"} {
		if _, ok := m[key]; ok {
			return true
		}
	}
	return false
}

func str(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func fromConfig(name string, cfg map[string]any) (*Pasted, *Skipped) {
	env := map[string]string{}
	if e, ok := cfg["env"].(map[string]any); ok {
		for k, v := range e {
			if s, ok := v.(string); ok {
				env[k] = s
			}
		}
	}
	headers := map[string]string{}
	if h, ok := cfg["headers"].(map[string]any); ok {
		for k, v := range h {
			if s, ok := v.(string); ok {
				headers[k] = expand(s, env)
			}
		}
	}
	if endpoint := str(cfg, "url", "serverUrl", "httpUrl", "uri"); endpoint != "" {
		transport := transportOf(str(cfg, "type", "transport"), endpoint)
		if _, ok := cfg["httpUrl"]; ok {
			transport = "streamable-http"
		}
		return build(name, expand(endpoint, env), transport, headers)
	}
	command := str(cfg, "command")
	var args []string
	if list, ok := cfg["args"].([]any); ok {
		for _, a := range list {
			if s, ok := a.(string); ok {
				args = append(args, expand(s, env))
			}
		}
	}
	return fromArgs(name, append([]string{command}, args...))
}

func fromCommand(line string) (*Pasted, *Skipped) {
	words := shellWords(line)
	if len(words) == 0 {
		return nil, nil
	}
	// claude mcp add [--transport http] [--header ...] <name> <url>
	if len(words) > 3 && words[0] == "claude" && words[1] == "mcp" && words[2] == "add" {
		var name, endpoint, transport string
		headers := map[string]string{}
		for i := 3; i < len(words); i++ {
			switch w := words[i]; {
			case (w == "--transport" || w == "-t") && i+1 < len(words):
				i++
				transport = words[i]
			case (w == "--header" || w == "-H") && i+1 < len(words):
				i++
				addHeader(headers, words[i])
			case strings.HasPrefix(w, "-"):
				if i+1 < len(words) && !strings.HasPrefix(words[i+1], "-") && !looksLikeURL(words[i+1]) && name != "" {
					i++
				}
			case looksLikeURL(w):
				endpoint = w
			case name == "":
				name = w
			}
		}
		if endpoint == "" {
			return nil, &Skipped{Name: name, Reason: "local_process", Detail: line}
		}
		return build(name, endpoint, transportOf(transport, endpoint), headers)
	}
	if len(words) == 1 && looksLikeURL(words[0]) {
		return build("", words[0], transportOf("", words[0]), map[string]string{})
	}
	return fromArgs("", words)
}

// fromArgs reads a program invocation: a remote bridge gives its URL, any
// other program is local and skipped.
func fromArgs(name string, words []string) (*Pasted, *Skipped) {
	joined := strings.TrimSpace(strings.Join(words, " "))
	bridge := false
	for _, w := range words {
		for _, b := range remoteBridges {
			if w == b || strings.HasPrefix(w, b+"@") {
				bridge = true
			}
		}
	}
	if !bridge {
		return nil, &Skipped{Name: orName(name, programName(words)), Reason: "local_process", Detail: joined}
	}
	headers := map[string]string{}
	endpoint := ""
	for i := 0; i < len(words); i++ {
		switch w := words[i]; {
		case w == "--header" && i+1 < len(words):
			i++
			addHeader(headers, words[i])
		case endpoint == "" && looksLikeURL(w):
			endpoint = w
		}
	}
	if endpoint == "" {
		return nil, &Skipped{Name: name, Reason: "invalid_url", Detail: joined}
	}
	transport := transportOf("", endpoint)
	for i, w := range words {
		if w == "--transport" && i+1 < len(words) && strings.HasPrefix(words[i+1], "sse") {
			transport = "sse"
		}
	}
	return build(name, endpoint, transport, headers)
}

func build(name, endpoint, transport string, headers map[string]string) (*Pasted, *Skipped) {
	clean, err := ValidateEndpoint(endpoint)
	if err != nil {
		return nil, &Skipped{Name: name, Reason: "invalid_url", Detail: endpoint}
	}
	p := &Pasted{Name: orName(name, nameFromURL(clean)), URL: clean, Transport: transport, Auth: "none", Headers: map[string]string{}}
	for k, v := range headers {
		if strings.EqualFold(k, "Authorization") {
			token, isBearer := strings.CutPrefix(strings.TrimSpace(v), "Bearer ")
			if isBearer {
				token = strings.TrimSpace(token)
				p.Auth = "bearer"
				if placeholderRe.MatchString(token) || token == "" {
					p.NeedsToken = true
				} else {
					p.Token = token
				}
				continue
			}
		}
		p.Headers[k] = v
	}
	return p, nil
}

// transportOf maps the names configs use onto the two this server speaks;
// without one, a URL ending in /sse is SSE and anything else streamable HTTP.
func transportOf(declared, endpoint string) string {
	switch strings.ToLower(strings.TrimSpace(declared)) {
	case "sse":
		return "sse"
	case "http", "streamable-http", "streamablehttp", "streamable_http":
		return "streamable-http"
	}
	if u, err := url.Parse(endpoint); err == nil && strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/sse") {
		return "sse"
	}
	return "streamable-http"
}

// nameFromURL turns https://mcp.linear.app/mcp into "linear".
func nameFromURL(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "mcp"
	}
	host := hostNoise.ReplaceAllString(strings.ToLower(u.Hostname()), "")
	parts := strings.Split(host, ".")
	if len(parts) > 1 {
		parts = parts[:len(parts)-1]
	}
	return parts[len(parts)-1]
}

func orName(name, fallback string) string {
	if strings.TrimSpace(name) != "" {
		return strings.TrimSpace(name)
	}
	return fallback
}

func programName(words []string) string {
	for _, w := range words[1:] {
		if !strings.HasPrefix(w, "-") {
			return strings.TrimPrefix(w, "@")
		}
	}
	return words[0]
}

func looksLikeURL(s string) bool { return urlInText.MatchString(s) && strings.Contains(s, "://") }

func addHeader(headers map[string]string, raw string) {
	if k, v, ok := strings.Cut(raw, ":"); ok {
		headers[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
}

// expand replaces ${VAR} with the snippet's own env value. A variable the
// snippet does not define is left as it is and reads as a placeholder; the
// server's own environment is never consulted.
func expand(s string, env map[string]string) string {
	return envRef.ReplaceAllStringFunc(s, func(ref string) string {
		name := envRef.FindStringSubmatch(ref)[1]
		if v, ok := env[name]; ok && !placeholderRe.MatchString(v) {
			return v
		}
		return ref
	})
}

// commandLines splits pasted text into commands, joining lines continued with
// a trailing backslash.
func commandLines(text string) []string {
	var out []string
	var cur strings.Builder
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if cont, ok := strings.CutSuffix(line, "\\"); ok {
			cur.WriteString(cont + " ")
			continue
		}
		cur.WriteString(line)
		if s := strings.TrimSpace(cur.String()); s != "" && !strings.HasPrefix(s, "#") {
			out = append(out, strings.TrimPrefix(strings.TrimPrefix(s, "$ "), "> "))
		}
		cur.Reset()
	}
	return out
}

// shellWords splits a command line the way a POSIX shell would for plain
// quoting: single and double quotes group, a backslash escapes.
func shellWords(line string) []string {
	var words []string
	var cur strings.Builder
	var quote rune
	inWord := false
	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			cur.WriteRune(r)
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case r == ' ' || r == '\t':
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words
}
