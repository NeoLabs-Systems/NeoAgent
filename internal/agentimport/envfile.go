package agentimport

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/runtimecfg"
)

// ---- the server's .env file ---------------------------------------------------

// envFileValues reads KEY=value lines as the server's loader does: the value is
// the rest of the line, unquoted and untrimmed, and the last assignment wins.
func envFileValues(file string) (map[string]string, error) {
	values := map[string]string{}
	raw, err := readEnvFile(file)
	if err != nil {
		return nil, err
	}
	for _, line := range regexp.MustCompile(`\r?\n`).Split(string(raw), -1) {
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		idx := strings.Index(line, "=")
		if key := trim(line[:idx]); key != "" {
			values[key] = line[idx+1:]
		}
	}
	return values, nil
}

// Only a missing file starts a new configuration. Permission and IO errors
// must stop a write rather than dropping existing, unreadable entries.
func readEnvFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read existing configuration: %w", err)
	}
	return data, nil
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
var lineBreaks = strings.NewReplacer("\r", "", "\n", "")

// upsertEnvValue replaces the first KEY= line of the file, or appends one, and
// rewrites the file atomically with mode 0600.
func upsertEnvValue(file, key, value string) error {
	key = lineBreaks.Replace(key)
	if !envName.MatchString(key) {
		return fmt.Errorf("Invalid environment variable name: %s", orWord(key, "(empty)"))
	}
	safe := lineBreaks.Replace(value)
	var lines []string
	raw, err := readEnvFile(file)
	if err != nil {
		return err
	}
	if len(raw) > 0 {
		lines = strings.Split(string(raw), "\n")
	}
	replaced := false
	for i, line := range lines {
		if strings.HasPrefix(line, key+"=") {
			lines[i] = key + "=" + safe
			replaced = true
			break
		}
	}
	if !replaced {
		lines = append(lines, key+"="+safe)
	}
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return runtimecfg.WritePrivateFile(file, []byte(strings.Join(lines, "\n")+"\n"))
}

func orWord(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
