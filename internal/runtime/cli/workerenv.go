package cli

import (
	"strings"
)

// DefaultWorkerEnvKeys are the environment variables a shell command inherits
// from the server. Everything else, the server's secrets above all, stays out.
var DefaultWorkerEnvKeys = []string{
	"HOME", "PATH", "SHELL", "TMPDIR", "TMP", "TEMP", "TERM", "LANG", "LC_ALL", "LC_CTYPE",
	"USER", "LOGNAME", "COLORTERM", "SystemRoot", "ComSpec", "PATHEXT", "WINDIR",
}

// WorkerEnv filters base ("KEY=value" entries) down to the default allowlist
// plus extraKeys, which may also come from a comma separated string such as
// NEOAGENT_SHELL_WORKER_ENV_ALLOWLIST.
func WorkerEnv(base []string, extraKeys string) []string {
	allowed := map[string]bool{}
	for _, key := range DefaultWorkerEnvKeys {
		allowed[key] = true
	}
	for _, key := range strings.Split(extraKeys, ",") {
		if key = strings.TrimSpace(key); key != "" {
			allowed[key] = true
		}
	}
	var out []string
	for _, kv := range base {
		if key, _, ok := strings.Cut(kv, "="); ok && allowed[key] {
			out = append(out, kv)
		}
	}
	return out
}
