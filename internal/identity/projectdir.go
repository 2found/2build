package identity

import (
	"os"
	"path/filepath"
	"strings"
)

// projects/<slug>/dir records a project's primary checkout: one line, an
// absolute path. The slug alone cannot say where the repository is.

// ProjectDir is what projectHome records, "" when nothing does. The folder may
// be gone since.
func ProjectDir(projectHome string) string {
	b, err := os.ReadFile(filepath.Join(projectHome, "dir"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// SetProjectDir records dir in projectHome, writing only when it differs.
func SetProjectDir(projectHome, dir string) error {
	if ProjectDir(projectHome) == dir {
		return nil
	}
	return os.WriteFile(filepath.Join(projectHome, "dir"), []byte(dir+"\n"), 0o644)
}
