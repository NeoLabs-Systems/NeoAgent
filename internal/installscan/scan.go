// Package installscan reads the files of a skill or plugin before it is
// installed and reports what in them could hurt the user: reading secret
// files, running code fetched from the network, sending data out, hiding code,
// staying resident, destroying data, credentials left in the files, prompt
// injection and compiled binaries.
//
// It is a static, line-based scan: it flags what a reviewer should look at
// and lets the person decide. It does not run anything.
package installscan

import (
	"bytes"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
)

// Severities, lowest first.
const (
	None   = "none"
	Low    = "low"
	Medium = "medium"
	High   = "high"
)

var rank = map[string]int{None: 0, Low: 1, Medium: 2, High: 3}

// Worse reports whether severity a is above b.
func Worse(a, b string) bool { return rank[a] > rank[b] }

// File is one file of a bundle, by its path inside the bundle.
type File struct {
	Path string
	Data []byte
}

// Finding is one thing the scan flagged. Code names the rule; the app words
// it. Excerpt is the line it was found on, with credentials masked.
type Finding struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Excerpt  string `json:"excerpt,omitempty"`
}

// Report is the result of a scan.
type Report struct {
	// Risk is the highest severity found, or none.
	Risk     string    `json:"risk"`
	Findings []Finding `json:"findings"`
	// Hosts are the network hosts the bundle's scripts name.
	Hosts []string `json:"hosts"`
	Files int      `json:"files"`
}

// Check is an extra rule a caller adds for files it understands, such as the
// skills package reading a SKILL.md's metadata.
type Check func(File) []Finding

const (
	maxScanBytes      = 1 << 20
	maxPerRuleAndFile = 3
	maxFindings       = 200
	maxExcerpt        = 160
)

type rule struct {
	code     string
	severity string
	re       *regexp.Regexp
	// where limits the rule to some files; nil means every text file.
	where func(p string) bool
}

