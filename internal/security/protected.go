package security

import (
	"path"
	"regexp"
	"strings"
)

// Protected files hold credentials or keys. Writing one, or naming one in a
// shell command, always asks the owner, whatever the approval mode or rules.
var (
	protectedDirs  = []string{".ssh", ".aws", ".gnupg", ".azure"}
	protectedNames = []string{".netrc", ".npmrc", ".pypirc", ".git-credentials", ".pgpass", "id_rsa", "id_ecdsa", "id_ed25519", "id_dsa"}
	protectedPaths = []string{".git/config", ".kube/config", ".docker/config.json", ".config/gcloud/", ".config/gh/hosts.yml"}
	protectedExts  = []string{".pem", ".p12", ".pfx", ".keystore", ".jks"}
	// .env, .env.local, prod.env; not .env.example and the like.
	envFile        = regexp.MustCompile(`^(\.env(\..+)?|.+\.env)$`)
	envExample     = regexp.MustCompile(`\.(example|sample|template|dist)$`)
	shellSeparator = regexp.MustCompile(`[\s'"=<>|;&()]+`)
)

// ProtectedPath says whether a path names a protected file.
func ProtectedPath(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" {
		return false
	}
	p = path.Clean(strings.ReplaceAll(p, `\`, "/"))
	padded := "/" + p + "/"
	for _, d := range protectedDirs {
		if strings.Contains(padded, "/"+d+"/") {
			return true
		}
	}
	for _, sub := range protectedPaths {
		if strings.Contains(padded, "/"+sub) {
			return true
		}
	}
	base := path.Base(p)
	for _, name := range protectedNames {
		if base == name {
			return true
		}
	}
	for _, ext := range protectedExts {
		if strings.HasSuffix(base, ext) {
			return true
		}
	}
	return envFile.MatchString(base) && !envExample.MatchString(base)
}

// touchesProtected says whether a write or shell call names a protected file.
func touchesProtected(category string, args map[string]any) bool {
	subject, shell := callSubject(args)
	switch {
	case shell && category == "shell":
		for _, word := range shellSeparator.Split(subject, -1) {
			if ProtectedPath(word) {
				return true
			}
		}
	case !shell && category == "file_write":
		return ProtectedPath(subject)
	}
	return false
}
