// Package env parses .env files natively — no bash is ever invoked.
package env

import (
	"os"
	"regexp"
	"strings"
)

// envLineRe mirrors the `^([A-Za-z_][A-Za-z0-9_]*)=(.*)` match in
// lib/load-env-file.sh. Lines that don't match are skipped.
var envLineRe = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=(.*)$`)

// KV is one parsed key/value pair from a .env file, in file order.
type KV struct{ Key, Val string }

// ParseFile parses a .env file into ordered key/value pairs, applying the
// syntax rules of _load_env_file in lib/load-env-file.sh. Comments, blank lines,
// and any line containing `${` are skipped; one layer of matching single or
// double quotes is stripped, and only on an unquoted value is an inline ` #`
// comment trimmed; a trailing CR (CRLF files) is dropped. A missing or
// unreadable file yields no pairs. The env-shadow rule (shell wins) is applied
// by callers, not here.
func ParseFile(path string) []KV {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var pairs []KV
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " \t\r\v\f"), "#") {
			continue
		}
		if line == "" || strings.Contains(line, "${") {
			continue
		}
		m := envLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		key, val := m[1], m[2]
		switch {
		case len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"',
			len(val) >= 2 && val[0] == '\'' && val[len(val)-1] == '\'':
			val = val[1 : len(val)-1]
		default:
			// `${val%% #*}` — greedy, so it cuts from the first " #".
			if i := strings.Index(val, " #"); i >= 0 {
				val = val[:i]
			}
		}
		pairs = append(pairs, KV{key, strings.TrimSuffix(val, "\r")})
	}
	return pairs
}