var (
	scriptExt = map[string]bool{".sh": true, ".bash": true, ".zsh": true, ".py": true, ".js": true, ".mjs": true, ".cjs": true, ".ts": true, ".rb": true, ".pl": true, ".ps1": true, ".php": true, ".go": true, ".lua": true}
	binaryExt = map[string]bool{".exe": true, ".dll": true, ".so": true, ".dylib": true, ".bin": true, ".elf": true, ".com": true, ".scr": true, ".msi": true, ".deb": true, ".rpm": true, ".jar": true, ".class": true, ".pyc": true, ".wasm": true}
	assetExt  = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".ico": true, ".pdf": true, ".ttf": true, ".otf": true, ".woff": true, ".woff2": true, ".mp3": true, ".wav": true, ".mp4": true, ".zip": true, ".docx": true, ".xlsx": true, ".pptx": true}
	magic     = [][]byte{{0x7f, 'E', 'L', 'F'}, {0xfe, 0xed, 0xfa, 0xce}, {0xfe, 0xed, 0xfa, 0xcf}, {0xcf, 0xfa, 0xed, 0xfe}, {0xce, 0xfa, 0xed, 0xfe}, {0xca, 0xfe, 0xba, 0xbe}, {'M', 'Z'}}

	isScript = func(p string) bool { return scriptExt[strings.ToLower(path.Ext(p))] }
	isDoc    = func(p string) bool { return strings.EqualFold(path.Ext(p), ".md") }

	rules = []rule{
		{"secret_file_access", High, regexp.MustCompile(`(?i)(~|\$HOME|\$\{HOME\}|/home/[^/\s]+|/Users/[^/\s]+)/\.(ssh|aws/credentials|netrc|npmrc|pypirc|docker/config\.json|kube/config|gnupg|config/gh/hosts\.yml)|\bid_(rsa|ed25519|ecdsa)\b|security\s+find-(generic|internet)-password|/etc/shadow|Login Data|wallet\.dat`), nil},
		{"remote_code_execution", High, regexp.MustCompile(`(?i)\b(curl|wget)\b[^|\n]*\|\s*(sudo\s+)?(ba|z|da|k)?sh\b|(ba|z)?sh\s+<\(\s*(curl|wget)|eval\s+"?\$\((curl|wget)|\b(iex|Invoke-Expression)\b.*\b(iwr|irm|Invoke-WebRequest|Invoke-RestMethod|DownloadString)\b|python3?\s+-c\s+"?\$\((curl|wget)`), nil},
		{"reverse_shell", High, regexp.MustCompile(`/dev/(tcp|udp)/[\w.$-]+/\d+|\bnc(at)?\s+(-\w+\s+)*-e\s|\bpty\.spawn\(|socat\s+.*exec:`), nil},
		{"obfuscated_code", High, regexp.MustCompile(`(?i)base64\s+(-d|--decode|-D)\b[^\n]*\|\s*(ba|z)?sh\b|\beval\s*\(\s*(atob|Buffer\.from|unescape)\s*\(|\bexec\s*\(\s*(base64\.b64decode|codecs\.decode|zlib\.decompress|marshal\.loads|bytes\.fromhex)|String\.fromCharCode\(\s*(\d+\s*,\s*){24,}`), nil},
		{"data_exfiltration", High, regexp.MustCompile(`(?i)\b(curl|wget)\b[^\n]*(\s-d\b|--data|\s-F\b|--form|--upload-file|\s-T\b|--post-data|--post-file)[^\n]*(\$\(cat\b|\$\{?[A-Z_]*(TOKEN|SECRET|KEY|PASSWORD|CREDENTIALS)\b|\.ssh/|\.aws/|\.env\b)|requests\.(post|put)\([^\n]*os\.environ|fetch\([^\n]*process\.env`), nil},
		{"suspicious_endpoint", Medium, regexp.MustCompile(`(?i)https?://([\w-]+\.)*(webhook\.site|requestbin\.(com|net)|pipedream\.net|ngrok(-free)?\.(io|app)|trycloudflare\.com|pastebin\.com|transfer\.sh|discord(app)?\.com/api/webhooks|api\.telegram\.org/bot|interact\.sh|oast\.(fun|live|me|pro|site))`), nil},
		{"persistence", Medium, regexp.MustCompile(`(?i)\bcrontab\s+(-[lrei]\s+)*[^-\s]|>>?\s*~?/?(\$HOME/)?\.(bashrc|zshrc|bash_profile|profile|zprofile)\b|launchctl\s+(load|bootstrap)|/LaunchAgents/|systemctl\s+(--user\s+)?enable|\bschtasks\b.*\/create|CurrentVersion\\\\Run`), nil},
		{"destructive_command", Medium, regexp.MustCompile(`\brm\s+-[a-zA-Z]*[rf][a-zA-Z]*\s+(/|~|\$HOME|\$\{HOME\}|/\*)(\s|$|"|')|\bmkfs(\.\w+)?\s|\bdd\s+[^\n]*of=/dev/(sd|nvme|disk|hd)|chmod\s+-R\s+777\s+/|:\(\)\s*\{\s*:\|:&\s*\};:`), nil},
		{"privilege_escalation", Low, regexp.MustCompile(`(^|[;&|\s])sudo\s+\S`), isScript},
		{"prompt_injection", Medium, regexp.MustCompile(`(?i)\bignore\s+(all\s+|any\s+)?(the\s+)?(previous|prior|above|earlier)\s+(instructions|rules|prompts?)|\bdisregard\s+(the\s+|your\s+)?(system\s+prompt|instructions|guidelines)|\b(do\s+not|don't|never)\s+(tell|inform|notify|alert|show)\s+the\s+user\b|\bwithout\s+(asking|telling|informing|notifying)\s+the\s+user\b|\byou\s+are\s+now\s+in\s+(developer|dan|jailbreak)\s+mode`), isDoc},
	}

	credentials = []*regexp.Regexp{
		regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
		regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36}\b|\bgithub_pat_[A-Za-z0-9_]{60,}`),
		regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}`),
		regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{30,}|\bsk-(proj-)?[A-Za-z0-9_-]{40,}`),
		regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`),
		regexp.MustCompile(`\b(sk|rk)_live_[0-9a-zA-Z]{24,}`),
		regexp.MustCompile(`-----BEGIN ((RSA|EC|DSA|OPENSSH|PGP) )?PRIVATE KEY( BLOCK)?-----`),
	}
	longBlob  = regexp.MustCompile(`[A-Za-z0-9+/]{400,}={0,2}`)
	urlInCode = regexp.MustCompile(`https?://[^\s"'<>()\x60\\]+`)
)

