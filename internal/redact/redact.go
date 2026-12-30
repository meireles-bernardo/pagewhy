// Package redact removes secrets from text before it leaves the cluster.
package redact

import "regexp"

var rules = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`\b(AKIA|ASIA)[A-Z0-9]{16}\b`), "[redacted-aws-key]"},
	{regexp.MustCompile(`\beyJ[\w-]+\.[\w-]+\.[\w-]+`), "[redacted-jwt]"},
	{regexp.MustCompile(`(?i)\b(bearer)\s+[\w.~+/=-]+`), "$1 [redacted]"},
	{regexp.MustCompile(`://([^:/\s@]+):[^@\s]+@`), "://$1:[redacted]@"},
	{regexp.MustCompile(`(?i)\b([\w-]*(?:password|passwd|secret|token|api[_-]?key))(["']?\s*[=:]\s*["']?)[^\s"',;&]+`), "$1$2[redacted]"},
}

// Secrets is best effort. Patterns miss things, so the collectors also avoid
// reading places where secrets normally live, such as environment variables.
func Secrets(s string) string {
	for _, r := range rules {
		s = r.re.ReplaceAllString(s, r.with)
	}
	return s
}
