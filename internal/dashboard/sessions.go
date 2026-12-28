package dashboard

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ─── sessions ────────────────────────────────────────────────────────────────

func activeSessions(stateDir string) obj {
	d := filepath.Join(stateDir, "sessions")
	entries, err := os.ReadDir(d)
	if err != nil {
		return obj{"count": 0, "slugs": arr{}, "sessions": arr{}}
	}
	now := timeNow()
	count := 0
	slugs := arr{}
	sessions := arr{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		mt := info.ModTime().Unix()
		if mt <= 0 {
			continue
		}
		ageMin := int((now - mt) / 60)
		if ageMin > 120 {
			continue
		}
		count++
		slugs = append(slugs, e.Name())
		sessions = append(sessions, sessionRow(filepath.Join(d, e.Name()), ageMin))
	}
	sort.SliceStable(sessions, func(i, j int) bool {
		return sessions[i].(obj)["age_min"].(int) < sessions[j].(obj)["age_min"].(int)
	})
	return obj{"count": count, "slugs": slugs, "sessions": sessions}
}

func sessionRow(path string, ageMin int) obj {
	f := parseFlatYAML(path)
	sid := strings.TrimSuffix(filepath.Base(path), ".yaml")
	return obj{
		"id":         sid,
		"ticket":     nilIfEmpty(f["ticket"]),
		"product":    nilIfEmpty(f["product"]),
		"cwd":        nilIfEmpty(f["cwd"]),
		"started_at": nilIfEmpty(f["started_at"]),
		"age_min":    ageMin,
	}
}

// parseFlatYAML reads the preamble session-writer's flat key:value schema.
func parseFlatYAML(path string) map[string]string {
	out := map[string]string{}
	b, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	for _, ln := range strings.Split(string(b), "\n") {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || strings.HasPrefix(ln, "#") || !strings.Contains(ln, ":") {
			continue
		}
		k, v, _ := strings.Cut(ln, ":")
		out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), "'\"")
	}
	return out
}