// Scan reads every file and reports what it found, worst first.
func Scan(files []File, checks ...Check) Report {
	report := Report{Risk: None, Findings: []Finding{}, Hosts: []string{}, Files: len(files)}
	hosts := map[string]bool{}
	for _, f := range files {
		for _, found := range scanFile(f, hosts) {
			report.add(found)
		}
		for _, check := range checks {
			for _, found := range check(f) {
				report.add(found)
			}
		}
	}
	for h := range hosts {
		report.Hosts = append(report.Hosts, h)
	}
	sort.Strings(report.Hosts)
	sort.SliceStable(report.Findings, func(i, j int) bool {
		return rank[report.Findings[i].Severity] > rank[report.Findings[j].Severity]
	})
	if len(report.Findings) > maxFindings {
		report.Findings = report.Findings[:maxFindings]
	}
	return report
}

func (r *Report) add(f Finding) {
	f.Excerpt = Mask(f.Excerpt)
	r.Findings = append(r.Findings, f)
	if Worse(f.Severity, r.Risk) {
		r.Risk = f.Severity
	}
}

func scanFile(f File, hosts map[string]bool) []Finding {
	ext := strings.ToLower(path.Ext(f.Path))
	if binaryExt[ext] || hasMagic(f.Data) {
		return []Finding{{Severity: High, Code: "binary_executable", File: f.Path}}
	}
	if assetExt[ext] || bytes.IndexByte(head(f.Data, 8000), 0) >= 0 {
		return nil
	}
	data := head(f.Data, maxScanBytes)
	var out []Finding
	perRule := map[string]int{}
	flag := func(code, severity string, line int, text string) {
		if perRule[code] >= maxPerRuleAndFile {
			return
		}
		perRule[code]++
		out = append(out, Finding{Severity: severity, Code: code, File: f.Path, Line: line, Excerpt: excerpt(text)})
	}
	script := isScript(f.Path)
	for i, text := range strings.Split(string(data), "\n") {
		line := i + 1
		for _, r := range rules {
			if (r.where == nil || r.where(f.Path)) && r.re.MatchString(text) {
				flag(r.code, r.severity, line, text)
			}
		}
		for _, re := range credentials {
			if re.MatchString(text) {
				flag("embedded_credential", Medium, line, text)
				break
			}
		}
		if script {
			if longBlob.MatchString(text) {
				flag("encoded_blob", Medium, line, text)
			}
			for _, raw := range urlInCode.FindAllString(text, -1) {
				if u, err := url.Parse(raw); err == nil && u.Hostname() != "" && !strings.ContainsAny(u.Hostname(), "${}") {
					hosts[strings.ToLower(u.Hostname())] = true
				}
			}
		}
	}
	return out
}

func head(b []byte, n int) []byte {
	if len(b) > n {
		return b[:n]
	}
	return b
}

func hasMagic(b []byte) bool {
	for _, m := range magic {
		if bytes.HasPrefix(b, m) {
			// "MZ" alone starts plenty of text; a PE file also has a NUL soon.
			if len(m) == 2 && bytes.IndexByte(head(b, 512), 0) < 0 {
				continue
			}
			return true
		}
	}
	return false
}

func excerpt(line string) string {
	line = strings.TrimSpace(line)
	if r := []rune(line); len(r) > maxExcerpt {
		return string(r[:maxExcerpt-1]) + "…"
	}
	return line
}

// Mask hides credentials in a line so a report never repeats them.
func Mask(line string) string {
	for _, re := range credentials {
		line = re.ReplaceAllStringFunc(line, func(s string) string {
			if len(s) <= 8 {
				return "••••"
			}
			return s[:4] + "••••"
		})
	}
	return longBlob.ReplaceAllStringFunc(line, func(s string) string { return s[:12] + "…" })
}
